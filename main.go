package main

import (
	"log"
	"order-processing-system/internal/api"
	"order-processing-system/internal/repository"
	"order-processing-system/internal/service"
)

func main() {
	log.Println("Starting Order Processing System...")
	
	// Initialize repository
	repo := repository.NewInMemoryOrderRepository()
	
	// Initialize services
	orderService := service.NewOrderService(repo)
	backgroundService := service.NewBackgroundService(repo, orderService)
	
	// Initialize and start HTTP server
	server := api.NewServer(orderService, backgroundService, 8080)
	
	log.Fatal(server.Start())
}