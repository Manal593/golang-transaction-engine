package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Card stores customer card information.
type Card struct {
	CardNumber string  `json:"cardNumber"`
	CardHolder string  `json:"cardHolder"`
	PINHash    string  `json:"-"`
	Balance    float64 `json:"balance"`
	Status     string  `json:"status"`
}

// Transaction stores transaction history.
type Transaction struct {
	TransactionID string    `json:"transactionId"`
	CardNumber    string    `json:"cardNumber"`
	Type          string    `json:"type"`
	Amount        float64   `json:"amount"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
}

// TransactionRequest receives API input.
type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

// TransactionResponse returns API results.
type TransactionResponse struct {
	Status        string  `json:"status"`
	ResponseCode  string  `json:"respCode"`
	Message       string  `json:"message"`
	Balance       float64 `json:"balance"`
	TransactionID string  `json:"transactionId,omitempty"`
}

// In-memory storage.
var (
	cards              = make(map[string]Card)
	transactions       []Transaction
	transactionCounter int
	mu                 sync.Mutex
)

// Convert PIN into SHA-256 hash.
func hashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(hash[:])
}

// Initialize sample cards.
func initializeCards() {
	cards["4123456789012345"] = Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PINHash:    hashPIN("1234"),
		Balance:    1000,
		Status:     "ACTIVE",
	}

	cards["5123456789012345"] = Card{
		CardNumber: "5123456789012345",
		CardHolder: "Jane Smith",
		PINHash:    hashPIN("5678"),
		Balance:    2000,
		Status:     "ACTIVE",
	}

	cards["6123456789012345"] = Card{
		CardNumber: "6123456789012345",
		CardHolder: "Blocked Customer",
		PINHash:    hashPIN("9999"),
		Balance:    1500,
		Status:     "BLOCKED",
	}
}

// Record a transaction.
func logTransaction(cardNumber, transactionType string, amount float64, status string) string {
	transactionCounter++

	id := "TXN" + strconv.Itoa(transactionCounter)

	transactions = append(transactions, Transaction{
		TransactionID: id,
		CardNumber:    cardNumber,
		Type:          transactionType,
		Amount:        amount,
		Status:        status,
		Timestamp:     time.Now(),
	})

	return id
}

// Process a banking transaction.
func processTransaction(req TransactionRequest) TransactionResponse {
	mu.Lock()
	defer mu.Unlock()

	card, exists := cards[req.CardNumber]

	if !exists {
		id := logTransaction(req.CardNumber, req.Type, req.Amount, "FAILED")
		return TransactionResponse{
			Status:        "FAILED",
			ResponseCode:  "05",
			Message:       "Invalid card",
			TransactionID: id,
		}
	}

	if card.Status != "ACTIVE" {
		id := logTransaction(req.CardNumber, req.Type, req.Amount, "FAILED")
		return TransactionResponse{
			Status:        "FAILED",
			ResponseCode:  "05",
			Message:       "Card is blocked",
			Balance:       card.Balance,
			TransactionID: id,
		}
	}

	if hashPIN(req.PIN) != card.PINHash {
		id := logTransaction(req.CardNumber, req.Type, req.Amount, "FAILED")
		return TransactionResponse{
			Status:        "FAILED",
			ResponseCode:  "06",
			Message:       "Invalid PIN",
			Balance:       card.Balance,
			TransactionID: id,
		}
	}

	if req.Amount <= 0 {
		id := logTransaction(req.CardNumber, req.Type, req.Amount, "FAILED")
		return TransactionResponse{
			Status:        "FAILED",
			ResponseCode:  "12",
			Message:       "Invalid amount",
			Balance:       card.Balance,
			TransactionID: id,
		}
	}

	switch strings.ToLower(req.Type) {
	case "withdraw":
		if card.Balance < req.Amount {
			id := logTransaction(req.CardNumber, req.Type, req.Amount, "FAILED")
			return TransactionResponse{
				Status:        "FAILED",
				ResponseCode:  "99",
				Message:       "Insufficient balance",
				Balance:       card.Balance,
				TransactionID: id,
			}
		}
		card.Balance -= req.Amount

	case "topup":
		card.Balance += req.Amount

	default:
		id := logTransaction(req.CardNumber, req.Type, req.Amount, "FAILED")
		return TransactionResponse{
			Status:        "FAILED",
			ResponseCode:  "12",
			Message:       "Invalid transaction type",
			Balance:       card.Balance,
			TransactionID: id,
		}
	}

	cards[req.CardNumber] = card

	id := logTransaction(req.CardNumber, req.Type, req.Amount, "SUCCESS")

	return TransactionResponse{
		Status:        "SUCCESS",
		ResponseCode:  "00",
		Message:       "Transaction completed successfully",
		Balance:       card.Balance,
		TransactionID: id,
	}
}

// POST /api/transaction
func transactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req TransactionRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "Invalid or extra JSON content", http.StatusBadRequest)
		return
	}

	if req.CardNumber == "" || req.PIN == "" || req.Type == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	response := processTransaction(req)
	writeJSON(w, http.StatusOK, response)
}

// GET /api/card/balance/{cardNumber}
func balanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cardNumber := strings.TrimPrefix(r.URL.Path, "/api/card/balance/")

	mu.Lock()
	card, exists := cards[cardNumber]
	mu.Unlock()

	if !exists || cardNumber == "" {
		http.Error(w, "Card not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"cardNumber": card.CardNumber,
		"balance":    card.Balance,
		"status":     card.Status,
	})
}

// GET /api/card/transactions/{cardNumber}
func historyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cardNumber := strings.TrimPrefix(r.URL.Path, "/api/card/transactions/")

	mu.Lock()
	defer mu.Unlock()

	if _, exists := cards[cardNumber]; !exists || cardNumber == "" {
		http.Error(w, "Card not found", http.StatusNotFound)
		return
	}

	var history []Transaction

	for _, transaction := range transactions {
		if transaction.CardNumber == cardNumber {
			history = append(history, transaction)
		}
	}

	if history == nil {
		history = []Transaction{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"cardNumber":   cardNumber,
		"transactions": history,
	})
}

// Send JSON responses.
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// Register API routes.
func setupRoutes() {
	http.HandleFunc("/api/transaction", transactionHandler)
	http.HandleFunc("/api/card/balance/", balanceHandler)
	http.HandleFunc("/api/card/transactions/", historyHandler)
}

// Start application.
func main() {
	initializeCards()
	setupRoutes()

	fmt.Println("================================")
	fmt.Println(" TRANSACTION PROCESSING ENGINE")
	fmt.Println("================================")
	fmt.Println("Server running on port 8080")
	fmt.Println("POST /api/transaction")
	fmt.Println("GET  /api/card/balance/{cardNumber}")
	fmt.Println("GET  /api/card/transactions/{cardNumber}")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
