# QuoteService

## 📖 Описание
QuoteService — сервис агрегации предложений от трёх условных провайдеров доставки (`alpha`, `beta`, `gamma`).  
Сервис принимает данные о посылке (откуда, куда, вес, размеры, приоритет) и возвращает список офферов с ценой и сроком доставки.  

Особенности:
- REST API (`/quotes`, `/providers`)
- Поддержка кэша (повторный запрос с теми же параметрами возвращается быстрее, с флагом `cache_hit=true`)
- Circuit Breaker для провайдеров (отключает временно «падающие» источники)
- Метрики успешных/ошибочных запросов
- Есть встроенные **mock-провайдеры** для локального запуска

---

## 🚀 Запуск

### Вариант 1. С мок-провайдерами (рекомендуется для проверки)
```bash
USE_MOCKS=1 go run ./cmd/quoteservice
```
👉 Поднимутся моки на портах 9001..9003 и сервис на 8080.

### Вариант 2. С реальными URL провайдеров

Нужно указать три переменные окружения:
```bash
export ALPHA_URL=http://host1:port
export BETA_URL=http://host2:port
export GAMMA_URL=http://host3:port
go run ./cmd/quoteservice
```

⸻

📡 API

1. Получение офферов — /quotes (POST)

Пример запроса:
```bash
curl -s -X POST http://localhost:8080/quotes \
  -H 'Content-Type: application/json' \
  -d '{
    "from_zip": "10115",
    "to_zip": "80331",
    "weight_kg": 2.3,
    "dimensions_cm": [20, 30, 10],
    "priority": "standard"
  }' | jq
```
Пример ответа:
```bash
{
  "offers": [
    {"provider":"alpha","price":8.5,"days":3,"currency":"EUR"},
    {"provider":"beta","price":9.1,"days":2,"currency":"EUR"},
    {"provider":"gamma","price":12.99,"days":2,"currency":"EUR"}
  ],
  "meta": {
    "cache_hit": false
  }
}
```
Повторный запрос с теми же данными:
```bash
"meta": { "cache_hit": true }
```

⸻

2. Статистика провайдеров — /providers (GET)

Пример запроса:
```bash
curl -s http://localhost:8080/providers | jq
```
Пример ответа:
```bash
{
  "alpha": {"ok_ratio": 1, "fail_count": 0, "circuit_open": false},
  "beta":  {"ok_ratio": 1, "fail_count": 0, "circuit_open": false},
  "gamma": {"ok_ratio": 1, "fail_count": 0, "circuit_open": false}
}
```

⸻

🔧 Проверка ошибок

Если данные некорректные (например, слишком короткий from_zip):
```bash
curl -s -X POST http://localhost:8080/quotes \
  -H 'Content-Type: application/json' \
  -d '{
    "from_zip": "1",
    "to_zip": "80331",
    "weight_kg": 2.3,
    "dimensions_cm": [20, 30, 10],
    "priority": "standard"
  }' | jq
```
Ответ:
```bash
422 "error": "validation"
```
⸻

🏎 Нагрузочное тестирование

Вариант 1. Параллельные curl
```bash
REQ='{"from_zip":"10115","to_zip":"80331","weight_kg":2.3,"dimensions_cm":[20,30,10],"priority":"standard"}'

for i in {1..100}; do
  curl -s -X POST http://localhost:8080/quotes \
    -H 'Content-Type: application/json' \
    -d "$REQ" &
done
wait
```
Вариант 2. Утилита hey
```bash
brew install hey
REQ='{"from_zip":"10115","to_zip":"80331","weight_kg":2.3,"dimensions_cm":[20,30,10],"priority":"standard"}'

hey -z 10s -c 50 -m POST -H 'Content-Type: application/json' -d "$REQ" http://localhost:8080/quotes
```
