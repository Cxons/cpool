package pool

func (p *Pool) waitQueueLen() int {
	p.mu.Lock()
	lenQueue := len(p.waitQueue)
	p.mu.Unlock()
	return lenQueue
}

func (p *Pool) readOpenCount() int {
	p.mu.Lock()
	openCount := p.openCount
	p.mu.Unlock()
	return openCount
}

func (p *Pool) readMaxConn() int {
	p.mu.Lock()
	maxConn := p.Config.MaxConn
	p.mu.Unlock()
	return maxConn
}

func (p *Pool) readIdleConnLen() int {
	p.mu.Lock()
	idleConnLen := len(p.idleConns)
	p.mu.Unlock()
	return idleConnLen
}

func (p *Pool) readMaxIdle() int {
	p.mu.Lock()
	maxIdle := p.Config.MaxIdle
	p.mu.Unlock()
	return maxIdle
}
