package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", h.createUser)
	mux.HandleFunc("GET /users/{id}", h.getUser)
	mux.HandleFunc("PATCH /users/{id}", h.updateUser)
	mux.HandleFunc("DELETE /users/{id}", h.deleteUser)

	mux.HandleFunc("POST /hotels", h.createHotel)
	mux.HandleFunc("GET /hotels/{id}", h.getHotel)
	mux.HandleFunc("PATCH /hotels/{id}", h.updateHotel)
	mux.HandleFunc("DELETE /hotels/{id}", h.deleteHotel)

	mux.HandleFunc("POST /room-types", h.createRoomType)
	mux.HandleFunc("GET /room-types/{id}", h.getRoomType)
	mux.HandleFunc("PATCH /room-types/{id}", h.updateRoomType)
	mux.HandleFunc("DELETE /room-types/{id}", h.deleteRoomType)

	mux.HandleFunc("POST /hotel-room-types", h.createHotelRoomType)
	mux.HandleFunc("GET /hotel-room-types/{id}", h.getHotelRoomType)
	mux.HandleFunc("PATCH /hotel-room-types/{id}", h.updateHotelRoomType)
	mux.HandleFunc("DELETE /hotel-room-types/{id}", h.deleteHotelRoomType)

	mux.HandleFunc("POST /inventory", h.createInventory)
	mux.HandleFunc("GET /inventory/{hotelRoomTypeId}/{stayDate}", h.getInventory)
	mux.HandleFunc("PATCH /inventory/{hotelRoomTypeId}/{stayDate}", h.updateInventory)
	mux.HandleFunc("DELETE /inventory/{hotelRoomTypeId}/{stayDate}", h.deleteInventory)

	mux.HandleFunc("POST /bookings", h.createBooking)
	mux.HandleFunc("GET /bookings/{id}", h.getBooking)
	mux.HandleFunc("PATCH /bookings/{id}", h.updateBooking)
	mux.HandleFunc("DELETE /bookings/{id}", h.deleteBooking)

	mux.HandleFunc("POST /booking-items", h.createBookingItem)
	mux.HandleFunc("GET /booking-items/{id}", h.getBookingItem)
	mux.HandleFunc("PATCH /booking-items/{id}", h.updateBookingItem)
	mux.HandleFunc("DELETE /booking-items/{id}", h.deleteBookingItem)

	return mux
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func notFound(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "строка с таким идентификатором не найдена")
}

func decodeBody(r *http.Request, dst any) bool {
	return json.NewDecoder(r.Body).Decode(dst) == nil
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func dbError(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			writeError(w, http.StatusBadRequest, "нарушено ограничение уникальности")
			return
		case "23503":
			writeError(w, http.StatusBadRequest, "нарушено ограничение внешнего ключа")
			return
		case "23514":
			writeError(w, http.StatusBadRequest, "значение не проходит проверку ограничений таблицы")
			return
		}
	}

	writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

func deleted(w http.ResponseWriter, tag pgconn.CommandTag) {
	if tag.RowsAffected() == 0 {
		notFound(w)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
