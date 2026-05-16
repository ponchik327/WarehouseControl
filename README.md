# WarehouseControl

Сервис учёта товаров на складе с полной историей изменений и разграничением доступа по ролям.

## Быстрый старт

1. Скопируйте `.env.example` в `.env` и при необходимости поменяйте секреты.
2. Поднимите все контейнеры:
   ```bash
   make up
   ```
3. Откройте `http://localhost:8080` в браузере. Войдите под одним из заранее заведённых пользователей:
   - `admin` / `admin` — полный доступ
   - `manager` / `manager` — создание и редактирование товаров
   - `viewer` / `viewer` — только просмотр
4. Посмотреть логи сервиса:
   ```bash
   make logs
   ```
5. Остановить контейнеры:
   ```bash
   make down            # тома базы сохраняются
   make down-volumes    # тома базы удаляются
   ```

Другие полезные команды:

- `make install` — установить `golangci-lint` и `mockery` в `$GOPATH/bin`.
- `make lint` — запустить линтер.
- `make test-unit` — запустить юнит-тесты.
- `make test-integration` — запустить интеграционные тесты (через testcontainers, требуется Docker).
- `make mocks` — перегенерировать моки из интерфейсов.

## Конфигурация

Сервис при старте читает два файла:

- `config.yaml` — несекретные настройки. Лежит в репозитории.
- `.env` — секреты и значения, зависящие от окружения. В репозитории не хранится. Шаблон — `.env.example`.

Переменные окружения переопределяют значения из `config.yaml`.

### `config.yaml`

| Ключ | Описание |
| --- | --- |
| `app.name` | имя сервиса в логах |
| `app.env` | окружение (`dev`, `prod`) |
| `server.host` | адрес для bind |
| `server.port` | порт для bind |
| `server.read_timeout` | таймаут чтения HTTP |
| `server.write_timeout` | таймаут записи HTTP |
| `server.idle_timeout` | таймаут простоя HTTP |
| `server.shutdown_timeout` | дедлайн graceful shutdown |
| `postgres.max_pool_size` | максимальный размер пула pgx |
| `postgres.max_conn_attempts` | количество попыток при первом подключении |
| `postgres.base_retry_delay` | начальная задержка между попытками подключения |
| `postgres.max_retry_delay` | максимальная задержка между попытками подключения |
| `jwt.ttl` | время жизни токена |
| `jwt.issuer` | значение claim `iss` |
| `logger.level` | `debug`, `info`, `warn`, `error` |
| `logger.engine` | `slog`, `zap`, `zerolog`, `logrus` |

### `.env`

| Переменная | Описание |
| --- | --- |
| `POSTGRES_HOST` | хост базы |
| `POSTGRES_PORT` | порт базы |
| `POSTGRES_USER` | пользователь базы |
| `POSTGRES_PASSWORD` | пароль базы |
| `POSTGRES_DB` | имя базы |
| `JWT_SECRET` | HMAC-секрет для подписи токенов |

## API

Все эндпоинты возвращают JSON. Защищённые эндпоинты требуют заголовок `Authorization: Bearer <token>`.

### Аутентификация

| Метод | Путь | Роли | Описание |
| --- | --- | --- | --- |
| `POST` | `/api/login` | публичный | обмен логина и пароля на JWT |
| `GET` | `/api/me` | любой авторизованный | данные текущего пользователя |

Тело запроса для логина:
```json
{"username": "admin", "password": "admin"}
```

Ответ:
```json
{"token": "<jwt>", "user": {"id": "...", "username": "admin", "role": "admin", ...}}
```

### Товары

| Метод | Путь | Роли | Описание |
| --- | --- | --- | --- |
| `GET` | `/api/items` | admin, manager, viewer | список товаров |
| `GET` | `/api/items/{id}` | admin, manager, viewer | получить один товар |
| `POST` | `/api/items` | admin, manager | создать товар |
| `PUT` | `/api/items/{id}` | admin, manager | обновить товар |
| `DELETE` | `/api/items/{id}` | admin | удалить товар |

Тело товара:
```json
{"name": "Widget", "description": "", "quantity": 10, "price": 1.5}
```

### История

| Метод | Путь | Роли | Описание |
| --- | --- | --- | --- |
| `GET` | `/api/history` | любой авторизованный | список записей истории с фильтрами |
| `GET` | `/api/history.csv` | любой авторизованный | те же данные в формате CSV |

Параметры запроса:

| Имя | Тип | Описание |
| --- | --- | --- |
| `item_id` | UUID | фильтр по товару |
| `actor_id` | UUID | фильтр по пользователю |
| `action` | `INSERT`, `UPDATE`, `DELETE` | фильтр по типу действия |
| `from` | timestamp RFC3339 | начало диапазона |
| `to` | timestamp RFC3339 | конец диапазона |
| `limit` | int | размер страницы, по умолчанию 200, максимум 1000 |
| `offset` | int | смещение для пагинации |

Записи в историю кладёт триггер Postgres на таблице `items`. Для `UPDATE` в поле `changes` (JSONB) лежат только изменённые поля в виде `{"field": {"old": ..., "new": ...}}`. Для `INSERT` и `DELETE` там полный снимок строки.

### Health-check

| Метод | Путь | Роли | Описание |
| --- | --- | --- | --- |
| `GET` | `/api/health` | публичный | проверка сервиса |
