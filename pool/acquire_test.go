package pool

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// now overview of how the function should work
/*
so a request for a connection comes in
check if there is an available connection in the pool
if not check if open count is less than MaxConn if so create a new connection and use that
if not then enter the waiter queue until the connection becomes available
s


now off the top of my head what might i need to test for?
1.successful acquire from pool
2. successful acquire from handover
3. successful waiter added and channel receiving of connection
3. cancellation removes waiter from queue
4. pool closed should return an error
5.
*/

func TestAcquire(t *testing.T) {
	t.Run("acquire from idle pool", func(t *testing.T) {
		//setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1,
		}
		con := &conn{
			InUse: false,
		}
		pool := Pool{
			Config:    config,
			openCount: 8,
			idleConns: []*conn{con}, // 1 connection in idle pool
		}
		c, err := pool.acquire(ctx)

		AssertNoError(t, err)

		if c != con {
			t.Fatal("expected the same connection")
		}
		if len(pool.idleConns) != 0 {
			t.Fatal("idle conn should be dequeued")
		}
		if !c.InUse {
			t.Error("connection should be marked in use")
		}
		if pool.openCount != 8 {
			t.Errorf("expected 8 open count so no change but got%d", pool.openCount)
		}
	})

	t.Run("acquire by creation", func(t *testing.T) {
		//setup
		ctx := context.Background()
		config := Config{
			MaxIdle: 10,
			MaxConn: 15,
		}
		pool := Pool{
			Config:    config,
			openCount: 10,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
		}

		pool.createFn = func(ctx context.Context) (*conn, error) {
			pool.openCount++
			return &conn{
				pgxConn: &spyConn{},
			}, nil
		}
		// execute
		c, _ := pool.acquire(ctx)

		// assert
		if pool.openCount != 11 {
			t.Errorf("expected open count to be 11, received %d", pool.openCount)
		}
		if !c.InUse {
			t.Error("connection should be marked in use")
		}
		if len(pool.waitQueue) != 0 {
			t.Error("routine should not enter wait queue")
		}
		if c == nil {
			t.Fatal("expected connection, received nil")
		}
	})

	t.Run("create connection failure rolls back open count", func(t *testing.T) {
		//setup
		ctx := context.Background()
		config := Config{
			MaxIdle: 10,
			MaxConn: 15,
		}
		pool := Pool{
			Config:    config,
			openCount: 10,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
		}

		pool.createFn = func(ctx context.Context) (*conn, error) {
			pool.openCount++
			var err error
			err = errors.New("failed to create connection")
			if err != nil {
				pool.openCount--
			}
			return nil, err
		}
		// execute
		_, err := pool.acquire(ctx)

		// assert
		AssertError(t, err)
		if pool.openCount != 10 {
			t.Errorf("expected roll back to 10, got %d", pool.openCount)
		}
	})

	t.Run("acquire waits when pool is exhausted", func(t *testing.T) {
		//setup
		ctx := context.Background()
		config := Config{
			MaxIdle: 10,
			MaxConn: 15,
		}
		pool := Pool{
			Config:    config,
			openCount: 15,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
		}
		done := make(chan any)

		go func() {
			defer close(done)
			pool.acquire(ctx)
		}()
		// purpose of sleep is to give the acquire time to append the waiter before reading
		time.Sleep(50 * time.Millisecond) // not best solution but works

		lenQueue := pool.waitQueueLen()

		if lenQueue != 1 {
			t.Errorf("expected 1 waiter got %d", len(pool.waitQueue))
		}
	})

	t.Run("acquire wakes when connection is released", func(t *testing.T) {
		// setup
		ctx := context.Background()
		config := Config{
			MaxIdle:     10,
			MaxConn:     15,
			MaxLifetime: time.Hour * 1,
		}
		pool := Pool{
			Config:    config,
			openCount: 15,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
		}

		con := &conn{
			InUse:     true,
			pgxConn:   &spyConn{},
			CreatedAt: time.Now(),
		}
		// so the idea is to simulate release and acquire
		receivedCh := make(chan *conn)

		go func() {
			c, _ := pool.acquire(ctx)
			receivedCh <- c
		}()
		time.Sleep(50 * time.Millisecond)
		// release a connection
		err := pool.release(ctx, con)
		AssertNoError(t, err)

		receivedconn := <-receivedCh

		if receivedconn != con {
			t.Error("expected release connection")
		}
	})

	t.Run("acquire timeout removes waiter", func(t *testing.T) {
		//setup
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*100)
		defer cancel()

		config := Config{
			MaxConn:     15,
			MaxIdle:     10,
			MaxLifetime: time.Hour * 1,
		}

		pool := Pool{
			Config:    config,
			openCount: 15,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
		}

		_, err := pool.acquire(ctx)

		AssertError(t, err)

		if len(pool.waitQueue) != 0 {
			t.Error("waiter should be removed")
		}
	})

	t.Run("pool closed", func(t *testing.T) {
		// setup
		ctx := context.Background()
		pool := Pool{
			closed: true,
		}
		_, err := pool.acquire(ctx)

		AssertError(t, err)

	})

	t.Run("conncurent acquire respects max conn", func(t *testing.T) {
		// setup
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		config := Config{
			MaxConn:     15,
			MaxIdle:     10,
			MaxLifetime: time.Hour * 1,
		}
		pool := Pool{
			Config:    config,
			idleConns: []*conn{},
			waitQueue: []*waiter{},
			openCount: 0,
		}
		pool.createFn = func(ctx context.Context) (*conn, error) {
			pool.mu.Lock()
			if pool.openCount >= pool.Config.MaxConn {
				pool.mu.Unlock()
				return nil, ErrMaxConn
			}
			pool.openCount++
			pool.mu.Unlock()

			return &conn{
				pgxConn: &spyConn{},
			}, nil
		}

		var wg sync.WaitGroup

		for range 100 {
			wg.Go(func() {
				pool.acquire(ctx)
			})
		}
		wg.Wait()

		if pool.readOpenCount() > pool.readMaxConn() {
			t.Errorf("max conn should not be exceeded expected max 15,got %d", pool.readOpenCount())
		}

		if pool.readIdleConnLen() > pool.readMaxIdle() {
			t.Errorf("max idle exceeded, expected max 10 got %d", pool.readIdleConnLen())
		}

	})
}
