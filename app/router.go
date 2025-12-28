package app

import (
	"net/http"

	"github.com/savinkumarn/go-stencil/app/controllers"
	"github.com/savinkumarn/go-stencil/da/connectors"
	"github.com/savinkumarn/go-stencil/dom/handlers"
)

// Router sets up all application routes
type Router struct {
	testController *controllers.TestController
}

// NewRouter creates a new instance of Router
func NewRouter(dbConnector connectors.DBConnector) *Router {
	// Initialize DAOs
	testDAO := connectors.NewTestDAO(dbConnector)

	// Initialize Services
	testService := handlers.NewTestService(testDAO)

	return &Router{
		testController: controllers.NewTestController(testService),
	}
}

// SetupRoutes configures all routes for the application
func (router *Router) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Swagger UI and API documentation
	mux.HandleFunc("/swagger.yaml", router.serveSwaggerSpec)
	mux.HandleFunc("/swagger", router.serveSwaggerUI)
	mux.HandleFunc("/", router.serveSwaggerUI) // Serve Swagger UI at root

	// Test CRUD endpoints
	mux.HandleFunc("/test/create", router.testController.CreateTest)
	mux.HandleFunc("/test/get", router.testController.GetTest)
	mux.HandleFunc("/test/update", router.testController.UpdateTest)
	mux.HandleFunc("/test/delete", router.testController.DeleteTest)
	mux.HandleFunc("/test/list", router.testController.ListTests)

	return mux
}

// serveSwaggerSpec serves the swagger.yaml file
func (router *Router) serveSwaggerSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	http.ServeFile(w, r, "swagger.yaml")
}

// serveSwaggerUI serves the Swagger UI HTML
func (router *Router) serveSwaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	http.ServeFile(w, r, "swagger-ui.html")
}
