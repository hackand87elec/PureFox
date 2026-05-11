# Docker-контейнер для разработки PureFox

Этот контейнер позволяет тестировать веб-интерфейс PureFox локально без необходимости сборки полной прошивки.

## Быстрый старт

### Вариант 1: Использование docker-compose (рекомендуется)

```bash
# Сборка и запуск
docker-compose up --build

# Веб-интерфейс будет доступен по адресу: http://localhost:8080
```

### Вариант 2: Прямое использование Docker

```bash
# Сборка образа
docker build -t purefox-dev .

# Запуск контейнера
docker run -d -p 8080:80 \
  -v $(pwd)/ext_tree/board/luckfox/rootfs_overlay/var/www:/var/www/html:ro \
  -v $(pwd)/ext_tree/board/luckfox/rootfs_overlay/opt:/opt:ro \
  --name purefox-dev purefox-dev
```

## Структура файлов

- `Dockerfile` - описание образа контейнера
- `docker-compose.yml` - конфигурация для удобного запуска
- `lighttpd.conf` - конфигурация веб-сервера Lighttpd
- `docker-entrypoint.sh` - скрипт инициализации контейнера

## Возможности

✅ Эмуляция веб-интерфейса PureFox  
✅ Горячая перезагрузка при изменении файлов (через volumes)  
✅ Заглушки системных команд (amixer, reboot, pidof)  
✅ Фиктивный статус системы для демонстрации  
✅ Логирование в файл  

## Ограничения

⚠️ Аудио-функции не работают (нет реального оборудования ALSA/I2S)  
⚠️ Переключение плееров эмулируется (скрипты не выполняют реальных действий)  
⚠️ Сетевые функции (Avahi, mDNS) не работают в контейнере  

## Разработка

### Изменение PHP-скриптов

Просто редактируйте файлы в `ext_tree/board/luckfox/rootfs_overlay/var/www/` - изменения применятся автоматически благодаря volume mounting.

### Просмотр логов

```bash
# Логи веб-сервера
tail -f docker_logs/access.log

# Логи контейнера
docker logs -f purefox-dev
```

### Отладка PHP

```bash
# Вход в контейнер
docker exec -it purefox-dev sh

# Проверка работы PHP
php -l /var/www/html/status_fast.php

# Тестирование API
curl http://localhost:80/status_fast.php
```

## Остановка

```bash
# При использовании docker-compose
docker-compose down

# При прямом запуске
docker stop purefox-dev
docker rm purefox-dev
```

## Требования

- Docker 20.10+
- Docker Compose 2.0+ (для варианта с docker-compose)
