# Ticket Booking API

A backend API for a ticket booking system, written in Go.

The project is in its early stages: the development environment (Docker + live reload) is set up, and the API entry point at `app/cmd/api` currently only prints a startup message. Booking features will be added on top of this foundation.

## Tech Stack

- **Go** 1.27.5 (module `github.com/Sanchayns6458/ticket-booking-api`)
- **Docker** and **Docker Compose** for the local development environment
- **[Air](https://github.com/air-verse/air)** for live reloading: the app rebuilds and restarts whenever a `.go` file changes

## Project Structure

```
backend-api/
├── .docker/
│   └── local-server/
│       └── Dockerfile      # Development image (Go + Air)
├── app/
│   ├── cmd/
│   │   └── api/            # Application entry point (package main)
│   ├── .air.toml           # Air live-reload configuration
│   ├── .env.example        # Template for environment variables
│   └── go.mod              # Go module definition
├── compose.yml             # Docker Compose services
├── start-docker.sh         # Helper script to manage the Docker environment
└── README.md
```

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) with the Docker Compose plugin (`docker compose`)
- Bash, to run `start-docker.sh`
- Optional: Go 1.27.5 and Air, if you want to run the app without Docker

## Getting Started

### 1. Create your environment file

The helper script will not start without `app/.env`. Copy the example file:

```bash
cp app/.env.example app/.env
```

Then edit `app/.env` as needed. `APP_PORT` sets the port on your machine that maps to port `8080` inside the container (defaults to `8080`):

```env
APP_PORT=8080
```

### 2. Start the project

From the `backend-api` directory, build the image and start the containers:

```bash
bash start-docker.sh --build
```

On later runs you can skip `--build` unless the Dockerfile changed:

```bash
bash start-docker.sh
```

When the container starts, it runs `go mod tidy` and then launches Air, which builds `./cmd/api` into `./bin/api` and runs it. The `app/` folder is mounted into the container, so edits on your machine trigger an automatic rebuild.

### 3. Stop the project

```bash
bash start-docker.sh stop
```

## `start-docker.sh` Reference

```
bash start-docker.sh [action] [options]
```

| Action    | What it does                                             |
|-----------|----------------------------------------------------------|
| `start`   | Start the containers (default when no action is given)  |
| `stop`    | Stop the running containers                              |
| `restart` | Remove the containers and start them again              |
| `status`  | Show container status                                    |
| `logs`    | Follow container logs                                    |

| Option          | What it does                                     |
|-----------------|--------------------------------------------------|
| `-d`, `--detach`| Run the containers in the background             |
| `--build`       | Rebuild the Docker image before starting         |
| `-h`, `--help`  | Show usage help                                  |

Examples:

```bash
bash start-docker.sh -d --build     # Build and start in the background
bash start-docker.sh logs           # Follow logs
bash start-docker.sh restart -d     # Restart in the background
bash start-docker.sh status         # Check whether the container is running
```

The script wraps `docker compose` with the project name `ticket-booking-api`, the compose file `compose.yml` and the env file `app/.env`.

## Running Without Docker

If you have Go installed locally:

```bash
cd app
go mod tidy
go run ./cmd/api
```

For live reloading, install Air and run it from the `app` directory:

```bash
go install github.com/air-verse/air@latest
cd app
air -c .air.toml
```

## Docker Details

- **Service:** `api-server` (container name `ticket-booking-api`)
- **Port:** `${APP_PORT:-8080}` on the host → `8080` in the container
- **Volumes:** `./app` is mounted at `/app`; Go module and build caches are kept in named volumes so rebuilds stay fast
- **Network:** `ticket-booking-network` (bridge)
- **Restart policy:** `unless-stopped`
