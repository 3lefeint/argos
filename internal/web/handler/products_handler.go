package handler

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"argos/internal/db"
	"argos/internal/service"
	"argos/internal/web/middleware"

	"github.com/gorilla/mux"
)

type ProductHandler struct {
	DB *sql.DB
}

func RegisterProductRoutes(r *mux.Router, dbConn *sql.DB) {
	h := &ProductHandler{DB: dbConn}

	// CORS is registered as router middleware, not per handler
	r.Use(middleware.CORSMiddleware)

	r.HandleFunc("/api/v1/products", h.Create).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/api/v1/products/{id:[0-9]+}/active", h.UpdateActive).Methods(http.MethodPatch, http.MethodOptions)
	r.HandleFunc("/api/v1/products/{id:[0-9]+}/alert", h.CreateAlert).Methods(http.MethodPost, http.MethodOptions)

	// Optional, not implemented yet: list and delete
	// r.HandleFunc("/api/v1/products", h.List).Methods(http.MethodGet)
	// r.HandleFunc("/api/v1/products/{id:[0-9]+}", h.Delete).Methods(http.MethodDelete)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var p db.Product

	// Limit the body size and reject unknown fields
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		slog.Warn("invalid product payload", "error", err)
		return
	}

	if err := db.InsertProduct(h.DB, p); err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "failed to insert product")
		slog.Error("product not created", "error", err)
		return
	}

	middleware.WriteJSON(w, http.StatusCreated, map[string]any{
		"message": "product created",
	})
}

func (h *ProductHandler) UpdateActive(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	idStr := mux.Vars(r)["id"]
	id, _ := strconv.Atoi(idStr)
	if id <= 0 {
		middleware.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req struct {
		Active *bool `json:"active"` // pointer, so a missing field can be detected
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.Active == nil {
		middleware.WriteError(w, http.StatusBadRequest, "`active` is required")
		return
	}

	var err error
	if *req.Active {
		err = db.EnableProduct(h.DB, id)
	} else {
		err = db.DisableProduct(h.DB, id)
	}
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "failed to update product")
		slog.Error("product not updated", "id", id, "active", *req.Active, "error", err)
		return
	}

	middleware.WriteJSON(w, http.StatusOK, map[string]any{
		"message": "product updated",
		"id":      id,
		"active":  *req.Active,
	})
}

func (h *ProductHandler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	idStr := mux.Vars(r)["id"]
	id, _ := strconv.Atoi(idStr)
	if id <= 0 {
		middleware.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	p, err := db.FetchProductByID(h.DB, id)
	if err == sql.ErrNoRows {
		middleware.WriteError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "failed to fetch product")
		slog.Error("product not loaded", "id", id, "error", err)
		return
	}

	if err := service.SetupProductAlert(p); err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "failed to create alert")
		slog.Error("alert not created", "id", id, "error", err)
		return
	}

	middleware.WriteJSON(w, http.StatusCreated, map[string]any{
		"message": "alert created",
		"product": p.Name,
	})
}
