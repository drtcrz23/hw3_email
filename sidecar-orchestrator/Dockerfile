FROM golang:1.24-alpine AS build

WORKDIR /app

RUN apk add --no-cache git

COPY . .

RUN go mod tidy
RUN go mod download
RUN go build -o /orchestrator main.go

FROM alpine
RUN apk add --no-cache ca-certificates

COPY --from=build /orchestrator /orchestrator

ENTRYPOINT ["/orchestrator"]

