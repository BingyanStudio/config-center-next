package service

type ErrorKind uint8

const (
	KindInvalidArgument ErrorKind = iota + 1
	KindNotFound
	KindConflict
	KindUnauthenticated
	KindForbidden
)

type Error struct {
	Kind    ErrorKind
	Message string
	Cause   error
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return ""
}

func (e *Error) Unwrap() error { return e.Cause }
