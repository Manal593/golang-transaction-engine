
# Transaction Processing Engine (Golang)

## 1. Project Overview

The Transaction Processing Engine is a backend application developed using Go (Golang).

It simulates basic banking card transactions, including withdrawals and top-ups. The application validates card details, verifies PINs using SHA-256 hashing, maintains account balances, and records transaction history.

## 2. Features

- Card validation
- Active and blocked card verification
- SHA-256 PIN hashing and verification
- Withdrawal transactions
- Top-up transactions
- Insufficient balance validation
- Transaction logging
- Account balance API
- Transaction history API
- In-memory data storage
- REST API using Go standard libraries

## 3. Technologies Used

- Go (Golang)
- net/http
- encoding/json
- crypto/sha256
- encoding/hex
- sync
- In-memory storage using Go maps and slices

## 4. Project Structure

```text
golang-transaction-engine/
│
├── main.go
└── README.md
```

## 5. How to Run the Project

### Prerequisites

Install Go on your system or use GitHub Codespaces with Go available.

### Step 1: Clone the repository

```bash
git clone YOUR_GITHUB_REPOSITORY_URL
```

### Step 2: Open the project directory

```bash
cd golang-transaction-engine
```

### Step 3: Format the code

```bash
gofmt -w main.go
```

### Step 4: Run the application

```bash
go run main.go
```

The server starts on port 8080.

## 6. Sample Test Cards

| Card Number | PIN | Status | Initial Balance |
|---|---|---|---:|
| 4123456789012345 | 1234 | ACTIVE | 1000 |
| 5123456789012345 | 5678 | ACTIVE | 2000 |
| 6123456789012345 | 9999 | BLOCKED | 1500 |

These are demonstration credentials for testing only.

## 7. API Endpoints

### A. Process Transaction

**Method:** POST

**Endpoint:**

```text
/api/transaction
```

**Sample Request – Withdrawal**

```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 100
}
```

**Sample Request – Top-up**

```json
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "topup",
  "amount": 500
}
```

### B. Check Card Balance

**Method:** GET

```text
/api/card/balance/4123456789012345
```

### C. View Transaction History

**Method:** GET

```text
/api/card/transactions/4123456789012345
```

## 8. Response Codes

| Response Code | Description |
|---|---|
| 00 | Transaction successful |
| 05 | Invalid or blocked card |
| 06 | Invalid PIN |
| 12 | Invalid transaction type or amount |
| 99 | Insufficient balance |

## 9. Testing

The application can be tested using:

- cURL commands in the terminal
- Postman using the API endpoints
- GitHub Codespaces port forwarding

Test cases include successful withdrawals, successful top-ups, invalid cards, incorrect PINs, blocked cards, invalid amounts, and insufficient balance.

## 10. Security and Storage

- PINs are converted into SHA-256 hashes.
- Plaintext PINs are not stored in card records or returned in API responses.
- A mutex protects shared in-memory data during concurrent requests.
- Card and transaction data are stored in memory and reset when the application restarts.


