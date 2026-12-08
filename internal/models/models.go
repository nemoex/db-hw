package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

type Date struct {
	time.Time
}

func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return Date{}, fmt.Errorf("ожидается дата в формате YYYY-MM-DD, получено %q", s)
	}
	return Date{t}, nil
}

func (d Date) String() string {
	return d.Format(dateLayout)
}

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *Date) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("дата должна быть строкой")
	}

	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}

	*d = parsed
	return nil
}

func (d Date) Value() (driver.Value, error) {
	return d.Time, nil
}

func (d *Date) Scan(src any) error {
	switch v := src.(type) {
	case time.Time:
		d.Time = v
	case string:
		parsed, err := ParseDate(v)
		if err != nil {
			return err
		}
		d.Time = parsed.Time
	default:
		return fmt.Errorf("не удалось прочитать дату из %T", src)
	}

	return nil
}

type User struct {
	ID        int64     `json:"id"`
	FullName  string    `json:"fullName"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"createdAt"`
}

type Hotel struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	City        string    `json:"city"`
	Address     string    `json:"address"`
	Description *string   `json:"description"`
	Rating      float64   `json:"rating"`
	CreatedAt   time.Time `json:"createdAt"`
}

type RoomType struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Capacity    int     `json:"capacity"`
	Description *string `json:"description"`
}

type HotelRoomType struct {
	ID         int64 `json:"id"`
	HotelID    int64 `json:"hotelId"`
	RoomTypeID int64 `json:"roomTypeId"`
	TotalRooms int   `json:"totalRooms"`
}

type Inventory struct {
	HotelRoomTypeID int64   `json:"hotelRoomTypeId"`
	StayDate        Date    `json:"stayDate"`
	Price           float64 `json:"price"`
	AvailableRooms  int     `json:"availableRooms"`
}

type Booking struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"userId"`
	CheckInDate  Date      `json:"checkInDate"`
	CheckOutDate Date      `json:"checkOutDate"`
	Status       string    `json:"status"`
	TotalPrice   float64   `json:"totalPrice"`
	CreatedAt    time.Time `json:"createdAt"`
}

type BookingItem struct {
	ID              int64   `json:"id"`
	BookingID       int64   `json:"bookingId"`
	HotelRoomTypeID int64   `json:"hotelRoomTypeId"`
	Quantity        int     `json:"quantity"`
	PriceForStay    float64 `json:"priceForStay"`
}
