package structs

type Transaction struct {
	Type   string  `json:"type"`
	Info   string  `json:"info"`
	Amount float64 `json:"amount"`
}

type UserAccount struct {
	Name         string        `json:"name"`
	Mail         string        `json:"mail"`
	Password     string        `json:"password"`
	Transactions []Transaction `json:"transactionlist"`
}
