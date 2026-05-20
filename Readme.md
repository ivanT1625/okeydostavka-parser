# 🛒 Парсер товаров для e-commerce сайтов

Парсер на Go для сбора информации о товарах и ценах с сайтов доставки продуктов.

## 🚀 Быстрый старт

### Требования

- Go 1.21+
- Docker (для запуска прокси-сервера)
- Интернет-соединение



### Установка зависимостей

```bash
  go mod download
```

### Сборка
```bash
    go build -v -o okeydostavka-parser.exe
```

### Запуск прокси
```bash
    # 1. Убедитесь, что конфиг прокси существует:
    mkdir -p proxy
    echo -e "log\nnserver 8.8.8.8\nproxy -p3128\nallow *" > proxy/3proxy.cfg
    
    # 2. Запустите 3proxy в Docker:
    docker-compose up -d
    
    # 3. Проверьте работу прокси:
    curl -x http://127.0.0.1:3128 https://httpbin.org/ip
```

### Запуск парсера

```bash
    # Основной режим: с прокси и сбором данных
    .\kuper-parser.exe ^
      -proxy="http://127.0.0.1:3128" ^
      -site="https://www.okeydostavka.ru" ^
      -cats="kislomolochnye,milk" ^
      -out="result.json"
    
    # Без прокси (только для отладки, некоторые сайты могут блокировать):
    .\kuper-parser.exe -site="https://www.okeydostavka.ru" -cats="milk" -headless=false
```


⚙️ Параметры командной строки

Флаг                   Описание                   Пример                       По умолчанию
-proxy             URL прокси-сервера       http://127.0.0.1:3128                 -
-site              Базовый URL сайта        https://www.okeydostavka.ru        https://www.okeydostavka.ru
-cats              Категории через запятую       kislomolochnye-produkty,konfety                    kislomolochnye-produkty,konfety
-out               Файл вывода                  result.json                    output.json
-headless   Режим без графического интерфейса    true/false                    true
-timeout           Таймаут запроса в секундах     120                           60
-delay          Задержка между запросами (мс)     2000                          1000



🏗️ Структура проекта

okeydostavka-parser/
├── config.go          # Конфигурация: флаги, env, валидация прокси
├── parser.go          # Инициализация chromedp, анти-детект настройки
├── scraper.go         # Логика парсинга: навигация, извлечение, нормализация
├── output.go          # Сохранение результатов: JSON, CSV
├── main.go            # Точка входа, оркестрация компонентов
├── go.mod/go.sum      # Зависимости проекта
├── docker-compose.yaml # Запуск 3proxy в Docker
├── proxy/
│   └── 3proxy.cfg     # Конфигурация прокси-сервера
└── README.md          # Документация