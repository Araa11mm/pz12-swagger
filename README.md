# ПЗ12 — Swagger UI и автоматическая генерация документации

Нерсисян Арам Овикович, группа ЭФМО-01-26, РТУ МИРЭА.

Проект продолжает ПЗ11: CRUD для заметок на Go с chi, слоями handler → service → repository и хранилищем в памяти. В ПЗ12 добавлены аннотации всех пяти CRUD-операций, модели запросов, Swagger UI и скрипт обновления документации.

## Установка и запуск

В PowerShell из корня проекта:

```powershell
go mod download
go install github.com/swaggo/swag/cmd/swag@v1.16.6
.\scripts\generate-docs.cmd
go mod tidy
go fmt ./...
go vet ./...
go test -count=1 ./...
$env:APP_ADDR = ":8083"
go run ./cmd/api
```

Откройте `http://localhost:8083/docs`. Сервер перенаправит на `/docs/index.html`. Спецификация загружается с `/docs/doc.json`; JS и CSS Swagger UI входят в зависимости и раздаются локально.

`APP_ADDR` по умолчанию равна `:8083`. `.env.example` показывает настройку; приложение читает переменные окружения, автоматической загрузки `.env` нет. Ctrl + C завершает сервер. Данные и счётчик ID находятся в памяти и сбрасываются после перезапуска.

## Подход и форматы

Использован code-first: источником документации являются комментарии в `cmd/api/main.go`, аннотации над HTTP-обработчиками и типы из `internal/core/note.go`. Сгенерированные файлы вручную не редактируются.

Используемый стабильный `swag` из модуля `github.com/swaggo/swag v1.16.6` генерирует **Swagger 2.0 (OpenAPI 2.0)**. Это соответствует выбранному в методичке инструменту; сгенерированный документ не является OpenAPI 3.0.3. Файл `api/openapi.yaml` из ПЗ11 заменён экспортом текущей автогенерации. Имя файла не определяет версию стандарта: её указывает поле `swagger: "2.0"`.

У этой сборки команда `swag --version` выводит строку `v1.16.4`. Фактическую версию модуля показывает информация о сборке:

```powershell
go version -m "$(go env GOPATH)\bin\swag.exe"
```

Скрипт находит генератор через `go env GOBIN` или `go env GOPATH`, проверяет версию модуля v1.16.6, запускает генерацию и копирует `docs/swagger.yaml` в `api/openapi.yaml`. Он не требует добавлять `go/bin` в PATH.

## Обновление документации

После изменения маршрутов, моделей или аннотаций выполните:

```powershell
.\scripts\generate-docs.cmd
go test -count=1 ./...
```

Команда генератора, которую вызывает скрипт:

```powershell
& "$(go env GOPATH)\bin\swag.exe" init -g main.go -d ./cmd/api,./internal/http,./internal/core --parseInternal --generatedTime=false -o ./docs --outputTypes go,json,yaml
```

Если документация изменилась во время работы сервера, остановите его и запустите заново: пакет `docs` встраивается при сборке. Сохраните изменения исходников, `docs/` и `api/openapi.yaml` в одном коммите. Список операций Swagger проверяется тестом; при изменении контракта нужно обновлять аннотации и соответствующие проверки.

## Структура

```text
cmd/api/main.go                        запуск, метаданные Swagger
internal/core/note.go                   Note, NoteCreate, NoteUpdate, ErrorResponse
internal/core/service/note_service.go   правила обработки
internal/repo/note_mem.go               хранилище с sync.RWMutex
internal/http/handlers/notes.go         CRUD и Swagger-аннотации
internal/http/router.go                маршруты API и Swagger UI
internal/http/router_test.go           тесты CRUD и ошибочных запросов
internal/http/swagger_test.go          UI, спецификация и модели
internal/repo/note_mem_test.go          параллельность и копирование данных
scripts/generate-docs.cmd              повторяемая генерация на Windows
docs/docs.go                          сгенерированный пакет, импортируется роутером
docs/swagger.json                     сгенерированная спецификация
docs/swagger.yaml                     сгенерированная спецификация YAML
api/openapi.yaml                      экспорт docs/swagger.yaml
```

В комментариях `@BasePath /api/v1` задаёт общий префикс, поэтому `@Router` содержит `/notes` и `/notes/{id}`. Host не закреплён в спецификации: UI вызывает API на том же сервере, с которого загружена документация.

## Маршруты и данные

| Метод | Путь | Результат |
| --- | --- | --- |
| GET | `/health` | 200, состояние приложения |
| GET | `/docs` | переход на Swagger UI |
| GET | `/docs/doc.json` | спецификация Swagger 2.0 |
| GET | `/api/v1/notes` | 200, массив заметок |
| POST | `/api/v1/notes` | 201, заметка и Location |
| GET | `/api/v1/notes/{id}` | 200, заметка |
| PATCH | `/api/v1/notes/{id}` | 200, обновлённая заметка |
| DELETE | `/api/v1/notes/{id}` | 204, без тела |

В UI описаны пять CRUD-операций группы `notes`. Служебный `/health` проверяется отдельно. Модели: `Note` — ответ, `NoteCreate` — тело создания, `NoteUpdate` — частичное обновление, `ErrorResponse` — ошибка.

Заголовок после удаления пробелов по краям должен содержать 1–200 символов Unicode. Содержимое можно оставить пустым. PATCH изменяет только переданные ненулевые поля: `null` сохраняет значение, пустой `content` очищает его. Нужно хотя бы одно ненулевое поле. Сервер назначает ID и `createdAt`; PATCH сохраняет `createdAt` и задаёт `updatedAt`.

Для POST и PATCH нужен `Content-Type: application/json`. Неизвестные поля и некорректный JSON отклоняются; максимальное тело — 1 МиБ. Ответы содержат JSON и `Cache-Control: no-store`; DELETE 204 не имеет тела. Ошибки: 400 — неверные данные/ID, 404 — заметка не найдена, 415 — неверный Content-Type, 500 — внутренняя ошибка. Список отсортирован по ID, без фильтрации и пагинации.

## Проверка через Swagger UI

1. POST `/notes`: `Try it out` → тело с `title` и `content` → `Execute`; ожидается 201 и Location.
2. GET `/notes`: получить массив с созданной заметкой, код 200.
3. GET `/notes/{id}`: подставить ID, ожидается 200.
4. PATCH `/notes/{id}`: передать только `{"content":"Updated content"}`, ожидается 200 с прежними `title`, `createdAt` и новым `updatedAt`.
5. DELETE `/notes/{id}`: ожидается 204 без тела.
6. Повторный GET удалённого ID: ожидается 404.

## Тесты и сборка

```powershell
go vet ./...
go test -count=1 ./...
go build -o pz12-swagger.exe ./cmd/api
```

Сохранены тесты ПЗ11: CRUD, некорректные запросы, граница Unicode, конкурентные создания/обновления и защита данных от изменения через указатели. Добавлена проверка `/docs`, HTML, локального CSS, JSON-спецификации, пяти операций и моделей. Отдельная проверка `required` подтверждает обязательность заголовка в документации создания.
