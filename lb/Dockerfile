FROM golang:1.24-alpine AS build

WORKDIR /app

RUN apk add --no-cache git

COPY . .

RUN go mod tidy
RUN go mod download
RUN go build -o /lb main.go

FROM alpine
RUN apk add --no-cache ca-certificates

COPY --from=build /lb /lb

ENTRYPOINT ["/lb"]
