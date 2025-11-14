package main

import (
	"context"
	"github.com/asriva32/Good-Eats/cmd/S3"
	"github.com/asriva32/Good-Eats/cmd/api"
	"github.com/asriva32/Good-Eats/cmd/db"
	"github.com/joho/godotenv"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	S3.InitializeS3()

	DBUrl := os.Getenv("DB_URL")

	pg, err := db.NewPG(context.Background(), DBUrl)
	if err != nil {
		panic(err)
	}
	err = pg.Ping(context.Background())
	if err != nil {
		panic(err)
	}

	defer pg.Close()

	server := api.NewAPIServer(":8080", pg.DB)
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
