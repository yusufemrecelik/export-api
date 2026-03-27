package service

import (
	"errors"
	"export-api/internal/model"
	"export-api/internal/repository"
)

type ShipmentService interface {
	CreateShipment(req model.CreateShipmentRequest) (int, error)
	GetShipmentByID(id int) (model.Shipment, error)

	GetAllShipments() ([]model.Shipment, error)
}

type shipmentService struct {
	repo repository.ShipmentRepository
}

func NewShipmentService(r repository.ShipmentRepository) ShipmentService {
	return &shipmentService{
		repo: r,
	}
}

func (s *shipmentService) CreateShipment(req model.CreateShipmentRequest) (int, error) {
	if req.ProductName == "" {
		return 0, errors.New("ürün adı boş olamaz")
	}
	if req.WeightKG <= 0 {
		return 0, errors.New("ağırlık sıfırdan büyük olmalıdır")
	}
	if req.DestinationCountry == "" {
		return 0, errors.New("hedef ülke boş olamaz")
	}

	newShipment := model.Shipment{
		ProductName:        req.ProductName,
		WeightKG:           req.WeightKG,
		DestinationCountry: req.DestinationCountry,
		TransportMode:      req.TransportMode,
		Status:             "pending",
	}

	id, err := s.repo.Create(newShipment)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *shipmentService) GetShipmentByID(id int) (model.Shipment, error) {
	if id <= 0 {
		return model.Shipment{}, errors.New("geçersiz sevkiyat numarası")
	}

	shipment, err := s.repo.GetByID(id)
	if err != nil {
		return model.Shipment{}, err
	}

	return shipment, nil
}

func (s *shipmentService) GetAllShipments() ([]model.Shipment, error) {

	shipments, err := s.repo.GetAll()

	if err != nil {

		return nil, err
	}

	return shipments, nil
}
