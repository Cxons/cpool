package pool

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestRelease(t *testing.T) {
	t.Run("Successful handover to waiter", func(t *testing.T) {
		// setup
		ctx := context.Background()
		// create a waiter
		wt := &waiter{
			Ch: make(chan *conn, 1),
		}
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{wt}, // 1 waiter
			idleConns: []*conn{},
		}
		spyConn := &spyConn{
			closedErr: nil,
		}
		conn := &conn{
			pgxConn:   spyConn,
			InUse:     true,
			CreatedAt: time.Now().Add(time.Minute * -30),
		}

		// execute
		err := pool.release(ctx, conn)

		// assert

		// should return no error
		AssertNoError(t, err)

		// wait queue length should be reduced
		if len(pool.waitQueue) != 0 {
			t.Error("wait queue not corrected decremented")
		}

		// make sure that idle conns remains the same
		if len(pool.idleConns) != 0 {
			t.Errorf("expected len of idle conns to be 0, received%d", len(pool.idleConns))
		}
	})

	t.Run("Successful release into idle pool", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{}, // no waiter
			idleConns: []*conn{},   // 0 idle connections
		}
		spyConn := &spyConn{
			closedErr: nil,
		}
		conn := &conn{
			pgxConn:   spyConn,
			InUse:     true,
			CreatedAt: time.Now().Add(time.Minute * -30),
		}

		// execute
		err := pool.release(ctx, conn)

		// assert
		AssertNoError(t, err)

		// confirm that len of idle connection increased
		if len(pool.idleConns) == 0 {
			t.Errorf("expected non zero connections in pool, got %d", len(pool.idleConns))
		}

	})

	t.Run("double release", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{}, // no waiter
			idleConns: []*conn{},   // 0 idle connections
		}
		spyConn := &spyConn{
			closedErr: nil,
		}
		conn := &conn{
			pgxConn:   spyConn,
			InUse:     false, // not sure if it is a good idea but i test for double release here
			CreatedAt: time.Now().Add(time.Minute * -30),
		}

		// execute
		err := pool.release(ctx, conn)

		AssertError(t, err)
	})

	t.Run("pool closed", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{}, // no waiter
			idleConns: []*conn{},   // 0 idle connections
			closed:    true,
		}
		spyConn := &spyConn{
			closedErr: nil,
		}
		conn := &conn{
			pgxConn:   spyConn,
			InUse:     true,
			CreatedAt: time.Now().Add(time.Minute * -30),
		}

		// execute
		_ = pool.release(ctx, conn)

		if !conn.Destroyed {
			t.Error("connection should be destroyed")
		}
	})

	t.Run("nil conn", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{}, // no waiter
			idleConns: []*conn{},   // 0 idle connections
		}

		err := pool.release(ctx, nil)

		if err != ErrNilConn {
			t.Errorf("error expected%v,error received%v", ErrNilConn, err)
		}

	})
	t.Run("nil pgxConn", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{}, // no waiter
			idleConns: []*conn{},   // 0 idle connections
		}
		conn := &conn{
			pgxConn:   nil,
			InUse:     true,
			CreatedAt: time.Now().Add(time.Minute * -30),
		}

		err := pool.release(ctx, conn)

		if err != ErrNilPgxConn {
			t.Errorf("error expected%v,error received%v", ErrNilPgxConn, err)
		}
	})

	t.Run("max idle exceeded", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     4, // 4 maximum idle connections allowed
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			waitQueue: []*waiter{},                 // no waiter
			idleConns: []*conn{{}, {}, {}, {}, {}}, // 5 idle connections exceeds max idle
		}
		spyConn := &spyConn{
			closedErr: nil,
		}
		conn := &conn{
			pgxConn:   spyConn,
			InUse:     true,
			CreatedAt: time.Now().Add(time.Minute * -30),
		}

		// execute
		_ = pool.release(ctx, conn)

		if !conn.Destroyed {
			t.Error("connection should be destroyed")
		}
	})

	t.Run("max lifetime exceeded", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{
			Config:    config,
			openCount: 12,
			waitQueue: []*waiter{},         // no waiter
			idleConns: []*conn{{}, {}, {}}, // 4 idle connections
		}
		spyConn := &spyConn{
			closedErr: nil,
		}
		conn := &conn{
			pgxConn:   spyConn,
			InUse:     true,
			CreatedAt: time.Now().Add(time.Minute * -62), // so 62 minutes ago or 1hour,2 min
		}

		// execute
		_ = pool.release(ctx, conn)

		if !conn.Destroyed {
			t.Error("connection should be destroyed")
		}

	})

	t.Run("concurrent releases same connection", func(t *testing.T) {
		var wg sync.WaitGroup
		conn := &conn{InUse: true, pgxConn: &spyConn{}}
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1, // 1 hour
		}
		pool := Pool{Config: config}

		for range 100 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				pool.release(context.Background(), conn)
			}()
		}
		wg.Wait()
		// Should not panic or race
	})

	t.Run("bad connection destroyed", func(t *testing.T) {
		pool := Pool{
			Config: Config{
				MaxIdle: 10,
				MaxConn: 20,
			},
		}

		conn := &conn{
			InUse:   true,
			Bad:     true,
			pgxConn: &spyConn{},
		}

		_ = pool.release(context.Background(), conn)

		if !conn.Destroyed {
			t.Fatal("expected bad conn to be destroyed")
		}
	})

}

func AssertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("expected no error received%v", err)
	}
}

func AssertError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Error("expected an error received none")
	}
}
