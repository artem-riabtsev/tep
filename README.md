# Config Analyzer

Утилита для анализа конфигурационных файлов (JSON/YAML) на наличие опасных настроек.

## Быстрый старт

```bash
# Сборка
go build -o analyzer main.go

# Анализ файла
./analyzer test.json

# Рекурсивный анализ папки
./analyzer --recursive ./configs/

# Из stdin
cat config.json | ./analyzer --stdin

# Не выходить с ошибкой
./analyzer --silent test.json
```

## Правила проверки

- debug-режим - LOW
- Пароль в открытом виде - HIGH
- 0.0.0.0 без ограничений - MEDIUM
- Отключённый TLS - HIGH
- Слабый алгоритм (MD5/SHA1/DES) - HIGH
- Права доступа 777 - HIGH

## HTTP-сервер
```bash
go build -o analyzer-server cmd/server/main.go
./analyzer-server
curl -X POST -d @test.json http://localhost:8080/analyze
```

## gRPC-сервер
```bash
go build -o analyzer-grpc cmd/grpc-server/main.go
./analyzer-grpc
grpcurl -plaintext -d '{"config":"{\"log\":{\"level\":\"debug\"}}","format":"json"}' localhost:50051 analyzer.AnalyzerService/Analyze
```

## Тесты
```bash
go test ./...
```

## Пример
```bash
echo '{"log":{"level":"debug"},"password":"123"}' > test.json
./analyzer test.json
```
Вывод:
Найденные проблемы:
[LOW] Логирование в debug-режиме
    Рекомендация: Поменяйте режим на более избирательный (info+).
[HIGH] Пароль в открытом виде
    Рекомендация: Используйте переменные окружения или секреты.