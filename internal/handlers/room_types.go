package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createRoomType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		Capacity    *int    `json:"capacity"`
		Description *string `json:"description"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.Name == "" || req.Capacity == nil || *req.Capacity <= 0 {
		writeError(w, http.StatusBadRequest, "поле name обязательно, capacity должно быть больше нуля")
		return
	}

	var roomType models.RoomType
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO room_types (name, capacity, description)
		VALUES ($1, $2, $3)
		RETURNING id, name, capacity, description`,
		req.Name, *req.Capacity, req.Description,
	).Scan(&roomType.ID, &roomType.Name, &roomType.Capacity, &roomType.Description)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, roomType)
}

func (h *Handler) getRoomType(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var roomType models.RoomType
	err := h.db.QueryRow(r.Context(), `
		SELECT id, name, capacity, description
		FROM room_types
		WHERE id = $1`,
		id,
	).Scan(&roomType.ID, &roomType.Name, &roomType.Capacity, &roomType.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, roomType)
}

func (h *Handler) updateRoomType(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var req struct {
		Name        *string `json:"name"`
		Capacity    *int    `json:"capacity"`
		Description *string `json:"description"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}

	var roomType models.RoomType
	err := h.db.QueryRow(r.Context(), `
		UPDATE room_types SET
			name        = COALESCE($2, name),
			capacity    = COALESCE($3, capacity),
			description = COALESCE($4, description)
		WHERE id = $1
		RETURNING id, name, capacity, description`,
		id, req.Name, req.Capacity, req.Description,
	).Scan(&roomType.ID, &roomType.Name, &roomType.Capacity, &roomType.Description)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, roomType)
}

func (h *Handler) deleteRoomType(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	tag, err := h.db.Exec(r.Context(), `DELETE FROM room_types WHERE id = $1`, id)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
