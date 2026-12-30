package structs

import "time"

type Transaction struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	Info       string    `json:"info"`
	Amount     float64   `json:"amount"`
	Occured_At time.Time `json:"time"`
}

type UserAccount struct {
	Name         string        `json:"name"`
	Mail         string        `json:"mail"`
	Password     string        `json:"password"`
	Transactions []Transaction `json:"transactionlist"`
}
