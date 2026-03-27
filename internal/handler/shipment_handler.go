package handler

import (
	"export-api/internal/model"
	"export-api/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ShipmentHandler struct {
	svc service.ShipmentService
}

func NewShipmentHandler(s service.ShipmentService) *ShipmentHandler {
	return &ShipmentHandler{
		svc: s,
	}
}

func (h *ShipmentHandler) CreateShipment(c *gin.Context) {
	var req model.CreateShipmentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz veri formatı"})
		return
	}

	id, err := h.svc.CreateShipment(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Sevkiyat başarıyla oluşturuldu",
		"id":      id,
	})
}

func (h *ShipmentHandler) GetShipmentByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Geçersiz ID formatı. Lütfen bir sayı girin."})
		return
	}

	shipment, err := h.svc.GetShipmentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, shipment)
}

func (h *ShipmentHandler) GetAllShipments(c *gin.Context) {

	shipments, err := h.svc.GetAllShipments()

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Sevkiyatlar getirilirken bir hata oluştu"})
		return
	}

	c.JSON(http.StatusOK, shipments)
}
