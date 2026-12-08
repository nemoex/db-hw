package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FullName string `json:"fullName"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.FullName == "" || req.Email == "" || req.Phone == "" {
		writeError(w, http.StatusBadRequest, "поля fullName, email и phone обязательны")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO users (full_name, email, phone)
		VALUES ($1, $2, $3)
		RETURNING id, full_name, email, phone, created_at`,
		req.FullName, req.Email, req.Phone,
	).Scan(&user.ID, &user.FullName, &user.Email, &user.Phone, &user.CreatedAt)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		SELECT id, full_name, email, phone, created_at
		FROM users
		WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.FullName, &user.Email, &user.Phone, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var req struct {
		FullName *string `json:"fullName"`
		Email    *string `json:"email"`
		Phone    *string `json:"phone"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(), `
		UPDATE users SET
			full_name = COALESCE($2, full_name),
			email     = COALESCE($3, email),
			phone     = COALESCE($4, phone)
		WHERE id = $1
		RETURNING id, full_name, email, phone, created_at`,
		id, req.FullName, req.Email, req.Phone,
	).Scan(&user.ID, &user.FullName, &user.Email, &user.Phone, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	tag, err := h.db.Exec(r.Context(), `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
