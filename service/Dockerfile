FROM golang:1.24-alpine AS build

WORKDIR /app

RUN apk add --no-cache git

COPY . .

RUN go mod tidy
RUN go mod download
RUN go build -o /service ./cmd/service

# Final stage
FROM alpine
RUN apk add --no-cache ca-certificates

COPY --from=build /service /service

ENTRYPOINT ["/service"]
