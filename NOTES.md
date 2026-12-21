# Заметки: rockets-go

## Идея

Переписать на Go тестовое задание [rockets](../rockets) (Kotlin, Spring Boot), чтобы изучить язык.
Предметная область уже знакома, поэтому всё внимание уходит на сам Go: как в нём принято писать HTTP, SQL,
транзакции, конкурентность и тесты.

Поведение остаётся тем же, что в оригинале (см. его README):
- сервис принимает сообщения о ракетах, которые приходят **не по порядку** и **at least once**;
- каждое сообщение сохраняется в журнал событий (`rocket_events`) и применяется к состоянию ракеты строго по
  `messageNumber`, а курсор (`last_applied_message_number`) показывает, до какого номера применено;
- параллельные запросы по одной ракете упорядочиваются блокировкой строки в PostgreSQL (`SELECT ... FOR UPDATE`);
- `202` отдаётся только после `COMMIT`, а при любой ошибке всё откатывается;
- REST API: `POST /messages`, `GET /rockets`, `GET /rockets/{channel}`, ошибки в формате RFC 9457 Problem Details.


## Команды

```
gofmt -l .               # файлы с неправильным форматированием (пусто — всё в порядке)
gofmt -d .               # diff: как файлы должны выглядеть
gofmt -w .               # исправить файлы на месте
go vet ./...             # ищет подозрительный код, который при этом компилируется

go run ./cmd/rockets     # скомпилировать во временную папку и сразу запустить; аргумент — путь к папке
                         # с пакетом, а не к файлу, поэтому запускать из корня проекта
go build -o rockets ./cmd/rockets   # исполняемый файл ./rockets, без внешних зависимостей
./rockets                # запуск
go version -m ./rockets  # какие версии зависимостей зашиты в бинарник
go build -ldflags="-s -w" -o rockets ./cmd/rockets   # без таблицы символов и отладочной информации

go test ./...            # все тесты во всех пакетах (основная команда)
go test -v ./internal/api                  # с именами подтестов
go test -v -run 'Post|Messages' ./internal/api   # только тесты, чьё имя подходит под регулярку

go get github.com/google/uuid   # добавить или обновить конкретную зависимость (go.mod + go.sum)
go mod tidy              # привести go.mod и go.sum в соответствие с тем, что реально импортирует код
go mod tidy -diff        # показать, что изменил бы tidy, не трогая файлы
go list -m all           # все модули сборки

make db-up               # docker compose up -d --wait postgres: только Postgres, ждёт healthy
make db-down             # docker compose down (данные в volume остаются)
make up                  # docker compose up -d --build --wait: пересобрать образ, Postgres + app в контейнерах
make down                # то же, что db-down: остановить всё
docker compose down -v   # стереть базу полностью
docker compose ps        # статус контейнеров (healthy?)
docker compose logs -f app   # логи приложения в контейнере
docker compose stop app  # SIGTERM приложению → graceful shutdown, Exited (0) за ~0.2 с
docker images | grep rockets # размер образов (Go 21.5 MB, Kotlin 575 MB)
make run                 # go run с DATABASE_URL из Makefile (можно переопределить переменной окружения)
GOFLAGS=-race make run   # сервер с детектором гонок (для нагрузки тестовой программой)
PORT=9095 make run       # другой порт (по умолчанию 8088)
go build -o rockets ./cmd/rockets && ./rockets   # бинарник; в другом терминале:
kill -TERM $(pgrep -x rockets)   # или -HUP / Ctrl+C (INT): "shutting down" → "stopped", exit 0
make -n <цель>           # показать команды цели, ничего не запуская

docker compose exec postgres psql -U rockets -c '\dt'      # таблицы в базе из compose
docker compose exec postgres psql -U rockets -c 'select version_id, is_applied from goose_db_version'
                         # применённые миграции (0 — служебная запись goose)
```

Проверка сервера (`:8088`, перед этим `make db-up` и `make run`):

```
go run ./cmd/rockets                     # без make: "DATABASE_URL is not set", exit status 1
make db-down && make run                 # "connect to database: ... connection refused", exit status 1

curl -i localhost:8088/health            # 200, application/json, {"status":"UP"}
curl -i localhost:8088/rockets           # 200, {"rockets":[]} из базы (пока POST /messages её не пишет)
curl -i 'localhost:8088/rockets?sort=name'                              # 400, problem+json
curl -i localhost:8088/rockets/193270a9-c9cf-404a-8f83-838e71d9ae67   # 404, problem+json
curl -i localhost:8088/rockets/nope                                    # 400, problem+json
curl -i -X POST localhost:8088/health    # 405 от ServeMux, Allow: GET, HEAD, text/plain
curl -i localhost:8088/foo               # 404 от ServeMux, text/plain
curl -i localhost:8088/messages          # 405 от ServeMux, text/plain

# 202, пустое тело, в логе сервера: received {...} со временем в UTC
curl -i -X POST localhost:8088/messages -d '{"metadata":{"channel":"193270a9-c9cf-404a-8f83-838e71d9ae67","messageNumber":1,"messageTime":"2022-02-02T19:39:05.86337+01:00","messageType":"RocketLaunched"},"message":{"type":"Falcon-9","launchSpeed":500,"mission":"ARTEMIS"}}'

# 400, application/problem+json
curl -i -X POST localhost:8088/messages -d '{"metadata":{"channel":"nope"}}'
curl -i -X POST localhost:8088/messages -d '{oops'
```

## Соответствие Kotlin / Spring → Go

| Kotlin / Spring | Go |
|---|---|
| Spring Boot, DI-контейнер | Нет. Зависимости собираются вручную в `main.go` через конструкторы `NewXxx(...)` |
| `@RestController` | `net/http` из стандартной библиотеки (маршруты вида `GET /rockets/{channel}`, Go 1.22+); структура `api.Handler` с зависимостями в полях |
| Интерфейс `MessageService` рядом с реализацией | Маленький интерфейс у **потребителя** (`api.MessageReceiver`); реализация не пишет `implements` |
| `sealed interface RocketEvent` | Интерфейс + структуры, разбор через `switch e := ev.(type)` |
| `data class` + `copy()` | Структура, передаваемая по значению |
| Исключения, `@ControllerAdvice` | Ошибки как значения, `errors.Is/As`, одна функция «ошибка → Problem Details» (`writeProblem`) |
| `InvalidMessageException` | Ошибка-маркер `var ErrInvalidMessage = errors.New(...)`, заворачивается через `%w` |
| `Long?`, `Instant?` | `*int64`, `*time.Time` или `pgtype.*` |
| `@JsonProperty("x")` | Тег поля `` `json:"x"` `` |
| `JdbcClient`, `@Transactional` | `pgx/v5` + `pgxpool`, транзакция явно: `Begin` / `Commit` / `Rollback`; репозиторий поверх транзакции — `store.New(tx)` через интерфейс `DBTX` |
| `Propagation.MANDATORY` | Нет. `FOR UPDATE` вне транзакции молча не блокирует — ловят соглашения, ревью, тест на конкурентность |
| Flyway | `goose` как библиотека, миграции зашиты в бинарник через `//go:embed`, применяются при старте |
| HikariCP (`DataSource`) | `pgxpool.Pool`: один на приложение, создаётся в `main`, передаётся в конструкторы |
| JDBC | `database/sql` (общий API) — у нас только мост для `goose`; основной код — родной API `pgx` |
| JUnit + Testcontainers | `testing`, table-driven тесты, `testcontainers-go` |
| MockMvc + `@TestConfiguration` с фейком | `httptest.NewRecorder` + `Routes().ServeHTTP(...)`, фейк — структура с нужным методом |
| Micrometer / Actuator | `prometheus/client_golang`, `/health` вручную |

Структура пакетов (предварительно):

