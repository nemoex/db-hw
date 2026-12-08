# Сервис поиска и бронирования номеров в сети отелей (`db-hw`)

Проект по курсу «Базы данных».

Здесь хранится код и миграции для сайта/приложения по нахождению и бронированию номеров в сети отелей.
В качестве БД используется **PostgreSQL**, в качестве протокола клиент-серверного взаимодействия — **REST**.

Описание всех рутов REST API находится в файле [`api.txt`](./api.txt).

## Использованные требования

### Функциональные требования:
- Пользователь должен иметь возможность найти отель по названию, городу, оценкам, наличию номеров в указанные даты, цене самого дешевого номера.
- Пользователь должен иметь возможность изучить карточку с описанием отеля. Карточка должна включать в себя название, адрес, существующие виды номеров.
- Пользователь должен иметь возможность посмотреть то, сколько и какие виды номеров доступны в отеле на указанную дату, а также увидеть стоимость номера определенного типа на свою дату (стоимость номера меняется раз в день и не чаще).
- Пользователь должен иметь возможность забронировать номер в отеле на сайте. Одна бронь может включать в себя один или больше номеров. Оплата кэшем по прибытии.
- Пользователь должен иметь возможность просмотреть свои брони и отменить бронь.
- Нельзя принимать новую бронь, если этот тип комнат закончился в данном отеле на эти даты.
- *(Опционально)* Пользователь должен иметь возможность найти номера определенного типа на определенную дату среди всех отелей.

### Нефункциональные требования:
- Чтение будет чаще записи, нужна большая пропускная способность на чтение.
- Отдаем приоритет скорости в поиске и консистентности (нельзя забронить одно место дважды) в бронировании.

## Выделенные сущности системы
- `users` — пользователи
- `hotels` — отели
- `room_types` — виды (категории) номеров
- `hotel_room_types` — виды номеров в конкретном отеле и их количество
- `room_daily_inventory` — цена и доступность номеров по дням
- `bookings` — бронирования
- `booking_items` — позиции внутри брони (сколько и каких номеров забронировано)

## Примерная схема зависимостей в БД

```mermaid
erDiagram
    users ||--o{ bookings : "создаёт"
    hotels ||--o{ hotel_room_types : "имеет"
    room_types ||--o{ hotel_room_types : "категория"
    hotel_room_types ||--o{ room_daily_inventory : "цена и остатки на дату"
    bookings ||--|{ booking_items : "включает"
    hotel_room_types ||--o{ booking_items : "бронируется"

    users {
        bigserial id PK
        varchar full_name
        varchar email UK
        varchar phone
        timestamptz created_at
    }

    hotels {
        bigserial id PK
        varchar name
        varchar city
        varchar address
        text description
        numeric rating
        timestamptz created_at
    }

    room_types {
        bigserial id PK
        varchar name UK
        smallint capacity
        text description
    }

    hotel_room_types {
        bigserial id PK
        bigint hotel_id FK
        bigint room_type_id FK
        int total_rooms
    }

    room_daily_inventory {
        bigint hotel_room_type_id PK,FK
        date stay_date PK
        numeric price
        int available_rooms
    }

    bookings {
        bigserial id PK
        bigint user_id FK
        date check_in_date
        date check_out_date
        varchar status
        numeric total_price
        timestamptz created_at
    }

    booking_items {
        bigserial id PK
        bigint booking_id FK
        bigint hotel_room_type_id FK
        int quantity
        numeric price_for_stay
    }
```

## Причины наличия избыточности и нарушения нормальных форм

### Избыточность
Атрибут `available_rooms` в таблице `room_daily_inventory` дублирует результат подсчёта свободных номеров (`total_rooms - SUM(quantity)` по `booking_items`), чтобы обеспечить быстрый поиск доступных отелей без лишних агрегаций и защиту от двойного бронирования.
Атрибут `total_price` в таблице `bookings` дублирует сумму по `booking_items`, чтобы быстрее получать список броней пользователя без лишнего `JOIN`.

### Нарушение нормальных форм
Все таблицы приведены к 3НФ, за исключением описанных выше денормализованных полей `available_rooms` и `total_price`, которые оставлены ради скорости чтения.

## Для запуска проекта нужно:

