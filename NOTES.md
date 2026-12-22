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
go test -count=1 ./...   # без кэша результатов (кэш не знает про состояние Docker)
make test-race           # все тесты с детектором гонок, без кэша (то же запускает CI)
go test -short ./...     # без интеграционных тестов (testcontainers)

go get github.com/google/uuid   # добавить или обновить конкретную зависимость (go.mod + go.sum)
go mod tidy              # привести go.mod и go.sum в соответствие с тем, что реально импортирует код
go mod tidy -diff        # показать, что изменил бы tidy, не трогая файлы
go list -m all           # все модули сборки

make db-up               # Postgres + Prometheus + Grafana без app (для make run), ждёт healthy
make db-down             # docker compose down (данные в volume остаются)
make up                  # docker compose up -d --build --wait: пересобрать образ, всё в контейнерах, включая app
make down                # то же, что db-down: остановить всё
docker compose down -v   # стереть базу полностью
docker compose ps        # статус контейнеров (healthy?)
docker compose logs -f app   # логи приложения в контейнере
docker compose stop app  # SIGTERM приложению → graceful shutdown, Exited (0) за ~0.2 с
docker images | grep rockets # размер образов (Go 21.5 MB, Kotlin 575 MB)
make run                 # go run с DATABASE_URL из Makefile (можно переопределить переменной окружения)
GOFLAGS=-race make run   # сервер с детектором гонок (для нагрузки тестовой программой)
PPROF_ADDR=127.0.0.1:6060 make run   # + pprof на отдельном порту: http://127.0.0.1:6060/debug/pprof/
PORT=9095 make run       # другой порт (по умолчанию 8088)
PPROF_ADDR=127.0.0.1:6060 make run

brew install golangci-lint      # версия 2.16.0; в CI фиксируем ту же
golangci-lint version
make lint                       # golangci-lint run ./... : линтеры + форматирование, файлы не меняет
golangci-lint fmt --diff        # что изменят форматтеры (gci, gofmt), файлы не трогает
golangci-lint fmt               # исправить форматирование и порядок импортов на месте
gh run watch                    # следить за запуском CI (или вкладка Actions на GitHub)
golangci-lint config verify     # проверить .golangci.yml: `run` неизвестные ключи молча пропускает

go test -coverprofile=/tmp/cover.out ./...   # прогонит тесты и запишет, какие строки выполнялись.         
  go tool cover -html=/tmp/cover.out          #     откроет в браузере код: зелёное выполнялось, красное нет  
  
  
  go run golang.org/x/vuln/cmd/govulncheck@latest ./... #
  Как она работает                                                                                                                                                                                                                                           
  1. Смотрит, какие версии библиотек и какая версия Go у проекта.                                                                
  2. Сверяет их с базой уязвимостей.                                                                                             
  3. Проверяет, доходит ли наш код до уязвимой функции.  

curl -s localhost:8088/metrics | grep -E '^(http_server_requests_seconds_count|pgxpool_)'   # наши метрики
open http://localhost:9090/targets   # Prometheus: одна цель host.docker.internal:8088 — UP при make run и make up
open http://localhost:3000/d/rockets # Grafana: дашборд «Rockets (Go)», без логина

go test -run '^$' -bench . ./internal/codec     # бенчмарки без обычных тестов
go test -run '^$' -fuzz FuzzParse -fuzztime 20s ./internal/codec   # фаззинг; входы — в кэше Go (go clean -fuzzcache)
go test -coverprofile=/tmp/cover.out ./... && go tool cover -html=/tmp/cover.out   # непокрытые строки — красные
go run golang.org/x/vuln/cmd/govulncheck@latest ./...   # известные уязвимости в зависимостях и stdlib
make wasm                # статический сайт в dist/ (в .gitignore): index.html, rockets.wasm, wasm_exec.js
python3 -m http.server 8089 -d dist   # открыть dist локально: с file:// браузер не даёт загрузить wasm
GOOS=js GOARCH=wasm golangci-lint run ./cmd/wasm   # make lint этот файл не видит (build-тег)
make build               # бинарник с версией из git; в логе при старте "rockets 9755d82 listening on :8088"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tmp/rockets-linux ./cmd/rockets
                         # кросс-компиляция для Linux на Mac; проверить формат — file /tmp/rockets-linux
go mod why -m golang.org/x/crypto   # зачем нужен модуль (цепочка импортов)
go list -m -u all        # что можно обновить

go test -run '^$' -bench Parse -count 10 -benchtime 0.3s ./internal/codec > /tmp/old.txt   # до; после правки — new.txt
go run golang.org/x/perf/cmd/benchstat@latest /tmp/old.txt /tmp/new.txt   # `~` — шум, процент и p < 0.05 — разница
go tool pprof -http=:8081 'http://127.0.0.1:6060/debug/pprof/profile?seconds=20'   # CPU-профиль, View → Flame Graph
curl -o /tmp/trace.out 'http://127.0.0.1:6060/debug/pprof/trace?seconds=3' && go tool trace /tmp/trace.out
                         # чего ждут горутины: Synchronization / Network blocking profile
DATABASE_URL='postgres://rockets@localhost:5432/rockets?pool_max_conns=25' make run   # другой размер пула

task/darwin_arm64/rockets launch "http://localhost:8088/messages"            # нагрузка: 100 000 сообщений, 3 воркера
task/darwin_arm64/rockets launch "http://localhost:8088/messages" -c 25 -m 20000   # 25 воркеров, 20 000 сообщений
                         # зерно одно (--seed 444): перед прогоном стереть базу (docker compose down -v);
                         # macOS убивает сразу — xattr -d com.apple.quarantine task/darwin_arm64/rockets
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
| Micrometer / Actuator | `prometheus/client_golang`: свой реестр из `main`, `/metrics`, гистограмма — middleware; `/health` вручную |
| `ResponseEntityExceptionHandler.handleUnexpected` | recover-middleware (`recoverPanics`) |

Структура пакетов (предварительно):

```
cmd/rockets/main.go     сборка зависимостей и запуск
cmd/wasm/main.go        то же для браузера: api.Handler + memory.Store, функция rocketsRequest для JS
internal/domain         Rocket, Event, ApplyMessage — чистый Go, без БД и HTTP
internal/codec          разбор и валидация сообщений (messageType + message → domain.Event)
internal/api            HTTP-обработчики, конверт запроса, Problem Details
internal/service        транзакции, алгоритм курсора и буфера
internal/store          SQL (pgx)
internal/store/migrations   SQL-миграции (`//go:embed` видит только папку пакета и ниже, поэтому не в корне)
internal/memory         хранилище в памяти для wasm: реализует интерфейсы api вместо service + store
internal/web            страница с ракетами (index.html без сборки и зависимостей)
internal/pgtest         запуск Postgres (testcontainers) + миграции для тестов; импортируют только тесты
internal/pgmetrics      метрики пула pgx для Prometheus (свой Collector); импортирует только main
monitoring/             prometheus.yml, provisioning и дашборд Grafana (поднимаются в compose всегда)
docs/                   скриншоты нагрузки для README (в .dockerignore)
README.md               описание проекта на английском (8.7), по образцу Kotlin
.golangci.yml           настройки линтеров и форматтеров
.github/workflows/      CI (GitHub Actions)
docker-compose.yml      postgres + app + prometheus + grafana для ручного запуска (тесты поднимают свой контейнер)
Dockerfile              multi-stage: golang:1.27-alpine → distroless/static-debian12:nonroot
.dockerignore           что не отправлять в контекст сборки (.git, task, .idea, *.md, бинарник)
```

Файлы `internal/api` (вход для чтения — `Routes()` в `handler.go`):

```
handler.go     Handler, NewHandler, Routes (все маршруты и цепочка middleware), health
messages.go    POST /messages: конверт запроса, разбор, MessageReceiver, обработчик
rockets.go     GET /rockets, GET /rockets/{channel}: разбор, ответы, RocketReader, обработчики
channel.go     parseChannel — общий для обоих эндпоинтов
middleware.go  recoverPanics, measureRequests, метрика, trackingWriter
respond.go     writeJSON, writeBody, problem, writeProblem

handler_test.go              api_test: фейки, helper'ы, TestHealth*
messages_test.go             api_test: HTTP-тесты POST /messages
messages_internal_test.go    api:      parseMessageRequest
rockets_test.go              api_test: HTTP-тесты /rockets*
rockets_internal_test.go     api:      parseRocketQuery, преобразование ответов
middleware_test.go           api_test: паника → 500, метрики
middleware_internal_test.go  api:      recoverPanics напрямую
respond_test.go              api:      writeJSON, writeProblem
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
- [x] 8. **Docker, compose, метрики** — сравнить нагрузку с версией на Kotlin.
  - [x] 8.1 `http.Server` с таймаутами вместо `http.ListenAndServe`, graceful shutdown по SIGINT/SIGTERM/SIGHUP,
    порт из `PORT` (по умолчанию 8088).
  - [x] 8.2 `Dockerfile` (multi-stage, distroless), `.dockerignore`, сервис `app` в compose
    (`pool_max_conns=10` в `DATABASE_URL`), `make up`/`make down`, `db-up` поднимает только Postgres.
  - [x] 8.3 middleware — паритет с `ApiExceptionHandler` в Kotlin (404/405 в Problem Details и лог запросов выкинуты,
    `log` → `slog` — по желанию).
    - [x] 8.3a recover от паники → `500` Problem Details (как `handleUnexpected`), `trackingWriter`.
  - [x] 8.4 метрики Prometheus — аналог Actuator + Micrometer.
    - [x] 8.4a `GET /metrics` (`promhttp`), метрики рантайма Go и процесса.
    - [x] 8.4b гистограмма `http_server_requests_seconds{method, uri, status}` (как `http.server.requests`), свой
      реестр из `main`, `trackingWriter` со статусом.
    - [x] рефакторинг `internal/api`: файлы по роли, тесты рядом с эндпоинтами (карта — в «Структуре пакетов»).
    - [x] 8.4c метрики пула: `internal/pgmetrics`, свой `prometheus.Collector` поверх `pool.Stat()` (аналог
      `hikaricp_*`).
    - [x] 8.4d Prometheus + Grafana в compose обычными сервисами, без профиля; дашборд из Kotlin, пул — на
      `pgxpool_*`, потоки Tomcat → `go_goroutines`.
  - [x] 8.5 нагрузка тестовой программой из `task/`, два вида прогонов (`-race` замедляет в 2–20 раз — цифры
    скорости под ним бессмысленны):
    - [x] 8.5a корректность: `GOFLAGS=-race make run`, 20 000 сообщений, 25 воркеров; `DATA RACE` в логе — 0;
      SQL-проверки.
    - [x] 8.5b производительность: 100 000 сообщений, 3 и 25 воркеров, скриншоты в `docs/`, таблица в README.
      Сделано через `make run` (пул 12, не сравнимо с Kotlin — база за пробросом порта); прогон в compose при 25
      воркерах падает с `EOF` — в README «Known issues», разбор и пересъёмка в compose — в «Отложено».
    - SQL-проверки (после каждого прогона, ожидаем 0 / равенство): зависшие — ракеты, где
      `last_applied_message_number` < `max(message_number)` в журнале; всё применено —
      `sum(last_applied_message_number)` = `count(*)` в `rocket_events`; нет `LAUNCHED`-ракет медленнее
      `launchSpeed` из `RocketLaunched`.
  - [x] 8.7 `README.md` на английском по образцу Kotlin: запуск, API, архитектура, обработка ошибок, тесты,
    нагрузка со скриншотами из `docs/`, Go vs Kotlin, масштабирование, known issues, ограничения (номер 8.7, хотя
    сделан раньше 8.6). Цифры нагрузки — с графиков `make run`.
  - [x] 8.6 линтер и CI.
    - [x] 8.6a `golangci-lint`: `.golangci.yml` (набор по умолчанию + `revive`, форматтер `gci`), `make lint`.
    - [x] 8.6b `gochecksumtype` — полнота type switch по `domain.Event` (`//sumtype:decl`), `exhaustive` — полнота
      `switch` по «enum» `Status`/`SortField`/`SortOrder`, `gosec`.
    - [x] 8.6c GitHub Actions (`.github/workflows/ci.yml`): на `push` в `main` и `pull_request`, параллельно `lint`
      и `test` (`make test-race`); форматтер `gofmt` в `.golangci.yml`.
- [x] 9. **Инструменты Go** — после основного функционала, на коде проекта. *Стандартный тулчейн: тесты,
  покрытие, профилирование, сборка, зависимости.*
  - [x] 9.1 Бенчмарки: `BenchmarkXxx(b *testing.B)`, `b.Loop()`, `go test -bench . -benchmem`. Сделан `BenchmarkParse`;
    остальные (`domain.ApplyMessage`, `parseMessageRequest`, `ListRockets`) — если понадобятся: разбор — доли
    процента времени запроса.
  - [x] 9.2 `benchstat`: сравнение «до/после» со статистикой (`-count 10`), а не на глаз.
  - [x] 9.3 Фаззинг: `FuzzParse` (`codec`) — не паникует, любая ошибка — `ErrInvalidMessage`, `Parse(Encode(e)) == e`.
    Одного примера достаточно, `parseMessageRequest` и `parseRocketQuery` не делаем.
  - [x] 9.4 Покрытие: `-coverprofile` + `go tool cover -html`. `GOCOVERDIR` (покрытие бинарника) не делали.
  - [x] 9.5 Профилирование под нагрузкой (раньше 9.2–9.4: идём от проблемы, а не от инструмента): `net/http/pprof`
    на отдельном порту, CPU-профиль, `go tool trace`. Не делали: `-memprofile`, профили `block`/`mutex`.
  - [x] 9.6 Сборка: версия из git в бинарнике (`-ldflags "-X main.version=..."` в `make build`), кросс-компиляция
    (`GOOS`/`GOARCH`). `go:build`-теги не делали.
  - [x] 9.7 Зависимости: `govulncheck`, `go mod why -m`, `go mod graph`. Обновления (`go get -u`), `go doc`,
    `go generate` не делали.

  Задел раньше: `go test -race` — шаг 7; `net/http/pprof` и кросс-компиляция для Docker — шаг 8 (отмечать там,
  что это часть шага 9).

- [x] 10. **Страница с ракетами** — визуализация сервиса, потом бесплатная публичная версия без сервера. HTML и JS
  пишет ассистент, Go — я.
  - [x] 10.1 Страница внутри сервиса: `internal/web/index.html`, `//go:embed`, маршрут `GET /{$}`, тест.
    Кнопки шлют `POST /messages`, состояние — `GET /rockets` раз в секунду. *`embed`, шаблон `{$}`.*
  - [x] 10.2 Вид страницы: стиль KotlinView, плитка на ракету, иконка ракеты в шапке и на вкладке, ссылка на GitHub.
  - [x] 10.3 WebAssembly: тот же `api.Handler` в браузере, вместо Postgres — память.
    *`GOOS=js GOARCH=wasm`, `syscall/js`, build-теги.*
    - [x] 10.3a `internal/memory`: `Store` с `Receive`, `ListRockets`, `FindRocket` (порядок, буфер, дубликаты) + тесты
      без Docker.
    - [x] 10.3b `cmd/wasm`: функция для JS, которая передаёт запрос в `Routes()` и возвращает ответ; `make wasm`.
    - [x] 10.3c страница: `backend` вызывает эту функцию вместо `fetch`; ракеты переживают перезагрузку (JS, ассистент).
  - [x] 10.4 Публикация на GitHub Pages через GitHub Actions (`.github/workflows/pages.yml`):
    https://maratmingazov.github.io/rockets-go/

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
- `cmd/rockets/main.go` — только сборка зависимостей и запуск (ручная сборка вместо DI); остальной код в
  `internal/`. Импорты идут вниз: `api` не знает про `store`, `domain` ни от кого не зависит.
- Файлы внутри пакета — по задаче/ресурсу (`messages.go`, `rockets.go`), а не по виду сущности; «на будущее» не
  заводим.
- Тесты: внешний пакет (`api_test`), table-driven с `t.Run`; внутренний — только для неэкспортированного. Если у
  файла есть оба вида — внутренние в `X_internal_test.go` (соглашение stdlib, например `net/http`). Ошибки
  `encoding/json` проверяем по своему префиксу, формат ответа — тестом на точную строку JSON.
- Интерфейс заводим, когда у него уже есть второй пользователь (фейк, вторая реализация) или он разворачивает
  зависимость между пакетами; иначе — конкретный тип (`service.New(*pgxpool.Pool)`, `*prometheus.Registry`).
- Импорты — три группы: stdlib, внешние модули, свои пакеты (проверяет `gci`).
- Ошибки наверх — `%w`; `%v` — когда сознательно прячем внутреннюю ошибку. Каждый уровень добавляет только свой
  контекст.
- `ctx context.Context` — первым параметром во всех методах зависимостей; в поля структур не кладём.

Профилирование (9.5):
- pprof — второй `http.Server` в том же процессе (`cmd/rockets/debug.go`), только если задан `PPROF_ADDR`: на
  публичном порту профилям не место, а `WriteTimeout` 10 с короче записи профиля.
- Порядок поиска: нагрузка → профиль/trace → бенчмарк найденного места → правка и сравнение. CPU-профиль не
  показывает ожидание, для него trace.

Страница (10):
- Вид — стиль проекта `../KotlinView`: тёмная страница «Night Harbour» и изометрическая диорама на парящей плите
  (`docs/DIORAMAS.md` там). У каждой ракеты своя плитка: остров с площадкой, под ним
  состояние и кнопки. Высота ракеты = скорость (0…10 000), цвет и растительность — от `channel`.
  Движок не подключён: нужное (проекция, коробки, деревья) написано заново внутри `index.html`, чтобы остался один файл.
- Один HTML-файл без фреймворка; всё общение с сервером — объект `backend` (`send`, `list`): для WebAssembly
  меняем только его.
- Номера сообщений считает страница (`localStorage`): API курсор не отдаёт. Поэтому видны только ракеты,
  запущенные с неё. Недоставленное сообщение остаётся на карточке (`Retry`) — дыры в номерах не будет.
  Галочку «придержать сообщение» (показывала порядок) пока убрали.
- WebAssembly (10.3): в браузер собираем `api.Handler` целиком, а не отдельный код поверх `domain` + `codec`: конверт,
  валидация и формат ответов те же, новая только память. Цена — размер: 12.8 МБ (3.2 МБ в gzip) против 4.8 МБ (1.3 МБ).
- `memory.Store`: `sync.Mutex` вместо `FOR UPDATE`; любое новое сообщение кладём в `pending` и применяем подряд до
  первой дыры. Фильтры и сортировку `ListRockets` не учитывает — странице не нужны.
- `index.html` один на обе версии: `data-backend="http"`, `make wasm` меняет на `wasm` через `sed`. Память Go живёт до
  перезагрузки, поэтому принятые сообщения лежат в `localStorage` и отправляются в Go заново.
- `pages.yml` не ждёт `ci.yml`: сайт обновится и при упавших тестах. Для демо приемлемо.
- GitHub Pages только раздаёт файлы: без сервера и Postgres, ракеты живут в браузере посетителя.

Линтер (8.6):
- `golangci-lint` v2 (`version: "2"`), линтеры добавляем по одному к набору по умолчанию.
- `errcheck`: в исключениях только `pgx.Tx.Rollback` и `sql.DB.Close` (идиомы с `defer`), остальное намеренно
  игнорируемое — явно `_ =` / `_, _ =`. Непроверенный `tx.Commit` по-прежнему ловится.
- `revive` с пресетом исключений `comments` (код без doc-комментариев); неиспользуемые параметры — `_`.
- `gochecksumtype`: `default-signifies-exhaustive: false` обязательно — иначе `default` (он у нас везде) считается
  покрытием и пропущенная ветка не находится. У `exhaustive` строгий режим по умолчанию. `default` не убираем:
  `nil`-событие линтер не видит.
- `gosec`: G404 (слабый генератор) отключён только в тестах — нужно фиксированное зерно; G706 (данные клиента в
  логе) отключён везде — не отличает `%s` от `%q`. Правило держим сами: сырые строки клиента в лог — через `%q`
  (подделка строк лога через `%0A`).
- `make lint` не зависит от `vet` (`govet` уже внутри, а `vet` тянет `fmt`, который меняет файлы); `test` и
  `build` не зависят от `lint`.
- CI: коммитим прямо в `main`, поэтому CI сообщает о проблеме после push, а не блокирует; защита ветки и PR — если
  понадобится. Версия линтера в `ci.yml` (`v2.16.0`) = локальной; версия Go — из `go.mod`.
- У `golangci-lint-action` нет короткого тега `v10`, только `v10.0.0` (у `checkout` и `setup-go` `v7` есть).

Домен:
- `domain.Rocket` — данные, передаётся по значению; `ApplyMessage` возвращает новое состояние (аналог
  `data class` + `copy()`).
- Вместо nullable — нулевые значения, смысл по `Status`. Новая ракета — `NewPendingRocket(channel)`
  (рекомендуемый путь, не запрет).
- `Status` — `type Status string` + константы, значения совпадают с API и БД. `Channel` — `string` в канонической
  форме UUID, проверка в `api`.
- События — интерфейс `domain.Event` с неэкспортированным `isEvent()` (аналог `sealed interface`), пять структур.
- Нарушение порядка, чужой канал, неизвестный статус/событие — `error` из `ApplyMessage`; `default` в `switch`
  обязателен.
- «Не найдено» — `domain.ErrRocketNotFound` (в домене: его возвращает `store`), проверка `errors.Is`.
- `domain.RocketQuery` — в домене (нужен `api` и `store`); `SortField`/`SortOrder` — строковые типы,
  `MinSpeed`/`MaxSpeed` — `*int64` (0 — допустимая граница).