```
cmd/rockets/main.go     сборка зависимостей и запуск
internal/domain         Rocket, Event, ApplyMessage — чистый Go, без БД и HTTP
internal/codec          разбор и валидация сообщений (messageType + message → domain.Event)
internal/api            HTTP-обработчики, конверт запроса, Problem Details
internal/service        транзакции, алгоритм курсора и буфера
internal/store          SQL (pgx)
internal/store/migrations   SQL-миграции (`//go:embed` видит только папку пакета и ниже, поэтому не в корне)
internal/pgtest         запуск Postgres (testcontainers) + миграции для тестов; импортируют только тесты
docker-compose.yml      postgres + app для ручного запуска (тесты поднимают свой контейнер через testcontainers)
Dockerfile              multi-stage: golang:1.27-alpine → distroless/static-debian12:nonroot
.dockerignore           что не отправлять в контекст сборки (.git, task, .idea, *.md, бинарник)
```

Схема пакетов, типов и вызовов (на момент 4.1c): https://miro.com/app/board/uXjVEChhAEw=/

## План

Маленькие шаги. Каждый шаг с тестами, `go test ./...` зелёный, изменения разобраны перед следующим шагом.

- [x] 1. **Каркас** — `go mod init`, структура, `main.go` с `/health`. *Модули, пакеты, `go run/build/test`, экспорт через заглавную букву.*
- [x] 2. **Домен** — `Rocket`, `RocketEvent`, `ApplyMessage` + table-driven тесты. *Структуры, методы, интерфейсы, type switch, ошибки.*
- [x] 3. **Codec** — разбор `messageType` + `message`, валидация. *`encoding/json`, `json.RawMessage`, теги, поля-указатели, ошибка-маркер и `%w`.*
- [x] 4. **HTTP без БД** — `POST /messages`, `GET /rockets`, Problem Details; зависимости — заглушки в `main.go` и фейки в тестах. *`http.Handler`, `httptest`, внешняя зависимость.*
  - [x] 4.1a `writeProblem` + тип `problem` (RFC 9457).
  - [x] 4.1b конверт запроса, `parseMessageRequest`, `github.com/google/uuid`.
  - [x] 4.1c `Handler`, `MessageReceiver`, `POST /messages`, временный `logReceiver` в `main.go`.
  - [x] 4.2 `GET /rockets`; в тестах фейк, в `main.go` заглушка с пустым списком.
    - [x] 4.2a `domain.RocketQuery`, `parseRocketQuery` (дженерик `parseEnum[T ~string]`, `strconv`).
    - [x] 4.2b `rocketResponse` + преобразование, `writeJSON`; `writeProblem` через неё.
    - [x] 4.2c `RocketLister`, второе поле `Handler`, маршрут `GET /rockets`, фейк в тестах, заглушка в `main.go`.
  - [x] 4.3 `GET /rockets/{channel}`: `r.PathValue`, `parseChannel`, `domain.ErrRocketNotFound` + `errors.Is`,
    404 в формате Problem Details; `RocketLister` → `RocketReader`.
  - [ ] ~~4.4 404/405 от `ServeMux` → Problem Details~~ — отложено до middleware на шаге 8 (см. «Отложено»).
- [x] 5. **PostgreSQL** — миграция, репозитории, тесты на testcontainers. *`context.Context`, пул, сканирование строк.*
  - [x] 5.1 Postgres в `docker-compose.yml`, `pgxpool` в `main.go`, адрес БД из `DATABASE_URL`, `Ping` при старте.
  - [x] 5.2 Миграция: `goose` + `//go:embed`, схема как в Kotlin (`V1__init.sql`), применяется при старте.
  - [x] 5.3 `context.Context` первым параметром в `Receive`, `ListRockets`, `FindRocket`; обработчики передают
    `r.Context()`.
  - [x] 5.4 `store`: `FindRocket`, `ListRockets` (динамический `WHERE`, сортировка из белого списка, nullable-колонки,
    UTC) + интеграционные тесты на testcontainers; `noRockets` уходит из `main.go`.
    - [x] 5.4a `store.Store`, `New(pool)`, `FindRocket`, `scanRocket` (`pgtype` для NULL, `.UTC()`).
    - [x] 5.4b `TestMain` + testcontainers (один контейнер на пакет, `TRUNCATE` перед тестом), тесты `FindRocket`.
    - [x] 5.4c `ListRockets`: динамический `WHERE`, позиционные параметры, сортировка из белого списка + тесты.
    - [x] 5.4d `main.go`: `store.New(pool)` вместо `noRockets`, проверка `curl`.
  - [x] 5.5 `store` для шага 6: `LockOrCreate`, `Update`, журнал событий (`InsertEventIfAbsent`, `EventsAfter`),
    событие → JSON в `codec`; работа внутри транзакции через общий интерфейс `pool`/`pgx.Tx`.
    - [x] 5.5a `codec.Encode`: событие → `messageType` + `json.RawMessage`, тест на круг `Parse(Encode(e)) == e`.
    - [x] 5.5b `store.DBTX` (`Query`, `QueryRow`), `Store{db DBTX}`, `New(db DBTX)`; чистый рефакторинг.
    - [x] 5.5c `LockOrCreate` (`ON CONFLICT DO NOTHING` + `FOR UPDATE`), `Update` (нулевые значения → `NULL`),
      `Exec` в `DBTX`, helper `begin(t)` в тестах.
    - [x] 5.5d `events.go`: `InsertEventIfAbsent`, `EventsAfter` (`pgx.CollectRows`, `codec.Parse` при чтении).
- [x] 6. **Сервис** — транзакция, `FOR UPDATE`, курсор и буфер.
  - [x] 6.1 `internal/pgtest.Start(ctx) (pool, stop, err)` — запуск Postgres для тестов нескольких пакетов.
  - [x] 6.2 `service.Service`, `Receive` (транзакция) + `receive` (алгоритм), тесты с эталоном.
  - [x] 6.3 `main.go`: `api.NewHandler(service.New(pool), store.New(pool))`, `logReceiver` удалён, проверка `curl`.
- [x] 7. **Конкурентность** — тест с горутинами, `sync.WaitGroup`, `go test -race`.
  - [x] 7.1 `concurrency_test.go`: генератор полёта, дубли + перемешивание с зерном, пул из 8 воркеров на канале,
    сравнение с эталоном и журналом; одна ракета (200 сообщений) и две ракеты (по 100).
  - [x] 7.2 `-race -count=5` — зелёный, гонок нет; без `FOR UPDATE` — красный во всех прогонах.
- [ ] 8. **Docker, compose, метрики** — сравнить нагрузку с версией на Kotlin.
  - [x] 8.1 `http.Server` с таймаутами вместо `http.ListenAndServe`, graceful shutdown по SIGINT/SIGTERM/SIGHUP,
    порт из `PORT` (по умолчанию 8088).
  - [x] 8.2 `Dockerfile` (multi-stage, distroless), `.dockerignore`, сервис `app` в compose
    (`pool_max_conns=10` в `DATABASE_URL`), `make up`/`make down`, `db-up` поднимает только Postgres.
  - [ ] 8.3 middleware: логирование запросов (`log/slog`: метод, путь, статус, длительность), recover от паники;
    404/405 от `ServeMux` → Problem Details (отложенное 4.4, план в «Отложено»).
  - [ ] 8.4 метрики Prometheus (`/metrics`): гистограмма HTTP-запросов, `pool.Stat()` (занятые/свободные
    соединения, `EmptyAcquireCount`); профиль `monitoring` в compose с Prometheus + Grafana, как `monitoring/`
    в Kotlin.
  - [ ] 8.5 нагрузка тестовой программой из `task/` (по умолчанию и с 25 воркерами) против сервера с
    `GOFLAGS=-race`; SQL-проверка «нет зависших сообщений» (курсор < максимального номера в журнале);
    сравнение с разделом «Load test» в README Kotlin.
  - [ ] 8.6 `golangci-lint` (`.golangci.yml`: `errcheck`, `gosec`, `exhaustive` — полнота `switch` по «enum»
    `Status`/`SortField`, `gochecksumtype` — полнота type switch по `domain.Event` с `//sumtype:decl`, `gci` —
    группы импортов, `revive`); `make lint`, `make test-race`; GitHub Actions: `gofmt` без изменения файлов,
    vet, lint, тесты.
- [ ] 9. **Инструменты Go** — после основного функционала, на коде проекта. *Стандартный тулчейн: тесты,
  покрытие, профилирование, сборка, зависимости.*
  - [ ] 9.1 Бенчмарки: `BenchmarkXxx(b *testing.B)`, `go test -bench . -benchmem` — `codec.Parse`,
    `domain.ApplyMessage`, `parseMessageRequest`, `ListRockets` на testcontainers.
  - [ ] 9.2 `benchstat`: сравнение «до/после» со статистикой (`-count`), а не на глаз.
  - [ ] 9.3 Фаззинг: `FuzzXxx(f *testing.F)`, `go test -fuzz` — `codec.Parse`, `parseMessageRequest`,
    `parseRocketQuery`; найденные входы в `testdata/fuzz`.
  - [ ] 9.4 Покрытие: `go test -cover`, `-coverprofile` + `go tool cover -html`, покрытие работающего бинарника
    (`go build -cover` + `GOCOVERDIR`, прогон `curl`).
  - [ ] 9.5 Профилирование: `-cpuprofile`/`-memprofile` + `go tool pprof` (top, list, flame graph),
    `net/http/pprof` под нагрузкой, профили `block`/`mutex`, `go tool trace` (горутины в ожидании `FOR UPDATE`).
  - [ ] 9.6 Сборка: кросс-компиляция (`GOOS`/`GOARCH`), `-ldflags -X` (версия/коммит в бинарник), `-trimpath`,
    статическая сборка, `go:build`-теги.
  - [ ] 9.7 Зависимости и анализ: `go mod why`, `go mod graph`, `go list -m -u all`, `go get -u` (MVS на практике),
    `govulncheck`, анализаторы `go vet`, `go doc`, `go generate`.

  Задел раньше: `go test -race` — шаг 7; `net/http/pprof` и кросс-компиляция для Docker — шаг 8 (отмечать там,
  что это часть шага 9).

