# Order Service + Payment Service (Clean Architecture)

Проект состоит из двух независимых микросервисов в одном репозитории:
- `order-service`
- `payment-service`

Общего кода нет: у каждого сервиса свои `domain`-структуры и интерфейсы.

## Идея доменов

### Order Service
Хранит заказы и их `payment_status`. При создании заказа вызывает Payment Service по HTTP.

### Payment Service
Хранит платежи и принимает решение по статусу:
- если `amount_cents > 100000` -> `Declined`
- иначе -> `Approved`

Деньги везде — `int64` в центах.

## Структура каждого сервиса

- [cmd/main.go](cci:7://file:///c:/Users/user/Assignment1/order-service/cmd/main.go:0:0-0:0)
  - composition root: читает env, подключает БД, собирает зависимости и стартует HTTP сервер
- `internal/domain`
  - сущности ([Order](cci:2://file:///c:/Users/user/Assignment1/order-service/internal/domain/order.go:4:0-10:1)/[Payment](cci:2://file:///c:/Users/user/Assignment1/payment-service/internal/domain/payment.go:4:0-10:1))
  - интерфейсы репозитория и usecase
  - общие доменные ошибки (например `ErrNotFound`)
- `internal/usecase`
  - бизнес-логика (что делаем и в каком порядке)
  - usecase работает через интерфейсы из `domain`
- `internal/repository`
  - конкретная реализация работы с PostgreSQL (sqlx)
  - в order-service тут же лежит HTTP-клиент для вызова payment-service
- `internal/transport/http`
  - Gin-хендлеры: парсят/валидируют вход, вызывают usecase, формируют HTTP-ответ

## Связь сервисов

`order-service` вызывает `payment-service` через `http.Client` с timeout 2 секунды.
Если вызов упал по таймауту, `order-service` возвращает `503`.

## База данных

У каждого сервиса своя PostgreSQL база и свои миграции:
- `order-service/migrations`
- `payment-service/migrations`