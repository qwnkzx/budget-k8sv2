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
	FaildToSendSQL        = errors.New("failed to send SQL")
	TransactionNotFound   = errors.New("This transaction not found")
	FailedDeleteFromTable = errors.New("Failed delete from table")
	FailedSort            = errors.New("Failed to sort")
)

// добавить транзакцию
func InsertRow(ctx context.Context,
	pool *pgxpool.Pool,
	t structs.Transaction,
) error {
	sqlQuery := `
	INSERT INTO transactions(
	id, info, amount, occured_at, type, author
	)
	VALUES ($1, $2, $3, $4, $5, $6)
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
		t.UserID,
	)

	if err != nil {
		return FaildToSendSQL
	}

	return nil
}

// искать по определенной транзакции
func SearchIDTransaction(
	id string,
	ctx context.Context,
	pool *pgxpool.Pool,
) (error, structs.Transaction) {
	sqlQuery := `
	SELECT id, info, amount, occured_at, type, author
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
		&transaction.UserID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FaildToSendSQL, structs.Transaction{}
		}
		return err, structs.Transaction{}
	}

	return nil, transaction
}

// получение всех транзакций
func GetAllTransactions(ctx context.Context,
	pool *pgxpool.Pool,
	name string,
) ([]structs.Transaction, error) {
	sqlQuery := `
	SELECT id,info, amount, occured_at, type, author FROM transactions 
	WHERE id = $6`
	rows, err := pool.Query(ctx, sqlQuery, name)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []structs.Transaction{}, TransactionNotFound
		}
		return []structs.Transaction{}, err
	}
	transac := make([]structs.Transaction, 0)
	val, err := pgx.CollectRows(rows, pgx.RowToStructByName[structs.Transaction])
	if err != nil {
		return []structs.Transaction{}, err
	}
	transac = append(transac, val...)

	return transac, nil

}

// поиск транзакции по определенному ID
func FindByTypeOfTransaction(
	ctx context.Context,
	pool *pgxpool.Pool,
	typ string,
) ([]structs.Transaction, error) {
	sqlQuery := `
	SELECT id, amount, occured_at, type, author FROM transactions
	WHERE type = $1
	ORDER BY id desc
	LIMIT 10 OFFSET 0;
	`
	listTransactions := make([]structs.Transaction, 0)

	rows, err := pool.Query(ctx, sqlQuery, typ)
	if err != nil {
		return []structs.Transaction{}, TransactionNotFound
	}
	values, err := pgx.CollectRows(rows, pgx.RowToStructByName[structs.Transaction])
	if err != nil {
		return []structs.Transaction{}, err
	}
	listTransactions = append(listTransactions, values...)

	return listTransactions, nil
}

// удаление из таблицы
func DeleteFromTable(
	ctx context.Context,
	pool *pgxpool.Pool,
	id_transaction string,
) error {
	sqlQuery := `
	DELETE FROM transactions WHERE id = $1;
	`
	_, err := pool.Exec(ctx, sqlQuery, id_transaction)
	if err != nil {
		return FailedDeleteFromTable
	}

	return nil
}
func SortByIncomeExpenses(
	ctx context.Context,
	pool *pgxpool.Pool,
	Type string,
) ([]structs.Transaction, error) {
	sqlQuery := `
	SELECT id, info, amount, occured_at, type, author FROM transactions 
	WHERE type = $1 
	`

	rows, err := pool.Query(ctx, sqlQuery, Type)
	if err != nil {
		return []structs.Transaction{}, FailedSort
	}

	values, err := pgx.CollectRows(rows, pgx.RowToStructByName[structs.Transaction])
	if err != nil {
		return []structs.Transaction{}, err
	}

	ListOfTransactions := make([]structs.Transaction, 0)

	ListOfTransactions = append(ListOfTransactions, values...)

	return ListOfTransactions, nil

}
