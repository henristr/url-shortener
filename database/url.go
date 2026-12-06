package database

import (
	"database/sql"
)

type UrlRepository struct {
	Db *sql.DB
}

type Url struct {
	Id   int
	Path string
	Url  string
}

func (r *UrlRepository) CreateTable() error {
	_, err := r.Db.Exec(`
		CREATE TABLE IF NOT EXISTS url (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			path TEXT NOT NULL,
			url TEXT NOT NUll
		)`)

	return err
}

func (r *UrlRepository) GetUrls() ([]Url, error) {
	var urls []Url

	rows, err := r.Db.Query(`SELECT id, path, url FROM url`)
	if err != nil {
		return urls, err
	}
	defer rows.Close()

	if rows.Err() != nil {
		return urls, err
	}

	for rows.Next() {
		var p Url

		err := rows.Scan(&p.Id, &p.Path, &p.Url)
		if err != nil {
			return urls, err
		}

		urls = append(urls, p)
	}

	return urls, err
}

func (r *UrlRepository) AddUrl(url Url) error {
	_, err := r.Db.Exec(`INSERT INTO url (path, url) VALUES ($1, $2)`, url.Path, url.Url)
	if err != nil {
		return err
	}

	return err
}

func (r *UrlRepository) ValidateUrl(path string) (string, error) {
	var url string

	err := r.Db.QueryRow(`SELECT url FROM url WHERE path = $1`, path).Scan(&url)

	return url, err
}

func (r *UrlRepository) DeleteUrl(id int) error {
	_, err := r.Db.Exec(`DELETE FROM url WHERE id = $1`, id)

	return err
}
