#!/bin/sh
exec /sidecar \
  -listen :8447 \
  -target my-service:8000 \
  -cert /certs/server.crt \
  -key /certs/server.key \
  -service my-custom-service
