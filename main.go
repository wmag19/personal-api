package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/wmag19/personal-api/cmd/api"
	"github.com/wmag19/personal-api/cmd/db"
	"github.com/wmag19/personal-api/cmd/web"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	sqlDbString := os.Getenv("DB_URL")
	sqlDB, err := sql.Open("pgx", sqlDbString) // handle errors
	if err != nil {
		log.Fatal(err)
	}
	store := db.New(sqlDB)
	srv := api.NewServer(store)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.HandleHealth)
	mux.HandleFunc("/", web.Home)
	mux.HandleFunc("POST /api/v1/metrics", srv.HandlerNewMetric) //Post

	log.Println("starting server on localhost:8081")
	err = http.ListenAndServe(":8081", mux)
	if err != nil {
		log.Fatal(err)
	}
}
