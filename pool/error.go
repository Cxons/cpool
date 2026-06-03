package pool

import "errors"

var (
	ErrMaxConn          = errors.New("Max connection exceeded")
	ErrDoubleRelease    = errors.New("double connection release detected")
	ErrMaxIdle          = errors.New("Max idle connection exceeded")
	ErrClosedConnection = errors.New("Connection closed unexpectedly")
	ErrNilConn          = errors.New("Nil connection not allowed")
	ErrNilPgxConn       = errors.New("Nil pgx connection detected")
	ErrDestroyedConn    = errors.New("Connection already destroyed")
	ErrPoolClosed       = errors.New("Pool is closed")
)
