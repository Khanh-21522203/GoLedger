package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"GoLedger/internal/models"
	"GoLedger/internal/service"
)

// UserHandler handles HTTP requests for users
type UserHandler struct {
	userService service.UserService
}

// OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	orderService service.OrderService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(orderService service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// Response is a standard API response structure
type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// sendJSON sends a JSON response
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// getIntParam gets an integer parameter from URL
func getIntParam(r *http.Request, key string) (int64, error) {
	str := r.URL.Query().Get(key)
	if str == "" {
		return 0, nil
	}
	val, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		return 0, err
	}
	return val, nil
}

// User Handlers

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	if err := h.userService.Create(&user); err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusCreated, Response{
		Data:    user,
		Message: "User created successfully",
	})
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Error: "Invalid user ID"})
		return
	}

	user, err := h.userService.GetByID(id)
	if err != nil {
		sendJSON(w, http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Data: user})
}

func (h *UserHandler) GetWithOrders(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Error: "Invalid user ID"})
		return
	}

	user, err := h.userService.GetWithOrders(userID)
	if err != nil {
		sendJSON(w, http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Data: user})
}

func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	limit, _ := getIntParam(r, "limit")
	offset, _ := getIntParam(r, "offset")

	if limit == 0 {
		limit = 20 // default limit
	}

	users, err := h.userService.GetAll(int(limit), int(offset))
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Data: users})
}

// Order Handlers

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var order models.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	if err := h.orderService.Create(&order); err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusCreated, Response{
		Data:    order,
		Message: "Order created successfully",
	})
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Error: "Invalid order ID"})
		return
	}

	order, err := h.orderService.GetByID(id)
	if err != nil {
		sendJSON(w, http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Data: order})
}

func (h *OrderHandler) GetByUserID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["userId"]
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, Response{Error: "Invalid user ID"})
		return
	}

	limit, _ := getIntParam(r, "limit")
	offset, _ := getIntParam(r, "offset")

	if limit == 0 {
		limit = 20 // default limit
	}

	orders, err := h.orderService.GetByUserID(userID, int(limit), int(offset))
	if err != nil {
		sendJSON(w, http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	sendJSON(w, http.StatusOK, Response{Data: orders})
}