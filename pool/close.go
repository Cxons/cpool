package pool

import "context"

func (p *Pool) Close(ctx context.Context) error {
	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return nil
	}

	p.closed = true

	idle := p.idleConns

	// remove all idle connections
	p.idleConns = nil

	waiters := p.waitQueue

	p.waitQueue = nil

	p.mu.Unlock()

	// close all waiters s
	for _, waiter := range waiters {
		close(waiter.Ch)
	}

	var firstErr error // apparently this is a pattern i.e returning the first error amongst others

	for _, conn := range idle {
		if err := p.destroy(ctx, conn); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr

}
