# Руководство по разработке

## Установка инструментов

### Линтер

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Protobuf компилятор

```bash
# Ubuntu/Debian
sudo apt-get install protobuf-compiler

# macOS
brew install protobuf

# Или через snap
snap install protoc
```

### Protobuf плагины для Go

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## Рабочий процесс

### Перед коммитом

1. **Форматирование кода:**
   ```bash
   make fmt
   ```

2. **Линтинг:**
   ```bash
   make lint
   ```

3. **Проверка с go vet:**
   ```bash
   make vet
   ```

4. **Запуск тестов:**
   ```bash
   make test
   ```

5. **Полная проверка:**
   ```bash
   make check
   ```

### Генерация protobuf

После изменения `proto/stats.proto`:

```bash
make proto
```

### Запуск тестов

```bash
# Все тесты
make test

# С покрытием
make test-coverage

# С race detector
make test-race
```

## CI/CD

Проект использует GitHub Actions для автоматической проверки:

- **Lint**: проверка кода линтером
- **Test**: запуск тестов на разных версиях Go
- **Build**: сборка для разных платформ (Linux, macOS, Windows)

CI запускается автоматически при:
- Push в ветки `main` и `dev`
- Создании Pull Request

## Стандарты кода

- Используйте `gofmt` или `gofumpt` для форматирования
- Следуйте рекомендациям `golangci-lint`
- Покрытие тестами должно быть > 60%
- Все публичные функции должны иметь комментарии

