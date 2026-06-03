package pool

import (
	"context"
	"time"
)

func (p *Pool) release(ctx context.Context, conn *conn) error {

	if conn == nil {
		return ErrNilConn
	}
	if conn.pgxConn == nil {
		return ErrNilPgxConn
	}
	p.mu.Lock()

	// if pool is closed then destroy connection
	if p.closed {
		p.mu.Unlock()
		return p.destroy(ctx, conn)
	}

	// if max lifetime is exceeded destroy also
	if time.Since(conn.CreatedAt) > p.Config.MaxLifetime {
		p.mu.Unlock()
		return p.destroy(ctx, conn)
	}

	// prevent double release
	if !conn.InUse {
		p.mu.Unlock()
		return ErrDoubleRelease
	}

	// then mark not in use
	conn.InUse = false

	// validate the connection is still valid...remember to implement marking during conn usage wrapper
	if conn.Bad {
		p.mu.Unlock()
		return p.destroy(ctx, conn)
	}

	// check for waiter and hand over if available
	if len(p.waitQueue) > 0 {
		// dequeue under lock
		waiter := p.waitQueue[0]
		p.waitQueue = p.waitQueue[1:]

		// then mark conn in use
		conn.InUse = true
		p.mu.Unlock()
		waiter.Ch <- conn
		return nil
	} else {
		// if not available then put connection into idle pool
		// if max idle exceeded destroy the connection
		if len(p.idleConns) >= p.Config.MaxIdle {
			p.mu.Unlock()
			return p.destroy(ctx, conn)

		}
		// add back to idle pool
		p.idleConns = append(p.idleConns, conn)
	}
	p.mu.Unlock()
	return nil
}
