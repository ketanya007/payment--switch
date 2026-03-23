# Payment Switch Engine

A Go-based backend service that processes card transactions and maintains card balances. It uses an in-memory database and standard HTTP libraries.

## Features
- In-memory thread-safe store for cards and transactions
- SHA256 PIN hashing
- REST API. Endpoints:
  - `POST /api/transaction` (withdraw, topup)
  - `GET /api/card/balance/{cardNumber}`
  - `GET /api/card/transactions/{cardNumber}`

## Setup and Run

1. Make sure you have Go installed (1.21 or higher).
2. Change into the project directory:
   ```bash
   cd C:\Users\ketanya\.gemini\antigravity\scratch\payment-switch
   ```
3. Run the application:
   ```bash
   go run .
   ```

The server will start on port `8080`.
The application preloads a test card on startup:
- Card Number: `4123456789012345`
- Name: `John Doe`
- PIN: `1234`
- Initial Balance: `1000`
- Status: `ACTIVE`

## API Examples (cURL)

### 1. Valid Withdraw Transaction
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d "{\"cardNumber\": \"4123456789012345\", \"pin\": \"1234\", \"type\": \"withdraw\", \"amount\": 200}"
```

### 2. Valid Topup Transaction
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d "{\"cardNumber\": \"4123456789012345\", \"pin\": \"1234\", \"type\": \"topup\", \"amount\": 200}"
```

### 3. Invalid PIN
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d "{\"cardNumber\": \"4123456789012345\", \"pin\": \"6666\", \"type\": \"withdraw\", \"amount\": 200}"
```

### 4. Invalid Card
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d "{\"cardNumber\": \"1111111111111111\", \"pin\": \"1234\", \"type\": \"withdraw\", \"amount\": 200}"
```

### 5. Insufficient Balance (e.g., trying to withdraw 5000)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d "{\"cardNumber\": \"4123456789012345\", \"pin\": \"1234\", \"type\": \"withdraw\", \"amount\": 5000}"
```

### 6. Get Balance
```bash
curl http://localhost:8080/api/card/balance/4123456789012345
```

### 7. Get Transaction History
```bash
curl http://localhost:8080/api/card/transactions/4123456789012345
```

## Postman API Testing
To test the API using Postman:
1. Open the Postman application.
2. Go to **File > Import**.
3. Select the `payment-switch.postman_collection.json` file included in this repository.
4. You will see a `Payment Switch Engine` collection with all the configured requests (Topup, Withdraw, Check Balance, etc.). Just click **Send** to test them!