## Формат работы

**Код пишу я, ассистент объясняет и ревьюит.**

- Шаги делятся на маленькие подшаги (2.1, 2.2, …). Перед каждым ассистент объясняет **что** делаем и **зачем**,
  потом — как.
- По моей просьбе ассистент расписывает точные пути файлов и их полное содержимое с построчным объяснением
  новых конструкций; файлы набираю я сам, потом задаю вопросы. Тесты по моей просьбе пишет ассистент.
- Конструкцию языка вводим только на том шаге, где она реально используется — никаких заготовок «на будущее».
- Команды (`gofmt`, `go vet`, `go test`, `go run`, `curl`) сначала запускаю я; ассистент прогоняет их сам
  только после меня, для проверки.
- Коммичу я сам, после того как всё зелёное.
- Код пока пишем **без комментариев** (doc-комментарии из `api`, `domain/query.go`, `main.go` убраны в `f3beb9a`);
  объяснения — в разговоре, а не в коде.
- NOTES.md ассистент обновляет только по моей просьбе.

Модуль: `github.com/MaratMingazov/rockets-go`.

## Принятые решения

Общее:
- `cmd/rockets/main.go` — только сборка и запуск; весь остальной код в `internal/`.
- Файлы внутри пакета группируем по задаче (`messages.go` — всё про `POST /messages`), а не по типу.
  Методы одного типа могут лежать в разных файлах — компилятору всё равно, это один пакет.
- Тесты: по умолчанию внешний пакет (`domain_test`, `codec_test`, `api_test`), table-driven с `t.Run`.
  Внутренний тест (`package api`) — только для неэкспортированных функций (`writeProblem`, `parseMessageRequest`).
- Ошибки от `encoding/json` в тестах проверяем только по нашему префиксу: их текст может меняться между
  версиями Go.

Домен:
- `domain.Rocket` — структура-данные, передаётся **по значению**; `ApplyMessage` имеет получатель-значение и
  возвращает новое состояние, исходное не меняется (аналог `data class` + `copy()`).
- Поля `Rocket` экспортированы; вместо nullable — нулевые значения, смысл понятен по `Status`
  (`LaunchedAt.IsZero()` — ещё не запущена).
- Новую ракету создаём через `NewPendingRocket(channel)`: нулевое значение `Status` — `""`, и `Rocket{}`
  без статуса `ApplyMessage` отвергнет. Конструктор — рекомендуемый путь, а не запрет: с экспортированными
  полями компилятор не мешает собрать ракету литералом (так делают тесты и будет делать `store`).
  Найти литералы: поиск по регулярке `Rocket\{` или Find Usages (Alt+F7) по типу.
- `Status` — `type Status string` + константы (значения совпадают с API и колонкой в БД). Строки снаружи
  превращаются в `Status` только через проверку на границе (будущий `ParseStatus`).
- `Channel` — `string` в канонической форме UUID (нижний регистр); проверка и приведение — в `api`.
- События: интерфейс `domain.Event` с неэкспортированным методом `isEvent()` — закрытое множество из пяти
  структур (аналог `sealed interface`).
- Нарушение порядка, чужой канал, неизвестный статус/событие — `ApplyMessage` возвращает `error`
  (в Kotlin было `require` → исключение). `default` в `switch` обязателен: Go не проверяет полноту.
- В `TestApplyMessage` поле `want` — функция «что меняется относительно исходной ракеты».

Codec:
- `codec.Parse(messageType, payload json.RawMessage) (domain.Event, error)`; `switch` по типу выбирает
  «проводную» структуру (`launchedWire` и т. д.), интерфейс `wire` с методом `toEvent()` превращает её
  в событие. В интерфейсе лежит указатель (`&launchedWire{}`): `Unmarshal` должен писать в структуру,
  а метод объявлен у указателя.
- Поля проводных структур — указатели (`*string`, `*int64`): `nil` = поле отсутствует или `null`.
  Указатели нужны только там, где ноль — допустимое значение.
- Все ошибки заворачивают `codec.ErrInvalidMessage` через `%w`. Ошибку `encoding/json` прикладываем через `%v`
  (наружу важен только факт невалидности).
- `null`-payload ловим явно до разбора. Для не-объектов (`5`, `[]`) текст ошибки от `encoding/json`,
  а не `must be a JSON object` как в Kotlin.
- Пустая строка или строка из пробелов — ошибка (`isBlank` в Kotlin → `strings.TrimSpace`).
- Неизвестные поля игнорируются. Ключи JSON сравниваются **без учёта регистра** (`{"LAUNCHSPEED":1}`
  подойдёт) — расхождение с Jackson, принимаем.

API:
- `api.Handler` — структура с зависимостями в неэкспортированных полях, создаётся только через `NewHandler`.
  Методы с получателем-указателем. Маршруты — метод `Routes()`; обработчик с зависимостью —
  метод (`h.postMessage` как значение-метод), без зависимостей — обычная функция (`health`).
- `api.MessageReceiver` — интерфейс у потребителя, назван по действию (`-er`), а не по слою (`Service`).
- Все методы зависимостей `Handler` (`Receive`, `ListRockets`, `FindRocket`) первым параметром берут
  `ctx context.Context`, обработчики передают `r.Context()` (5.3). В интерфейсах имена параметров оставляем —
  это документация.
- Интерфейс зависимости лежит в файле своего обработчика (`MessageReceiver` — `messages.go`,
  `RocketReader` — `rockets.go`). В `handler.go` только сборка: `Handler`, `NewHandler`, `Routes`, `health` —
  по `Routes` видны все маршруты. `health` вынесем в свой файл, когда у него появится зависимость (проверка БД).
- Зависимости `Handler` — параметры `NewHandler`; когда их станет много — структура `Deps`/`Config`.
- Конверт `{metadata, message}` разбирается в `parseMessageRequest(io.Reader)`; поля конверта без указателей —
  нулевые значения невалидны сами по себе (`messageNumber` 0, пустой `channel`, нулевое время).
- `channel` в запросе и в пути — `string` + `parseChannel` (`channel.go`, общий для `messages.go` и
  `rockets.go`): `uuid.Parse` ради понятной ошибки, наружу — каноническая форма `id.String()`.
- Время приводим к UTC на границе (`.UTC()`), иначе `==` у `time.Time` различает пояса.
- Статус ошибки определяется этапом: всё до `Receive` — `400` с текстом ошибки в `detail`; ошибка `Receive` —
  `500`, в `detail` только `"Internal error"`, подробности в лог.
- `writeProblem` пишет ответ сам (в Go обработчик ничего не возвращает); ответ пишется ровно один раз,
  после записи — сразу `return`.
- Тело запроса ограничено `http.MaxBytesReader` (1 МиБ); превышение даёт `400`, а не `413`.
- `Content-Type` запроса не проверяем (Spring отвечал `415`).
- Хвост после JSON-тела (`{...} мусор`) `json.Decoder` молча игнорирует.
- `GET /rockets`: `domain.RocketQuery` лежит в домене (нужен и `api`, и `store`); `SortField`/`SortOrder` —
  строковые типы с константами, значения совпадают с API. `MinSpeed`/`MaxSpeed` — `*int64` (0 — допустимая
  граница), `Status ""` — без фильтра. Значения по умолчанию (`launchedAt`, `desc`) подставляет парсер:
  полей со значением по умолчанию в Go нет.
- `parseRocketQuery(url.Values)` — все ошибки `400`. Пустой параметр (`?sort=`) = отсутствующий (Spring дал бы
  `400`); у повторённого параметра берётся первое значение (`Get`). Сравнение регистрозависимое.
  Текст ошибок в нашем стиле (`"sort" must be one of ..., was "name"`), не как в Kotlin.
- Допустимые значения — слайсы, а не map: порядок обхода map случаен, а текст ошибки должен быть стабильным.
- Сравнение структур с полями-указателями в тестах — `reflect.DeepEqual` (`!=` сравнивает адреса);
  указатель на литерал — `new(int64(0))` (Go 1.26+).
- Ответ `GET /rockets` — обёртка `rocketsResponse{Rockets []rocketResponse}` (`{"rockets": [...]}`, место
  для пагинации); отдельные структуры в `api`, тегов на `domain.Rocket` нет; курсор наружу не отдаём.
  `explosionReason` — `*string` без `omitempty`: у невзорвавшейся ракеты `null`, как у Jackson.
  Пустой список — `make(..., 0, n)`, чтобы было `[]`, а не `null` (закреплено тестом, в т. ч. для `nil`).
- Время в ответе — RFC 3339 без хвостовых нулей (`...05.86337Z`), Jackson писал `...05.863370Z`; принимаем.
  `Z` будет, только если время в UTC — проверить у времени из БД на шаге 5.
