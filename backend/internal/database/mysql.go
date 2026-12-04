package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"

	"online-certifications-tracker/backend/internal/config"
)

const (
	maxOpenConnections = 25
	maxIdleConnections = 25
	connectionMaxAge   = 5 * time.Minute
)

func Connect(cfg config.Config) (*sql.DB, error) {
	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("connect to mysql: DB_HOST, DB_USER, and DB_NAME are required")
	}
	if cfg.DBPort < 1 || cfg.DBPort > 65535 {
		return nil, fmt.Errorf("connect to mysql: DB_PORT must be between 1 and 65535")
	}
	if cfg.DBConnectTimeout <= 0 {
		return nil, fmt.Errorf("connect to mysql: connection timeout must be positive")
	}

	driverConfig := mysql.Config{
		User:      cfg.DBUser,
		Passwd:    cfg.DBPassword,
		Net:       "tcp",
		Addr:      net.JoinHostPort(cfg.DBHost, strconv.Itoa(cfg.DBPort)),
		DBName:    cfg.DBName,
		Timeout:   cfg.DBConnectTimeout,
		ParseTime: true,
	}
	if cfg.DBTLS != "" && cfg.DBTLS != "false" {
		driverConfig.TLSConfig = cfg.DBTLS
	}

	db, err := sql.Open("mysql", driverConfig.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open mysql connection: %w", err)
	}
	db.SetMaxOpenConns(maxOpenConnections)
	db.SetMaxIdleConns(maxIdleConnections)
	db.SetConnMaxLifetime(connectionMaxAge)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DBConnectTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping mysql database: %w", err)
	}

	return db, nil
}
