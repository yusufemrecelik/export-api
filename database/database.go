package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("veritabani acilamadi: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("veritabani baglantisi basarisiz: %v", err)
	}

	DB = db
	log.Println("veritabani baglantisi basarili")
}

func Migrate() {
	query := `
		CREATE TABLE IF NOT EXISTS shipments (
			id                  SERIAL PRIMARY KEY,
			product_name        TEXT NOT NULL,
			weight_kg           NUMERIC(10, 2) NOT NULL,
			destination_country TEXT NOT NULL,
			transport_mode      TEXT NOT NULL,
			status              TEXT NOT NULL DEFAULT 'pending',
			created_at          TIMESTAMP DEFAULT NOW()
		)
	`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("migration basarisiz: %v", err)
	}

	log.Println("migration tamamlandi")

}
