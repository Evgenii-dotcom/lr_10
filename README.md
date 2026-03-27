# Лабораторная работа №10: Веб-разработка FastAPI (Python) vs Gin (Go)

**Студент:** Гуляев Евгений Александрович  
**Группа:** 221331  
**Вариант:** 5

---

## Выполненные задания

### Средней сложности

- **Задание 1** — Go Gin API с логированием и валидацией JSON
- **Задание 2** — FastAPI клиент, который вызывает Go API
- **Задание 3** — Graceful shutdown и Swagger/OpenAPI для Go и Python

### Повышенной сложности

- **Задание P1** — gRPC сервер на Go + клиент на Python
- **Задание P2** — Docker Compose для Go gRPC и Python FastAPI сервисов с общей сетью

---

## Инструкция по запуску

### 1. Задание 1 — Go Gin API

```bash
cd task-1-go-api
go run .
```

### 2. Задание 2 — FastAPI клиент
**Запуск Go сервера**
```bash
cd task-1-go-api
go run .
```

```bash
cd task-5-json-communication
uvicorn main:app --reload
```


### 3. Задание 3 — Graceful shutdown 

```bash
cd task-7-graceful-shutdown
go run main.go
uvicorn main:app
```
- Go Gin: Swagger UI доступен по адресу http://localhost:8080/swagger/index.html
- FastAPI: Документация доступна по адресу http://localhost:8000/docs
- Graceful shutdown проверяется при остановке сервера (Ctrl+C)

### 4. Задание P1 — gRPC Go + Python

**Запуск Go gRPC сервера**
``` bash
cd advanced-1-grpc/go-server
go run .
``` 
**Запуск Python клиента**
``` bash
cd advanced-1-grpc/python-service
python client.py 
```

### 5. Задание P2 — Docker Compose Go + Python
``` bash
cd advanced-5-docker
docker-compose build
docker-compose up
```
    