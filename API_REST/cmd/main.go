package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	dbConnection, err := db.ConnectDb()

	if err != nil {
		panic(err)
	}

	//camada de repository
	ProductRepository := repository.NewProductRepository(dbConnection)

	// Camada de usercase
	ProductUsecase := usecase.NewProdctUseCase(ProductRepository)

	// Camada de controllers
	productController := controller.NewProductController(ProductUsecase)

	//Server recebe a rota ("/rota", função do gin Context){ctx.Jason converte em json, cood 200ok e gin.h é o retorno jason}
	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"Message": "pong",
		})
	})

	//server get + rota + o controller referente
	server.GET("/products", productController.GetProducts)
	server.POST("/product", productController.CreateProduct)
	server.GET("/products/:productId", productController.GetProductById)

	server.Run(":8000")

}
