# System Monitoring Daemon

Демон для сбора и мониторинга системной статистики через gRPC.

## Описание

Демон собирает информацию о системе (load average, CPU, диски, сеть) и отправляет её клиентам через gRPC с использованием server-side streaming.

## Требования

- Go 1.21+
- Linux (Ubuntu 18.04+)
- protoc (для генерации protobuf кода)

## Установка

```bash
# Установка зависимостей
go mod download

# Генерация protobuf кода
make proto

# Сборка демона
make build

# Сборка клиента
make build-client
```

## Использование

### Запуск как обычная программа

```bash
# С портом по умолчанию (50051)
./bin/system-monitoring-daemon

# С указанием порта
./bin/system-monitoring-daemon -port 8080

# С конфигурационным файлом
./bin/system-monitoring-daemon -config config.json
```

### Запуск как systemd служба

```bash
# Копируем бинарник
sudo cp bin/system-monitoring-daemon /usr/local/bin/

# Создаем директорию для конфига
sudo mkdir -p /etc/system-monitoring
sudo cp config.example.json /etc/system-monitoring/config.json

# Копируем service файл
sudo cp system-monitoring.service /etc/systemd/system/

# Перезагружаем systemd
sudo systemctl daemon-reload

# Запускаем службу
sudo systemctl start system-monitoring

# Включаем автозапуск
sudo systemctl enable system-monitoring

# Проверяем статус
sudo systemctl status system-monitoring

# Просмотр логов
sudo journalctl -u system-monitoring -f
```

### Запуск в Docker

```bash
# Сборка образа
docker build -t system-monitoring:latest .

# Запуск контейнера
docker run -d \
  --name system-monitoring \
  --privileged \
  -p 50051:50051 \
  -v $(pwd)/config.example.json:/etc/system-monitoring/config.json:ro \
  system-monitoring:latest

# Или через docker-compose
docker-compose up -d

# Просмотр логов
docker logs -f system-monitoring-daemon
```

### Запуск клиента

```bash
# Подключение к демону
./bin/client -address localhost:50051 -interval 5 -window 15

# Только сетевая статистика
./bin/client -network -interval 5 -window 15
```

### Конфигурационный файл

Пример `config.json`:

```json
{
  "port": 50051,
  "enabled": {
    "load_average": true,
    "cpu": true,
    "disk": true,
    "network": true
  }
}
```

## Тестирование

```bash
# Запуск всех тестов
make test

# Запуск тестов с покрытием
make test-coverage

# Запуск тестов с race detector
make test-race
```

## Линтинг и проверка кода

```bash
# Установка линтера
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Запуск линтера
make lint

# Автоисправление проблем
make lint-fix

# Форматирование кода
make fmt

# Проверка с go vet
make vet

# Полная проверка (lint + vet + test)
make check
```

## CI/CD

Проект использует GitHub Actions для автоматической проверки:

- **Lint**: проверка кода линтером (golangci-lint)
- **Test**: запуск тестов на разных версиях Go (1.21, 1.22)
- **Build**: сборка для разных платформ (Linux, macOS, Windows)

CI запускается автоматически при push в ветки `main`/`dev` и при создании Pull Request.

Подробнее см. [CONTRIBUTING.md](CONTRIBUTING.md)

## Архитектура

- `internal/collector` - сборщики статистики (load average, CPU, disk, network)
- `internal/aggregator` - агрегация статистики за временное окно
- `internal/manager` - управление сборщиками
- `internal/server` - gRPC сервер
- `internal/config` - конфигурация
- `cmd/daemon` - основной демон
- `cmd/client` - клиент для отображения статистики

## Собираемая статистика

- **Load Average**: средняя загрузка системы (1min, 5min, 15min)
- **CPU**: процент использования в user mode, system mode, idle
- **Disk**: TPS, KB/s, информация о файловых системах (использовано MB, inode)
- **Network**: top talkers по протоколам и трафику, слушающие сокеты, статистика TCP соединений

## Лицензия

MIT

