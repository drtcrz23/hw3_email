# Руководство по тестированию HW3 Service Mesh

## Тестирование HW2 компонентов (базовая функциональность)

### 1. Проверка здоровья сервисов

```bash
curl http://localhost:8080/health

curl http://localhost:8080/api/notes

curl -k https://localhost/api/notes
```

### 2. Создание заметки через

```bash
curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"test1","description":"Первая тестовая заметка"}'

curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"test2","description":"Вторая тестовая заметка"}'

curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"test3","description":"Третья тестовая заметка"}'
```

### 3. Получение списка заметок

```bash
curl http://localhost:8080/api/notes

curl -k https://localhost/api/notes
```

### 4. Получение конкретной заметки

```bash
curl http://localhost:8080/api/notes/test1

curl -k https://localhost/api/notes/test1
```

### 5. Обновление заметки

```bash
curl -X PUT http://localhost:8080/api/notes/test1 \
  -H "Content-Type: application/json" \
  -d '{"description":"Обновленное описание заметки"}'

curl http://localhost:8080/api/notes/test1
```

### 6. Удаление заметки

```bash
curl -X DELETE http://localhost:8080/api/notes/test3

curl http://localhost:8080/api/notes
```

### 7. Тестирование через gRPC клиент

```bash
cd client
go run main.go
```

Это создаст 3 заметки через gRPC и выведет список всех заметок.

---

## Тестирование HW3 компонентов (Service Mesh)

### 1. Проверка side-car proxy (HTTPS Everywhere)

#### Проверка health через side-car:

```bash
# notes1 через side-car (HTTPS)
curl -k https://localhost:8443/health

# notes2 через side-car (HTTPS)
curl -k https://localhost:8444/health

# notes3 через side-car (HTTPS)
curl -k https://localhost:8445/health

# email-service через side-car (HTTPS)
curl -k https://localhost:8446/health
```

#### Создание заметки через side-car (HTTPS):

```bash
# Создать заметку через notes1 side-car
curl -k -X POST https://localhost:8443/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"sidecar-test1","description":"Заметка через side-car HTTPS"}'

# Получить список через side-car
curl -k https://localhost:8443/api/notes

# Попробовать через другой side-car (notes2)
curl -k https://localhost:8444/api/notes
```

**Важно**: Все запросы идут через HTTPS, но сами сервисы работают по HTTP без изменений!

### 2. Тестирование email-service

#### Проверка доступности email-service:

```bash
curl http://localhost:8080/api/send

curl -k https://localhost:8446/health
```

#### Отправка заметки по email:

**Шаг 1**: Создайте заметку (если еще не создана):
```bash
curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"email-test","description":"Заметка для отправки по email"}'
```

**Шаг 2**: Отправьте заметку по email через email-service:

```bash
# Через HTTP (если email-service доступен через LB)
# Или напрямую (нужно проверить, доступен ли email-service через LB)

curl -k -X POST https://localhost:8446/api/send \
  -H "Content-Type: application/json" \
  -d '{"note_id":"email-test"}'
```

**Шаг 3**: Проверьте логи email-service:
```bash
docker compose logs email-service
```

сообщения вида:
```
[EMAIL] Sending note to notes@example.com: ID=email-test, Description=...
[EMAIL] Note sent successfully to notes@example.com
```

### 3. Тестирование side-car orchestrator

#### Проверка здоровья orchestrator:

```bash
curl http://localhost:9090/health
```

#### Регистрация нового сервиса:

```bash
curl -X POST http://localhost:9090/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-custom-service",
    "target": "my-service",
    "https_port": "8447",
    "http_port": "8000"
  }'
```

Ответ должен быть:
```json
{"status":"ok","config":"/sidecar-configs/my-custom-service.sh"}
```

#### Получение сгенерированного конфига:

```bash
curl http://localhost:9090/api/config/my-custom-service
```

Вывод будет скриптом для запуска side-car:
```bash
#!/bin/sh
exec /sidecar \
  -listen :8447 \
  -target my-service:8000 \
  -cert /certs/server.crt \
  -key /certs/server.key \
  -service my-custom-service
```

#### Проверка сгенерированных конфигов:

```bash
ls -la sidecar-configs/

cat sidecar-configs/my-custom-service.sh
```

---

## Полный сценарий тестирования (end-to-end)

### Сценарий 1: Создание и отправка заметки по email

```bash
curl -X POST http://localhost:8080/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"e2e-test","description":"End-to-end тестовая заметка"}'

curl http://localhost:8080/api/notes/e2e-test

curl -k -X POST https://localhost:8446/api/send \
  -H "Content-Type: application/json" \
  -d '{"note_id":"e2e-test"}'

docker compose logs email-service | tail -5
```

### Сценарий 2: HTTPS Everywhere - работа через side-car

```bash
# 1. Создать заметку через side-car (HTTPS)
curl -k -X POST https://localhost:8443/api/notes \
  -H "Content-Type: application/json" \
  -d '{"id":"https-test","description":"Заметка через HTTPS side-car"}'

# 2. Получить заметку через другой side-car (HTTPS)
curl -k https://localhost:8444/api/notes/https-test

# 3. Обновить через третий side-car (HTTPS)
curl -k -X PUT https://localhost:8445/api/notes/https-test \
  -H "Content-Type: application/json" \
  -d '{"description":"Обновлено через HTTPS side-car"}'

# 4. Проверить изменения
curl -k https://localhost:8443/api/notes/https-test
```

### Сценарий 3: Load Balancer + Side-car

```bash
# 1. Создать несколько заметок через LB
for i in {1..5}; do
  curl -X POST http://localhost:8080/api/notes \
    -H "Content-Type: application/json" \
    -d "{\"id\":\"lb-test$i\",\"description\":\"Заметка $i через LB\"}"
done

# 2. Получить список через side-car (HTTPS)
curl -k https://localhost:8443/api/notes | jq '.[] | select(.id | startswith("lb-test"))'

# 3. Отправить одну из заметок по email
curl -k -X POST https://localhost:8446/api/send \
  -H "Content-Type: application/json" \
  -d '{"note_id":"lb-test3"}'
```
