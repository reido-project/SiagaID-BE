FROM golang:1.27.5-alpine3.23 AS build

RUN apk add --no-cache build-base

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/siagaid-api .

FROM alpine:3.23

RUN apk add --no-cache ca-certificates libgcc tzdata \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app/logs/api \
    && chown -R app:app /app

WORKDIR /app
COPY --from=build --chown=app:app /out/siagaid-api ./siagaid-api

ENV APP_TIMEZONE=Asia/Jakarta
EXPOSE 8080
USER app

CMD ["./siagaid-api"]
