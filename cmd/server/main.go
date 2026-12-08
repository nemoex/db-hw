package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/nemoex/db-hw/internal/db"
	"github.com/nemoex/db-hw/internal/handlers"
)

func main() {
	var addr, dsn string
	flag.StringVar(&addr, "addr", env("APP_ADDR", ":8080"), "адрес http-сервера")
	flag.StringVar(&dsn, "dsn", env("DATABASE_URL", ""), "строка подключения к postgres")
	flag.Parse()

	if dsn == "" {
		log.Fatal("не задан адрес БД: укажите флаг -dsn или переменную окружения DATABASE_URL")
	}

	pool, err := db.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("подключение к БД: %v", err)
	}
	defer pool.Close()

	srv := &http.Server{
		Addr:    addr,
		Handler: handlers.New(pool).Router(),
	}

	log.Printf("сервер слушает %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("http-сервер: %v", err)
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
