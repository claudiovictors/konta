package config

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
)

func (d *DatabaseConfig) Connect() (*sql.DB, error) {
	dsn := mysql.Config{
		User:      d.Username,
		Passwd:    d.Password,
		Net:       "tcp",
		Addr:      fmt.Sprintf("%s:%d", d.HostName, d.Port),
		DBName:    d.Dbname,
		Collation: d.Charset,
		ParseTime: d.ParseTime,
	}

	db, err := sql.Open(d.Driver, dsn.FormatDSN())
	if err != nil {
		return nil, err
	}

	if d.Pool.MaxOpen > 0 {
		db.SetMaxOpenConns(d.Pool.MaxOpen)
	}
	if d.Pool.MaxIdle > 0 {
		db.SetMaxIdleConns(d.Pool.MaxIdle)
	}
	if d.Pool.MaxConn > 0 {
		db.SetConnMaxLifetime(time.Duration(d.Pool.MaxConn) * time.Minute)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return db, nil
}
