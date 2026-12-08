package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createInventory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		HotelRoomTypeID *int64       `json:"hotelRoomTypeId"`
		StayDate        *models.Date `json:"stayDate"`
		Price           *float64     `json:"price"`
		AvailableRooms  *int         `json:"availableRooms"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.HotelRoomTypeID == nil || req.StayDate == nil || req.Price == nil || req.AvailableRooms == nil {
		writeError(w, http.StatusBadRequest, "поля hotelRoomTypeId, stayDate, price и availableRooms обязательны")
		return
	}

	var item models.Inventory
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO room_daily_inventory (hotel_room_type_id, stay_date, price, available_rooms)
		VALUES ($1, $2, $3, $4)
		RETURNING hotel_room_type_id, stay_date, price, available_rooms`,
		*req.HotelRoomTypeID, *req.StayDate, *req.Price, *req.AvailableRooms,
	).Scan(&item.HotelRoomTypeID, &item.StayDate, &item.Price, &item.AvailableRooms)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) getInventory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "hotelRoomTypeId")
	if !ok {
		writeError(w, http.StatusBadRequest, "hotelRoomTypeId должен быть положительным числом")
		return
	}

	stayDate, err := models.ParseDate(r.PathValue("stayDate"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var item models.Inventory
	err = h.db.QueryRow(r.Context(), `
		SELECT hotel_room_type_id, stay_date, price, available_rooms
		FROM room_daily_inventory
		WHERE hotel_room_type_id = $1 AND stay_date = $2`,
		id, stayDate,
	).Scan(&item.HotelRoomTypeID, &item.StayDate, &item.Price, &item.AvailableRooms)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) updateInventory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "hotelRoomTypeId")
	if !ok {
		writeError(w, http.StatusBadRequest, "hotelRoomTypeId должен быть положительным числом")
		return
	}

	stayDate, err := models.ParseDate(r.PathValue("stayDate"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req struct {
		Price          *float64 `json:"price"`
		AvailableRooms *int     `json:"availableRooms"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}

	var item models.Inventory
	err = h.db.QueryRow(r.Context(), `
		UPDATE room_daily_inventory SET
			price           = COALESCE($3, price),
			available_rooms = COALESCE($4, available_rooms)
		WHERE hotel_room_type_id = $1 AND stay_date = $2
		RETURNING hotel_room_type_id, stay_date, price, available_rooms`,
		id, stayDate, req.Price, req.AvailableRooms,
	).Scan(&item.HotelRoomTypeID, &item.StayDate, &item.Price, &item.AvailableRooms)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) deleteInventory(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "hotelRoomTypeId")
	if !ok {
		writeError(w, http.StatusBadRequest, "hotelRoomTypeId должен быть положительным числом")
		return
	}

	stayDate, err := models.ParseDate(r.PathValue("stayDate"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	tag, err := h.db.Exec(r.Context(), `
		DELETE FROM room_daily_inventory
		WHERE hotel_room_type_id = $1 AND stay_date = $2`,
		id, stayDate,
	)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
