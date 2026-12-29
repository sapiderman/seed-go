package connector

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sapiderman/seed-go/internal/config"
)

// PgxPool is the Pgx connection pool
type PgxPool struct {
	pool *pgxpool.Pool
}

// PgxNewConnection initialize connection pol
func PgxNewConnection(ctx context.Context) (*PgxPool, error) {
	logf := slog.With("module", "pgx", "fn", "PgxNewConnection")

	pgxConnectorStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
		config.C.PSQL.Host, config.C.PSQL.Port, config.C.PSQL.User, config.C.PSQL.Pass, config.C.PSQL.DBName)

	conn, err := pgxpool.New(ctx, pgxConnectorStr)
	if err == nil {
		err = conn.Ping(ctx)
	}
	if err != nil {
		logf.Error("connect failed", "err", err)
		return nil, err
	}

	pg := PgxPool{pool: conn}
	return &pg, nil
}

// PgxCloseConnection close
func (p *PgxPool) PgxCloseConnection(ctx context.Context) error {

	p.pool.Close()
	return nil
}

// InsertUser inserts a single user to the database
func (p *PgxPool) InsertUser(ctx context.Context, users *NewUser) error {
	logf := slog.With("module", "pgx", "fn", "InsertUser")

	if _, err := p.pool.Exec(ctx, `insert into shortened_urls(id, url) values ($1, $2)	on conflict (id) do update set url=excluded.url`, users); err != nil {
		logf.Error("insert user failed", "err", err)
		return err
	}

	return nil
}

// CreateAllTables queries for a user name
func (p *PgxPool) CreateAllTables(ctx context.Context) ([]Device, error) {
	logf := slog.With("module", "pgx", "fn", "CreateAllTables")

	_, err := p.pool.Exec(ctx, createTblUsersSQL)
	if err != nil {
		logf.Error("create users table failed", "err", err)
		return nil, err
	}
	_, err = p.pool.Exec(ctx, createTblDevicesSQL)
	if err != nil {
		logf.Error("create devices table failed", "err", err)
		return nil, err
	}

	devices := []Device{}
	return devices, nil
}

// InsertDevice inserts a single user to the database
func (p *PgxPool) InsertDevice(ctx context.Context, users *NewUser) error {
	return nil
}

// InsertArticle inserts a single user to the database
func (p *PgxPool) InsertArticle(ctx context.Context, users *NewUser) error {
	return nil
}

// FindUserName queries for a user name
func (p *PgxPool) FindUserName(ctx context.Context, users *NewUser) error {
	return nil
}

// ListAllUsers queries for a user name
func (p *PgxPool) ListAllUsers(ctx context.Context) ([]User, error) {
	users := []User{}

	return users, nil
}

// ListAllDevices queries for a user name
func (p *PgxPool) ListAllDevices(ctx context.Context) ([]Device, error) {
	logf := slog.With("module", "pgx", "fn", "ListAllDevices")

	_, err := p.pool.Exec(ctx, `SELECT * FROM devices`)
	if err != nil {
		logf.Error("list devices failed", "err", err)
		return nil, err
	}

	devices := []Device{}
	return devices, nil
}

// ListAllArticles queries for a user name
func (p *PgxPool) ListAllArticles(ctx context.Context) error {
	return nil
}
