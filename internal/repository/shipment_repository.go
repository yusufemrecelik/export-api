package repository

import (
	"database/sql"
	"errors"
	"export-api/database"
	"export-api/internal/model"
	"fmt"
)

type ShipmentRepository interface {
	Create(shipment model.Shipment) (int, error)
	GetByID(id int) (model.Shipment, error)

	GetAll() ([]model.Shipment, error)
}

type shipmentRepository struct{}

func NewShipmentRepository() ShipmentRepository {
	return &shipmentRepository{}
}

func (r *shipmentRepository) Create(shipment model.Shipment) (int, error) {
	query := `
		INSERT INTO shipments (product_name, weight_kg, destination_country, transport_mode, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	var id int
	err := database.DB.QueryRow(query,
		shipment.ProductName,
		shipment.WeightKG,
		shipment.DestinationCountry,
		shipment.TransportMode,
		shipment.Status,
	).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("sevkiyat kaydedilemedi: %w", err)
	}
	return id, nil
}

func (r *shipmentRepository) GetByID(id int) (model.Shipment, error) {
	query := `
		SELECT id, product_name, weight_kg, destination_country, transport_mode, status
		FROM shipments
		WHERE id = $1
	`
	var s model.Shipment
	err := database.DB.QueryRow(query, id).Scan(
		&s.ID, &s.ProductName, &s.WeightKG, &s.DestinationCountry, &s.TransportMode, &s.Status,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return s, errors.New("sevkiyat bulunamadı")
		}
		return s, fmt.Errorf("sevkiyat getirilirken hata oluştu: %w", err)
	}
	return s, nil
}

func (r *shipmentRepository) GetAll() ([]model.Shipment, error) {

	query := `
		SELECT id, product_name, weight_kg, destination_country, transport_mode, status
		FROM shipments
	`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("sevkiyatlar listelenirken hata oluştu: %w", err)
	}

	defer rows.Close()

	var shipments []model.Shipment

	for rows.Next() {
		var s model.Shipment

		err := rows.Scan(
			&s.ID,
			&s.ProductName,
			&s.WeightKG,
			&s.DestinationCountry,
			&s.TransportMode,
			&s.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("satır okunurken hata oluştu: %w", err)
		}

		shipments = append(shipments, s)
	}

	return shipments, nil
}
