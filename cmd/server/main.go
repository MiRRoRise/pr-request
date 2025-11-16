package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MiRRoRise/pr-reviewer/internal/api"
	"github.com/MiRRoRise/pr-reviewer/internal/handler"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://user:pass@localhost:5432/reviewer?sslmode=disable"
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	for i := 0; i < 10; i++ {
		if err := db.Ping(); err != nil {
			log.Printf("Waiting for database... (attempt %d/10)", i+1)
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Database is not responding:", err)
	}

	log.Println("Running database migrations...")
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal("Migration failed:", err)
	}
	log.Println("Migrations completed successfully!")

	server := handler.NewServer(db)
	router := api.Handler(server)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}
