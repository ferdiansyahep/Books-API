package db

import (
	"books-api/config"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
)

var DB *pgx.Conn

func Connect(cfg *config.Config) {
	dsn := cfg.GetDBConnString()
	fmt.Println("Connecting to DB with:", dsn)
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	DB = conn
	fmt.Println("Database connected")
}

func Close() {
	if DB != nil {
		DB.Close(context.Background())
	}
}
