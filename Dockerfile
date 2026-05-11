FROM php:8.2-cli-alpine

# Установка зависимостей
RUN apk add --no-cache \
    lighttpd \
    lighttpd-mod-fastcgi \
    spawn-fcgi \
    bash \
    coreutils \
    procps \
    jq \
    curl

# Создание структуры директорий как в PureFox
RUN mkdir -p /var/www/html /etc/init.d /opt /tmp /etc

# Копирование веб-интерфейса из репозитория
COPY ./ext_tree/board/luckfox/rootfs_overlay/var/www /var/www/html
COPY ./ext_tree/board/luckfox/rootfs_overlay/opt /opt
COPY ./ext_tree/board/luckfox/rootfs_overlay/etc/init.d /etc/init.d

# Создание заглушек для системных команд, которые не работают в Docker
# Это нужно, чтобы PHP скрипты не падали при вызове amixer, reboot и т.д.
RUN echo '#!/bin/bash\necho "Simulated: $@"' > /usr/local/bin/amixer && \
    chmod +x /usr/local/bin/amixer && \
    echo '#!/bin/bash\necho "1234"' > /usr/local/bin/pidof && \
    chmod +x /usr/local/bin/pidof && \
    echo '#!/bin/bash\necho "Simulated reboot"' > /usr/local/bin/reboot && \
    chmod +x /usr/local/bin/reboot && \
    echo '#!/bin/bash\necho "Simulated ifconfig"' > /usr/local/bin/ifconfig && \
    chmod +x /usr/local/bin/ifconfig

# Конфигурация Lighttpd
COPY lighttpd.conf /etc/lighttpd/lighttpd.conf

# Порт для веб-интерфейса
EXPOSE 80

# Скрипт запуска
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

ENTRYPOINT ["/docker-entrypoint.sh"]
