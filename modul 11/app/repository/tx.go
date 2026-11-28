package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

// WithTx mengeksekusi transaksi dengan mekanisme retry otomatis bila terjadi serialization/deadlock error.
func (m *TxManager) WithTx(ctx context.Context, fn func(tx DBTX) error) error {
	const maxRetries = 3
	var err error

	for i := 0; i < maxRetries; i++ {
		err = m.runOnce(ctx, fn)
		if err == nil {
			return nil
		}

		// Cek error serialization failure (40001) / deadlock (40P01)
		if pgErr, ok := err.(*pgconn.PgError); ok && (pgErr.Code == "40001" || pgErr.Code == "40P01") {
			continue
		}
		break
	}
	return err
}

// WithTxOnce sama dengan WithTx, tetapi TIDAK PERNAH melakukan retry.
// Dipakai ketika fn melakukan tindakan luar (seperti kirim email/enqueue task)
// sambil memegang lock database, agar tindakan luar tersebut tidak diulang.
func (m *TxManager) WithTxOnce(ctx context.Context, fn func(tx DBTX) error) error {
	return m.runOnce(ctx, fn)
}

func (m *TxManager) runOnce(ctx context.Context, fn func(tx DBTX) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return nil
}