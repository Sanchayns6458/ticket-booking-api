
#!/usr/bin/env bash

set -euo pipefail

# Project configuration
readonly ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly COMPOSE_FILE="${ROOT_DIR}/compose.yml"
readonly ENV_FILE="${ROOT_DIR}/app/.env"
readonly PROJECT_NAME="ticket-booking-api"
readonly SERVICE_NAME="api-server"

# Check Docker Compose availability
if ! command -v docker >/dev/null 2>&1; then
    echo "Error: Docker is not installed or not available in PATH."
    exit 1
fi

if ! docker compose version >/dev/null 2>&1; then
    echo "Error: Docker Compose is not available."
    exit 1
fi

if [[ ! -f "${COMPOSE_FILE}" ]]; then
    echo "Error: compose.yml not found."
    exit 1
fi

if [[ ! -f "${ENV_FILE}" ]]; then
    echo "Error: app/.env not found."
    exit 1
fi

# Check whether the API container is running
if ! docker compose \
    --env-file "${ENV_FILE}" \
    --file "${COMPOSE_FILE}" \
    --project-name "${PROJECT_NAME}" \
    ps --status running --services | grep -qx "${SERVICE_NAME}"; then

    echo "Error: API container is not running."
    echo "Start your Docker environment using:"
    echo "  bash start-docker.sh"
    exit 1
fi

# Open an interactive shell inside the API container
echo "Opening shell inside ${SERVICE_NAME}..."

docker compose \
    --env-file "${ENV_FILE}" \
    --file "${COMPOSE_FILE}" \
    --project-name "${PROJECT_NAME}" \
    exec "${SERVICE_NAME}" sh "$@"
