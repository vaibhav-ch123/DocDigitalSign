package main

import (
	"errors"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is required")
	}
	runner, err := migrate.New("file://migrations", url)
	if err != nil {
		log.Fatal("cannot initialize migration runner; check DATABASE_URL and run from backend/")
	}
	defer runner.Close()
	if err := runner.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal(err)
	}
	version, dirty, err := runner.Version()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("schema version %d (dirty=%t)", version, dirty)
}