- Формат ответа проверяем тестом на точную строку JSON, а не сравнением структур.
- `respond.go`: `writeJSON` (`application/json`) и `writeProblem` (`application/problem+json`) — обёртки над
  `writeBody(w, status, contentType, v)`. Пока кодирует `json.Encoder` прямо в `w`: статус фиксируется в
  `WriteHeader`, поэтому ошибку кодирования только логируем.
- Файлы — по ресурсу, а не по виду сущности: в `rockets.go` всё про `/rockets` (разбор параметров, ответ,
  обработчики). Резать, когда файл разрастётся или helper станет общим. В Go перенос внутри пакета ничего
  не стоит (импорты не меняются), поэтому файлы «на будущее» не заводим.
- In-memory хранилища нет (в Kotlin его тоже не было): было бы кодом на выброс, а фильтры и сортировку
  пришлось бы писать дважды. До шага 5 в `main.go` заглушки `logReceiver` и `noRockets` (пустой список,
  поиск ничего не находит), в тестах — фейки; `sync.Mutex` и гонки — на шаге 7.
- `RocketReader` — один интерфейс на чтение (как `RocketQueryService` в Kotlin): `ListRockets(q)` и
  `FindRocket(channel)`; реализация одна (`store`), отдельный `RocketFinder` дал бы лишний параметр.
  Сортировку и исключение PENDING делает реализация, `FindRocket` для неизвестной и PENDING-ракеты возвращает
  ошибку с `domain.ErrRocketNotFound` — это контракт для `store` (в коде комментариев нет), в `api` двойной
  проверки нет. Прочие ошибки → `500`, как у `Receive`.
- «Не найдено» — ошибка-маркер `domain.ErrRocketNotFound` (в `domain`, а не в `api`: её будет возвращать
  `store`, а он не импортирует `api`), как `pgx.ErrNoRows`. Реализация может завернуть её через `%w`, поэтому
  проверка — `errors.Is`, не `==`; в обработчике она стоит до общего `err != nil`. Неизвестная и PENDING-ракета
  одинаково дают `404` `Rocket <uuid> not found` (как в Kotlin); `404` не логируем. Альтернатива
  `(Rocket, bool, error)` тоже нормальна, выбрали sentinel ради идиомы.
- `GET /rockets/{channel}`: `r.PathValue("channel")`; `{channel}` — ровно один непустой сегмент
  (`/rockets/a/b` — `404` от `ServeMux`). Не-UUID → `400`. Ответ — одна ракета без обёртки.
- Тесты обработчиков: фейки `recordingReceiver` / `recordingReader` запоминают вызовы (`FindRocket` ищет
  в том же списке `rockets`, иначе `ErrRocketNotFound`); helper'ы `serve` (для `/messages`), `getRockets`
  (для `/rockets/...`) и общий `serveHandler`. Неиспользуемую зависимость
  подставляем пустым фейком, а не `nil` (иначе паника вместо понятного падения). Тесты обработчика проверяют
  связку (статус, `Content-Type`, что данные дошли), точный JSON — в тестах преобразования.

PostgreSQL (шаг 5):
- Две разные базы: Postgres из `docker-compose.yml` — для ручного запуска (`make db-up`, `make run`, `curl`);
  тесты поднимают **свой** контейнер через `testcontainers-go` (как в Kotlin) и адрес берут у него, а не из
  `DATABASE_URL`. `go test ./...` не трогает базу из compose и не требует её; нужен только запущенный Docker.
- Интеграционные тесты отделяем через `testing.Short()`: по умолчанию запускаются, `go test -short ./...` их
  пропускает (`if testing.Short() { t.Skip(...) }`). Build-тег не берём: файлы с ним не видят `go vet` и GoLand.
- Миграции — `goose` как библиотека: SQL-файлы в `internal/store/migrations/`, зашиты через `//go:embed`,
  применяются при старте приложения и в тестах. Одна миграция — один файл с `-- +goose Up` (обязателен).
  `-- +goose Down` пока не пишем: применяем только вперёд, как Flyway; локально проще `docker compose down -v`.
  `Down` никогда не вызывается сам — только `goose down` / `goose.Down(...)` явно. Упавший `Up` откатывает
  транзакция Postgres (DDL транзакционный), а не `Down`.
- `goose` написан против `database/sql` (`*sql.DB`), а у нас `pgxpool`: мост — `stdlib.OpenDBFromPool(pool)`
  из `pgx/v5/stdlib` (тот же пул, второй адрес не нужен). Весь остальной код — родной API `pgx`.
- `docker-compose.yml`: блок из Kotlin, но `POSTGRES_HOST_AUTH_METHOD: trust` вместо пароля — в репозитории нет
  паролей, строку `postgres://rockets@localhost:5432/rockets` можно держать в `Makefile`. Порт открыт только на
  `127.0.0.1` (с `trust` обязательно). Если запущен Postgres из Kotlin-проекта — порт 5432 занят.
- `Makefile`: `export DATABASE_URL ?= ...` (`?=` — если ещё не задана, `export` — передать в `go run`),
  цели `db-up` (`--wait` ждёт healthcheck) и `db-down`. Команды целей — только с **таба**, не пробелов
  (иначе `missing separator`).
- `main.go`: `main` только вызывает `run() error` и делает `log.Fatal`. Причина: `log.Fatal` → `os.Exit`, а он
  не выполняет `defer`; в `run` обычный `return`, и `defer pool.Close()` срабатывает. `Ctrl+C` пока тоже
  убивает без `defer` — graceful shutdown на шаге 8.
- `DATABASE_URL` из `os.Getenv`, значения по умолчанию в коде нет — без переменной приложение не стартует.
- `pgxpool.New` не подключается (соединения ленивые), поэтому сразу `pool.Ping` с
  `context.WithTimeout(ctx, 5*time.Second)` + `defer cancel()` — падаем при старте, если базы нет.
- Пул один на приложение: владелец `main` (создаёт и закрывает), дальше передаётся указателем в конструкторы
  (`store.New(pool)`, на шаге 6 — `service.New(pool, st)`). `store` пул не закрывает. Безопасен для горутин.
- Ошибки «наверх» заворачиваем через `%w` (`create database pool: %w`); `%v` — только когда сознательно прячем
  внутреннюю ошибку.
- `go get <модуль>` до того, как код импортирует пакет, пишет модуль как `// indirect` и тянет зависимости
  только корневого пакета (`pgxpool` требует ещё `puddle`) → `missing go.sum entry`. Лечится `go mod tidy`;
  запускать после каждого нового/убранного внешнего импорта.
- Новый внешний пакет — порядок: `go get` → импорт в коде → `go mod tidy`. Если сначала написать импорт,
  GoLand (Optimize imports) может убрать его как нерешённый, а `tidy` без импорта вычистит модуль из `go.mod`
  (так было с `goose`). Истина для `tidy` — импорты, а не `go.mod`. Альтернатива — Alt+Enter на импорте → `go get`.
- Импорты — три группы: стандартная библиотека, внешние модули, свои пакеты. `gofmt` сортирует только внутри
  группы и чужой пакет в группе не заметит; GoLand: Code Style → Go → Imports → группировать *Current project
  packages*.
- `main` импортирует почти все наши пакеты — это нормально: composition root, ручная сборка вместо
  DI-контейнера. Важно, чтобы стрелки импортов шли вниз (`api` не знает про `store`, `domain` ни от кого не
  зависит); циклы Go запрещает сам.

Миграции (5.2):
- `internal/store/migrations/00001_init.sql`: `-- +goose Up` + схема из Kotlin `V1__init.sql` один в один.
  Версия — числовой префикс имени до `_`. Весь файл — одна транзакция. Запросы goose делит по `;` в конце
  строки (тела функций с `$$` — в `StatementBegin`/`StatementEnd`).
- `store.Migrate(ctx, pool)` (`migrate.go`): `//go:embed migrations/*.sql` → `embed.FS`; `fs.Sub(..., "migrations")`,
  потому что в `embed.FS` путь хранится целиком, а goose ищет файлы в корне; `stdlib.OpenDBFromPool(pool)` +
  `defer db.Close()` (закрывает только обёртку, не пул; `Provider.Close` закрыл бы тот же `db`, не вызываем).
- Provider API (`goose.NewProvider(goose.DialectPostgres, db, fsys)` + `provider.Up(ctx)`), а не глобальные
  `goose.SetDialect`/`goose.Up`: без глобального состояния. Результаты `Up` пока отбрасываем; опции
  (`WithVerbose`, блокировка для нескольких экземпляров) — не нужны.
- В `main`: после `Ping`, до сборки `Handler` (сервер не принимает запросы без схемы). Передаём корневой `ctx`,
  а не `pingCtx`: DDL не обрываем по таймауту.
