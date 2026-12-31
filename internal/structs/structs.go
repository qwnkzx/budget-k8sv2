package structs

import "time"

type Transaction struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	Info       string    `json:"info"`
	Amount     int64     `json:"amount"`
	Occured_At time.Time `json:"time"`
	UserID     string    `json:"user_id"`
}

type UserAccount struct {
	Name     string `json:"name"`
	Mail     string `json:"mail"`
	Password string `json:"-"`
	UserID   string `json:"user_id"`
}
