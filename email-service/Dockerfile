FROM golang:1.24-alpine AS build

WORKDIR /app

RUN apk add --no-cache git

COPY . .

RUN go mod tidy
RUN go mod download
RUN go build -o /email-service ./cmd/service

FROM alpine
RUN apk add --no-cache ca-certificates

COPY --from=build /email-service /email-service

ENTRYPOINT ["/email-service"]

