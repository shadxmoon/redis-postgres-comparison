package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

const (
	iterations = 10000
	pgDSN      = "postgres://user:password@localhost:5433/benchmark?sslmode=disable"
	redisAddr  = "localhost:6379"
)

func main() {
	ctx := context.Background()

	pgDB, err := sql.Open("pgx", pgDSN)
	if err != nil {
		log.Fatalf("Ошибка подключения к PG: %v", err)
	}
	defer pgDB.Close()

	if err := pgDB.PingContext(ctx); err != nil {
		log.Fatalf("Не удалось подключиться к PG (проверь docker-compose и pgDSN): %v", err)
	}

	_, err = pgDB.ExecContext(ctx, `
		DROP TABLE IF EXISTS benchmark_test;
		CREATE TABLE benchmark_test (id TEXT PRIMARY KEY, val TEXT);
	`)
	if err != nil {
		log.Fatalf("Ошибка создания таблицы в PG: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Не удалось подключиться к Redis (проверь, запущен ли docker): %v", err)
	}

	rdb.FlushDB(ctx)

	fmt.Printf("--- Запуск бенчмарка (%d итераций) ---\n\n", iterations)

	fmt.Println("[PostgreSQL] Тестирование...")

	start := time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)
		_, err := pgDB.ExecContext(ctx, "INSERT INTO benchmark_test (id, val) VALUES ($1, $2)", id, "some_value_"+id)
		if err != nil {
			log.Fatalf("PG Insert Error: %v", err)
		}
	}
	pgWriteDuration := time.Since(start)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)
		var val string
		err := pgDB.QueryRowContext(ctx, "SELECT val FROM benchmark_test WHERE id = $1", id).Scan(&val)
		if err != nil {
			log.Fatalf("PG Select Error: %v", err)
		}
	}
	pgReadDuration := time.Since(start)

	fmt.Println("[Redis] Тестирование...")

	start = time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)
		err := rdb.Set(ctx, id, "some_value_"+id, 0).Err()
		if err != nil {
			log.Fatalf("Redis Set Error: %v", err)
		}
	}
	redisWriteDuration := time.Since(start)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)
		_, err := rdb.Get(ctx, id).Result()
		if err != nil {
			log.Fatalf("Redis Get Error: %v", err)
		}
	}
	redisReadDuration := time.Since(start)

	fmt.Println("\n================ РЕЗУЛЬТАТЫ ================")
	fmt.Printf("PostgreSQL | ЗАПИСЬ: %v (%.0f оп/сек)\n", pgWriteDuration, float64(iterations)/pgWriteDuration.Seconds())
	fmt.Printf("PostgreSQL | ЧТЕНИЕ: %v (%.0f оп/сек)\n", pgReadDuration, float64(iterations)/pgReadDuration.Seconds())
	fmt.Println("--------------------------------------------")
	fmt.Printf("Redis      | ЗАПИСЬ: %v (%.0f оп/сек)\n", redisWriteDuration, float64(iterations)/redisWriteDuration.Seconds())
	fmt.Printf("Redis      | ЧТЕНИЕ: %v (%.0f оп/сек)\n", redisReadDuration, float64(iterations)/redisReadDuration.Seconds())
	fmt.Println("============================================")
}
