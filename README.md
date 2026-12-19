# Banking API

A Go HTTP API for managing customers and their bank accounts.

## Requirements

- Go 1.27 or later
- A running MySQL server with the `banking` database created

## Database configuration

The API reads its MySQL connection settings from environment variables. Set them in your shell before starting the API; do not commit real credentials.

```sh
export DB_USER="your_mysql_user"
export DB_PASSWD="your_mysql_password"
export DB_ADDR="127.0.0.1"
export DB_PORT="3306"
export DB_NAME="banking"
```

## Run

From the project directory, run:

```sh
go run .
```

The API listens on `http://localhost:8000`.

## Endpoints

- `GET /customers` — list customers
- `GET /customer/{customer_id}` — get a customer
- `POST /customers/{customer_id}/account` — create a customer account
- `POST /customers/{customer_id}/accounts/{account_id}/transactions` — deposit to or withdraw from an account; JSON body: `{"transaction_type":"deposit","amount":100}`

## Authentication and authorization

The banking API's authentication middleware requires an `Authorization` header, extracts the bearer token, and delegates token and route authorization to the companion service at `http://localhost:8181/auth/verify`. See the separate [banking-auth repository](https://github.com/VusiMn/banking-auth).

The authorization service should enforce this role-based access policy:

| Action | Admin | User |
| --- | --- | --- |
| List all customers (`GET /customers`) | Any customer list | Not allowed |
| Get a customer (`GET /customer/{customer_id}`) | Any customer | Own profile only |
| Create an account (`POST /customers/{customer_id}/account`) | For any customer | Not allowed |
| Make a transaction (`POST /customers/{customer_id}/accounts/{account_id}/transactions`) | On any customer's account | On own account only |

Authorization should use the role and user identity from a verified JWT. For regular users, the requested customer and account must belong to the authenticated user; IDs supplied in the URL alone must not grant access.