# go-save-json-proto-postgresql

**A Go service that accepts a JSON payload, parses it using Protobuf definitions, and stores the structured data as JSONB in PostgreSQL.**

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

---

## 📖 Overview

This service exposes a REST endpoint (`POST /api/v1/products`) that receives a JSON object with a `tbtopNote` field. The inner structure (`regular`, `promo`, `summary`) is validated via a Protobuf schema and then stored in PostgreSQL as a `jsonb` column. The project demonstrates a clean integration of:

- **Protobuf** (with `google.protobuf.Struct` for dynamic keys)
- **`protojson`** for JSON ↔ Protobuf conversion
- **sqlc** for type‑safe database queries
- **Echo** framework for the HTTP server
- **pgx** as the PostgreSQL driver

---

## 🚀 Features

- Accepts JSON with dynamic promo keys (e.g., `"SAT://xxx1"`)
- Validates the payload against a Protobuf schema
- Stores the note as `jsonb` – fully queryable in PostgreSQL
- Minimal dependencies and clean project structure
- Configuration via YAML
- Auto‑incrementing primary key `tbtop_id`

---

## 📋 Prerequisites

- **Go** 1.21 or newer
- **PostgreSQL** (12+ recommended)
- **protoc** compiler (v3.15+)
- **protoc-gen-go** and **sqlc** installed

Install the required tools:

```bash
# protoc (on Ubuntu)
sudo apt install protobuf-compiler

# or on macOS
brew install protobuf

# protoc-gen-go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

# sqlc
go install github.com/kyleconroy/sqlc/cmd/sqlc@latest

🛠️ Installation & Setup
1. Clone the repository
bash

git clone https://github.com/satriaardiperdana-2020/go-save-json-proto-postgresql.git
cd go-save-json-proto-postgresql

2. Install Go dependencies
bash

go mod tidy

3. Configure the database

Edit config-development.yaml with your PostgreSQL credentials:
yaml

server:
  port: 8080
database:
  url: "postgres://your_user:your_password@localhost:5432/your_db?sslmode=disable"

4. Run the database migration

Create the table:
bash

psql -U your_user -d your_db < migrations/001_create_products.up.sql

5. Generate the code

    Protobuf – generates order.pb.go

bash

protoc --proto_path=pkg/grpc/v1 --go_out=gen/go --go_opt=paths=source_relative pkg/grpc/v1/order.proto

    sqlc – generates type‑safe Go code for PostgreSQL queries

bash

sqlc generate

6. Run the server
bash

go run cmd/main.go

The server will start on http://localhost:8080.
📮 API Usage
Endpoint

POST /api/v1/products
Request Body

The JSON payload must have a top‑level field "tbtopNote" containing the note object:
json

{
  "tbtopNote": {
    "regular": [
      {"label": "Less Ice", "qty": 2},
      {"label": "Less Sugar", "qty": 1}
    ],
    "promo": {
      "SAT://xxx1": [
        {"label": "Less Ice", "qty": 2},
        {"label": "Less Sugar", "qty": 1}
      ],
      "SAT://xxx2": [
        {"label": "Less Ice", "qty": 1},
        {"label": "Less Sugar", "qty": 1}
      ]
    },
    "summary": [
      {"label": "Less Ice", "qty": 5},
      {"label": "Less Sugar", "qty": 3}
    ]
  }
}

Example curl command
bash

curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"tbtopNote": {"regular": [{"label": "Less Ice", "qty": 2}, {"label": "Less Sugar", "qty": 1}], "promo": {"SAT://xxx1": [{"label": "Less Ice", "qty": 2}, {"label": "Less Sugar", "qty": 1}], "SAT://xxx2": [{"label": "Less Ice", "qty": 1}, {"label": "Less Sugar", "qty": 1}]}, "summary": [{"label": "Less Ice", "qty": 5}, {"label": "Less Sugar", "qty": 3}]}}'

Successful Response
json

{
  "tbtop_id": 1,
  "tbtop_note": {
    "regular": [
      {"label": "Less Ice", "qty": 2},
      {"label": "Less Sugar", "qty": 1}
    ],
    "promo": {
      "SAT://xxx1": [
        {"label": "Less Ice", "qty": 2},
        {"label": "Less Sugar", "qty": 1}
      ],
      "SAT://xxx2": [
        {"label": "Less Ice", "qty": 1},
        {"label": "Less Sugar", "qty": 1}
      ]
    },
    "summary": [
      {"label": "Less Ice", "qty": 5},
      {"label": "Less Sugar", "qty": 3}
    ]
  }
}

📂 Project Structure
text

go-save-json-proto-postgresql/
├── cmd/
│   └── main.go                   # application entry point
├── internal/
│   ├── config/
│   │   └── config.go             # YAML configuration loader
│   ├── handler/
│   │   └── product_handler.go   # HTTP handler (business logic)
│   ├── repository/
│   │   └── postgresql/           # sqlc generated & queries
│   │       ├── queries.sql       # SQL queries
│   │       └── (generated *.go)
│   └── store/
│       └── store.go              # wrapper over sqlc Queries
├── pkg/
│   └── grpc/
│       └── v1/
│           └── order.proto       # Protobuf schema
├── gen/
│   └── go/
│       └── grpc/
│           └── v1/
│               └── order.pb.go   # generated from .proto
├── migrations/
│   └── 001_create_products.up.sql # database schema
├── config-development.yaml       # runtime configuration
├── sqlc.yaml                     # sqlc configuration
├── go.mod
└── README.md

🔧 Configuration

The service is configured via config-development.yaml:
yaml

server:
  port: 8080          # port to listen on

database:
  url: "postgres://user:password@localhost:5432/mydb?sslmode=disable"

You can override settings by changing the file or using environment variables.
🗄️ Database Schema
sql

CREATE TABLE public.tb_transaction_order_product (
    tbtop_id BIGSERIAL PRIMARY KEY,
    tbtop_note JSONB NOT NULL
);

The jsonb column stores the note as a binary JSON object, enabling efficient indexing and querying.
🧪 Testing the API

After starting the server, you can test it with the curl command above. You should receive a 201 Created response with the generated tbtop_id and the stored note.

Check the database:
sql

SELECT * FROM tb_transaction_order_product;

You can also query specific fields inside the JSONB:
sql

SELECT tbtop_note->'regular'->0->>'label' AS first_label
FROM tb_transaction_order_product;

🤝 Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.
📄 License

This project is licensed under the MIT License – see the LICENSE file for details.
💬 Contact

Maintainer: Satria Ardi Perdana



---

## ✅ What This README Covers

- **Project overview** – clear description of what the service does.
- **Prerequisites** – tools you need.
- **Step‑by‑step setup** – from cloning to running.
- **API documentation** – request/response examples with `curl`.
- **Project structure** – helps contributors understand the layout.
- **Database schema** – shows the minimal table.
- **Testing tips** – how to verify the integration.

You can copy this directly into your `README.md` file. If you want to add a **license** section, just include a `LICENSE` file (e.g., MIT). Otherwise, the README is complete and ready for your GitHub repository.