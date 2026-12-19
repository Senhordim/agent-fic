package store

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrEmailTaken         = errors.New("email taken")
	ErrAlreadyInHousehold = errors.New("already in household")
	ErrInviteInvalid      = errors.New("invite invalid")
	ErrInviteExpired      = errors.New("invite expired")
	ErrDuplicate          = errors.New("duplicate")
	ErrInUse              = errors.New("in use")
	ErrConflict           = errors.New("conflict")
	ErrLinked             = errors.New("linked")
	ErrInvalidAmount      = errors.New("invalid amount")
	ErrBadCursor          = errors.New("bad cursor")
	ErrCardHasPayments    = errors.New("card has payments")
	ErrPurchasePaid       = errors.New("purchase has paid invoice")
)
