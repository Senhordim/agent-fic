package store

import (
	"encoding/json"
	"testing"
)

func msg(role, text string) ChatMessageInput {
	parts, _ := json.Marshal([]map[string]string{{"type": "text", "text": text}})
	return ChatMessageInput{MessageID: role + "-1", Role: role, Parts: parts}
}

func TestDeriveThreadTitleFromContent(t *testing.T) {
	cases := []struct {
		name string
		msgs []ChatMessageInput
		want string
	}{
		{
			name: "saude financeira",
			msgs: []ChatMessageInput{
				msg("user", "Como está minha saúde financeira?"),
				msg("assistant", "Sua saúde financeira está equilibrada."),
			},
			want: "Saúde financeira",
		},
		{
			name: "dividas",
			msgs: []ChatMessageInput{
				msg("user", "Qual dívida quitar primeiro?"),
				msg("assistant", "Priorize a dívida com maior juros."),
			},
			want: "Dívidas e quitação",
		},
		{
			name: "sobra",
			msgs: []ChatMessageInput{
				msg("user", "Quanto sobra até o fim do mês?"),
				msg("assistant", "Sobram R$ 500,00."),
			},
			want: "Fluxo de caixa do mês",
		},
		{
			name: "fallback resposta do assistente",
			msgs: []ChatMessageInput{
				msg("user", "Me ajude por favor"),
				msg("assistant", "Separei R$ 200 para a viagem porque sobrou no orçamento."),
			},
			want: "Fluxo de caixa do mês",
		},
		{
			name: "fallback conteúdo do assistente",
			msgs: []ChatMessageInput{
				msg("user", "Oi"),
				msg("assistant", "Pronto! Estou à disposição."),
			},
			want: "Pronto! Estou à disposição.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := deriveThreadTitle(tc.msgs); got != tc.want {
				t.Errorf("deriveThreadTitle = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDeriveThreadTitleFallbackUser(t *testing.T) {
	got := deriveThreadTitle([]ChatMessageInput{msg("user", "Uma pergunta bem longa sobre planejamento financeiro familiar para o próximo ano inteiro")})
	if got == "" || len([]rune(got)) > 61 {
		t.Errorf("fallback user = %q", got)
	}
}
