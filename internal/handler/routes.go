package handler

import (
	"net/http"

	"github.com/gorilla/mux"
)

// RegisterRoutes registers all HTTP routes
func RegisterRoutes(router *mux.Router, userHandler *UserHandler, orderHandler *OrderHandler) {
	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		sendJSON(w, http.StatusOK, Response{Message: "Service is healthy"})
	}).Methods("GET")

	// User routes
	userRouter := router.PathPrefix("/api/users").Subrouter()
	userRouter.HandleFunc("", userHandler.Create).Methods("POST")
	userRouter.HandleFunc("", userHandler.GetAll).Methods("GET")
	userRouter.HandleFunc("/{id}", userHandler.GetByID).Methods("GET")
	userRouter.HandleFunc("/{id}/orders", userHandler.GetWithOrders).Methods("GET")

	// Order routes
	orderRouter := router.PathPrefix("/api/orders").Subrouter()
	orderRouter.HandleFunc("", orderHandler.Create).Methods("POST")
	orderRouter.HandleFunc("/{id}", orderHandler.GetByID).Methods("GET")
	orderRouter.HandleFunc("/user/{userId}", orderHandler.GetByUserID).Methods("GET")
}