- Отличия от Flyway: вызов явный (нет автоконфигурации); контрольных сумм нет — правка применённого файла
  молча игнорируется, поэтому применённые миграции не редактируем; пропущенная старая версия — ошибка
  (как без `outOfOrder`); блокировка от параллельного запуска — только опцией (вернуться на шаге 8).
- `embed.FS` — read-only `fs.FS`, данные внутри бинарника (как ресурсы в jar); пути только внутри папки пакета;
  изменил `.sql` — пересобрать (`go run` делает сам).
- `DATABASE_URL` для `make run` подставляет `Makefile`; пользователь и база — в самом URL
  (`postgres://rockets@localhost:5432/rockets`), пароля нет из-за `trust`. Без `make` — задать переменную
  в команде/сессии или в Run Configuration GoLand.

Store на чтение (5.4):
- `store.Store` — структура с неэкспортированным полем (до 5.5b `pool`, теперь `db DBTX`), создаётся `store.New(pool)` (не `NewStore`: имя пакета
  уже говорит). Singleton языком не гарантируется и не нужен: `Store` без состояния, единственным должен быть
  пул, и его создаёт только `main`. Глобальный singleton (`sync.Once`) — антипаттерн: скрытая зависимость,
  нет изоляции в тестах.
- Сигнатуры методов диктует `api.RocketReader` (`channel string`, а не `uuid.UUID`, — решение домена).
- `rocketColumns` — явный список колонок вместо `SELECT *`: `Scan` раскладывает **по позиции**, порядок
  фиксирован в коде; константа общая для `FindRocket` и `ListRockets`.
- Параметры — позиционные `$1, $2` (именованных у pgx нет), значения уходят отдельно от SQL. `string` → `UUID`
  и `domain.Status` → `TEXT` pgx кодирует сам (через базовый тип `string`).
- `FindRocket`: PENDING отсекается в SQL (`status <> $2`), поэтому «нет ракеты» и «PENDING» — одинаково
  `pgx.ErrNoRows` → `fmt.Errorf("...: %w", domain.ErrRocketNotFound)`. `QueryRow` откладывает все ошибки до `Scan`.
- `scanRocket(row pgx.Row)`: `pgx.Row` — интерфейс с `Scan`, подходит и для `QueryRow`, и для `pgx.Rows`.
  NULL-колонки — в `pgtype.Text`/`Int8`/`Timestamptz` (NULL → нулевое значение поля, `Valid` не нужен);
  NOT NULL — прямо в поля (`&r.Channel`). `var r domain.Rocket` — нулевое значение как ёмкость для `Scan`
  (`r domain.Rocket{}` в `var`-блоке — синтаксическая ошибка: после имени тип, а не значение).
- Время из БД pgx отдаёт в `time.Local` — `.UTC()` на границе; закреплено тестом (`==` у `time.Time` сравнивает
  и пояс). Пункт «`Z` у времени из БД» закрыт.
- `ListRockets` (5.4c), как `findAllVisible` в Kotlin: условия — срез строк, значения — `args []any`; замыкание
  `where(cond, value)` добавляет значение и берёт номер `$n` из `len(args)` **после** `append` (номера не
  считаем руками). В SQL склеиваются только наши литералы; `ORDER BY` не параметризуется, поэтому колонка и
  направление — из белого списка (`sortColumn`, `sortDirection`, `default` → ошибка, пустое значение тоже:
  значения по умолчанию ставит только `api`). Тай-брейкер `, channel` всегда `ASC`.
- Много строк: `Query` → `defer rows.Close()` (иначе соединение не вернётся в пул) → `for rows.Next()` →
  `scanRocket(rows)` → после цикла **обязательно** `rows.Err()` (`Next` = `false` и при конце, и при ошибке).
  Альтернатива — `pgx.CollectRows`. Нет строк — `nil`-срез (`api` отдаёт `[]`).
- Тесты `ListRockets`: один набор данных на функцию (A и D с равной скоростью — тай-брейкер; PENDING в базе, но
  ни в одном ответе), подтесты только читают; сравниваем порядок каналов (`slices.Equal`), поля уже проверил
  `TestFindRocket`. `MaxSpeed: new(int64(0))` — фильтр, а не «нет фильтра». Белый список проверен, в т. ч.
  `"speed; DROP TABLE rockets"`.

Тесты на testcontainers (5.4b):
- `store_test.go`: `TestMain(m *testing.M)` — один контейнер `postgres:17-alpine` на пакет
  (`postgres.Run(..., postgres.BasicWaitStrategies())`, реквизиты по умолчанию — пароля в коде нет), адрес из
  `ConnectionString(ctx, "sslmode=disable")`, `store.Migrate`, пакетная `testPool`. Порт случайный — не
  конфликтует с compose. Ryuk убирает контейнеры, если процесс умер.
- В `TestMain`: `flag.Parse()` до `testing.Short()`; при `-short` контейнер не поднимаем, но `m.Run()` вызываем
  (тесты пропустят себя через `t.Skip`). Код `m.Run()` в `os.Exit` не передаём (Go 1.15+ делает сам) — работает
  `defer stop()`.
- `newStore(t)`: `t.Skip` при `-short`, `TRUNCATE rocket_events, rockets`, `store.New(testPool)`. `exec(t, sql,
  args...)` — вставка тестовых данных прямым SQL (`args ...any`). Тесты пакета идут последовательно.
- `go test` кеширует результат по коду/флагам/env, состояние Docker в ключ не входит → для честного прогона
  `go test -count=1 ./internal/store`.
- testcontainers — в общем `go.mod` (отдельного `testImplementation` нет), но в бинарник не попадает.
- Имя файла с `TestMain` — любое (`main_test.go` — частое соглашение); неиспользуемая функция пакета — не ошибка
  компиляции (только переменные и импорты).

Codec в обратную сторону (5.5a):
- `codec.Encode(e) (string, json.RawMessage, error)` — в `codec`, а не в `store`: формат описан в одном месте.
  Переиспользует проводные структуры (`&launchedWire{Type: &e.Type, ...}`) — теги не дублируются. `w any`, а не
  `wire`: метод `toEvent()` здесь не нужен. Не валидирует (события уже прошли `Parse`).
- `default` достижим только для `nil`: свой тип с `isEvent()` вне `domain` не объявить. Ошибка не заворачивает
  `ErrInvalidMessage` — это ошибка программиста, не клиента.
- `[]byte` присваивается в `json.RawMessage` без конверсии: базовые типы совпадают и `[]byte` — неименованный.
- Тест: точная строка JSON (формат в базе живёт дольше кода) + круг `Parse(Encode(e)) == e`; `==` у интерфейсов
  работает, потому что события — сравнимые структуры (срез внутри дал бы панику).
- Полноту `switch` Go не проверяет; новое событие — искать `case domain.Launched` / Find Implementations, позже
  линтер (шаг 8). Полиморфизм (метод в интерфейсе) дал бы проверку компилятором, но для `codec` не годится:
  JSON-формат не должен жить в домене.

Транзакции и `DBTX` (5.5b):
- Как в продакшене передают транзакцию в репозиторий: (1) интерфейс `DBTX` + `New(tx)`/`WithTx(tx)` — как в `sqlc`,
  самый частый; (2) транзакция в `context` (`avito-tech/go-transaction-manager`, `trManager.Do(ctx, fn)`) —
  встречается, но зависимость скрыта; (3) `tx` явным параметром; (4) ORM: `db.Transaction(func(tx) error)`.
  Общее ядро — замыкание «выполни `fn`; `nil` → `Commit`, ошибка/паника → `Rollback`». Выбрали (1).
- `DBTX` = «DB **или** TX» (из `database/sql`: `*sql.DB` / `*sql.Tx`), конвенция `sqlc`. Объявлен у потребителя
  (`store`), только нужные методы, сигнатуры скопированы из pgx один в один. Реализуют `*pgxpool.Pool`, `pgx.Tx`,
  `*pgx.Conn` — без `implements`; список — Find Implementations.
- Два вида `Store`: один на приложение поверх пула (чтение) и временный `store.New(tx)` на каждую транзакцию —
  дёшево, у `Store` нет своего состояния.
- `WithTx` не завели: при одном поле он равен `New(tx)`. Нужен, когда в `Store` есть ещё поля (логгер, метрики,
  prepared statements) — копирует их и меняет только `db`. Мутировать поле нельзя: один `Store` у всех горутин.
- В интерфейсе лежит указатель (`*pgxpool.Pool`), а не копия пула; положить `pgxpool.Pool` значением нельзя —
  методы у `*Pool` (`method Query has pointer receiver`). Указатель на интерфейс (`*DBTX`) не нужен никогда:
  указатель на конкретную структуру, интерфейс значением.
- Пул — по указателю: внутри `sync.Mutex`, `sync.Once`, `atomic.*`, копия разошлась бы по состоянию
  (`go vet`: `copylocks`). По значению — данные без идентичности (`Rocket`, `time.Time`).
