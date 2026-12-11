# Развёртывание на сервере

Нужен сервер с публичным IP.

```bash
ssh root@<IP>
apt update && apt -y install docker.io docker-compose-plugin git make

git clone https://github.com/vxps/go.git cashapp && cd cashapp
cp .env.example .env
sed -i "s/^JWT_SECRET=.*/JWT_SECRET=$(openssl rand -hex 32)/" .env

ufw allow 8080/tcp
docker compose up -d --build
docker compose ps

curl http://<IP>:8080/ping
```

Google Таблицам нужен HTTPS. Если домена нет, на сервере можно запустить `make tunnel` и взять адрес оттуда.
