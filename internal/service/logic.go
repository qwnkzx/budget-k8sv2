package service

import (
	"context"
	"errors"
	"fmt"
	sqlresponses "learn_go/internal/repository/sql_responses"
	"learn_go/internal/structs"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUser(u structs.UserAccount) (structs.UserAccount, error) {

	if err := CheckPassword(u.Password); err != nil {
		return structs.UserAccount{}, err
	}

	if err := CheckMail(u.Mail); err != nil {
		return structs.UserAccount{}, err
	}
	CheckMail(u.Mail)
	newUser := structs.UserAccount{
		Name:     u.Name,
		Password: u.Password,
		Mail:     u.Mail,
		UserID:   GenerateID(),
	}
	return newUser, nil
}

/*
основаня логика приложения
*/

func SendToDatabase(
	ctx context.Context,
	t structs.Transaction,
	u structs.UserAccount,
	pool *pgxpool.Pool,
) error {
	validStruct, err := CheckTransaction(t)
	if err != nil {
		return err
	}
	sqlresponses.InsertRow(ctx, pool, validStruct)
	return nil
}

func SelectById(
	ctx context.Context,
	user structs.UserAccount,
	t structs.Transaction,
	pool *pgxpool.Pool,
) (structs.Transaction, error) {
	if t.UserID != user.UserID {
		return structs.Transaction{}, fmt.Errorf("ошибка")
	}
	err, validStruct := sqlresponses.SearchIDTransaction(t.UserID, ctx, pool)
	if err != nil {
		return structs.Transaction{}, err
	}
	return validStruct, nil
}

func GetTransactions(
	ctx context.Context,
	pool *pgxpool.Pool,
	u structs.UserAccount,
) ([]structs.Transaction, error) {
	if u.UserID == "" {
		return []structs.Transaction{}, ErrToApplyAuthor
	}
	validListTransactions, err := sqlresponses.GetAllTransactions(ctx, pool, u.UserID)
	if err != nil {
		return []structs.Transaction{}, err
	}
	return validListTransactions, nil
}

func DeleteFromDatabase(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
) error {
	if id == "" {
		return errors.New("Incorrect to write id transaction")
	}
	if err := sqlresponses.DeleteFromTable(ctx, pool, id); err != nil {
		return sqlresponses.FailedDeleteFromTable
	}
	return nil
}

func SortByType(
	ctx context.Context,
	pool *pgxpool.Pool,
	Type string,
) ([]structs.Transaction, error) {

	ListOfTRansctions, err := sqlresponses.SortByIncomeExpenses(ctx, pool, Type)
	if err != nil {
		return []structs.Transaction{}, sqlresponses.FailedSort
	}
	return ListOfTRansctions, nil
}
