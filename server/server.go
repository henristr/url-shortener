package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/henristr/url-shortener/database"
	"github.com/joho/godotenv"
)

var (
	port          string
	urlRepository database.UrlRepository
	baseUrl       string
)

func StartServer(urlRepo database.UrlRepository) {
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
	}
	port = os.Getenv("PORT")
	baseUrl = os.Getenv("BASE_URL")

	urlRepository = urlRepo

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", indexHandler())
	mux.HandleFunc("GET /{path}", pathHandler())

	log.Printf("Server listening on: %s\n", baseUrl)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func indexHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		err := json.NewEncoder(w).Encode(map[string]string{"message": "Running"})
		if err != nil {
			log.Fatal(err)
		}
	}
}

func pathHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.PathValue("path")

		url, err := urlRepository.ValidateUrl(path)
		if err != nil {
			log.Println(err)
			return
		}

		if url == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			err := json.NewEncoder(w).Encode(map[string]string{"error": "url not found"})
			if err != nil {
				log.Println(err)
				return
			}
			return
		}

		http.Redirect(w, r, url, http.StatusFound)
	}
}
