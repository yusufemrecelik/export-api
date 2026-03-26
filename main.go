package main

import (
	database "export-api/Database"
	"export-api/models"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	fmt.Println("Ihracat Api Sistemi Baslatiliyor")

	database.Connect()
	database.Migrate()

	router := gin.Default()

	router.GET("/api/health", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"status":  "success",
			"message": "Ihracat api sistemi calisiyor",
		})

	})

	router.POST("/api/Shipment", func(ctx *gin.Context) {

		var Shipm models.Shipment
		err := ctx.ShouldBindJSON(&Shipm)
		if err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}

		sqlStatement := `
	insert into shipments ( product_name, weight_kg, destination_country, transport_mode, status)
	values ($1, $2, $3, $4, $5)
	returning id
	`
		var Newid int

		err = database.DB.QueryRow(sqlStatement, Shipm.ProductName, Shipm.Weight_KG, Shipm.DestinationCountry, Shipm.TransportMode, Shipm.Status).Scan(&Newid)

		if err != nil {
			log.Printf("veritabani hatasi: %v ", err)
			ctx.JSON(500, gin.H{"error": "Veritabanına kaydedilirken bir sorun oluştu"})
			return
		}
		ctx.JSON(201, gin.H{
			"status":      "success",
			"message":     "İhracat sevkiyatı başarıyla kaydedildi!",
			"shipment_id": Newid,
		})

	})
	fmt.Println("Sunucu 8080 portunda dinleniyor")

	router.Run(":8080")

}
