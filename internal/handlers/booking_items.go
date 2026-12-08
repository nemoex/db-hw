package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createBookingItem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookingID       *int64   `json:"bookingId"`
		HotelRoomTypeID *int64   `json:"hotelRoomTypeId"`
		Quantity        *int     `json:"quantity"`
		PriceForStay    *float64 `json:"priceForStay"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.BookingID == nil || req.HotelRoomTypeID == nil || req.Quantity == nil || req.PriceForStay == nil {
		writeError(w, http.StatusBadRequest, "поля bookingId, hotelRoomTypeId, quantity и priceForStay обязательны")
		return
	}
	if *req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "quantity должно быть больше нуля")
		return
	}

	var item models.BookingItem
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO booking_items (booking_id, hotel_room_type_id, quantity, price_for_stay)
		VALUES ($1, $2, $3, $4)
		RETURNING id, booking_id, hotel_room_type_id, quantity, price_for_stay`,
		*req.BookingID, *req.HotelRoomTypeID, *req.Quantity, *req.PriceForStay,
	).Scan(&item.ID, &item.BookingID, &item.HotelRoomTypeID, &item.Quantity, &item.PriceForStay)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) getBookingItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var item models.BookingItem
	err := h.db.QueryRow(r.Context(), `
		SELECT id, booking_id, hotel_room_type_id, quantity, price_for_stay
		FROM booking_items
		WHERE id = $1`,
		id,
	).Scan(&item.ID, &item.BookingID, &item.HotelRoomTypeID, &item.Quantity, &item.PriceForStay)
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

func (h *Handler) updateBookingItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var req struct {
		Quantity     *int     `json:"quantity"`
		PriceForStay *float64 `json:"priceForStay"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.Quantity != nil && *req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "quantity должно быть больше нуля")
		return
	}

	var item models.BookingItem
	err := h.db.QueryRow(r.Context(), `
		UPDATE booking_items SET
			quantity       = COALESCE($2, quantity),
			price_for_stay = COALESCE($3, price_for_stay)
		WHERE id = $1
		RETURNING id, booking_id, hotel_room_type_id, quantity, price_for_stay`,
		id, req.Quantity, req.PriceForStay,
	).Scan(&item.ID, &item.BookingID, &item.HotelRoomTypeID, &item.Quantity, &item.PriceForStay)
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

func (h *Handler) deleteBookingItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	tag, err := h.db.Exec(r.Context(), `DELETE FROM booking_items WHERE id = $1`, id)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
