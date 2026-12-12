# payments

Сервис сгенерирован с помощью [Go Service Platform](https://github.com/Blond-beard-catboy/go-service-platform).

Это пример Go-микросервиса с PostgreSQL, JSON-логированием, метриками Prometheus, Docker Compose, Kubernetes/Kustomize, Grafana, централизованным логированием через Loki и Alloy и GitHub Actions CI.

## Локальный запуск

Требования: Go 1.25+, Docker Engine, Docker Compose v2, curl и jq.

```bash
cp .env.example .env
docker compose up --build -d
./scripts/smoke-test.sh
```

Стандартные адреса:

| Компонент | Адрес |
|---|---|
| API | http://127.0.0.1:8080 |
| Prometheus | http://127.0.0.1:9090 |
| Grafana | http://127.0.0.1:3000 |
| Loki | http://127.0.0.1:3100 |
| Alloy readiness | http://127.0.0.1:12345/-/ready |

Для Grafana используется пользователь `admin` и значение `GRAFANA_ADMIN_PASSWORD` из локального файла `.env`. Не коммить этот файл и не используй демонстрационные пароли в реальных окружениях.

Если порты заняты другими сервисами, измени host-порты в `.env` перед запуском.

Остановить Compose-стек, сохранив данные:

```bash
docker compose down
```

Команда `docker compose down -v` дополнительно удаляет тома с данными PostgreSQL и мониторинга.

## HTTP API

| Метод | Endpoint | Назначение |
|---|---|---|
| GET | `/healthz` | Проверка жизнеспособности процесса |
| GET | `/readyz` | Проверка готовности и подключения к PostgreSQL |
| GET | `/api/v1/info` | Информация о сервисе |
| GET | `/api/v1/records` | Получение списка записей |
| POST | `/api/v1/records` | Создание записи |
| GET | `/metrics` | Метрики Prometheus |

Примеры запросов:

```bash
curl -i http://127.0.0.1:8080/healthz
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:8080/api/v1/info
curl -i http://127.0.0.1:8080/api/v1/records

curl -i -X POST http://127.0.0.1:8080/api/v1/records \
  -H 'Content-Type: application/json' \
  -d '{"name":"first record"}'

curl -i http://127.0.0.1:8080/metrics
```

Маршрут `/` не является веб-страницей: это backend API. Для проверки сервиса используй перечисленные endpoints.

Структурированные JSON-логи приложения:

```bash
docker compose logs -f api
```

## Тесты и проверки

```bash
make test
make lint
go test -race -count=1 ./...
go vet ./...
docker compose config -q
kubectl kustomize deploy/kubernetes >/dev/null
bash -n scripts/*.sh
```

Интеграционный тест PostgreSQL использует переменную `TEST_DATABASE_URL` и создаёт/удаляет отдельную временную схему. Указывай только выделенную тестовую базу данных.

## Kubernetes и Minikube

Образ приложения должен быть собран и загружен в Minikube. Перед применением Kustomize создай namespace и Kubernetes Secret. Используй собственные пароли; значения ниже предназначены только для локальной лаборатории.

```bash
docker build -t payments:local .
minikube image load payments:local

kubectl apply -f deploy/kubernetes/namespace.yaml
kubectl create secret generic payments-db -n payments \
  --from-literal=username=payments \
  --from-literal=password='change-this-local-password' \
  --from-literal=database=payments \
  --from-literal=admin-password='change-this-grafana-password'

kubectl apply -k deploy/kubernetes
kubectl rollout status statefulset/payments-postgres -n payments
kubectl rollout status deployment/payments-api -n payments
kubectl rollout status deployment/payments-prometheus -n payments
kubectl rollout status deployment/payments-loki -n payments
kubectl rollout status deployment/payments-alloy -n payments
kubectl rollout status deployment/payments-grafana -n payments

./scripts/kubernetes-smoke-test.sh
```

В текущем локальном окружении `payments` использует следующие NodePort:

| Компонент | Адрес |
|---|---|
| API | `http://$(minikube ip):30082` |
| Prometheus | `http://$(minikube ip):30091` |
| Loki | `http://$(minikube ip):30101` |
| Grafana | `http://$(minikube ip):30302` |

Эти порты выделены для данного локального развёртывания, чтобы не конфликтовать с namespace `notifications`. При переносе в другой кластер проверь и при необходимости измени NodePort.

Проверить состояние ресурсов:

```bash
kubectl get pods -n payments -o wide
kubectl get services -n payments
kubectl get pvc -n payments
```

Удалить только окружение payments:

```bash
kubectl delete namespace payments
```

Удаление namespace удалит PVC и демонстрационные данные. Для production дополнительно настрой внешний менеджер секретов, StorageClass, TLS/Ingress, политики ресурсов, резервное копирование и доставку уведомлений об алертах.

## Что входит в шаблон сервиса

- Структурированные JSON-логи с именем сервиса и контекстом HTTP-запроса.
- Метрики Prometheus: количество запросов и гистограмма задержек с ограниченным набором route labels.
- Liveness не зависит от PostgreSQL; readiness проверяет доступность базы.
- Docker Compose запускает API, PostgreSQL, ограниченный Docker Socket Proxy, Prometheus, Grafana, Loki и Alloy.
- Kubernetes использует Deployment для stateless API и StatefulSet с PVC для PostgreSQL.
- Grafana автоматически подключает источники Prometheus и Loki и загружает dashboard сервиса.
- GitHub Actions выполняет форматирование Go, vet, тесты с race detector и сборку Docker-образа.

Это демонстрационный стартовый сервис, а не полностью управляемая production-платформа. Замени примерный endpoint `records` бизнес-логикой своего приложения.
