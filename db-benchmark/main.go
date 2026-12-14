package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	dto "github.com/prometheus/client_model/go"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

const (
	iterations = 10000
)

var (
	pgWriteDurationSummary = promauto.NewSummary(prometheus.SummaryOpts{
		Name:       "db_postgres_write_duration_seconds",
		Help:       "Длительность записи в PostgreSQL",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001}, // p50, p90, p99 перцентили
	})
	pgReadDurationSummary = promauto.NewSummary(prometheus.SummaryOpts{
		Name:       "db_postgres_read_duration_seconds",
		Help:       "Длительность чтения из PostgreSQL",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	})
	redisWriteDurationSummary = promauto.NewSummary(prometheus.SummaryOpts{
		Name:       "db_redis_write_duration_seconds",
		Help:       "Длительность записи в Redis",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	})
	redisReadDurationSummary = promauto.NewSummary(prometheus.SummaryOpts{
		Name:       "db_redis_read_duration_seconds",
		Help:       "Длительность чтения из Redis",
		Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	})
)

func main() {

	pgDSN := getEnv(
		"PG_DSN",
		"postgres://user:password@localhost:5433/benchmark?sslmode=disable",
	)

	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")

	ctx := context.Background()

	http.Handle("/metrics", promhttp.Handler())

	go func() {
		log.Println("Metrics server started on :2112")
		log.Fatal(http.ListenAndServe(":2112", nil))
	}()

	pgDB, err := sql.Open("pgx", pgDSN)
	if err != nil {
		log.Fatalf("Ошибка подключения к PG: %v", err)
	}
	defer pgDB.Close()

	if err := pgDB.PingContext(ctx); err != nil {
		log.Fatalf("Не удалось подключиться к PG: %v", err)
	}

	_, err = pgDB.ExecContext(ctx, `DROP TABLE IF EXISTS benchmark_test`)
	if err != nil {
		log.Fatalf("Ошибка удаления таблицы: %v", err)
	}

	_, err = pgDB.ExecContext(ctx, `
    CREATE TABLE benchmark_test (
        id TEXT PRIMARY KEY,
        val TEXT
    )
`)
	if err != nil {
		log.Fatalf("Ошибка создания таблицы: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Не удалось подключиться к Redis: %v", err)
	}

	if err := rdb.FlushDB(ctx).Err(); err != nil {
		log.Fatalf("Ошибка очистки Redis: %v", err)
	}

	fmt.Printf("--- Запуск бенчмарка (%d итераций) ---\n\n", iterations)

	fmt.Println("[PostgreSQL] Тестирование записи...")
	start := time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)

		opStart := time.Now()
		_, err := pgDB.ExecContext(ctx, "INSERT INTO benchmark_test (id, val) VALUES ($1, $2)", id, "some_value_"+id)
		if err != nil {
			log.Fatalf("PG Insert Error: %v", err)
		}
		pgWriteDurationSummary.Observe(time.Since(opStart).Seconds())
	}
	pgWriteDuration := time.Since(start)

	fmt.Println("[PostgreSQL] Тестирование чтения...")
	start = time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)
		var val string

		opStart := time.Now()
		err := pgDB.QueryRowContext(ctx, "SELECT val FROM benchmark_test WHERE id = $1", id).Scan(&val)
		if err != nil {
			log.Fatalf("PG Select Error: %v", err)
		}
		pgReadDurationSummary.Observe(time.Since(opStart).Seconds())
	}
	pgReadDuration := time.Since(start)

	fmt.Println("[Redis] Тестирование записи...")
	start = time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)

		opStart := time.Now()
		err := rdb.Set(ctx, id, "some_value_"+id, 0).Err()
		if err != nil {
			log.Fatalf("Redis Set Error: %v", err)
		}
		redisWriteDurationSummary.Observe(time.Since(opStart).Seconds())
	}
	redisWriteDuration := time.Since(start)

	fmt.Println("[Redis] Тестирование чтения...")
	start = time.Now()
	for i := 0; i < iterations; i++ {
		id := strconv.Itoa(i)

		opStart := time.Now()
		_, err := rdb.Get(ctx, id).Result()
		if err != nil {
			log.Fatalf("Redis Get Error: %v", err)
		}
		redisReadDurationSummary.Observe(time.Since(opStart).Seconds())
	}
	redisReadDuration := time.Since(start)

	fmt.Println("\n================ РЕЗУЛЬТАТЫ БЕНЧМАРКА ================")
	fmt.Printf("PostgreSQL | ЗАПИСЬ: %v (%.0f оп/сек)\n", pgWriteDuration, float64(iterations)/pgWriteDuration.Seconds())
	fmt.Printf("PostgreSQL | ЧТЕНИЕ: %v (%.0f оп/сек)\n", pgReadDuration, float64(iterations)/pgReadDuration.Seconds())
	fmt.Println("------------------------------------------------------")
	fmt.Printf("Redis      | ЗАПИСЬ: %v (%.0f оп/сек)\n", redisWriteDuration, float64(iterations)/redisWriteDuration.Seconds())
	fmt.Printf("Redis      | ЧТЕНИЕ: %v (%.0f оп/сек)\n", redisReadDuration, float64(iterations)/redisReadDuration.Seconds())
	fmt.Println("======================================================")

	fmt.Println("\n================ СОБРАННЫЕ МЕТРИКИ (Prometheus) ================")
	printSummaryMetric("PostgreSQL Запись (секунды)", pgWriteDurationSummary)
	printSummaryMetric("PostgreSQL Чтение (секунды)", pgReadDurationSummary)
	printSummaryMetric("Redis Запись      (секунды)", redisWriteDurationSummary)
	printSummaryMetric("Redis Чтение      (секунды)", redisReadDurationSummary)
}

func printSummaryMetric(label string, metric prometheus.Summary) {
	m := &dto.Metric{}
	_ = metric.Write(m)

	summary := m.GetSummary()

	fmt.Printf("[%s]:\n", label)
	fmt.Printf("  Всего операций (Count): %d\n", summary.GetSampleCount())
	fmt.Printf("  Общее время (Sum): %.4f сек\n", summary.GetSampleSum())

	for _, q := range summary.GetQuantile() {
		fmt.Printf(
			"  Перцентиль p%.0f: %.6f сек (%.2f мс)\n",
			q.GetQuantile()*100,
			q.GetValue(),
			q.GetValue()*1000,
		)
	}

	fmt.Println("Бенчмарк завершён. Ожидание Prometheus...")
	select {}
}
