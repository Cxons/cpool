package pool

import (
	"context"
	"sync"
)

type CPool interface {
	createConn(ctx context.Context) (*conn, error)
}

type Pool struct {
	mu sync.Mutex

	Config    Config
	waitQueue []*waiter
	idleConns []*conn
	closed    bool

	openCount int // how many total connections are available

	createFn func(ctx context.Context) (*conn, error)
}

type waiter struct {
	Ch chan *conn
}

func NewPool(config Config) *Pool {

	// initializes the necessary queues
	waitQueue := make([]*waiter, 0)
	idleConn := make([]*conn, 0)
	pool := &Pool{
		Config:    config,
		waitQueue: waitQueue,
		idleConns: idleConn,
		openCount: 0,
		closed:    false,
	}
	pool.createFn = pool.createConn
	return pool

}