Codec:
- `codec.Parse(messageType, payload)` → `domain.Event`: проводные структуры (`launchedWire`, …) с полями-указателями
  (`nil` = поля нет), интерфейс `wire` с `toEvent()`.
- Все ошибки заворачивают `codec.ErrInvalidMessage` (`%w`), ошибку `encoding/json` — через `%v`.
- `null`-payload и пустые строки — ошибка; неизвестные поля игнорируются; ключи JSON без учёта регистра —
  расхождение с Jackson, принимаем.
- `codec.Encode(e)` → `(messageType, json.RawMessage)`: формат в одном месте, те же проводные структуры, без
  валидации. Тест — точная строка JSON + круг `Parse(Encode(e)) == e`.

API:
- `api.Handler`: зависимости в неэкспортированных полях, `NewHandler(...)`, маршруты — `Routes()`. Интерфейсы
  зависимостей — у потребителя, по действию (`MessageReceiver`, `RocketReader`), в файле своего обработчика.
- `RocketReader` — один интерфейс на чтение (`ListRockets`, `FindRocket`). Сортировку и исключение PENDING делает
  реализация; неизвестная и PENDING-ракета → `ErrRocketNotFound` → `404`.
- Конверт `{metadata, message}` — `parseMessageRequest(io.Reader)`, поля без указателей (нулевые значения
  невалидны). `channel` в теле и в пути — `parseChannel` (`uuid.Parse`, наружу каноническая форма).
- Время приводим к UTC на границе (`.UTC()`) — и из запроса, и из БД.
- Статус ошибки — по этапу: до `Receive` — `400` с текстом в `detail`; сбой зависимости — `500`, `detail`
  `"Internal error"`, подробности в лог; `404` не логируем.
- `writeJSON`/`writeProblem` поверх `writeBody`; ответ пишется ровно один раз, после — `return`.
- `parseRocketQuery`: все ошибки `400`; пустой параметр = отсутствует, у повторённого — первое значение,
  сравнение регистрозависимое; значения по умолчанию (`launchedAt`, `desc`) ставит парсер. Допустимые значения —
  слайсы, не map (стабильный текст ошибки).
- Ответ `GET /rockets` — `{"rockets": [...]}`, пустой — `[]`; структуры ответа в `api`, тегов на `domain.Rocket`
  нет; курсор наружу не отдаём; `explosionReason` — `null` у невзорвавшейся.
- `GET /rockets/{channel}`: `r.PathValue`, не-UUID → `400`, ответ без обёртки.
- Тесты обработчиков — фейки-структуры (`recordingReceiver`, `recordingReader`); неиспользуемая зависимость —
  пустой фейк, не `nil`; `internal/memory` — только для wasm, не для них.
- Принятые расхождения с Kotlin: тело до 1 МиБ, превышение — `400`, не `413`; `Content-Type` запроса не проверяем
  (Spring — `415`); хвост после JSON-тела игнорируется; время без хвостовых нулей (`...05.86337Z`); тексты
  ошибок в своём стиле; `404`/`405` от `ServeMux` — `text/plain` (статусы и `Allow` верные). Если понадобится
  Problem Details: обёртка в `Routes` — `mux.Handler(r)` вернул пустой шаблон → передать `mux.ServeHTTP` writer,
  который в `WriteHeader` пишет `writeProblem`; catch-all `/` не годится — `405` станет `404`.

PostgreSQL:
- Две базы: из compose — для ручного запуска (`make db-up`, `make run`); тесты поднимают свою через
  testcontainers (`internal/pgtest.Start` → `(pool, stop, err)`, контейнер на пакет, `TRUNCATE` перед тестом).
  Интеграционные тесты пропускаются по `-short`, не build-тегом.
- `DATABASE_URL` из env без значения по умолчанию; `pool.Ping` с таймаутом при старте; `main` только вызывает
  `run() error`, чтобы работали `defer`.
- Пул один на приложение: создаёт и закрывает `main`, передаётся указателем; размер задаём явно
  (`pool_max_conns=10` в compose).
- compose: `POSTGRES_HOST_AUTH_METHOD: trust`, порты на `127.0.0.1` — паролей в репозитории нет.
- Миграции — `goose` как библиотека (Provider API), SQL в `internal/store/migrations/` через `//go:embed`,
  применяются при старте и в тестах; только `Up`; применённые не редактируем (контрольных сумм нет). Мост к
  `database/sql` — `stdlib.OpenDBFromPool(pool)`, остальной код — родной API `pgx`.
- `store.Store{db DBTX}`, `New(db)`: `DBTX` — интерфейс у потребителя (как в `sqlc`), реализуют пул и `pgx.Tx`; на
  транзакцию — временный `store.New(tx)`. `WithTx` не заводим, пока в `Store` одно поле.
- Явный список колонок (`rocketColumns`), позиционные `$n`, NULL ↔ нулевые значения через `pgtype`.
- `ListRockets`: динамический `WHERE` (номер `$n` из `len(args)`), `ORDER BY` только из белого списка,
  тай-брейкер `channel ASC`.
- `LockOrCreate`: `INSERT ... ON CONFLICT DO NOTHING` + `SELECT ... FOR UPDATE` (не `DO UPDATE ... RETURNING` —
  лишняя версия строки). `Update` пишет полное состояние, `RowsAffected() != 1` — ошибка.
