#!/bin/bash

# Создаем директорию для сертификатов
mkdir -p certs
mkdir -p nginx/certs

# Генерируем самоподписанный сертификат
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout certs/server.key \
  -out certs/server.crt \
  -subj "/C=RU/ST=Moscow/L=Moscow/O=HW3/CN=localhost"

# Копируем сертификаты в nginx/certs для совместимости
cp certs/server.crt nginx/certs/server.crt
cp certs/server.key nginx/certs/server.key

echo "Certificates generated in ./certs and ./nginx/certs"
echo "You can now run: docker compose up -d --build"

