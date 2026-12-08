package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createHotelRoomType(w http.ResponseWriter, r *http.Request) {
	var req struct {
		HotelID    *int64 `json:"hotelId"`
		RoomTypeID *int64 `json:"roomTypeId"`
		TotalRooms *int   `json:"totalRooms"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.HotelID == nil || req.RoomTypeID == nil || req.TotalRooms == nil || *req.TotalRooms <= 0 {
		writeError(w, http.StatusBadRequest, "поля hotelId и roomTypeId обязательны, totalRooms должно быть больше нуля")
		return
	}

	var hrt models.HotelRoomType
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO hotel_room_types (hotel_id, room_type_id, total_rooms)
		VALUES ($1, $2, $3)
		RETURNING id, hotel_id, room_type_id, total_rooms`,
		*req.HotelID, *req.RoomTypeID, *req.TotalRooms,
	).Scan(&hrt.ID, &hrt.HotelID, &hrt.RoomTypeID, &hrt.TotalRooms)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, hrt)
}

func (h *Handler) getHotelRoomType(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var hrt models.HotelRoomType
	err := h.db.QueryRow(r.Context(), `
		SELECT id, hotel_id, room_type_id, total_rooms
		FROM hotel_room_types
		WHERE id = $1`,
		id,
	).Scan(&hrt.ID, &hrt.HotelID, &hrt.RoomTypeID, &hrt.TotalRooms)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, hrt)
}

func (h *Handler) updateHotelRoomType(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var req struct {
		HotelID    *int64 `json:"hotelId"`
		RoomTypeID *int64 `json:"roomTypeId"`
		TotalRooms *int   `json:"totalRooms"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}

	var hrt models.HotelRoomType
	err := h.db.QueryRow(r.Context(), `
		UPDATE hotel_room_types SET
			hotel_id     = COALESCE($2, hotel_id),
			room_type_id = COALESCE($3, room_type_id),
			total_rooms  = COALESCE($4, total_rooms)
		WHERE id = $1
		RETURNING id, hotel_id, room_type_id, total_rooms`,
		id, req.HotelID, req.RoomTypeID, req.TotalRooms,
	).Scan(&hrt.ID, &hrt.HotelID, &hrt.RoomTypeID, &hrt.TotalRooms)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, hrt)
}

func (h *Handler) deleteHotelRoomType(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	tag, err := h.db.Exec(r.Context(), `DELETE FROM hotel_room_types WHERE id = $1`, id)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