- Без явной транзакции каждый запрос через пул — неявная транзакция Postgres (автокоммит): сервер открывает её
  при запросе и коммитит на `Sync`, `BEGIN` не отправляется. `Scan` — не отдельный запрос, а дочитывание ответа.
  Соединение пул отдаёт в `poolRow.Scan` (`QueryRow`) и в `rows.Close()` (`Query`; `Next` = `false` закрывает
  сам, `defer` — для раннего `return`). Для большого результата транзакция открыта, пока клиент читает строки.
- `pgx.Tx`: `Begin` берёт соединение и шлёт `BEGIN`, держит его до `Commit`/`Rollback`. `defer tx.Rollback(ctx)`
  сразу после `Begin` (после `Commit` — no-op с `ErrTxClosed`); забытая транзакция — `idle in transaction` с
  блокировками.

Store на запись (5.5c, 5.5d):
- `LockOrCreate`: `INSERT ... ON CONFLICT (channel) DO NOTHING` (параллельная вставка новой ракеты ждёт на
  уникальном индексе) + `SELECT ... FOR UPDATE` → `scanRocket`. Обычный `SELECT` блокировку не ждёт (MVCC),
  поэтому `GET /rockets` запись не тормозит. Один запрос через `ON CONFLICT DO UPDATE ... RETURNING` не берём —
  пишет новую версию строки на каждое сообщение.
- `Update` пишет полное состояние; `RowsAffected() != 1` → ошибка (не `ErrRocketNotFound`: это баг, не клиент).
  Обратная сторона «нулевых значений»: `nullText` (`Valid: s != ""`), `nullTime` (`Valid: !t.IsZero()`),
  скорость — `pgtype.Int8{Valid: r.Status != StatusPending}` (0 — допустимая скорость). `pgtype.Int8` — это
  `BIGINT` (8 байт), не Go-шный `int8`. Время пишем без `.UTC()`: `TIMESTAMPTZ` хранит момент, не пояс.
- `Exec` → `pgconn.CommandTag`, `RowsAffected()`.
- `InsertEventIfAbsent` → `(false, nil)` для дубликата (нормальный отрицательный ответ ≠ сбой). `json.RawMessage`
  pgx кладёт в `JSONB` как есть, `CAST` не нужен. Внешний ключ: сначала строка ракеты.
- `EventsAfter`: `pgx.CollectRows(rows, func(pgx.CollectableRow) (T, error))` — сам делает `Next`/`Close`/`Err`;
  `T` выводится из функции. Пустой результат — `[]T{}`, не `nil`. JSONB сканируем в `[]byte`. Ошибка `codec.Parse`
  = испорченный журнал: `%w` сохраняет `ErrInvalidMessage`, но для клиента это `500`.
- `store` импортирует `codec` — стрелка вниз (`store → codec → domain`).
- Тесты с транзакцией: `begin(t)` — `testPool.Begin` + `t.Cleanup(Rollback)`. В Cleanup — `context.Background()`:
  `t.Context()` отменяется перед Cleanup. `_ = tx.Rollback(...)` — ошибку игнорируем явно. Порядок: `newStore(t)`,
  потом `begin(t)`.
- Незакоммиченное в транзакции теста не видно через `exec` (другое соединение, Read Committed): `UPDATE` найдёт
  0 строк без ошибки. Данные для чтения без транзакции — прямым SQL через `exec`.
- Тест полезно один раз увидеть упавшим (временно сломать код) — проверка, что он что-то ловит.

Тестовая инфраструктура (6.1):
- Код из `_test.go` другого пакета импортировать нельзя → общий запуск контейнера в обычном пакете
  `internal/pgtest` (как `net/http/httptest`). `TestMain`, `-short` и helper'ы — в каждом тестовом пакете свои.
- `pgtest.Start` возвращает `(pool, stop, err)`, а не пишет в чужую глобальную переменную; «ресурс + функция
  освобождения + ошибка» — как `context.WithCancel`.
- `pgtest → store` (для `Migrate`) без цикла, потому что тесты внешние (`package store_test`); внутренний тест
  дал бы цикл `store → pgtest → store`.
- testcontainers в бинарник не попадает: туда идут только пакеты, достижимые из `cmd/rockets`
  (`go version -m ./rockets | grep testcontainers` — пусто). `go.mod` тестовые и обычные импорты не различает.
- `go test ./...` тестирует пакеты параллельно → у `store` и `service` по своему контейнеру (случайные порты).

Сервис (6.2, 6.3):
- `service.Service{pool}`, `New(pool)`; `store` создаёт сам: `store.New(tx)`. Зависимость — конкретный
  `*pgxpool.Pool`: тесты на настоящей базе, подменять нечего. Имя `service.Service` — по аналогии со
  `store.Store`.
- `Receive` — механика транзакции (таймаут, `Begin`, `defer Rollback`, `Commit`, одно оборачивание ошибки),
  `receive(ctx, st, msg)` — только алгоритм; ранний выход = `return nil`, `Commit` в одном месте. Это паттерн
  «замыкание в транзакции» без обобщения; helper `inTx` — когда появится вторая транзакционная операция.
- Ранние выходы **коммитят**: в случае «дыры» сообщение только что легло в журнал. Для дубликатов `Commit`
  просто снимает блокировку.
- Таймаут транзакции (`@Transactional(timeout = 5)`) — `context.WithTimeout(ctx, 5*time.Second)` от
  `r.Context()`: отмена по таймауту или уходу клиента; `ctx` затеняет параметр, чтобы ниже не взять контекст
  без таймаута. `cancel()` закрывает `Done`, останавливает таймер, отцепляет от родителя (без него — утечка
  таймеров под нагрузкой; `go vet`: `lostcancel`); родителя не трогает.
- `defer tx.Rollback(ctx)` — страховка: после `Commit` pgx даже не идёт в базу (`ErrTxClosed`), реально
  откатывает только при ошибке и панике. Без него забытый путь = соединение не вернулось в пул + `idle in
  transaction` с `FOR UPDATE`. `defer` выполняются LIFO: `Rollback` раньше `cancel()`, контекст ещё жив; если
  время вышло — pgx закрывает соединение, Postgres откатывает сам.
- Ошибки: методы `store` уже несут контекст — в `receive` возвращаем как есть, в `Receive` заворачиваем один
  раз (`receive <channel> #<n>: ...`). Каждый уровень добавляет только то, что знает он.
- Применяем объект из запроса (`rocket, err = rocket.ApplyMessage(msg)`, `=` — переменные уже есть), буфер
  из `EventsAfter` дочитываем до первой дыры (`break`), одна запись `Update` в конце.
- Тесты без моков: логика наполовину в SQL (`ON CONFLICT`, `FOR UPDATE`, порядок, видимость в транзакции),
  мок проверил бы только порядок вызовов. В продакшене встретишь и вариант с интерфейсом-репозиторием и
  сгенерированными моками (`mockery`, `gomock`).
