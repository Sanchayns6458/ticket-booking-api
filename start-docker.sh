
#!/usr/bin/env bash

set -euo pipefail

readonly ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly ENV_FILE="${ROOT_DIR}/app/.env"
readonly COMPOSE_FILE="${ROOT_DIR}/compose.yml"
readonly PROJECT_NAME="ticket-booking-api"

ACTION="start"
DETACHED=false
BUILD=false

for ARG in "$@"; do
    case "$ARG" in
        start|stop|restart|status|logs)
            ACTION="$ARG"
            ;;
        -d|--detach)
            DETACHED=true
            ;;
        --build)
            BUILD=true
            ;;
        -h|--help)
            echo "Usage: bash start-docker.sh [action] [options]"
            echo ""
            echo "Actions: start, stop, restart, status, logs"
            echo "Options: -d, --detach, --build, -h, --help"
            exit 0
            ;;
        *)
            echo "Unknown argument: $ARG"
            exit 1
            ;;
    esac
done

if [[ ! -f "$ENV_FILE" ]]; then
    echo "Error: app/.env not found."
    exit 1
fi

compose() {
    docker compose \
        --env-file "$ENV_FILE" \
        --file "$COMPOSE_FILE" \
        --project-name "$PROJECT_NAME" \
        "$@"
}

case "$ACTION" in
    start)
        if [[ "$BUILD" == true ]]; then
            echo "Building Docker images..."
            compose build
        fi

        if [[ "$DETACHED" == true ]]; then
            compose up -d
        else
            compose up
        fi
        ;;

    stop)
        compose stop
        ;;

    restart)
        compose down

        if [[ "$BUILD" == true ]]; then
            compose build
        fi

        if [[ "$DETACHED" == true ]]; then
            compose up -d
        else
            compose up
        fi
        ;;

    status)
        compose ps
        ;;

    logs)
        compose logs -f
        ;;
esac
