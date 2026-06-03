package pool

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (p *Pool) QueryRow(ctx context.Context, query string, args ...any) *RowWrapper {
	return &RowWrapper{
		pool:  p,
		ctx:   ctx,
		query: query,
		args:  args,
	}
}
func (r *RowWrapper) Scan(dest ...any) error {
	return r.pool.withConn(r.ctx, func(conn *conn) error {
		return conn.pgxConn.QueryRow(r.ctx, r.query, r.args...).Scan(dest...)
	})
}

// Query is special because of it should not release the connection immediately
func (p *Pool) Query(ctx context.Context, query string, args ...any) (*RowsWrapper, error) {

	conn, err := p.acquire(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := conn.pgxConn.Query(ctx, query, args...)

	if err != nil {
		p.release(ctx, conn)
		return nil, err
	}

	return &RowsWrapper{
		pool: p,
		rows: rows,
		conn: conn,
	}, nil
}

func (r *RowsWrapper) Next() bool {
	ok := r.rows.Next()

	if !ok {
		r.Close()
	}
	return ok
}

func (r *RowsWrapper) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r *RowsWrapper) Err() error {
	return r.rows.Err()
}

func (r *RowsWrapper) Values() ([]any, error) {
	return r.rows.Values()
}

func (r *RowsWrapper) FieldDescriptions() []pgconn.FieldDescription {
	return r.rows.FieldDescriptions()
}

func (r *RowsWrapper) Close() {
	r.once.Do(func() {
		r.rows.Close()
		// release connection on close
		r.pool.release(context.Background(), r.conn)
	})

}

func (p *Pool) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	var tag pgconn.CommandTag
	err := p.withConn(ctx, func(c *conn) error {
		var err error
		tag, err = c.pgxConn.Exec(ctx, query, args...)
		return err
	})
	return tag, err
}

func (p *Pool) Ping(ctx context.Context) error {
	return p.withConn(ctx, func(conn *conn) error {
		return conn.pgxConn.Ping(ctx)
	})
}

func (p *Pool) Begin(ctx context.Context) (*Tx, error) {

	conn, err := p.acquire(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := conn.pgxConn.Begin(ctx)
	if err != nil {
		p.release(ctx, conn)
		return nil, err
	}

	return &Tx{
		conn: conn,
		tx:   tx,
		pool: p,
	}, nil

}

func (t *Tx) Commit(ctx context.Context) error {
	var err error

	t.once.Do(func() {
		err = t.tx.Commit(ctx)
		_ = t.pool.release(ctx, t.conn)
	})
	return err
}

func (t *Tx) RollBack(ctx context.Context) error {
	var err error

	t.once.Do(func() {
		err = t.tx.Rollback(ctx)
		_ = t.pool.release(ctx, t.conn)
	})
	return err
}

func (t *Tx) Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	return t.tx.Exec(ctx, query, args...)
}

func (t *Tx) Query(ctx context.Context, query string, args ...any) (pgx.Rows, error) {
	return t.tx.Query(ctx, query, args...)
}

func (t *Tx) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	return t.tx.QueryRow(ctx, query, args...)
}
