package main

import (
	"os"
	"project-rental-alat-musik/config"
	"project-rental-alat-musik/internal/client"
	"project-rental-alat-musik/internal/handler"
	"project-rental-alat-musik/internal/middleware"
	"project-rental-alat-musik/internal/repository"
	"project-rental-alat-musik/internal/usecase"

	_ "project-rental-alat-musik/docs"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"

	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Rental Alat Musik API
// @version 1.0
// @description REST API untuk penyewaan alat musik dengan saldo deposit dan Xendit sandbox.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	_ = godotenv.Load()
	db := config.InitDB()

	// 1. Repository & Client
	userRepo := repository.NewUserRepository(db)
	instrumentRepo := repository.NewInstrumentRepository(db)
	rentalRepo := repository.NewRentalRepository(db)
	topupRepo := repository.NewTopupRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	xenditClient := client.NewXenditClient()

	// 2. Usecase
	userUC := usecase.NewUserUsecase(userRepo)
	instrumentUC := usecase.NewInstrumentUsecase(instrumentRepo)
	rentalUC := usecase.NewRentalUsecase(rentalRepo, instrumentRepo, userRepo, xenditClient)
	topupUC := usecase.NewTopupUsecase(topupRepo, userRepo, xenditClient)
	paymentUC := usecase.NewPaymentUsecase(paymentRepo, xenditClient)

	// 3. Handler
	userH := handler.NewUserHandler(userUC)
	instrumentH := handler.NewInstrumentHandler(instrumentUC)
	rentalH := handler.NewRentalHandler(rentalUC)
	topupH := handler.NewTopupHandler(topupUC)
	paymentH := handler.NewPaymentHandler(paymentUC)

	// 4. Echo Setup
	e := echo.New()
	logger := logrus.New()
	e.Use(middleware.LogrusLogger(logger))
	e.HTTPErrorHandler = middleware.NewHTTPErrorHandler(logger)

	// Public Routes
	e.POST("/register", userH.Register)
	e.POST("/login", userH.Login)
	e.GET("/instruments", instrumentH.GetAll)
	e.GET("/instruments/:id", instrumentH.GetByID)

	// Protected Routes (JWT - Customer & Admin)
	auth := e.Group("", middleware.AuthMiddleware)
	auth.GET("/profile", userH.GetProfile)
	auth.POST("/top-up", topupH.Create)
	auth.GET("/top-up/:external_id", topupH.CheckStatus)
	auth.POST("/rent-products", rentalH.Create)
	auth.GET("/payments/:external_id", paymentH.CheckStatus)
	auth.GET("/booking-report", rentalH.GetByUserID)

	// Admin Only Routes (JWT + Role Admin)
	admin := auth.Group("", middleware.AdminOnly)
	admin.POST("/instruments", instrumentH.Create)
	admin.PUT("/instruments/:id", instrumentH.Update)
	admin.DELETE("/instruments/:id", instrumentH.Delete)
	admin.POST("/instruments/:id/repair", instrumentH.Repair)
	admin.POST("/rentals/:id/return", rentalH.UpdateStatus)

	// Swaggo
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}