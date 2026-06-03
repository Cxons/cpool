package pool

import (
	"context"
	"testing"
	"time"
)

func TestClose(t *testing.T) {
	t.Run("pool actually closes", func(t *testing.T) {
		//setup
		ctx := context.Background()
		pool := Pool{}

		// execute
		_ = pool.Close(ctx)

		//assert
		if !pool.closed {
			t.Error("pool should be closed")
		}
	})

	t.Run("idle connection are destroyed", func(t *testing.T) {
		//setup
		ctx := context.Background()
		spy1 := &spyConn{}
		spy2 := &spyConn{}
		conn1 := &conn{
			pgxConn: spy1,
		}
		conn2 := &conn{
			pgxConn: spy2,
		}
		pool := Pool{
			idleConns: []*conn{conn1, conn2},
		}

		// execute
		_ = pool.Close(ctx)

		// assert
		if spy1.closedCalledCount != 1 {
			t.Error("connection not cleaned up")
		}
		if spy2.closedCalledCount != 1 {
			t.Error("connectio nnot cleaned up")
		}
	})

	t.Run("idle slice is empty", func(t *testing.T) {
		//setup
		ctx := context.Background()
		pool := Pool{
			idleConns: []*conn{{}, {}, {}}, // 3 idle connections
		}

		// execute
		_ = pool.Close(ctx)

		//assert
		if pool.idleConns != nil {
			t.Error("idle slice should be nil")
		}
	})

	t.Run("waiters are woken", func(t *testing.T) {
		//setup
		ctx := context.Background()
		config := Config{
			MaxConn: 10,
		}
		pool := Pool{
			openCount: 10,
			Config:    config,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
		}
		errChan := make(chan error)

		go func() {
			_, err := pool.acquire(ctx)
			errChan <- err
		}()

		select {
		case <-time.After(time.Second):
			t.Error("waiter did not enter queue")
		default:
			if pool.waitQueueLen() == 1 {
				goto ready
			}

			time.Sleep(time.Millisecond)
		}
	ready:

		pool.Close(ctx)

		select {
		case <-time.After(time.Second * 1):
			t.Fatal("acquire never woke up after pool close")
		case acquireErr := <-errChan:
			if acquireErr != ErrPoolClosed {
				t.Fatalf("expected pool closed error received,%v", acquireErr)
			}
		}

		if pool.waitQueueLen() != 0 {
			t.Fatal("wait queue should be empty")
		}

	})
}
