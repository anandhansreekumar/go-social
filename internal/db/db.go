package db

import (
	"context"
	"database/sql"
	"time"
)

// New returns a pinged PostgreSQL connection pool. maxIdleTime is a duration
// string such as "15m". The caller must register the "postgres" driver and close
// the pool.
func New(addr string, maxOpenConns, maxIdleConns int, maxIdleTime string) (*sql.DB, error) {
	db, err := sql.Open("postgres", addr)
	if err != nil {
		return nil, err
	}

	duration, err := time.ParseDuration(maxIdleTime)
	if err != nil {
		return nil, err
	}

	db.SetConnMaxIdleTime(duration)
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)

	// Connectivity test
	err = testDbConnectivity(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// testDbConnectivity pings the database to verify that a connection can be
// established. It returns an error if the ping fails or does not complete
// within 5 seconds.
func testDbConnectivity(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return db.PingContext(ctx)
}
