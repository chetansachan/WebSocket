package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"websocket-chat/migrations"
)

// Bootstrap connects to the configured database, creating it when the server
// reports that it does not exist yet, and then applies the embedded schema.
//
// Free hosting tiers rarely expose a psql shell, so the service provisions its
// own database on first boot. Every statement in the schema is idempotent.
func Bootstrap(ctx context.Context, databaseURL string) error {
	conn, err := connectOrCreate(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, migrations.InitSQL); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}

	return nil
}

func connectOrCreate(ctx context.Context, databaseURL string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err == nil {
		return conn, nil
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "3D000" {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	cfg, parseErr := pgx.ParseConfig(databaseURL)
	if parseErr != nil {
		return nil, parseErr
	}

	target := cfg.Database
	cfg.Database = "postgres"

	admin, adminErr := pgx.ConnectConfig(ctx, cfg)
	if adminErr != nil {
		return nil, fmt.Errorf("connect admin database: %w", adminErr)
	}
	defer admin.Close(ctx)

	if _, execErr := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{target}.Sanitize()); execErr != nil {
		var createErr *pgconn.PgError
		// 42P04: someone else created it between the failed connect and now.
		if !errors.As(execErr, &createErr) || createErr.Code != "42P04" {
			return nil, fmt.Errorf("create database %s: %w", target, execErr)
		}
	}

	conn, err = pgx.Connect(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect created database: %w", err)
	}

	return conn, nil
}
