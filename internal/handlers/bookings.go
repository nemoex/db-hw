package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nemoex/db-hw/internal/models"
)

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID       *int64       `json:"userId"`
		CheckInDate  *models.Date `json:"checkInDate"`
		CheckOutDate *models.Date `json:"checkOutDate"`
		Status       *string      `json:"status"`
		TotalPrice   *float64     `json:"totalPrice"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}
	if req.UserID == nil || req.CheckInDate == nil || req.CheckOutDate == nil || req.TotalPrice == nil {
		writeError(w, http.StatusBadRequest, "поля userId, checkInDate, checkOutDate и totalPrice обязательны")
		return
	}
	if !req.CheckOutDate.After(req.CheckInDate.Time) {
		writeError(w, http.StatusBadRequest, "checkOutDate должна быть позже checkInDate")
		return
	}

	var booking models.Booking
	err := h.db.QueryRow(r.Context(), `
		INSERT INTO bookings (user_id, check_in_date, check_out_date, status, total_price)
		VALUES ($1, $2, $3, COALESCE($4, 'confirmed'), $5)
		RETURNING id, user_id, check_in_date, check_out_date, status, total_price, created_at`,
		*req.UserID, *req.CheckInDate, *req.CheckOutDate, req.Status, *req.TotalPrice,
	).Scan(&booking.ID, &booking.UserID, &booking.CheckInDate, &booking.CheckOutDate,
		&booking.Status, &booking.TotalPrice, &booking.CreatedAt)
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, booking)
}

func (h *Handler) getBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var booking models.Booking
	err := h.db.QueryRow(r.Context(), `
		SELECT id, user_id, check_in_date, check_out_date, status, total_price, created_at
		FROM bookings
		WHERE id = $1`,
		id,
	).Scan(&booking.ID, &booking.UserID, &booking.CheckInDate, &booking.CheckOutDate,
		&booking.Status, &booking.TotalPrice, &booking.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, booking)
}

func (h *Handler) updateBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	var req struct {
		CheckInDate  *models.Date `json:"checkInDate"`
		CheckOutDate *models.Date `json:"checkOutDate"`
		Status       *string      `json:"status"`
		TotalPrice   *float64     `json:"totalPrice"`
	}
	if !decodeBody(r, &req) {
		writeError(w, http.StatusBadRequest, "тело запроса должно быть корректным json")
		return
	}

	var booking models.Booking
	err := h.db.QueryRow(r.Context(), `
		UPDATE bookings SET
			check_in_date  = COALESCE($2, check_in_date),
			check_out_date = COALESCE($3, check_out_date),
			status         = COALESCE($4, status),
			total_price    = COALESCE($5, total_price)
		WHERE id = $1
		RETURNING id, user_id, check_in_date, check_out_date, status, total_price, created_at`,
		id, req.CheckInDate, req.CheckOutDate, req.Status, req.TotalPrice,
	).Scan(&booking.ID, &booking.UserID, &booking.CheckInDate, &booking.CheckOutDate,
		&booking.Status, &booking.TotalPrice, &booking.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		dbError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, booking)
}

func (h *Handler) deleteBooking(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}

	tag, err := h.db.Exec(r.Context(), `DELETE FROM bookings WHERE id = $1`, id)
	if err != nil {
		dbError(w, err)
		return
	}

	deleted(w, tag)
}
