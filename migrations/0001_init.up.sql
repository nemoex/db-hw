CREATE TABLE users (
    id          BIGSERIAL PRIMARY KEY,
    full_name   VARCHAR(150) NOT NULL,
    email       VARCHAR(255) NOT NULL UNIQUE,
    phone       VARCHAR(30)  NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE hotels (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(200)  NOT NULL,
    city        VARCHAR(100)  NOT NULL,
    address     VARCHAR(300)  NOT NULL,
    description TEXT,
    rating      NUMERIC(2, 1) NOT NULL DEFAULT 0.0 CHECK (rating >= 0 AND rating <= 5),
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE TABLE room_types (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    capacity    SMALLINT     NOT NULL CHECK (capacity > 0),
    description TEXT
);

CREATE TABLE hotel_room_types (
    id           BIGSERIAL PRIMARY KEY,
    hotel_id     BIGINT NOT NULL REFERENCES hotels(id) ON DELETE CASCADE,
    room_type_id BIGINT NOT NULL REFERENCES room_types(id) ON DELETE RESTRICT,
    total_rooms  INT    NOT NULL CHECK (total_rooms > 0),
    UNIQUE (hotel_id, room_type_id)
);

CREATE TABLE room_daily_inventory (
    hotel_room_type_id BIGINT         NOT NULL REFERENCES hotel_room_types(id) ON DELETE CASCADE,
    stay_date          DATE           NOT NULL,
    price              NUMERIC(10, 2) NOT NULL CHECK (price >= 0),
    available_rooms    INT            NOT NULL CHECK (available_rooms >= 0),
    PRIMARY KEY (hotel_room_type_id, stay_date)
);

CREATE TABLE bookings (
    id             BIGSERIAL PRIMARY KEY,
    user_id        BIGINT         NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    check_in_date  DATE           NOT NULL,
    check_out_date DATE           NOT NULL,
    status         VARCHAR(20)    NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
    total_price    NUMERIC(12, 2) NOT NULL CHECK (total_price >= 0),
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    CHECK (check_out_date > check_in_date)
);

CREATE TABLE booking_items (
    id                 BIGSERIAL PRIMARY KEY,
    booking_id         BIGINT         NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    hotel_room_type_id BIGINT         NOT NULL REFERENCES hotel_room_types(id) ON DELETE RESTRICT,
    quantity           INT            NOT NULL CHECK (quantity > 0),
    price_for_stay     NUMERIC(10, 2) NOT NULL CHECK (price_for_stay >= 0),
    UNIQUE (booking_id, hotel_room_type_id)
);

CREATE INDEX idx_hotels_city_rating ON hotels (city, rating DESC);
CREATE INDEX idx_hotels_name ON hotels (name);
CREATE INDEX idx_hotel_room_types_room_type_id ON hotel_room_types (room_type_id);
CREATE INDEX idx_inventory_date_avail_price
    ON room_daily_inventory (stay_date, available_rooms, price)
    WHERE available_rooms > 0;
CREATE INDEX idx_bookings_user_id ON bookings (user_id);
