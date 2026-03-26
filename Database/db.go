package database

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {

	constr := "host=localhost port=5432 user=admin password=secretpassword dbname=export_db sslmode=disable"

	var err error

	DB, err = sql.Open("postgres", constr)

	if err != nil {
		log.Fatalf("Veri Baglanti Kapisi Acilmadi: %v", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("Veri Baglantisi Basarisiz: %v", err)
	}

	log.Println("Veri Baglantisi Basarili")

}
