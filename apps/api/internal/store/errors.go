package store

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrEmailTaken         = errors.New("email taken")
	ErrAlreadyInHousehold = errors.New("already in household")
	ErrInviteInvalid      = errors.New("invite invalid")
	ErrInviteExpired      = errors.New("invite expired")
)
