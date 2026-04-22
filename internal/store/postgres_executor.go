package store

import (
	"context"
	"fmt"
	"strings"

	embedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresExecutor binds the repository executor boundary to an embedded Postgres instance.
type PostgresExecutor struct {
	postgres     *embedpostgres.EmbeddedPostgres
	pool         *pgxpool.Pool
	capabilities map[Capability]bool
}

func NewPostgresExecutor(ctx context.Context, cfg Config) (*PostgresExecutor, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	port := 5433
	database := "agent_memory"
	username := "postgres"
	password := "postgres"

	ep := embedpostgres.NewDatabase(
		embedpostgres.DefaultConfig().
			Port(uint32(port)).
			Database(database).
			Username(username).
			Password(password),
	)
	if err := ep.Start(); err != nil {
		return nil, err
	}

	dsn := cfg.DSN
	if dsn == "embedded://postgres" || dsn == "postgres://embedded" {
		dsn = fmt.Sprintf("postgres://%s:%s@localhost:%d/%s?sslmode=disable", username, password, port, database)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		_ = ep.Stop()
		return nil, err
	}

	exec := &PostgresExecutor{
		postgres:     ep,
		pool:         pool,
		capabilities: map[Capability]bool{},
	}
	for capability, enabled := range cfg.Capabilities {
		exec.capabilities[capability] = enabled
	}
	_ = exec.detectCapabilities()

	return exec, nil
}

func (p *PostgresExecutor) Close(ctx context.Context) error {
	if p.pool != nil {
		p.pool.Close()
	}
	if p.postgres != nil {
		return p.postgres.Stop()
	}
	return nil
}

func (p *PostgresExecutor) Exec(cmd ExecCommand) error {
	_, err := p.pool.Exec(context.Background(), rewritePlaceholders(cmd.SQL), cmd.Args...)
	return err
}

func (p *PostgresExecutor) QueryOne(cmd ExecCommand) (map[string]any, error) {
	rows, err := p.pool.Query(context.Background(), rewritePlaceholders(cmd.SQL), cmd.Args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values, err := collectRows(rows)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, nil
	}
	return values[0], nil
}

func (p *PostgresExecutor) QueryMany(cmd ExecCommand) ([]map[string]any, error) {
	rows, err := p.pool.Query(context.Background(), rewritePlaceholders(cmd.SQL), cmd.Args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectRows(rows)
}

func (p *PostgresExecutor) HasCapability(cap Capability) bool {
	return p.capabilities[cap]
}

func (p *PostgresExecutor) detectCapabilities() error {
	_, err := p.pool.Exec(context.Background(), "CREATE EXTENSION IF NOT EXISTS vector")
	if err != nil {
		if strings.Contains(err.Error(), "extension \"vector\" is not available") {
			p.capabilities[CapabilityPgvector] = false
			return nil
		}
		return err
	}
	p.capabilities[CapabilityPgvector] = true
	return nil
}

func rewritePlaceholders(sql string) string {
	var b strings.Builder
	arg := 1
	for _, ch := range sql {
		if ch == '?' {
			b.WriteString(fmt.Sprintf("$%d", arg))
			arg++
			continue
		}
		b.WriteRune(ch)
	}
	return b.String()
}
