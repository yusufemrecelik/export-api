package model

type Shipment struct {
	ID                 int     `json:"id"`
	ProductName        string  `json:"product_name"`
	WeightKG           float64 `json:"weight_kg"`
	DestinationCountry string  `json:"destination_country"`
	TransportMode      string  `json:"transport_mode"`
	Status             string  `json:"status"`
}

type CreateShipmentRequest struct {
	ProductName        string  `json:"product_name"`
	WeightKG           float64 `json:"weight_kg"`
	DestinationCountry string  `json:"destination_country"`
	TransportMode      string  `json:"transport_mode"`
	Status             string  `json:"status"`
}