package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/savinkumarn/go-stencil/app"
	"github.com/savinkumarn/go-stencil/da/connectors"
)

func main() {
	// Database configuration
	dbConfig := connectors.NewDBConfig(
		"localhost",
		5432,
		"hospitalmgmtdb",
		"zophy",
		"password",
	)

	// Create database connector factory
	factory := connectors.NewDBConnectorFactory()

	// Create PostgreSQL connector
	connector, err := factory.CreateConnector(connectors.PostgreSQL, dbConfig)
	if err != nil {
		log.Fatalf("Failed to create database connector: %v", err)
	}

	// Connect to database
	ctx := context.Background()
	if connErr := connector.Connect(ctx); connErr != nil {
		log.Fatalf("Failed to connect to database: %v", connErr)
	}
	defer connector.Disconnect(ctx)

	log.Println("Database connected successfully")

	// Create router and setup routes
	router := app.NewRouter(connector)
	mux := router.SetupRoutes()

	// Server configuration
	port := "6789"
	serverAddr := fmt.Sprintf(":%s", port)

	log.Printf("Starting server on port %s...", port)

	// Start HTTP server
	if err := http.ListenAndServe(serverAddr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
