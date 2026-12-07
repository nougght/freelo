package service

import "errors"

// error keys returned to the client
const (
	KeyInsufficientBalance      = "insufficient_balance"
	KeyInvalidInput             = "invalid_input"
	KeyInvalidCredentials       = "invalid_credentials"
	KeyInvalidToken             = "invalid_token"
	KeyUserNotFound             = "user_not_found"
	KeyFreelanceProfileNotFound = "freelance_profile_not_found"
	KeyEmailTaken               = "email_taken"
	KeyUsernameTaken            = "username_taken"
)

type Error struct {
	Key string
	Err error
}

func NewError(key string, err error) *Error {
	return &Error{Key: key, Err: err}
}

func (e *Error) Error() string {
	return e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

var (
	errInsufficientBalance      = NewError(KeyInsufficientBalance, errors.New("insufficient available balance"))
	ErrUserNotFound             = NewError(KeyUserNotFound, errors.New("user not found"))
	ErrFreelanceProfileNotFound = NewError(KeyFreelanceProfileNotFound, errors.New("freelance profile not found"))
	ErrEmailTaken               = NewError(KeyEmailTaken, errors.New("email already taken"))
	ErrUsernameTaken            = NewError(KeyUsernameTaken, errors.New("username already taken"))
	ErrInvalidCredentials       = NewError(KeyInvalidCredentials, errors.New("invalid email or password"))
	ErrInvalidToken             = NewError(KeyInvalidToken, errors.New("invalid or missing token"))
)

func invalidInput(message string) *Error {
	return NewError(KeyInvalidInput, errors.New(message))
}

const (
	KeyResourceNotFound = "resource_not_found"
	KeyActionForbidden  = "action_forbidden"
	KeyStateConflict    = "state_conflict"
)

var (
	errResourceNotFound = NewError(KeyResourceNotFound, errors.New("requested resource not found"))
	errActionForbidden  = NewError(KeyActionForbidden, errors.New("this action is unavailable to this user"))
	errStateConflict    = NewError(KeyStateConflict, errors.New("this action was already taken or is unavailable in the current state"))
)
