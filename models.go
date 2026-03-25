package main

import "time"

type Card struct {
	CardNumber string  `json:"cardNumber"`
	CardHolder string  `json:"cardHolder"`
	PinHash    string  `json:"pinHash"`
	Balance    float64 `json:"balance"`
	Status     string  `json:"status"` // ACTIVE / BLOCKED
}

type TransactionReq struct {
	CardNumber string  `json:"cardNumber"`
	Pin        string  `json:"pin"`
	Type       string  `json:"type"` // withdraw, topup
	Amount     float64 `json:"amount"`
}

type TransactionResp struct {
	Status   string  `json:"status"`
	RespCode string  `json:"respCode"`
	Balance  float64 `json:"balance,omitempty"`
	Message  string  `json:"message,omitempty"`
}

type TransactionLog struct {
	TransactionID string    `json:"transactionId"`
	CardNumber    string    `json:"cardNumber"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"` // SUCCESS / FAILED
	Timestamp     time.Time `json:"timestamp"`
}
