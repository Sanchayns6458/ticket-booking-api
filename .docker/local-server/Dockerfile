FROM golang:1.27.5-alpine3.25

WORKDIR /app

RUN apk upgrade --no-cache && \
    apk add --no-cache \
    git \
    curl \
    build-base \
    ca-certificates \
    tzdata


# Install Air for live reloading
RUN go install github.com/air-verse/air@latest

EXPOSE 8080

CMD ["sh", "-c", "go mod tidy && exec air -c .air.toml"]