- `InsertEventIfAbsent` → `(false, nil)` для дубликата; `EventsAfter` — `pgx.CollectRows`, ошибка `codec.Parse` =
  испорченный журнал (`500`). Стрелка `store → codec → domain`.
- Тесты с транзакцией — `begin(t)` + `Rollback` в `t.Cleanup`; данные для чтения — прямым SQL через `exec`.

Сервис:
- `service.Service{pool}`, `New(pool)`: зависимость — конкретный `*pgxpool.Pool`, тесты на настоящей базе, без
  моков.
- `Receive` — механика транзакции (таймаут 5 с от `r.Context()`, `Begin`, `defer Rollback`, `Commit`, одно
  оборачивание ошибки); `receive` — только алгоритм. Helper `inTx` — когда появится вторая транзакционная операция.
- Ранние выходы (дубликат, дыра) коммитят. Буфер из `EventsAfter` дочитываем до первой дыры, одна запись `Update`
  в конце.
- Тесты — сравнение с эталоном `appliedInOrder(n)` (идеальная доставка первых N сообщений чистым доменом).

Конкурентность:
- Все записи по ракете — под её `FOR UPDATE`; Read Committed достаточно, `Serializable` не нужен. Без
  `FOR UPDATE` — зависшее сообщение в буфере (проверено: красный 5/5).
- Тест: 8 воркеров на 1–2 ракеты, пул воркеров на небуферизованном канале, данные с фиксированным зерном,
  `-race -count=5`.

Сервер и остановка (8.1):
- `http.Server` с таймаутами: `ReadHeaderTimeout` 5 с, `ReadTimeout` 10 с, `WriteTimeout` 10 с (больше
  транзакции), `IdleTimeout` 60 с. Порт из `PORT`, по умолчанию 8088.
- Graceful shutdown по SIGINT/SIGTERM/SIGHUP (`signal.NotifyContext`): сервер в горутине, `select` по ошибке
  сервера и сигналу, `Shutdown` с новым контекстом, потом закрытие пула.
- Цепочка таймаутов: `txTimeout` 5 с < `shutdownTimeout` 7 с < `docker stop` 10 с.

Docker (8.2):
- Multi-stage: `golang:1.27-alpine` → `distroless/static-debian12:nonroot`; `CGO_ENABLED=0`, `-trimpath`,
  `-ldflags="-s -w"`. Образ 21.5 MB против 575 MB у Kotlin.
- Сначала `go.mod`/`go.sum` + `go mod download` (кэш слоя), кэш BuildKit, `.dockerignore`.
- `ENTRYPOINT` в exec-форме — бинарник PID 1 и сам получает SIGTERM.
- В compose `app` ходит в `postgres:5432` и стартует после healthcheck базы; у `app` healthcheck нет (в distroless
  нечем).

Middleware (8.3):
- `recoverPanics` в `Routes()` — паритет с `handleUnexpected`: ответ не начат → `500` Problem Details с
  `"Internal error"`, текст паники и стек только в лог; ответ начат (`trackingWriter`) → лог +
  `panic(http.ErrAbortHandler)`, чтобы оборвать соединение без второго лога; сам `http.ErrAbortHandler`
  пробрасываем.
- Цепочка: `measureRequests(recoverPanics(mux))` — метрики снаружи и видят `500` от recover (закреплено тестом).
- Лог каждого запроса не делаем — в Kotlin его не было; его роль играют метрики.

Метрики (8.4):
- Свой `prometheus.NewRegistry()`, создаётся в `main` (там же коллекторы Go и процесса), передаётся в
  `NewHandler`; `/metrics` — `promhttp.HandlerFor(registry, ...)`. Глобальный реестр не берём: регистрация в
  `NewHandler` при каждом вызове в тестах паниковала бы (`duplicate metrics collector registration`), и счётчики
  были бы общими. `promhttp.Handler()` отдаёт **глобальный** реестр — легко забыть при переходе (тест
  `TestMetricsExcludeGoRuntime`).
- `http_server_requests_seconds{method, uri, status}` — имя и метки как в Micrometer (подойдёт Kotlin-дашборд).
  `uri` — шаблон `r.Pattern` без метода (читаем после `next.ServeHTTP`), пустой → `UNKNOWN`; путь не берём —
  взрыв кардинальности. Корзины 0.5 мс … 10 с (`DefBuckets` начинаются с 5 мс, p50 Kotlin — 0.5 мс).
- `trackingWriter` общий для обоих middleware: `status` — первый `WriteHeader` (повторный `net/http`
  игнорирует), `Write` без `WriteHeader` → `200`; `0` = ответ не начат, в метрике считается `200`.
- Ограничения: `method` как есть (выдуманные методы — новые ряды); ответ, оборванный через `ErrAbortHandler`, в
  метрику не попадает.
- `/metrics` на том же порту, что API (как в Kotlin); в продакшене часто — отдельный служебный порт.
- Пул: `internal/pgmetrics.Collector` — свой `prometheus.Collector`: `Collect` на каждый запрос `/metrics` берёт
  `pool.Stat()` и отдаёт `MustNewConstMetric` (не `Gauge.Set` из горутины — свежие значения, без горутины).
  Метрики — таблица `{Desc, тип, func(*Stat) float64}`, префикс `pgxpool_`. Отдельный пакет: `store` про SQL.
  Тест на настоящем пуле (`pgtest`), `testutil.CollectAndLint` — соглашения имён.
