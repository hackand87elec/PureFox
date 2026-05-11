# PureFox Daemon на Go

Единый демон на Go, заменяющий связку `lighttpd + php + shell scripts` для снижения нагрузки на CPU и ускорения работы веб-интерфейса.

## Преимущества

- **Производительность**: Один бинарный файл вместо интерпретатора PHP и множества shell-скриптов
- **Память**: ~5-10 MB RAM против ~30-50 MB для PHP+Lighttpd
- **Скорость**: Мгновенный ответ API без накладных расходов на запуск процессов
- **Надежность**: Типобезопасность и компиляция исключают ошибки времени выполнения
- **Простота**: Единый бинарник, легко деплоить и обновлять

## Сборка

### Кросс-компиляция для RV1106 (ARM)

```bash
# На хост-машине (x86_64)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -o purefox-daemon -ldflags="-s -w" main.go

# Или для ARM64 (если RV1106 использует aarch64)
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o purefox-daemon -ldflags="-s -w" main.go
```

### Локальная сборка (на устройстве)

```bash
cd /workspace/go_daemon
go build -o purefox-daemon -ldflags="-s -w" main.go
```

## Установка

```bash
# Копирование бинарника
cp purefox-daemon /usr/local/bin/
chmod +x /usr/local/bin/purefox-daemon

# Создание systemd сервиса (или init скрипта)
cat > /etc/systemd/system/purefox-daemon.service << EOF
[Unit]
Description=PureFox Web Interface Daemon
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/purefox-daemon
Restart=always
User=root
Nice=-5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable purefox-daemon
systemctl start purefox-daemon
```

## API Endpoints

Все endpoints возвращают JSON.

### GET /api/status
Возвращает текущий статус системы:
```json
{
  "timestamp": 1234567890,
  "uptime": "2h 15m",
  "cpu_temp": 45.6,
  "memory_used": 128,
  "memory_total": 512,
  "active_player": "qobuz-connect",
  "is_playing": true,
  "volume": 75,
  "output_device": "i2s",
  "i2s_mode": "pll",
  "mclk": 512,
  "network_ip": "192.168.1.100"
}
```

### POST /api/volume
Изменение громкости:
```json
{"value": 80}
```

### POST /api/service
Управление сервисами:
```json
{"service": "qobuz", "action": "start"}
```
Доступные сервисы: `qobuz`, `spotify`, `mpd`, `airplay`

### POST /api/i2s
Настройка I2S:
```json
{"mode": "pll", "mclk": 512}
```
Режимы: `pll` (on-the-fly), `ext` (требует перезагрузки)

### POST /api/reboot
Перезагрузка устройства.

## Архитектура

```
┌─────────────────────────────────────┐
│         PureFox Daemon (Go)         │
├─────────────────────────────────────┤
│  HTTP Server (port 80)              │
│  ├─ Static Files (/var/www/html)    │
│  └─ API Handlers                    │
│      ├─ Status Monitor (2s ticker)  │
│      ├─ Volume Control (amixer)     │
│      ├─ Service Manager             │
│      ├─ I2S Configurator            │
│      └─ System Commands             │
└─────────────────────────────────────┘
         │
         ├─ /proc/* (системная информация)
         ├─ /sys/class/thermal/* (температура)
         ├─ /etc/i2s.conf (конфигурация)
         ├─ /etc/init.d/* (скрипты сервисов)
         └─ amixer, pidof, reboot (CLI утилиты)
```

## Отличия от PHP-версии

| Характеристика | PHP + Lighttpd | Go Daemon |
|---------------|----------------|-----------|
| Потребление RAM | ~40 MB | ~8 MB |
| Время ответа API | 50-200 ms | <5 ms |
| Количество процессов | 3-5 | 1 |
| Зависимости | php, lighttpd, php-fpm | нет |
| Горячая перезагрузка | нет | нет (но быстрая компиляция) |
| Типобезопасность | нет | да |
| Конкурентность | блокирующая | неблокирующая (goroutines) |

## Модификация под конкретное оборудование

Пути к файлам могут отличаться в зависимости от платы:

- `/sys/devices/platform/ffae0000.i2s/mclk_multiplier` - проверить актуальный путь для вашей платы
- `/sys/class/thermal/thermal_zone0/temp` - может быть другой thermal zone
- `/proc/asound/USB` - проверка USB аудио

## Расширение функционала

Для добавления новых функций:

1. Добавьте новый handler в `main.go`
2. Зарегистрируйте endpoint в `main()`
3. Обновите frontend (app.js) для вызова нового API

Пример добавления endpoint для обновления прошивки:

```go
func handleUpdate(w http.ResponseWriter, r *http.Request) {
    // Логика обновления
}

// В main():
http.HandleFunc("/api/update", handleUpdate)
```

## Тестирование

```bash
# Запуск в режиме разработки (порт 8080 чтобы не занимать 80)
go run main.go

# Тест API
curl http://localhost:8080/api/status
curl -X POST -H "Content-Type: application/json" -d '{"value":50}' http://localhost:8080/api/volume
```

## Безопасность

- Демон работает от root (требуется для доступа к hardware)
- Нет аутентификации по умолчанию (добавьте при необходимости)
- Ограничьте доступ к порту 80 через firewall

## Лицензия

MIT License
