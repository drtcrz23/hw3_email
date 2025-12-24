FROM golang:1.24-alpine AS build

WORKDIR /app

COPY . .

RUN go mod tidy
RUN go build -o /sidecar main.go

FROM alpine
RUN apk add --no-cache ca-certificates

COPY --from=build /sidecar /sidecar

ENTRYPOINT ["/sidecar"]

