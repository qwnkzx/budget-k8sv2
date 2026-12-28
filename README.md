# BudgetFlow

BudgetFlow is a personal finance management application written in Go. The project is designed to help users manage their financial transactions and track their expenses.

The main goal of the project is to build a backend application using Go and modern backend development practices.

## Features

- Create and store financial transactions.
- Retrieve transaction information.
- PostgreSQL database integration.
- REST API for interacting with the application.

Additional features are planned as development progresses.

## Tech Stack

- **Go** — backend development.
- **PostgreSQL** — data storage.
- **pgx** — PostgreSQL driver and connection pool.
- **Docker** — containerization.
- **Git** — version control.

## Project Structure

```text
budgetflow-k8sv2/
├── cmd/
│   └── app/
├── internal/
│   ├── cache/
│   ├── handlers/
│   ├── repository/
│   │    ├── connect/
│   │    └── sql_responses/
│   ├── structs/
│   └── service/
├── go.mod
└── README.md
```

The project structure may change as new components are introduced.

## Getting Started

### Requirements

- Go
- PostgreSQL
- Git

### Clone the repository

```bash
git clone https://github.com/qwnkzz/budgetflow.git
cd budgetflow
```

### Configure environment variables

Create a `.env` file in the project root:

```env
DATABASE_URL=postgres://username:password@localhost:5432/budgetflow
```

Make sure PostgreSQL is running and the database exists.

### Install dependencies

```bash
go mod download
```

### Run the application

```bash
go run ./cmd/app
```

## Development

The project is actively developed. New functionality, improvements and tests will be added over time.

## License

This project is licensed under the MIT License.