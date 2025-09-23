package main

import (
	"log"

	"github.com/ThembaniFubesi/social/internal/db"
	"github.com/ThembaniFubesi/social/internal/env"
	"github.com/ThembaniFubesi/social/internal/store"
)

func main() {
	addr := env.GetString("DB_ADDR", "postgres://postgres:password@localhost:5432/social?sslmode=disable")
	conn, err := db.New(addr, 3, 3, "15m")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	store := store.NewStorage(conn)
	db.Seed(store)
}
