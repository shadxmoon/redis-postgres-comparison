# redis-postgres-comparison
бенчмарк на го, сравнивающий скорость записи и чтения

1) go mod tidy
2) go get github.com/redis/go-redis/v9
3) go get github.com/jackc/pgx/v5

- docker compose up -d

- go run main.go


в докере
♥ docker run -d --name my-redis -p 6379:6379 redis 
♥ go mod init db-benchmark
