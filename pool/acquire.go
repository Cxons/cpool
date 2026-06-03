package pool

import (
	"context"
)

func (p *Pool) acquire(ctx context.Context) (*conn, error) {

	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return nil, ErrPoolClosed
	}
	// check for available connections in the pool
	lenIdle := len(p.idleConns)
	lastIndex := lenIdle - 1
	// if there is an idle connection in pool then return that
	if lenIdle > 0 {
		availConn := p.idleConns[lastIndex]
		// mark in use..very important
		availConn.InUse = true
		// decrease idle conn queue
		p.idleConns = p.idleConns[:lastIndex]
		p.mu.Unlock()
		return availConn, nil
	}

	// if there is none in the pool. then create a new conn if maxconn is not exceeded
	if p.openCount < p.Config.MaxConn {
		p.mu.Unlock()
		conn, err := p.createFn(ctx)
		if err != nil {
			return nil, err
		}
		if !conn.InUse {
			conn.InUse = true
		}
		return conn, nil
	}

	// now if maxconn is reached then the routine should wait..tricky part
	waiter := &waiter{
		Ch: make(chan *conn, 1),
	}
	// append to wait queue
	p.waitQueue = append(p.waitQueue, waiter)

	// unlock is important as we do not want to block while holding lock
	p.mu.Unlock()

	// wait for connection to be available
	select {
	case conn, ok := <-waiter.Ch:
		if !ok {
			return nil, ErrPoolClosed
		}
		return conn, nil
	case <-ctx.Done():
		// if timeout remove from waiting queue
		p.mu.Lock()
		for i, w := range p.waitQueue {
			if w == waiter {
				p.waitQueue = append(p.waitQueue[:i], p.waitQueue[i+1:]...)
				break // exit loop..do not waste resources
			}
		}
		p.mu.Unlock()
		return nil, ctx.Err()

	}

}
