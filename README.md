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

![скриншот](illustration.png)

redis показал результат в десятки раз быстрее postgres sql, так как редис не создает таблицы, а работает спокойно через гет (взять) и сет (положить)
постгрес показал результаты медленнее так как записывает все на жесткий диск 
а редис на оперативку

+++ добавлены метрики создаваемые с помощью библиотеки Prometheus для голанг 
