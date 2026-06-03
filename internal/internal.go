package internal

import (
	"context"
	"fmt"
	"time"

	p "github.com/cxons/cpool/pool"
)

func Check() {
	pool := p.NewPool(p.Config{
		MaxConn:     2,
		MaxIdle:     1,
		MaxLifetime: time.Hour * 1,
		ConnString:  "postgresql://postgres:chukwuma@localhost:5432/makeshiftnesa",
	})
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Second,
	)
	defer cancel()

	var v any

	err := pool.QueryRow(
		ctx,
		`SELECT pg_sleep(5)`,
	).Scan(&v)

	fmt.Println(err)

}