- Чего нет по сравнению с Hikari: числа ждущих сейчас (косвенно — `rate(pgxpool_empty_acquires_total)`),
  перцентилей времени `Acquire` (только среднее: `rate(..._acquire_duration_seconds_total) / rate(..._acquires_total)`)
  и времени удержания соединения (можно через хуки пула — не делаем).
- Prometheus + Grafana в compose без профиля (`make db-up` и `make up`), версии образов как в Kotlin, порты на
  `127.0.0.1`, Grafana без логина. Истории графиков после `down` нет (без volume).
- Prometheus — **одна** цель `host.docker.internal:8088` (+ `extra_hosts: host-gateway` для Linux): при `make run`
  это процесс на хосте, при `make up` — опубликованный порт контейнера. Было две (`app:8088` + host): при
  `make up` обе `UP` на одно приложение → каждая `sum(...)` на дашборде удваивалась (пул 20 при max 10).
- В compose пул 10 (`pool_max_conns=10`), у `make run` — по умолчанию `max(4, NumCPU)` = 12; для сравнения
  графиков — дописать в `Makefile`.
- `go_goroutines` = ~10 фоновых (`main` в `select`, цикл `Accept`, сигналы, health check пула, keep-alive
  соединение Prometheus, служебные) + **2 на соединение клиента**: `conn.serve` (в ней же обработчик и SQL) и
  фоновое чтение сокета (отменяет `r.Context()`, если клиент ушёл). Замер: 3 воркера — 16, 25 — ~60. Точный
  состав — дамп `net/http/pprof` (9.5). В Kotlin вместо этого пул потоков Tomcat.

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

8.1 — `3ec1989`: SIGTERM/SIGHUP/INT дают «listening → shutting down → stopped», exit 0; `PORT=9095` работает;
занятый порт → `serve: listen tcp :9095: bind: address already in use`. Не прогнан сценарий «Shutdown ждёт
запрос в полёте» (заблокировать строку в `psql` через `BEGIN; SELECT ... FOR UPDATE`, послать POST, SIGTERM).
8.2 — `8805035`: образ 21.5 MB, `/health` из контейнера 200, `docker compose stop app` за ~0.2 с, Exited (0);
`make up`/`make down` и `make db-up` + `make run` проверены. Всё остановлено.

Мелочи отдельными коммитами:
- `Dockerfile`: строки сдвинуты на 2 пробела, нет перевода строки в конце;
- `main.go`: пустая строка перед `}` в `run`;
- `handler_test.go`: doc-комментарии у фейков и helper'ов (правило «без комментариев»);
- GoLand File Nesting: к правилу `.go` добавить суффикс `_internal_test.go`;
- SQL в `Update` одной строкой (~230 символов) — разбить на строки по смыслу;
- хвостовые пробелы (копирование из терминала) — `grep -rn '[[:space:]]$' --include='*.go' .`.

8.3a — `e1e1424`: `recoverPanics` + тесты; вручную `panic("boom")` в `health` → `500` problem+json и стек в логе,
без middleware — `Empty reply from server`. 8.3b (404/405) и 8.3c (лог запросов) выкинуты.

8.4a — `6f31e85` (`/metrics`), 8.4b — `2933f0d` (гистограмма, свой реестр), рефакторинг `internal/api` —
`c1c9139` (перенос без изменений кода, 76 тестов до и после), 8.4c — `ad1b0cb` (`pgmetrics`), 8.4d — `79cdf9c`
(Prometheus + Grafana, дашборд). Проверено вручную: метрики в `/metrics`, Targets в Prometheus, графики в Grafana
при `make run` и `make up`. Шаг 8.4 закрыт.

8.5a — без кода: `-race`, 20 000 сообщений, 25 воркеров — `DATA RACE` 0, зависших 0, `applied = logged = 20000`,
ракет медленнее стартовой скорости 0.

8.5b — прогоны 100 000 сообщений через `make run` (пул 12), скриншоты в `docs/` (`Load*`, `PgPool*`, `Goroutines*`,
`3Workers` / `25Workers`). С графиков: 3 воркера ~1 300 msg/s, p50/p95/p99 1.8/3.5/4.8 мс, пул 3 из 12, горутин 16;
25 воркеров ~2 500 msg/s, 8.6/22.5/24.5 мс, пул 12 из 12 весь прогон, горутин ~60. Не прислано: `time` и
SQL-проверки этих прогонов.
- С Kotlin **не сравнимо**: при `make run` каждый из ~5 SQL на сообщение идёт через проброс порта в VM Docker
  Desktop (p50 1.8 мс против 0.5 у Kotlin, у которого app в compose рядом с базой).
- В compose (`make up`) 25 воркеров держали ~5 650 msg/s (как Kotlin 5 600), через ~40 с — `EOF` у программы.
  Сервер жив (без рестартов и OOM), в логе пусто, все дошедшие запросы — `202`, `canceled_acquires` 0; горутины
  61 → 12 в момент обрыва — соединения клиента пропали, до обработчиков запросы не доходят. Программа сдалась на
  72 299 из 100 000 (15 ракет с дырами — недосланные сообщения, не баг). Гипотеза — проброс порта Docker Desktop.
  Проверить: `netstat` по `:8088` во время прогона (переиспользует ли программа соединения — `ESTABLISHED` ~25
  или тысячи `TIME_WAIT`), первые ошибки в выводе программы, повторяемость. У Kotlin на том же стенде ошибок не
  было (Tomcat закрывает keep-alive через 100 запросов, Go — нет) — разница серверов тоже возможна.
- Найден и исправлен баг дашборда: две цели Prometheus при `make up` удваивали `sum(...)` (см. «Метрики»). Цифры
  прогона 1 в compose до исправления удвоены.

