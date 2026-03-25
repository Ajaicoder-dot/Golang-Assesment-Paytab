# Payment Switch

A backend service that processes card transactions and maintains card balances. It simulates a simplified payment switch authorization engine using an in-memory database.

## Features
- In-memory data store for cards and transactions.
- RESTful HTTP API for processing withdrawing and topup transactions.
- Secure PIN validation using SHA-256 hashing.
- Endpoints to retrieve balances and transaction history logs.
- Pure Go implementation using only standard libraries.

## Setup Instructions

### Prerequisites
- [Go 1.20+](https://go.dev/doc/install) installed on your system.
  - *Troubleshooting: If you see the error `'go' is not recognized as an internal or external command`, it means Go is not installed on your system or the PATH variable hasn't updated. You can easily install it on Windows via terminal by running: `winget install GoLang.Go`. After it installs, Restart your terminal before running any Go commands.*

### Build and Run
1. Navigate to the project directory in your terminal:
   ```sh
   cd e:\Golang\payment-switch
   ```
2. Run the application directly:
   ```sh
   go run .
   ```
   Or build an executable:
   ```sh
   go build -o payment-switch
   ./payment-switch
   ```
3. The server will start on `http://localhost:8080`.

## Seeded Data
For testing, the system is pre-populated with two cards:
- **Card 1 (ACTIVE):**
  - Card Number: `4123456789012345`
  - PIN: `1234`
  - Balance: `1000`
- **Card 2 (BLOCKED):**
  - Card Number: `1111222233334444`
  - PIN: `0000`
  - Balance: `500`

## API Testing Examples (Postman & Curl)

### How to Check in Postman
A Postman collection is included in the project directory (`Payment-Switch.postman_collection.json`). You can import it into Postman to test all endpoints automatically:

1. Guarantee your local server is running by typing `go run .` in your terminal.
2. Open your **Postman** application.
3. Near the top-left corner, click **Import**.
4. **Drag and drop** the `Payment-Switch.postman_collection.json` file from your project folder directly into the popup.
5. In your sidebar on the left, expand the new collection named `"Payment Switch"` to view the 3 saved API requests.
6. Click on a request (e.g., **Process Transaction**), view the already pre-configured URL and JSON Body, and click the blue **Send** button. 
7. You will immediately see the `"SUCCESS"` response payload at the bottom!

---

### Curl Commands
If you prefer running tests through your terminal via `curl`:

**1. Process Transaction (Withdraw)**
```sh
curl -X POST http://localhost:8080/api/transaction \
     -H "Content-Type: application/json" \
     -d '{
           "cardNumber": "4123456789012345",
           "pin": "1234",
           "type": "withdraw",
           "amount": 200
         }'
```

**2. Process Transaction (Topup)**
```sh
curl -X POST http://localhost:8080/api/transaction \
     -H "Content-Type: application/json" \
     -d '{
           "cardNumber": "4123456789012345",
           "pin": "1234",
           "type": "topup",
           "amount": 500
         }'
```

**3. Check Balance**
```sh
curl http://localhost:8080/api/card/balance/4123456789012345
```

**4. Get Transaction History**
```sh
curl http://localhost:8080/api/card/transactions/4123456789012345
```
