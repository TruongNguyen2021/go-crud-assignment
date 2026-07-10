# README.md

## Project Description
Simple Product Management API

## Tech stacks
- Go
- Docker
- Postgres
- golang-migrate
- gin framework

## Project Structure
- ./internal/app
- ./internal/db
- ./internal/models
- ./internal/routes
- ./migrations

## How To Run Database (Postgres)
NOTE: The container will spin up an Postgres database and create a schema for the application
```bash
docker-compose up -d
```

## How To Run Application (Go)
NOTE: the application will execute migrations automatically
```bash
chmod +x go-crud-assignment
./go-crud-assignment
```

## Test The API
See ./documents/products/curl_commands.sh

## Run migrations standalone
### Migrate up (apply all pending migrations)
```bash
migrate -path db/migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" up
```

### Migrate down (rollback)
```bash
# Roll back exactly 1 step
migrate -path db/migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" down 1

# Roll back ALL migrations (use with extreme caution!)
migrate -path db/migrations -database "postgres://user:pass@localhost:5432/dbname?sslmode=disable" down
```

Run command without exposing credential
```bash
export $(cat .env | xargs) && migrate -path db/migrations -database "$DATABASE_URL" up
```