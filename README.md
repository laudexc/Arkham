# Arkham

Локальный журнал партии в настольные «Ужасы Аркхэма» (2-е издание).

## Запуск в браузере

Откройте терминал в папке проекта и выберите один из способов. Команды запуска одинаковы для PowerShell и CMD на Windows, а также для Bash и Zsh на Linux и macOS.

### Через Docker Compose — с сохранением партий

Запустите Docker и выполните:

```sh
docker compose up --build
```

Docker Compose сам запустит PostgreSQL. Порты `8081` и `5432` должны быть свободны.

Чтобы остановить приложение, нажмите **Ctrl+C**, затем выполните `docker compose down`. Партии сохранятся в томе Docker.

### Через Go — для быстрой пробы

Нужен Go 1.26.2 или новее.

```sh
go run ./cmd/arkham-server
```

По умолчанию партии хранятся в памяти до остановки сервера (**Ctrl+C**).

## Первая партия

После запуска любым способом откройте [localhost:8081](http://localhost:8081). В разделе **Новая сессия** введите название партии, ID Древнего `base/azathoth` и имя сыщика `Amanda Sharpe`. Нажмите **Создать стол**.

## HTTP API

Выполняйте запросы в отдельном терминале, пока сервер запущен. В Bash и Zsh используйте `curl`, в PowerShell и CMD — `curl.exe` с теми же аргументами.

```sh
curl -f http://localhost:8081/healthz
curl -f http://localhost:8081/api/v1/sessions
```

Первая команда проверяет доступность сервера, вторая выводит список партий.

Чтобы создать партию через API, сохраните этот JSON в файл `session.json` в текущей папке:

```json
{
  "name": "Demo game",
  "ancient_one_id": "base/azathoth",
  "investigator_names": ["Amanda Sharpe"]
}
```

```sh
curl -f -H "Content-Type: application/json" --data-binary "@session.json" http://localhost:8081/api/v1/sessions
```

Скопируйте ID партии из ответа и подставьте его вместо `SESSION_ID`. Команды ниже показывают состояние партии, начинают её и переводят в следующую фазу.

```sh
curl -f http://localhost:8081/api/v1/sessions/SESSION_ID
curl -f -X POST http://localhost:8081/api/v1/sessions/SESSION_ID/start
curl -f -X POST http://localhost:8081/api/v1/sessions/SESSION_ID/advance
```

## Консоль и тесты

```sh
go run ./cmd/arkham-cli help
go test ./...
```