- Эталон вместо ручных ожиданий: `appliedInOrder(n)` — первые `n` сообщений строго по порядку чистым доменом;
  свойство «любой порядок, дубли, дыры → то же состояние, что идеальная доставка первых N». Сценарии — по ветке
  алгоритма на каждый. Состояние читаем `LockOrCreate` в откатываемой транзакции (видит PENDING и курсор;
  внутри helper'а — `defer tx.Rollback(t.Context())`, тест ещё жив).
- `TestReceiveRollsBackOnError`: `message(1, nil)` → `Encode` падает после `LockOrCreate` → в `rockets` 0 строк:
  откатился и `INSERT` ракеты.
- Ловушка `:=` в цикле: `rocket, err := ...` создало бы новую `rocket` внутри цикла — `var err error` заранее
  и `=`.
- `main.go`: `api.NewHandler(service.New(pool), store.New(pool))` — проверка `*service.Service` на
  `api.MessageReceiver` компилятором в этом вызове; один пул на запись и чтение. После перезапуска базы пул
  открывает новые соединения сам, первый запрос может упасть на старом.

Конкурентность (шаг 7):
- Почему работает: все записи по ракете — под её `FOR UPDATE` (`InsertEventIfAbsent` строго после
  `LockOrCreate`); Read Committed после ожидания блокировки отдаёт последнюю закоммиченную версию строки (свежий
  курсор), поэтому `Serializable` не нужен (на `Repeatable Read` была бы ошибка сериализации).
- Без `FOR UPDATE` на практике — **зависшее сообщение**: A (#6) и B (#7) обе читают курсор 5; A применяет #6,
  но не видит незакоммиченный #7; B считает #7 «дырой» и кладёт в журнал. Курсор 6, #7 в буфере, применить
  некому: следующие тоже уходят в буфер, дубль #7 — `!inserted`. Lost update — второй возможный вид.
- Для конкуренции важно отношение отправителей к ракетам: отправителей заметно больше (8 на 1–2 ракеты); при
  8 на 100 столкновений почти нет. Несколько ракет — проверка, что каналы не путаются и блокировка на строку
  (глобальная блокировка прошла бы корректность — ловится только замером скорости).
- Параллельность ограничена (8 воркеров): таймаут `Receive` отсчитывается с вызова; горутина на каждое из 250
  сообщений запустила бы все таймеры сразу, и под `-race` хвост очереди на `FOR UPDATE` падал бы по
  `deadline exceeded` (flaky). Ещё ограничивает пул: в базе одновременно не больше `MaxConns` транзакций.
- Пул воркеров: небуферизованный канал — производитель (горутина теста) отдаёт сообщение первому свободному
  воркеру; `for m := range queue` выходит после `close`; закрывает отправитель (отправка в закрытый — паника);
  забытый `close` — вечное ожидание и `Wait` не вернётся. Лучше деления «через одно»: балансировка, как одна
  общая очередь в кассы. В продакшене — то же или `errgroup` + `SetLimit(n)` (`golang.org/x/sync`).
- Горутина на задачу — нормальная идиома, когда ограничивать незачем (горутина — несколько КБ). С Go 1.22
  переменная цикла своя на итерацию; в старом коде `m := m` / `go func(m T){...}(m)`.
- `wg.Go(func)` (Go 1.25+) = `wg.Add(1)` + `go func(){ defer wg.Done() ... }()`; `Add` — до `go`, не внутри.
- Из чужой горутины — только `t.Errorf` (безопасен конкурентно); `t.Fatalf` останавливает лишь текущую горутину
  (`go vet`: `testinggoroutine`).
- `math/rand/v2`: `rand.New(rand.NewPCG(7, 7))` — воспроизводимые данные; чередование горутин всё равно
  случайное, поэтому `-count`. `slices.Clone` перед `append` — иначе можно писать в общий массив исходного среза.
  `r.Shuffle(n, swap)`, обмен `a[i], a[j] = a[j], a[i]`, `for range n`, `switch` без выражения.
- Конкурентная безопасность не проверяется компилятором: общее либо неизменяемо (`Service.pool`, константы),
  либо задокументировано («concurrency-safe»: `pgxpool`, `context`), остальное — своё у вызова (`tx`,
  `store.New(tx)`, `msg` по значению). Соглашение Go: тип небезопасен, если документация не говорит обратного
  (`pgx.Conn`, `map`, `bytes.Buffer` — нет).
- `-race` — флаг сборки, а не «запуск в потоках»: инструментирует обращения к памяти и строит happens-before;
  ловит отсутствие синхронизации, даже если столкновения в этот раз не было; только выполненные пути;
  в 2–20 раз медленнее. Гонку **в базе** не видит — её ловит эталон. Работает и для сервиса:
  `GOFLAGS=-race make run` + одновременные запросы (`curl ... &` + `wait`, тестовая программа); последовательные
  `curl` почти ничего не покажут — между ними есть синхронизация внутри `net/http`.
- `go test` параллелит пакеты (`-p`), тесты внутри пакета — только с `t.Parallel()`. `-run` — регулярка по
  имени теста (`^...$` — точное, `Test/sub` — подтесты, пробелы → `_`).
- `defer tx.Rollback` выполняется всегда; откатывает, если до него не было `Commit`. Чтение в тесте — транзакция
  без `Commit`, всё внутри (и `INSERT` из `LockOrCreate`) исчезает.
- Пул по умолчанию: `MaxConns` = max(4, `runtime.NumCPU()`) (здесь 12), `MinConns` 0 (растёт по требованию),
  idle 30 мин, lifetime 1 ч, health check 1 мин. Настройка — `?pool_max_conns=10` в URL или
  `pgxpool.ParseConfig` + `NewWithConfig`. В продакшене задают явно: `NumCPU` в контейнере — ядра узла;
  `экземпляры × MaxConns` < `max_connections` Postgres (100), иначе PgBouncer; больше соединений ≠ быстрее.
  `pool.Stat()`: `AcquiredConns`, `IdleConns`, `EmptyAcquireCount` (сколько раз ждали соединение).

`context.Context` (разобрали в 5.1):
- Несёт по цепочке вызовов сигнал отмены (клиент ушёл, таймаут, остановка) и дедлайн; передаётся явно первым
  параметром `ctx` (скрытого `ThreadLocal` в Go нет), не хранится в полях структур, `nil` не передаём
  (`context.TODO()`, если не ясно). Ближайший аналог — отмена корутин в Kotlin.
- Дерево: `context.Background()` — пустой корень, только на верхнем уровне (`main`; в тестах — `t.Context()`);
  `WithTimeout`/`WithCancel` — дети, отмена родителя отменяет детей. В обработчиках — `r.Context()`
  (отменяется, когда клиент отключился).
- Под капотом: таймер — запись в очереди рантайма (`time.AfterFunc`), не поток; отмена = `close(done)`, все
  ждущие `<-ctx.Done()` просыпаются разом. Функции не опрашивают флаг, а ждут в `select` (горутина
  припаркована, CPU не тратит). `pgx` при отмене ставит сокету дедлайн «сейчас», а для запроса ещё шлёт
  Postgres отмену. `defer cancel()` обязателен — останавливает таймер и отцепляет от родителя
  (`go vet`: `lostcancel`).
- Почему не в поле структуры (5.3): `ctx` живёт одну операцию, а `Handler`/`store`/`service` — всё приложение
  (сохранённый контекст отменится, и следующие вызовы упадут с `context canceled`); одна структура обслуживает
  много запросов в разных горутинах — поле одно, контекстов много (чужая отмена + гонка данных); сигнатура
  перестаёт показывать, что операцию можно отменить; не строится дерево контекстов. Исключение — объекты
  на одну операцию (`http.Request`).
- Смена сигнатуры интерфейса: сначала меняем интерфейс, потом `go vet ./...` перечисляет все места
  (`does not implement ... (wrong type for method)`, `have`/`want`). Ошибка указывает на место использования
  (`NewHandler(&fake{})`), а чинить — объявление метода.
- Неиспользуемый параметр — не ошибка компиляции (в отличие от локальной переменной и импорта): сигнатуру
  часто диктует интерфейс. Явно — `_ context.Context` или все параметры без имён (так было в `noRockets`, до 5.4d).
- Ошибка `# .../internal/api_test` — это внешний тестовый пакет (`package api_test` в `*_test.go`), а не файл.
  Формат места ошибки у всех инструментов Go — `путь:строка:колонка`.

## Сервер и остановка (8.1)

- `http.ListenAndServe(addr, h)` — сокращение для `(&http.Server{Addr: addr, Handler: h}).ListenAndServe()`
  с нулевыми таймаутами (ждать вечно) и без способа остановить. Поэтому сервер — явная структура.
- Таймауты `http.Server` и от чего защищают:
  - `ReadHeaderTimeout` 5 с — медленные заголовки (Slowloris: тысячи соединений шлют по байту и держат горутины);
  - `ReadTimeout` 10 с — чтение всего запроса вместе с телом (медленное тело);
  - `WriteTimeout` 10 с — от конца чтения заголовков до конца записи ответа; должен быть больше времени
    обработчика (у нас транзакция до 5 с). Обработчик он **не останавливает** — только закрывает соединение,
    клиент получает обрыв; остановить работу может только `ctx` с таймаутом внутри (наш `txTimeout`);
  - `IdleTimeout` 60 с — сколько держать keep-alive соединение между запросами.
- `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)` — контекст, который отменяется
  при первом сигнале. Внутри `signalCtx` встраивает `Context` и держит канал `ch` (буфер 1, `signal.Notify`
  не блокируется). `stop()` = `cancel` + `signal.Stop`: после него второй `Ctrl+C` снова убивает процесс сразу
  (поведение по умолчанию). SIGINT — `Ctrl+C`, SIGTERM — `docker stop`/Kubernetes, SIGHUP — закрыли вкладку
  терминала. JVM ловит их сама (shutdown hooks, Spring `server.shutdown=graceful`), в Go — явно.
- Сервер в горутине: `ListenAndServe` блокирует. `serveErr := make(chan error, 1)` — буфер 1, чтобы горутина
  могла записать ошибку и завершиться, даже если её уже никто не читает. `select` ждёт первое: `serveErr`
  (порт занят — выходим с ошибкой) или `ctx.Done()` (сигнал). После `Shutdown` `ListenAndServe` возвращает
  `http.ErrServerClosed` — это нормальный исход; у нас его никто не читает (лежит в буфере), поэтому проверка
  `errors.Is(err, http.ErrServerClosed)` не нужна.
- `Shutdown(ctx)`: закрывает listener (новые соединения отклоняются), закрывает idle-соединения и ждёт, пока
  активные запросы допишут ответ. Контекст ограничивает только ожидание — истёк → `Shutdown` возвращает
  ошибку, а обработчики продолжают работать, пока процесс не выйдет. Контекст для него — новый
  (`context.Background()` + таймаут), не отменённый сигнальный.
- Цепочка таймаутов: `txTimeout` 5 с < `shutdownTimeout` 7 с < `docker stop` 10 с (потом SIGKILL) — транзакция
  успевает закончиться до конца ожидания, а ожидание — до убийства контейнера.
- После `Shutdown` закрывается пул (`defer pool.Close()`) — порядок важен: сначала запросы, потом база.

## Docker (8.2)

- Multi-stage: стадия `build` (`golang:1.27-alpine`, весь тулчейн) → финальный образ
  `gcr.io/distroless/static-debian12:nonroot`: только бинарник, CA-сертификаты, tzdata, пользователь 65532;
  нет shell, пакетного менеджера, `curl` (`docker compose exec app id` не работает — нечем). Меньше размер и
  поверхность атаки. Образ 21.5 MB против 575 MB у Kotlin (JRE + Spring).
- `CGO_ENABLED=0` — статический бинарник без libc, иначе в `static`-образе не запустится. `-trimpath` — без
  локальных путей в бинарнике (воспроизводимость), `-ldflags="-s -w"` — без символов и DWARF.
- Порядок слоёв: сначала `go.mod`/`go.sum` + `go mod download` — слой с зависимостями кэшируется, пока они не
  менялись; потом `COPY . .`. `RUN --mount=type=cache` (BuildKit) — кэш модулей и сборки между сборками, в
  образ не попадает.
- `.dockerignore` — контекст сборки 252 KB вместо всего каталога (`.git`, `task/` с бинарниками).
- `ENTRYPOINT ["/rockets"]` в exec-форме: бинарник — PID 1 и сам получает SIGTERM. Shell-форма
  (`ENTRYPOINT /rockets`) запустила бы `sh -c`, который сигнал не передаёт (и в distroless его нет). PID 1 в
  Linux игнорирует сигналы без обработчика — у нас обработчик есть (`NotifyContext`).
- В compose сервисы видят друг друга по имени: из контейнера `app` база — `postgres:5432`, `localhost` — сам
  контейнер. Порты опубликованы на `127.0.0.1` — не видны в локальной сети.
- `depends_on: condition: service_healthy` — app стартует после healthcheck Postgres. У app healthcheck нет
  (в distroless нечем делать запрос; вариант — подкоманда бинарника `rockets health`); `--wait` для сервиса
  без healthcheck ждёт только «running».
- Makefile: рецепты отступаются **табами** (пробелы → `missing separator`).

## Где остановились

5.1 — `08defc7`, 5.2 — `ede3dc6`: при старте `store.Migrate` создаёт `rockets`, `rocket_events`,
`goose_db_version` (версии `0` и `1`), схема сверена с Kotlin. 5.3 — `89a88e6`: `ctx` во всех методах
зависимостей `Handler`. 5.4a — `bc14500`, 5.4b — `99e2c6b`: `store.Store.FindRocket` + тесты на testcontainers. 5.4c — `5c64d87`: `ListRockets`
(`*store.Store` теперь полностью реализует `api.RocketReader`). 5.4d — `14a4238`: в `main.go`
`store.New(pool)` вместо заглушки `noRockets`; `GET /rockets` и `GET /rockets/{channel}` читают из базы.
5.5a — `0f3a800` (`codec.Encode`), 5.5b — `27a726d` (`DBTX`), 5.5c — `a9262f8` (`LockOrCreate`, `Update`),
5.5d — `13d2761` (журнал событий). Шаг 5 закрыт.
6.1 — `6b26c29` (`internal/pgtest`), 6.2 — `2cff938` (`service.Receive` + тесты; в том же коммите чистка
импортов и пробелов в SQL; в сообщении опечатка `Recieve`). 6.3 — `d4a5804` (сквозная проверка `curl`:
1 → 3 → 2 → дубликат 2: скорость 2500, курсор 3). Сценарий «база остановлена → `500`» ещё не прогнан вручную.
Шаг 6 закрыт: `POST /messages` меняет ракеты, поведение как в Kotlin.
7.1 — `e8ff12f` (тест конкурентности). 7.2 — проверено без кода: `-race -count=5` зелёный (~3.7 с), без
`FOR UPDATE` красный 5/5 — курсор застревает (1, 6, 8, 41…), журнал полный. Шаг 7 закрыт.
В `e8ff12f` добавлена папка `task/` — описание задания и бинарники тестовой программы (darwin/linux), в git
**намеренно**; `.exe` отсекает правило `*.exe` в `.gitignore`.
Не сделано: helper `storedRocket` → `readRocket` с проверкой `EXISTS` (сейчас при отсутствии ракеты молча
создаёт PENDING в откатываемой транзакции и сравнение может совпасть).

8.1 — `3ec1989`: SIGTERM/SIGHUP/INT дают «listening → shutting down → stopped», exit 0; `PORT=9095` работает;
занятый порт → `serve: listen tcp :9095: bind: address already in use`. Не прогнан сценарий «Shutdown ждёт
запрос в полёте» (заблокировать строку в `psql` через `BEGIN; SELECT ... FOR UPDATE`, послать POST, SIGTERM).
8.2 — `8805035`: образ 21.5 MB, `/health` из контейнера 200, `docker compose stop app` за ~0.2 с, Exited (0);
`make up`/`make down` и `make db-up` + `make run` проверены. Всё остановлено.

Мелочи отдельными коммитами:
- `Dockerfile`, `.dockerignore`: строки сдвинуты на 2 пробела; нет перевода строки в конце у `Dockerfile`,
  `.dockerignore`, `docker-compose.yml`;
- `main.go`: импорт `service` в группе внешних пакетов; пустая строка перед `}` в `run`;
- неиспользуемый `ctx` назван `ctx`, а не `_`: фейки в `handler_test.go` (`Receive`, `ListRockets`,
  `FindRocket`);
- SQL в `Update` одной строкой (~230 символов) — разбить на строки по смыслу;
- GoLand при автоимпорте кладёт свои пакеты в группу внешних — включить группировку *Current project packages*
  (Code Style → Go → Imports) или проверять `goimports -local github.com/MaratMingazov/rockets-go -l .`.
  Хвостовые пробелы (копирование из терминала) — `grep -rn '[[:space:]]$' --include='*.go' .`.

Следующий — **8.3 middleware**: логирование запросов через `log/slog`, recover от паники, 404/405 от `ServeMux`
в Problem Details (план в «Отложено», 4.4). Дальше 8.4 метрики, 8.5 нагрузка, 8.6 линтер и CI.
Мини-шаг `domain.Channel` — по желанию.

Не решено по 4.2b:
- `writeBody`: сначала `json.Marshal`, потом заголовки и `Write` — тогда ошибка кодирования даёт `500`
  (константное тело, без рекурсии через `writeProblem`), как Spring до commit ответа; тест — `make(chan int)`.
- переименовать `rocketsResponse` → `rocketListResponse` (отличается от `rocketResponse` одной буквой).

Отложено:
- 4.4: ответы 404/405 от `ServeMux` сейчас `text/plain` — привести к Problem Details вместе с middleware в
  8.3. Catch-all `/` не годится (теряется `405`). План: в `Routes` обёртка — если `mux.Handler(r)` вернул
  пустой шаблон, `mux.ServeHTTP` получает `problemWriter` (встраивает `http.ResponseWriter`, перехватывает
  `WriteHeader`, выбрасывает текстовое тело, `Allow` сохраняется). Обслуживать всегда через `mux.ServeHTTP`,
  иначе не заполнится `r.PathValue`;
- блокировка миграций от параллельного старта нескольких экземпляров (опция goose с session locker) — когда
  появится больше одного экземпляра `app` (например, `docker compose up --scale app=2` в 8.5);
- `413` вместо `400` для слишком большого тела — упражнение на `errors.As(err, &maxErr)`, по желанию.

## Открытые вопросы

- `domain.Channel` (`type Channel string`, создаётся только через `parseChannel`) вместо голой `string` — защита
  типом от подстановки чужой строки без зависимости домена от `uuid`. Отдельный мини-шаг после 5.4, если захочу.

- Решено: тип в `store` — `store.Store` (на 5.5 в нём же журнал событий, `Rockets` стало бы неточным).
- Решено: миграции — `goose`, интеграционные тесты — `testing.Short()` (см. «PostgreSQL» в принятых решениях).

## Окружение

- Go 1.27.4 (darwin/arm64), установлен через Homebrew.
- Docker с `docker compose` (v2) — для `make db-up` и для testcontainers в тестах.
- Зависимости: `github.com/google/uuid`, `github.com/jackc/pgx/v5` (v5.13.0), `github.com/pressly/goose/v3`
  (v3.30.2).
- GoLand: правило File Nesting `.go` → `_test.go` (тест показывается под основным файлом).
