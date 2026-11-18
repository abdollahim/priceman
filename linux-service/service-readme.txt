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