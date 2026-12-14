# redis-postgres-comparison
бенчмарк на го, сравнивающий скорость записи и чтения

go mod tidy
go get github.com/redis/go-redis/v9
go get github.com/jackc/pgx/v5

docker compose up -d

go run main.go
