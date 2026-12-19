package ofx

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
)

type ExistingTxn struct {
	ID          uuid.UUID
	OccurredOn  time.Time
	AmountCents int64
	Kind        string
	Description string
	ImportFitID *string
	Ignored     bool
}

type MatchStatus string

const (
	StatusNew             MatchStatus = "new"
	StatusMatchedExisting MatchStatus = "matched_existing"
	StatusAlreadyImported MatchStatus = "already_imported"
)

type MatchOutcome struct {
	Statuses        []MatchStatus
	MatchedTxnID    map[int]uuid.UUID
	MatchedExisting map[uuid.UUID]bool
}

// NormalizeDescription remove acentos, baixa caixa e mantém apenas letras/dígitos separados por espaço.
func NormalizeDescription(s string) string {
	decomposed := norm.NFD.String(s)
	var b strings.Builder
	lastSpace := true
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func meaningfulTokens(normalized string) map[string]bool {
	out := make(map[string]bool)
	for _, tok := range strings.Fields(normalized) {
		if len([]rune(tok)) >= 3 {
			out[tok] = true
		}
	}
	return out
}

func descriptionScore(a, b string) float64 {
	na, nb := NormalizeDescription(a), NormalizeDescription(b)
	if na == "" || nb == "" {
		return 0
	}
	if (len([]rune(na)) >= 3 && strings.Contains(nb, na)) || (len([]rune(nb)) >= 3 && strings.Contains(na, nb)) {
		return 1
	}
	ta, tb := meaningfulTokens(na), meaningfulTokens(nb)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	smaller := len(ta)
	if len(tb) < smaller {
		smaller = len(tb)
	}
	common := 0
	for tok := range ta {
		if tb[tok] {
			common++
		}
	}
	ratio := float64(common) / float64(smaller)
	if ratio >= 0.5 {
		return ratio
	}
	return 0
}

func SimilarDescription(a, b string) bool {
	return descriptionScore(a, b) > 0
}

func dayDiff(a, b time.Time) int {
	// datas civis (UTC meia-noite): diferença em dias inteiros
	d := int64(a.Sub(b) / (24 * time.Hour))
	if d < 0 {
		d = -d
	}
	if d > 1000000 {
		return 1000000
	}
	return int(d)
}

type matchCandidate struct {
	entryIdx int
	txnID    uuid.UUID
	dayDiff  int
	score    float64
}

// Match classifica entradas OFX contra transações existentes (FITID e depois fuzzy 1:1).
func Match(entries []Entry, existing []ExistingTxn) MatchOutcome {
	out := MatchOutcome{
		Statuses:        make([]MatchStatus, len(entries)),
		MatchedTxnID:    make(map[int]uuid.UUID),
		MatchedExisting: make(map[uuid.UUID]bool),
	}
	for i := range out.Statuses {
		out.Statuses[i] = StatusNew
	}
	fitMap := make(map[string]ExistingTxn)
	fuzzyPool := make([]ExistingTxn, 0, len(existing))
	for _, t := range existing {
		if t.ImportFitID != nil && *t.ImportFitID != "" {
			fitMap[*t.ImportFitID] = t
		} else {
			fuzzyPool = append(fuzzyPool, t)
		}
	}
	for i, e := range entries {
		if t, ok := fitMap[e.FitID]; ok {
			out.Statuses[i] = StatusAlreadyImported
			out.MatchedExisting[t.ID] = true
		}
	}

	candidates := make([]matchCandidate, 0)
	for i, e := range entries {
		if out.Statuses[i] != StatusNew {
			continue
		}
		for _, t := range fuzzyPool {
			if t.Kind != e.Kind || t.AmountCents != e.AmountCents {
				continue
			}
			diff := dayDiff(e.OccurredOn, t.OccurredOn)
			if diff > 1 {
				continue
			}
			score := descriptionScore(e.Description, t.Description)
			if score <= 0 {
				continue
			}
			candidates = append(candidates, matchCandidate{entryIdx: i, txnID: t.ID, dayDiff: diff, score: score})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.dayDiff != b.dayDiff {
			return a.dayDiff < b.dayDiff
		}
		if a.score != b.score {
			return a.score > b.score
		}
		if a.txnID != b.txnID {
			return a.txnID.String() < b.txnID.String()
		}
		return a.entryIdx < b.entryIdx
	})
	for _, c := range candidates {
		if out.Statuses[c.entryIdx] != StatusNew || out.MatchedExisting[c.txnID] {
			continue
		}
		out.Statuses[c.entryIdx] = StatusMatchedExisting
		out.MatchedTxnID[c.entryIdx] = c.txnID
		out.MatchedExisting[c.txnID] = true
	}
	return out
}
