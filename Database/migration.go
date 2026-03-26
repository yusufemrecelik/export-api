package database

import (
	"log"
)

func Migrate() {

	createUserTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		company_name VARCHAR(255) NOT NULL,
		mail VARCHAR(255) NOT NULL UNIQUE,
		password_hash VARCHAR(255) NOT NULL,
		role VARCHAR(50) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	createShipmentTable := `
	CREATE TABLE IF NOT EXISTS shipments (
		id SERIAL PRIMARY KEY,
		user_id INTEGER REFERENCES users(id),
		product_name VARCHAR(255) NOT NULL,
		weight_kg FLOAT NOT NULL,
		destination_country VARCHAR(255) NOT NULL,
		transport_mode VARCHAR(50) NOT NULL,
		status VARCHAR(50) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(createUserTable)
	if err != nil {
		log.Fatalf("Kullanici Tablosu Olusturulamadi: %v", err)
	}

	_, err = DB.Exec(createShipmentTable)
	if err != nil {
		log.Fatalf("Nakliye Tablosu Olusturulamadi: %v", err)
	}

}
