package main

import (
	"export-api/database"
	"export-api/internal/handler"
	"export-api/internal/repository"
	"export-api/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Uyarı: .env dosyası bulunamadı, sistem değişkenleri kullanılacak.")
	}

	database.Connect()
	database.Migrate()

	shipmentRepo := repository.NewShipmentRepository()

	shipmentService := service.NewShipmentService(shipmentRepo)

	shipmentHandler := handler.NewShipmentHandler(shipmentService)

	r := gin.Default()

	r.POST("/shipments", shipmentHandler.CreateShipment)
	r.GET("/shipments/:id", shipmentHandler.GetShipmentByID)
	r.GET("/shipments", shipmentHandler.GetAllShipments)

	log.Println("Sunucu 8080 portunda çalışmaya başlıyor... 🚀")
	r.Run(":8080")
}
