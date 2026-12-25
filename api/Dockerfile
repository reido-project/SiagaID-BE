FROM golang:1.27.5-trixie AS build

RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/siagaid-api .

FROM debian:trixie-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates libgcc-s1 tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system app \
    && useradd --system --gid app --home-dir /app app \
    && mkdir -p /app/logs/api \
    && chown -R app:app /app

WORKDIR /app
COPY --from=build --chown=app:app /out/siagaid-api ./siagaid-api

ENV APP_TIMEZONE=Asia/Jakarta
EXPOSE 8080
USER app

CMD ["./siagaid-api"]
