package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createHotel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string   `json:"name"`
		City        string   `json:"city"`
		Address     string   `json:"address"`
		Description *string  `json:"description"`
		Rating      *float64 `json:"rating"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.Name == "" || req.City == "" || req.Address == "" {
		writeError(w, http.StatusBadRequest, "поля name, city и address обязательны")
		return
	}

	rating := 0.0
	if req.Rating != nil {
		rating = *req.Rating
	}

	var hotel models.Hotel
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO hotels (name, city, address, description, rating)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, city, address, description, rating, created_at`,
		req.Name, req.City, req.Address, req.Description, rating,
	).Scan(&hotel.ID, &hotel.Name, &hotel.City, &hotel.Address, &hotel.Description, &hotel.Rating, &hotel.CreatedAt)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, hotel)
}

func (h *Handler) getHotel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var hotel models.Hotel
	err := h.db.QueryRow(r.Context(), `
		SELECT id, name, city, address, description, rating, created_at
		FROM hotels
		WHERE id = $1`,
		id,
	).Scan(&hotel.ID, &hotel.Name, &hotel.City, &hotel.Address, &hotel.Description, &hotel.Rating, &hotel.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, hotel)
}

func (h *Handler) updateHotel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var req struct {
		Name        *string  `json:"name"`
		City        *string  `json:"city"`
		Address     *string  `json:"address"`
		Description *string  `json:"description"`
		Rating      *float64 `json:"rating"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}

	var hotel models.Hotel
	err := h.db.QueryRow(r.Context(), `
		UPDATE hotels SET
			name        = COALESCE($2, name),
			city        = COALESCE($3, city),
			address     = COALESCE($4, address),
			description = COALESCE($5, description),
			rating      = COALESCE($6, rating)
		WHERE id = $1
		RETURNING id, name, city, address, description, rating, created_at`,
		id, req.Name, req.City, req.Address, req.Description, req.Rating,
	).Scan(&hotel.ID, &hotel.Name, &hotel.City, &hotel.Address, &hotel.Description, &hotel.Rating, &hotel.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, hotel)
}

func (h *Handler) deleteHotel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	tag, err := h.db.Exec(r.Context(), `DELETE FROM hotels WHERE id = $1`, id)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
