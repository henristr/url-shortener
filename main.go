package main

import (
	"database/sql"
	"log"

	"github.com/henristr/url-shortener/database"
	"github.com/henristr/url-shortener/discord"
	"github.com/henristr/url-shortener/server"

	_ "modernc.org/sqlite"
)

func main() {
	dbConnection, err := sql.Open("sqlite", "data.db")
	if err != nil {
		log.Fatal(err)
	}

	urlRepository := database.UrlRepository{
		Db: dbConnection,
	}

	if err := urlRepository.CreateTable(); err != nil {
		log.Fatal(err)
	}

	go server.StartServer(urlRepository)

	discord.StartServer(urlRepository)
}
