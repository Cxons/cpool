package pool

import "time"

type Config struct {
	MaxConn     int           // maximum number of connections in the pool
	ConnString  string        // database connection string
	MaxIdle     int           // maximum number of connections in the idle queue
	MaxLifetime time.Duration //how long should a connection live
}
