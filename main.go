package main

import (
	"context"
	httpserver "helpdesk/httpServer"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("cant connect pastgres")
	}

	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalf("ping postgres: %v", err)
	}
	log.Println("PostgreSQL connected")

	err = httpserver.StartHTTPServer(pool)
	if err != nil {
		log.Fatal("startHTTPserver")
	}

}