8.7 — `d291bff`: `README.md`, скриншоты и `docs/Architecture.jpg`, `monitoring/prometheus.yml` с одной целью.
Цифры нагрузки в README приблизительные (с графиков), в Known issues — `EOF` в compose; ссылка на Kotlin
относительная (`../rockets`) — заменить на URL репозитория, если он публичный.

8.6a — `2e2e03a` (`golangci-lint`, `make lint`), `1cc8e06` (`gci`), `fbf73d7` (`revive`). Багов линтер не нашёл:
5 непроверенных ошибок, которые можно игнорировать, один `switch` и неиспользуемые параметры.
8.6b — `0277541` (полнота `switch`; проверено: без ветки `MissionChanged` `make lint` красный), `750a758` (`gosec`,
путь в логе паники через `%q`). 8.6c — `8f5b6d5`, `32d17ab` (тег action): CI зелёный, `lint` 53 с, `test` 42 с.
По желанию: снять лимит вывода (`issues: max-issues-per-linter: 0`, `max-same-issues: 0`) — по умолчанию не больше
трёх одинаковых замечаний, остальные скрыты.

9.1 — `BenchmarkParse`: 309 нс, 112 B, 5 аллокаций (`launchedWire`, три поля-указателя, `domain.Launched` в
интерфейсе).

9.5 — `make run`, 25 воркеров. CPU-профиль: занято 0.85 ядра из 12 (~7%), `parseMessageRequest` 0.6% — упираемся не
в процессор. Trace, 3 с на вариант (по одному замеру — цифры приблизительные):

| | Пул 12 | Пул 25 |
|---|---|---|
| Сообщений в секунду | 2 686 | 3 226 |
| Ожидание `Acquire` на сообщение | 4.7 мс | 0 |
| Ожидание Postgres на сообщение | 4.3 мс | 7.4 мс |
| Одно обращение в `LockOrCreate` | 0.59 мс | 1.68 мс |
| `Begin` / `Commit` | 0.53 / 0.92 мс | 0.64 / 1.25 мс |

- На сообщение ~7 обращений к базе, почти все по ~0.55 мс, даже `Begin` — похоже, платим за дорогу до базы
  (проброс порта Docker Desktop), а не за запросы.
- Больший пул дал ~+20%: очередь в основном переехала из пула в базу. Размер по умолчанию не меняем.
- Гипотеза, **не проверена**: рост `LockOrCreate` — очередь на `FOR UPDATE` одной ракеты. Проверить —
  `pg_stat_activity` (`wait_event_type = 'Lock'`) под нагрузкой. Если верна, поможет меньше обращений к базе:
  короче и запрос, и время удержания блокировки.

9.3 — ~10 млн входов за 20 с, ошибок нет. 9.4 — `domain`, `pgmetrics` 100%, `api` 98.6%, `codec` 98.5%, `store` 87.5%,
`service` 83.3%: непокрыты в основном ветки «база вернула ошибку», за процентом не гонимся. 9.7 — уязвимостей в
вызываемом коде 0; одна в модуле `x/crypto` (`openpgp`, GO-2026-5932) — его приводит `testcontainers`, в бинарник
не попадает. Модулей: в бинарнике 19, с тестами 60, в графе 159.

9.6 — `var version = "dev"` в `main.go`, `make build` подставляет `git describe --tags --always --dirty`. `dev` остаётся
при `make run` и в Docker: `.git` в `.dockerignore`, версию туда надо передавать через `ARG` (не сделано).

9.2 — `json.Unmarshal` против `json.NewDecoder(bytes.NewReader(...)).Decode` в `codec.Parse` (правка временная): 294 → 416 нс
(+41%), 112 → 600 B, 5 → 10 аллокаций. Есть байты — `Unmarshal` (ещё и ловит хвост после JSON), есть поток —
`Decoder`. На фоне ~9 мс запроса под нагрузкой разница незаметна.

10.1, 10.2 — `2c6b1ab`: страница на `GET /`, CI зелёный.

10.3a — `262296d`, 10.3b — `c3de98f`, 10.3c — `a3e67bc`, 10.4 — `9e7e42b`: сайт опубликован, запуск Pages 56 с.

**Шаги 1–10 закрыты.** По желанию: 8.3d (`slog`), мини-шаг `domain.Channel`, остальное — ниже.

Не решено по 4.2b:
- `writeBody`: сначала `json.Marshal`, потом заголовки и `Write` — тогда ошибка кодирования даёт `500`
  (константное тело, без рекурсии через `writeProblem`), как Spring до commit ответа; тест — `make(chan int)`.
- переименовать `rocketsResponse` → `rocketListResponse` (отличается от `rocketResponse` одной буквой).

Отложено:
- блокировка миграций от параллельного старта нескольких экземпляров (опция goose с session locker) — когда
  появится больше одного экземпляра `app` (например, `docker compose up --scale app=2` в 8.5);
- `413` вместо `400` для слишком большого тела — упражнение на `errors.As(err, &maxErr)`, по желанию;
- `EOF` у тестовой программы при 25 воркерах и app в compose (подробности — в 8.5b выше): `netstat` по `:8088`
  во время прогона, первые ошибки программы, повторяемость, сравнение с keep-alive Tomcat; потом переснять 8.5b
  в compose (`make up`, пул 10, сравнимо с Kotlin), заменить таблицу и скриншоты в README, убрать Known issue;
  с прогоном — `time` и SQL-проверки, кандидат в настройки — `GOMEMLIMIT`.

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
