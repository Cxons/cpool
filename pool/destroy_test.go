package pool

import (
	"context"
	"sync"

	// "sync"
	"testing"
)

func TestDestroy(t *testing.T) {
	// // pattern is setup,execute and assert
	t.Run("should successfully destroy", func(t *testing.T) {
		// setup
		pool := Pool{
			openCount: 4,
		}
		ctx := context.Background()
		spyConn := &spyConn{
			closedErr:         nil,
			closedCalledCount: 0,
		}
		conn := conn{
			InUse:   true,
			Bad:     true,
			pgxConn: spyConn,
		}

		// execute
		err := pool.destroy(ctx, &conn)

		// now assert
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if !spyConn.closed {
			t.Error("connection was not closed on destroy")
		}
		if !conn.Bad {
			t.Error("connection not marked as bad before destroying")
		}
		if !conn.InUse {
			t.Error("connection not in use cannot be destroyed")
		}
	})

	// test for if close fails
	t.Run("close returns error", func(t *testing.T) {
		// setup
		pool := Pool{
			openCount: 4,
		}
		ctx := context.Background()
		spyConn := &spyConn{
			closedErr: ErrClosedConnection,
		}
		conn := conn{
			pgxConn: spyConn,
			InUse:   true,
			Bad:     true,
		}

		// execute
		err := pool.destroy(ctx, &conn)

		if err == nil {
			t.Error("expected an error, received none")
		}
		// open count should never be less than 0 when close fails
		if pool.openCount < 0 {
			t.Errorf("Expected greateer than 0 open count, got %d", pool.openCount)
		}
		// should mark as bad even when close fails
		if !conn.Bad {
			t.Error("connection should still be marked as bad even after close error")
		}

	})

	// test for when a nil conn is passed
	t.Run("nil connection ", func(t *testing.T) {
		// setup
		pool := Pool{
			openCount: 3,
		}
		ctx := context.Background()

		//execute
		err := pool.destroy(ctx, nil)

		if err == nil {
			t.Errorf("Expected %v,got nil instead", ErrNilConn)
		}
		// open count should never be less than 0 when close fails
		if pool.openCount < 0 {
			t.Errorf("Expected greateer than 0 open count, got %d", pool.openCount)
		}
	})

	// test for nil pgxConn
	t.Run("nil pgxConn", func(t *testing.T) {
		pool := Pool{
			openCount: 3,
		}
		ctx := context.Background()
		conn := conn{
			pgxConn: nil,
			Bad:     true,
			InUse:   true,
		}

		// execute
		err := pool.destroy(ctx, &conn)

		// should throw an error
		if err == nil {
			t.Errorf("Expected %v, got nil instead", ErrNilPgxConn)
		}
		// open count should never be less than 0 when close fails
		if pool.openCount < 0 {
			t.Errorf("Expected greateer than 0 open count, got %d", pool.openCount)
		}

	})

	// test for concurrent destroy calls on same conn
	t.Run("concurrent destroy calls on same conn", func(t *testing.T) {
		// setup
		pool := Pool{
			openCount: 5,
		}
		ctx := context.Background()
		spyConn := spyConn{
			closedErr: nil,
		}
		conn := conn{
			pgxConn: &spyConn,
			InUse:   true,
			Bad:     true,
		}

		var wg sync.WaitGroup
		var mu sync.Mutex

		syErrors := make([]error, 10)
		for i := range 10 {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				err := pool.destroy(ctx, &conn)
				mu.Lock()
				syErrors[idx] = err
				mu.Unlock()

			}(i)
		}
		wg.Wait()
		successCount := 0
		for _, val := range syErrors {
			if val == nil {
				successCount++
			}
		}

		if successCount != 1 {
			t.Errorf("Expected 1 successful destroy, got %d", successCount)
		}
		if spyConn.closedCalledCount != 1 {
			t.Errorf("Expected 1 pgx conn close call, got %d", spyConn.closedCalledCount)
		}
	})

}
