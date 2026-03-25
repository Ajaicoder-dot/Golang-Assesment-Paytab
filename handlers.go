package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type APIHandler struct {
	store *Store
}

func NewAPIHandler(store *Store) *APIHandler {
	return &APIHandler{store: store}
}

func (h *APIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	path := r.URL.Path

	if r.Method == http.MethodPost && path == "/api/transaction" {
		h.handleTransaction(w, r)
		return
	}

	if r.Method == http.MethodGet && strings.HasPrefix(path, "/api/card/balance/") {
		cardNumber := strings.TrimPrefix(path, "/api/card/balance/")
		h.handleGetBalance(w, r, cardNumber)
		return
	}

	if r.Method == http.MethodGet && stringsHasPrefix(path, "/api/card/transactions/") {
		cardNumber := strings.TrimPrefix(path, "/api/card/transactions/")
		h.handleGetTransactions(w, r, cardNumber)
		return
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
}

func stringsHasPrefix(s, prefix string) bool {
    return strings.HasPrefix(s, prefix)
}

func generateTxID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (h *APIHandler) handleTransaction(w http.ResponseWriter, r *http.Request) {
	var req TransactionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TransactionResp{
			Status:   "FAILED",
			RespCode: "05",
			Message:  "Invalid request format",
		})
		return
	}

	txId := generateTxID()
	resp := h.store.ProcessTransaction(req, txId, time.Now())

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func (h *APIHandler) handleGetBalance(w http.ResponseWriter, r *http.Request, cardNumber string) {
	card, ok := h.store.GetCard(cardNumber)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "FAILED",
			"message": "Card not found",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"cardNumber": card.CardNumber,
		"balance":    card.Balance,
	})
}

func (h *APIHandler) handleGetTransactions(w http.ResponseWriter, r *http.Request, cardNumber string) {
	_, ok := h.store.GetCard(cardNumber)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "FAILED",
			"message": "Card not found",
		})
		return
	}

	txLogs := h.store.GetTransactions(cardNumber)
	if txLogs == nil {
		txLogs = []TransactionLog{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(txLogs)
}
