package pool

import "context"

func (p *Pool) destroy(ctx context.Context, conn *conn) error {

	if conn == nil {
		return ErrNilConn
	}
	if conn.pgxConn == nil {
		return ErrNilPgxConn
	}
	p.mu.Lock()
	if conn.Destroyed {
		p.mu.Unlock()
		return ErrDestroyedConn
	}

	p.mu.Unlock()
	err := conn.pgxConn.Close(ctx)
	if err != nil {
		return err
	}
	p.mu.Lock()
	p.openCount--
	conn.Destroyed = true
	p.mu.Unlock()
	return nil
}
