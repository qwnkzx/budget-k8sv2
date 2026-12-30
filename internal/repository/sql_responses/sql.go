package sqlresponses

import (
	"context"
	"errors"
	"learn_go/internal/structs"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	FaildToSendSQL = errors.New("failed to send SQL")
)

func InsertRow(ctx context.Context,
	pool *pgxpool.Pool,
	t structs.Transaction,
) error {
	sqlQuery := `
	INSERT INTO transactions(
	id, info, amount, occured_at, type
	)
	VALUES ($1, $2, $3, $4, $5)
	ON CONFLICT (id) DO NOTHING;
	`

	now := time.Now()

	_, err := pool.Exec(ctx,
		sqlQuery,
		t.ID,
		t.Info,
		t.Amount,
		now,
		t.Type,
	)

	if err != nil {
		return FaildToSendSQL
	}

	return nil
}

func SearchIDTransaction(
	id int,
	ctx context.Context,
	pool *pgxpool.Pool,
) (error, structs.Transaction) {
	sqlQuery := `
	SELECT id, info, amount, occured_at, type
	FROM transactions 
	WHERE id = $1
	OFFSET 0
	LIMIT 5;
	`

	var transaction structs.Transaction
	err := pool.QueryRow(ctx, sqlQuery, id).Scan(
		&transaction.ID,
		&transaction.Info,
		&transaction.Amount,
		&transaction.Occured_At,
		&transaction.Type,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FaildToSendSQL, structs.Transaction{}
		}
	}

	return nil, transaction
}
