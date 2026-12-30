package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	fmt.Println(dsn)
	if dsn == "" {
		dsn = "postgres://hvlpg:hvlpg@localhost:5434/mydb?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("havuz oluşturulamadı: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("veritabanına bağlanılamadı: %v", err)

	}
	var version string
	if err := pool.QueryRow(ctx, "SELECT version()").Scan(&version); err != nil {
		log.Fatalf("sorgu hatası: %v", err)
	}

	fmt.Println("Bağlantı başarılı:", version)

}
