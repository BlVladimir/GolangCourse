# Catalog Service


## API

| Метод | Endpoint | Описание |
|---|---|---|
| GET | `/load-movies?from=N&to=M` | JSON-массив фильмов с id в диапазоне `[N; M]` |
| GET | `/last-movie` | JSON-объект фильма с максимальным id |
| GET | `/search?q=...` | JSON-массив фильмов, найденных по поисковому запросу |
| GET | `/swagger/index.html` | Swagger UI |

gRPC на порту `9090` (если `GRPC_ADDR` не переопределён): методы `LoadMovies`, `GetLastMovie`.

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---|---|
| `MOVIE_BASE_URL` | `https://homeworksite.site` | Базовый URL стенда. Фильм с id запрашивается по `{MOVIE_BASE_URL}/{id}/info.0.json` |
| `HTTP_ADDR` | `:8080` | Адрес HTTP-сервера |
| `GRPC_ADDR` | `:9090` | Адрес gRPC-сервера |
| `DATABASE_URL` | — | DSN подключения к PostgreSQL (обязательно) |
| `REDIS_ADDR` | — | Адрес Redis `host:port` (обязательно) |
| `WORKERS` | `10` | Количество воркеров при синхронизации |
| `TIMEOUT` | `5s` | Таймаут одного HTTP-запроса к стенду |

Значения из окружения имеют приоритет над дефолтами. Сервис запускается **без обязательных CLI-аргументов**.

## Docker Compose

Compose поднимает три сервиса: `catalog-service`, `postgres`, `redis`.

### Запуск

```bash
docker compose up --build
```

При старте:
1. Приложение применяет SQL-миграции к PostgreSQL.
2. Синхронизирует каталог со стенда — загружает фильмы, которых ещё нет в БД.
3. Строит поисковый индекс в Redis.
4. Запускает HTTP и gRPC серверы.

Первый запуск может занять несколько минут (зависит от количества фильмов на стенде и количества воркеров).

### Адрес API

- HTTP: **http://localhost:8080**
- Swagger: **http://localhost:8080/swagger/index.html**
- gRPC: **localhost:9090**

### Переопределение `MOVIE_BASE_URL`

```bash
MOVIE_BASE_URL=http://localhost:8000 docker compose up --build
```

### Проверка

```bash
curl 'http://localhost:8080/load-movies?from=1&to=3' | jq
curl 'http://localhost:8080/last-movie' | jq
curl 'http://localhost:8080/search?q=solaris' | jq
curl -o /dev/null -w "%{http_code}\n" 'http://localhost:8080/load-movies?from=3&to=1'   # 400
curl -o /dev/null -w "%{http_code}\n" 'http://localhost:8080/swagger/index.html'         # 200
```

### Остановка

```bash
docker compose down        # контейнеры остановлены, данные PostgreSQL и Redis сохраняются в volumes
docker compose down -v     # контейнеры и volumes удалены, данные потеряны
```

## Kubernetes

### Предварительная подготовка

Кластер (любой — minikube, kind, Docker Desktop Kubernetes). Пример для minikube:

```bash
minikube start --driver=docker
```

Собрать образ и загрузить в кластер:

```bash
docker build -t catalog-service:latest .

# для minikube
minikube image load catalog-service:latest
```

### Применение манифестов

```bash
kubectl apply -f k8s/
```

Создаются:
- `ConfigMap/catalog-config` — не-секретные настройки (`MOVIE_BASE_URL`, `HTTP_ADDR`)
- `Secret/catalog-secret` — DSN PostgreSQL, адрес Redis
- `Deployment/catalog-service` — приложение, `replicas: 2`, readiness/liveness probes, resource requests/limits
- `Service/catalog-service` — NodePort, selector `app: catalog-service`
- `Deployment/postgres` + `Service/postgres`
- `Deployment/redis` + `Service/redis`

### Доступ к API

```bash
# проброс порта
kubectl port-forward svc/catalog-service 8080:80 &
curl 'http://localhost:8080/last-movie' | jq
```

### Изменение числа реплик

```bash
# увеличить до 3
kubectl scale deployment catalog-service --replicas=3
kubectl get pods -l app=catalog-service

# уменьшить обратно до 2
kubectl scale deployment catalog-service --replicas=2
```

### Проверка при двух готовых репликах

```bash
$ kubectl get pods -l app=catalog-service
NAME                               READY   STATUS    RESTARTS   AGE
catalog-service-66cdc4d578-92vgb   1/1     Running   0          5m
catalog-service-66cdc4d578-c8n4p   1/1     Running   0          5m

$ kubectl get deployment catalog-service
NAME              READY   UP-TO-DATE   AVAILABLE   AGE
catalog-service   2/2     2            2           5m

$ curl 'http://localhost:8080/last-movie'
{"id":200,"title":"One Night with the King","year":2006,"director":"Michael O. Sajbel"}

$ curl 'http://localhost:8080/search?q=solaris'
[{"id":1,"title":"Solaris","year":1972,"director":"Andrei Tarkovsky"}]
```

### Остановка

```bash
kubectl delete -f k8s/
```

### Удаление кластера

```bash
minikube delete      # для minikube
```

## Тесты

```bash
# Весь проект с покрытием
go test -coverpkg=./... -coverprofile=coverage.out ./...

# Итоговый процент
go tool cover -func=coverage.out | tail -1

# Unit-тесты
go test ./internal/usecase/ ./internal/handler/http_api/ ./internal/handler/grpc_api/ ./internal/domain/ ./internal/config/

# Integration-тесты
go test ./internal/adapter/postgres/ ./internal/adapter/redis_searcher/ ./internal/adapter/filmstand/
```

## Веб-интерфейс

- **Поиск**: <http://localhost:8080/> — форма с полем `q`
- **Результаты**: <http://localhost:8080/results?q=solaris>

Примеры запросов:
- `http://localhost:8080/results?q=Solaris` — по названию
- `http://localhost:8080/results?q=Tarkovsky` — по режиссёру
- `http://localhost:8080/results?q=xyzzy` — пустой результат с сообщением

Видео работы:
https://drive.google.com/file/d/1DfTR-YShZCgTYw27M2UHxYt0A6z8LSvG/view?usp=drive_link