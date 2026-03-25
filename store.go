package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

type Store struct {
	mu           sync.RWMutex
	cards        map[string]*Card
	transactions map[string][]TransactionLog
}

func NewStore() *Store {
	return &Store{
		cards:        make(map[string]*Card),
		transactions: make(map[string][]TransactionLog),
	}
}

func HashPin(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

func (s *Store) SeedData() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cards["4123456789012345"] = &Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    HashPin("1234"),
		Balance:    1000,
		Status:     "ACTIVE",
	}
	s.cards["1111222233334444"] = &Card{
		CardNumber: "1111222233334444",
		CardHolder: "Jane Smith",
		PinHash:    HashPin("0000"),
		Balance:    500,
		Status:     "BLOCKED",
	}
}

func (s *Store) GetCard(cardNumber string) (*Card, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.cards[cardNumber]
	return c, ok
}

func (s *Store) ProcessTransaction(req TransactionReq, txId string, timestamp time.Time) TransactionResp {
	s.mu.Lock()
	defer s.mu.Unlock()

	log := TransactionLog{
		TransactionID: txId,
		CardNumber:    req.CardNumber,
		Type:          req.Type,
		Amount:        req.Amount,
		Timestamp:     timestamp,
	}

	card, ok := s.cards[req.CardNumber]
	if !ok {
		log.Status = "FAILED"
		s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)
		return TransactionResp{Status: "FAILED", RespCode: "05", Message: "Invalid card"}
	}

	if card.Status != "ACTIVE" {
		log.Status = "FAILED"
		s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)
		return TransactionResp{Status: "FAILED", RespCode: "05", Message: "Invalid card"}
	}

	if HashPin(req.Pin) != card.PinHash {
		log.Status = "FAILED"
		s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)
		return TransactionResp{Status: "FAILED", RespCode: "06", Message: "Invalid PIN"}
	}

	if req.Type != "withdraw" && req.Type != "topup" {
		log.Status = "FAILED"
		s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)
		return TransactionResp{Status: "FAILED", RespCode: "05", Message: "Invalid transaction type"}
	}

	if req.Amount <= 0 {
		log.Status = "FAILED"
		s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)
		return TransactionResp{Status: "FAILED", RespCode: "05", Message: "Invalid amount"}
	}

	if req.Type == "withdraw" {
		if card.Balance < req.Amount {
			log.Status = "FAILED"
			s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)
			return TransactionResp{Status: "FAILED", RespCode: "99", Message: "Insufficient balance"}
		}
		card.Balance -= req.Amount
	} else if req.Type == "topup" {
		card.Balance += req.Amount
	}

	log.Status = "SUCCESS"
	s.transactions[req.CardNumber] = append(s.transactions[req.CardNumber], log)

	return TransactionResp{
		Status:   "SUCCESS",
		RespCode: "00",
		Balance:  card.Balance,
	}
}

func (s *Store) GetTransactions(cardNumber string) []TransactionLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.transactions[cardNumber]
}
