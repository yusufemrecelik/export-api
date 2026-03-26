package models

import "time"

type User struct {
	Id            int       `json:"id"`
	Company_name  string    `json:"company_name"`
	Mail          string    `json:"mail"`
	Password_hash string    `json:"-"`
	Role          string    `json:"role"`
	CreatedAT     time.Time `json:"created-at"`
}

type Shipment struct {
	Id                 int       `json:"id"`
	UserId             int       `json:"user_id"`
	ProductName        string    `json:"productname"`
	Weight_KG          float64   `json:"weight_kg"`
	DestinationCountry string    `json:"destination_country"`
	TransportMode      string    `json:"transport_mode"`
	Status             string    `json:"status"`
	CreatedAT          time.Time `json:"created_at"`
}
