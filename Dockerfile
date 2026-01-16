FROM golang:1.22-alpine AS build

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go test ./...
RUN go build -o bot


FROM alpine:3.19

WORKDIR /app

COPY --from=build /app/bot /app/bot

ENV BOT_TOKEN=""

CMD ["/app/bot"]
