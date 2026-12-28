#!/usr/bin/env bash
# Prepare a droplet once. Run as root: ./setup.sh [domain] [port]
set -euo pipefail

domain=${1:-pbx.pbbgaming.com}
port=${2:-18446}
here=$(cd "$(dirname "$0")" && pwd)

command -v rsync >/dev/null || { apt-get update && apt-get install -y rsync; }

id pbx >/dev/null 2>&1 || useradd --system --home-dir /opt/pbx --shell /usr/sbin/nologin pbx
install -d /opt/pbx /opt/pbx/public
install -d -o pbx -g pbx -m 750 /opt/pbx/storage /opt/pbx/storage/app/private /opt/pbx/backups

if [ ! -f /opt/pbx/.env ]; then
    install -o root -g pbx -m 640 /dev/null /opt/pbx/.env
    cat > /opt/pbx/.env <<ENV
APP_NAME="PBeM Exchange"
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:$(head -c 32 /dev/urandom | base64)
APP_URL=https://$domain
SERVER_HOST=127.0.0.1
SERVER_PORT=$port
LOG_CHANNEL=stderr
LOG_LEVEL=info
DATABASE_URL=sqlite:storage/database.sqlite
SESSION_DRIVER=database
SESSION_LIFETIME=43200
SESSION_SECURE_COOKIE=true
CACHE_STORE=database
QUEUE_CONNECTION=database
INERTIA_SSR=false
BCRYPT_ROUNDS=12
FILESYSTEM_DISK=local
MAIL_MAILER=log
MAIL_FROM_ADDRESS=noreply@pbbgaming.com
MAIL_FROM_NAME="PBeM Exchange"
ENV
fi

install -m 644 "$here/pbx.service" /etc/systemd/system/pbx.service
install -m 644 "$here/pbx-queue.service" /etc/systemd/system/pbx-queue.service
install -m 644 "$here/pbx-schedule.service" /etc/systemd/system/pbx-schedule.service
install -m 644 "$here/pbx-schedule.timer" /etc/systemd/system/pbx-schedule.timer
install -m 644 "$here/pbx-backup.service" /etc/systemd/system/pbx-backup.service
install -m 644 "$here/pbx-backup.timer" /etc/systemd/system/pbx-backup.timer

systemctl daemon-reload
systemctl enable pbx pbx-queue pbx-schedule.timer pbx-backup.timer
