#!/bin/bash

echo "Starting PureFox Docker Environment..."

# Запуск PHP FastCGI в фоне
echo "Starting PHP FastCGI..."
spawn-fcgi -s /tmp/php-fastcgi.socket -M 0777 -- /usr/bin/php-cgi

# Запуск Lighttpd
echo "Starting Lighttpd..."
lighttpd -f /etc/lighttpd/lighttpd.conf

# Создание фиктивного статуса системы для демонстрации
echo "Creating dummy system status..."
mkdir -p /tmp
cat > /tmp/system_status.json <<EOF
{
    "active_player": "mpd",
    "alsa_output": "USB",
    "volume": 75,
    "i2s_mode": "PLL",
    "mclk": 512,
    "network": "connected",
    "uptime": "00:01:00"
}
EOF

# Бесконечный цикл для поддержания работы контейнера
echo "Container is running. Web interface available at http://localhost:8080"
echo "Press Ctrl+C to stop."

# Мониторим процесс lighttpd, если он падает - перезапускаем
while true; do
    if ! pidof lighttpd > /dev/null; then
        echo "Lighttpd crashed, restarting..."
        lighttpd -f /etc/lighttpd/lighttpd.conf
    fi
    sleep 5
done
