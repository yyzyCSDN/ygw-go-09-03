package priorityview

import "errors"

var (
	ErrInvalidItem     = errors.New("invalid queue item")
	ErrDuplicateItem   = errors.New("queue item already exists")
	ErrEmptyQueue      = errors.New("no ready queue item")
	ErrLeaseNotFound   = errors.New("queue lease not found")
	ErrInvalidDocument = errors.New("invalid queue document")
	ErrInvalidCursor   = errors.New("priority page cursor not found")
)
