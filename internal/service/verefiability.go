package service

import (
	"errors"
	"learn_go/internal/structs"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrToApplyName   = errors.New("Failed to write name, please try again :)")
	ShortPassword    = errors.New("Your password less 8 characters")
	ErrPasswordWeak  = errors.New("Пароль должен быть более надежный")
	ErrInvalidEmail  = errors.New("некорректный формат email")
	ErrInvalidAmount = errors.New("сумма транзакции должна быть больше нуля")
	ErrEmptyType     = errors.New("тип транзакции не может быть пустым")
	ErrToApplyAuthor = errors.New("Неверно указано имя")
)

func CheckName(name string) error {
	if name == "" {
		return ErrToApplyName
	}
	return nil
}

func CheckPassword(pass string) error {
	if utf8.RuneCountInString(pass) < 8 {
		return ShortPassword
	}
	var (
		hasUpper  bool
		hasLower  bool
		hasNumber bool
		hasSymbol bool
	)

	for _, char := range pass {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSymbol = true
		}
	}
	if !hasUpper || !hasLower || !hasNumber || !hasSymbol {
		return ErrPasswordWeak
	}

	return nil
}

func CheckTransactionS(t []structs.Transaction) ([]structs.Transaction, error) {
	if t == nil {
		return make([]structs.Transaction, 0), nil
	}
	return t, nil
}

func CheckTransaction(t structs.Transaction) (structs.Transaction, error) {
	if t.Amount <= 0 {
		return structs.Transaction{}, ErrInvalidAmount
	}
	if t.Type == "" {
		return structs.Transaction{}, ErrEmptyType
	}
	if t.Author == "" {
		return structs.Transaction{}, ErrToApplyAuthor
	}
	return t, nil
}

func CheckMail(email string) error {
	email = strings.TrimSpace(email)
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return ErrInvalidEmail
	}
	parts := strings.Split(addr.Address, "@")
	if len(parts) != 2 || !strings.Contains(parts[1], ".") {
		return ErrInvalidEmail
	}
	return nil

}
