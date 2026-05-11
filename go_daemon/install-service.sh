#!/bin/bash
# Systemd сервис для PureFox Daemon

cat > /etc/systemd/system/purefox-daemon.service << 'EOF'
[Unit]
Description=PureFox Web Interface Daemon (Go)
Documentation=https://github.com/purefox
After=network.target sound.target
Wants=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/purefox-daemon
Restart=always
RestartSec=3
User=root
Group=root
Nice=-5
LimitNOFILE=65536

# Logging
StandardOutput=journal
StandardError=journal
SyslogIdentifier=purefox

# Security (опционально)
# NoNewPrivileges=true
# ProtectSystem=strict
# ReadWritePaths=/etc /var/www/html

[Install]
WantedBy=multi-user.target
EOF

echo "✓ Systemd сервис создан"
echo ""
echo "Для активации выполните:"
echo "  systemctl daemon-reload"
echo "  systemctl enable purefox-daemon"
echo "  systemctl start purefox-daemon"
echo ""
echo "Для проверки статуса:"
echo "  systemctl status purefox-daemon"
echo "  journalctl -u purefox-daemon -f"
