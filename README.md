# Stocks Go PostgreSQL API

A RESTful API built with Go, PostgreSQL, and Gorilla Mux for managing stock records. This project demonstrates CRUD (Create, Read, Update, Delete) operations using a PostgreSQL database.

## Features

* Create a stock
* Get a stock by ID
* Get all stocks
* Update a stock
* Delete a stock
* PostgreSQL integration
* Environment variable configuration using `.env`

## Tech Stack

* Go
* PostgreSQL
* Gorilla Mux
* PostgreSQL Driver (lib/pq)
* Godotenv

## Project Structure

```text
stocks-go-postgres/
├── main.go
├── router/
│   └── router.go
├── middleware/
│   └── handlers.go
├── models/
│   └── stock.go
├── .env
├── go.mod
└── go.sum
```

## Stock Model

```json
{
  "stockid": 1,
  "name": "Apple",
  "price": 180,
  "company": "Apple Inc"
}
```

## Database Setup

Create a PostgreSQL database and table:

```sql
CREATE TABLE stocks (
    stockid SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    price BIGINT NOT NULL,
    company VARCHAR(100) NOT NULL
);
```

## Environment Variables

Create a `.env` file in the project root:

```env
POSTGRES_URL=postgres://postgres:password@localhost:5432/stocksdb?sslmode=disable
```

Replace the values with your PostgreSQL credentials.

## Installation

Clone the repository:

```bash
git clone <repository-url>
cd stocks-go-postgres
```

Install dependencies:

```bash
go mod tidy
```

Run the application:

```bash
go run main.go
```

The server starts on:

```text
http://localhost:8080
```

## API Endpoints

### Create Stock

**POST** `/api/newstock`

Request Body:

```json
{
  "name": "Apple",
  "price": 180,
  "company": "Apple Inc"
}
```

Response:

```json
{
  "success": true,
  "message": "stock created successfully",
  "id": 1
}
```

---

### Get Stock By ID

**GET** `/api/stock/{id}`

Example:

```http
GET /api/stock/1
```

Response:

```json
{
  "stockid": 1,
  "name": "Apple",
  "price": 180,
  "company": "Apple Inc"
}
```

---

### Get All Stocks

**GET** `/api/stock`

Response:

```json
[
  {
    "stockid": 1,
    "name": "Apple",
    "price": 180,
    "company": "Apple Inc"
  }
]
```

---

### Update Stock

**PUT** `/api/stock/{id}`

Request Body:

```json
{
  "name": "Apple",
  "price": 200,
  "company": "Apple Inc"
}
```

Response:

```json
{
  "success": true,
  "message": "Stock updated successfully. Total rows affected 1",
  "id": 1
}
```

---

### Delete Stock

**DELETE** `/api/deletestock/{id}`

Response:

```json
{
  "success": true,
  "message": "Stock deleted successfully. Total rows affected 1",
  "id": 1
}
```

## HTTP Status Codes

| Status Code               | Description                   |
| ------------------------- | ----------------------------- |
| 200 OK                    | Request successful            |
| 201 Created               | Resource created successfully |
| 400 Bad Request           | Invalid request               |
| 404 Not Found             | Resource not found            |
| 500 Internal Server Error | Server error                  |

## Future Improvements

* Better error handling
* Database connection pooling
* Input validation
* Logging middleware
* Unit tests
* Docker support
* API documentation with Swagger

## Author

Nandu

Built with Go and PostgreSQL.
