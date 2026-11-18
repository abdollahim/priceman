// build
set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags "-s -w" -o pricewatch-headless-linux ./cmd/headless

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=1

// prepare VPS
sudo useradd --system --no-create-home --shell /usr/sbin/nologin pricewatch
sudo mkdir -p /opt/pricewatch /var/log/pricewatch
sudo chown pricewatch:pricewatch /var/log/pricewatch

// upload files
scp pricewatch-headless config.json user@YOUR_VPS:/tmp/
sudo mv /tmp/pricewatch-headless /tmp/config.json /opt/pricewatch/
sudo chmod 755 /opt/pricewatch/pricewatch-headless
sudo chmod 640 /opt/pricewatch/config.json
sudo chown -R pricewatch:pricewatch /opt/pricewatch

// config
"debug": false,
"log": { "enabled": true, "path": "/var/log/pricewatch/service.log" },
"telegram": { "enabled": true, "chat_id": "YOUR_CHAT_ID", "token_env": "TELEGRAM_TOKEN", "token": "" }

// create /etc/systemd/system/pricewatch.service
[Unit]
Description=Pricewatch Telegram notifier
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=pricewatch
Group=pricewatch
WorkingDirectory=/opt/pricewatch
ExecStart=/opt/pricewatch/pricewatch-headless
EnvironmentFile=/etc/pricewatch.env
Restart=on-failure
RestartSec=30
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/var/log/pricewatch
PrivateTmp=true

[Install]
WantedBy=multi-user.target

// make service
sudo systemctl daemon-reload
sudo systemctl enable --now pricewatch
sudo systemctl status pricewatch

// logs
tail -f /var/log/pricewatch/service.log
journalctl -u pricewatch -f

// rotation
create /etc/logrotate.d/pricewatch

/var/log/pricewatch/service.log {
    weekly
    rotate 8
    compress
    missingok
    notifempty
    copytruncate
}

// update later
Build a new binary, upload it, and restart:
sudo systemctl restart pricewatch

// troubleshooting
sudo mv /tmp/pricewatch-headless-linux /opt/pricewatch/pricewatch-headless
sudo chown pricewatch:pricewatch /opt/pricewatch/pricewatch-headless
sudo chmod 755 /opt/pricewatch/pricewatch-headless
file /opt/pricewatch/pricewatch-headless

sudo systemctl reset-failed pricewatch
sudo systemctl restart pricewatch
sudo systemctl status pricewatch
tail -f /var/log/pricewatch/service.log