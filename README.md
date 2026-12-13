# Система управления заказами — рефакторинг по SOLID

Учебный проект по рефакторингу системы заказов на Go. Исходная версия была
жёстко связана с SQLite и отправкой e-mail. После рефакторинга бизнес-логика
не зависит от конкретных хранилищ и каналов уведомлений: сервис работает через
интерфейсы, а реализации подключаются в `main`.

## Что умеет проект

- создавать заказ с валидацией входных данных;
- сохранять заказы в SQLite или в памяти;
- уведомлять клиента по e-mail или SMS;
- добавлять новые базы данных и каналы уведомлений без изменения `OrderService`.

## Структура

```text
.
├── cmd/
│   └── orders/
│       └── main.go                  # composition root: сборка зависимостей
├── internal/
│   ├── domain/
│   │   ├── order.go                 # Order, Customer, Status
│   │   └── message.go               # Message, OrderCreatedMessage
│   ├── ports/
│   │   └── ports.go                 # RepositoryWriter, RepositoryInitializer, Notifier
│   ├── repository/
│   │   ├── sqlite.go                # SQLiteRepo
│   │   ├── sqlite_test.go           # интеграционный тест SQLite
│   │   ├── memory.go                # MemoryRepo
│   │   └── memory_test.go
│   ├── notification/
│   │   ├── email.go                 # EmailSender
│   │   ├── sms.go                   # SMSSender
│   │   └── notification_test.go
│   └── service/
│       ├── order_service.go         # бизнес-логика
│       └── order_service_test.go    # тесты с моками
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

Каталог `internal` не даёт импортировать внутренние пакеты из других модулей и
помогает сохранять границы слоёв.

## Применение принципов SOLID

### SRP — Single Responsibility Principle

Ответственность разделена по пакетам и типам:

- `domain` описывает сущности и сообщение, не зная о БД и транспорте;
- `repository` отвечает только за сохранение данных;
- `notification` отвечает только за доставку сообщений;
- `OrderService` содержит только бизнес-логику создания заказа;
- `main` собирает приложение и выбирает конкретные реализации.

`OrderService` не печатает уведомления и не выполняет SQL-запросы.

### OCP — Open/Closed Principle

Система расширяется добавлением новых реализаций, а не изменением сервиса:

- `SQLiteRepo` и `MemoryRepo` реализуют один контракт хранения;
- `EmailSender` и `SMSSender` реализуют один контракт уведомления.

Чтобы добавить, например, PostgreSQL или Telegram, достаточно создать новую
структуру с нужными методами и подключить её в `main`. Код `OrderService` при
этом не меняется.

### LSP — Liskov Substitution Principle

`EmailSender` и `SMSSender` взаимозаменяемы: обе структуры реализуют
`Notifier.Send(ctx, domain.Message)`. Сервис работает с любой из них через
базовый интерфейс `Notifier`, не проверяя конкретный тип. Общий контракт
сообщения задаёт интерфейс `domain.Message`.

### ISP — Interface Segregation Principle

Интерфейсы небольшие и разделены по назначению:

- `RepositoryWriter` — только запись заказа;
- `RepositoryInitializer` — только подготовка хранилища и создание таблиц;
- `Notifier` — только отправка сообщения.

`OrderService` зависит только от `RepositoryWriter` и `Notifier` и не обязан
знать о методах инициализации схемы.

### DIP — Dependency Inversion Principle

Зависимости внедряются через конструктор:

```go
func NewOrderService(
	repository ports.RepositoryWriter,
	notifier ports.Notifier,
) *OrderService
```

Сервис зависит от абстракций из пакета `ports`, а не от `SQLiteRepo`,
`EmailSender` или `SMSSender`. Направление зависимостей: `main` → `service` →
`ports`/`domain`; конкретные реализации также подключаются в `main`.

## Ключевые контракты

```go
type RepositoryWriter interface {
	Save(ctx context.Context, order domain.Order) (int64, error)
}

type RepositoryInitializer interface {
	Init(ctx context.Context) error
}

type Notifier interface {
	Send(ctx context.Context, message domain.Message) error
}
```

## Запуск

Требуется Go 1.22+ и компилятор C (CGO) для `github.com/mattn/go-sqlite3`.
На macOS достаточно Xcode Command Line Tools, на Linux — `build-essential`.

```bash
go mod tidy
go run ./cmd/orders
```

Либо через Makefile:

```bash
make run
```

При первом запуске создаётся файл `orders.db` (он добавлен в `.gitignore`).
В `main` показаны три сценария с одним и тем же кодом `OrderService`:

1. `SQLiteRepo` + `EmailSender`;
2. `SQLiteRepo` + `SMSSender`;
3. `MemoryRepo` + `EmailSender`.

Пример вывода:

```text
=== SQLite + e-mail ===
[EMAIL] Кому: Иван <ivan@example.com>
Тема: Заказ #1 оформлен
Здравствуйте, Иван!
Ваш заказ #1 на сумму 10.50 руб. успешно создан.
Состав: apple, banana.
Статус: pending.
Итог: заказ #1 сохранён, клиент Иван уведомлён.

=== SQLite + SMS ===
[SMS] Кому: Мария (+7 900 765-43-21)
Здравствуйте, Мария!
Ваш заказ #2 на сумму 12.90 руб. успешно создан.
Состав: coffee, milk.
Статус: pending.
Итог: заказ #2 сохранён, клиент Мария уведомлён.

=== in-memory + e-mail ===
[EMAIL] Кому: Пётр <petr@example.com>
Тема: Заказ #1 оформлен
Здравствуйте, Пётр!
Ваш заказ #1 на сумму 5.40 руб. успешно создан.
Состав: tea.
Статус: pending.
Итог: заказ #1 сохранён, клиент Пётр уведомлён.
```

## Тесты и проверки

```bash
go test ./...
go vet ./...
go fmt ./...
```

Или одной командой:

```bash
make check
```

В `internal/service/order_service_test.go` используются моки `mockWriter` и
`mockNotifier`. Они реализуют интерфейсы `RepositoryWriter` и `Notifier`, но не
обращаются к реальной базе данных и не отправляют настоящие сообщения. Это
позволяет независимо проверить:

- успешное создание заказа и передачу сообщения;
- ошибку сохранения (уведомление не отправляется);
- ошибку уведомления;
- валидацию входных данных.

В `internal/notification/notification_test.go` проверяются оба отправителя:
формат вывода, обязательность e-mail/телефона. Вывод направляется в
`bytes.Buffer`, поэтому тесты не зависят от консоли.

В `internal/repository` есть тест `SQLiteRepo` на временной базе: он проверяет
создание схемы (в том числе повторный `Init`) и сохранение заказа, а также
тесты `MemoryRepo` на назначение идентификаторов и отмену контекста.

## Примечания по обработке ошибок

- Ошибки оборачиваются через `%w`, поэтому вызывающий код может использовать
  `errors.Is`/`errors.As`.
- Если заказ сохранён, но уведомление отправить не удалось, `CreateOrder`
  возвращает ошибку. В production-системе для надёжной доставки стоит добавить
  outbox и повторные попытки; для учебного проекта важно показать явную
  обработку сбоя зависимости.
- Валидация отделена от сохранения: при некорректных данных репозиторий и
  отправитель не вызываются.
