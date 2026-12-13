# Concurrent Job Processing System

A concurrent background job processing system built using **Go, Goroutines, Channels, Mutexes, and REST APIs**.

## Overview

This project implements a worker pool that processes multiple jobs concurrently. Users can submit jobs through REST APIs and track their execution status.

Jobs are placed into a buffered channel, where multiple workers retrieve and process them independently. The system supports retry mechanisms, thread-safe job management, and context-based shutdown.

## Features

- **Concurrent Processing:** Multiple workers process jobs simultaneously using goroutines.
- **Buffered Job Queue:** Channels distribute jobs between the API and workers.
- **Job Tracking:** Tracks Pending, Processing, Completed, and Failed statuses.
- **Retry Mechanism:** Retries failed jobs up to a configurable limit.
- **Thread Safety:** Uses `sync.RWMutex` to protect shared job data.
- **Graceful Shutdown:** Uses Go contexts and WaitGroups to coordinate shutdown.
- **REST APIs:** Submit jobs and retrieve job details through HTTP endpoints.
- **Configuration:** Supports configurable worker count, queue capacity, and server port.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend implementation |
| Gin | REST API framework |
| Goroutines | Concurrent execution |
| Channels | Job distribution |
| sync.RWMutex | Thread-safe storage |
| sync.WaitGroup | Worker lifecycle management |
| Context | Cancellation and shutdown |
| Postman | API testing |

## Project Structure

```text
concurrent-job-processor/
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── job_handler.go
│   │   │   └── health_handler.go
│   │   ├── middleware/
│   │   │   ├── logger.go
│   │   │   └── recovery.go
│   │   ├── router.go
│   │   └── server.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── job/
│   │   ├── status.go
│   │   ├── model.go
│   │   ├── repository.go
│   │   └── manager.go
│   │
│   ├── queue/
│   │   └── queue.go
│   │
│   └── worker/
│       ├── worker.go
│       ├── pool.go
│       └── processor.go
│
├── pkg/
│   └── response/
│       └── response.go
│
├── docs/
│   └── api.md
│
├── tests/
│   ├── api_test.go
│   ├── manager_test.go
│   ├── repository_test.go
│   └── worker_test.go
│
├── .gitignore
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## Installation and Setup

### Prerequisites

- Go 1.19 or later
- Git
- Postman (optional, for API testing)

### Clone the Repository

```bash
git clone https://github.com/Divyapriya382006/concurrent-job-processor.git

cd concurrent-job-processor
```

### Install Dependencies

```bash
go mod tidy
```

### Run the Application

```bash
go run ./cmd/server
```

The server starts at:

```text
http://localhost:8080
```

## Configuration

The application supports the following environment variables:

| Variable | Default | Description |
|---|---|---|
| SERVER_PORT | 8080 | HTTP server port |
| WORKER_COUNT | 3 | Number of workers |
| QUEUE_CAPACITY | 10 | Maximum buffered jobs |

Example:

```powershell
$env:SERVER_PORT="8080"
$env:WORKER_COUNT="5"
$env:QUEUE_CAPACITY="20"

go run ./cmd/server
```

## API Documentation

Base URL: `http://localhost:8080`

### 1. Health Check

`GET /health`

Checks whether the server is running.

### 2. Submit a Job

`POST /api/v1/jobs`

Request body:

```json
{
  "type": "email",
  "payload": "Send welcome email"
}
```

Expected response: `202 Accepted`

### 3. Retrieve All Jobs

`GET /api/v1/jobs`

Returns all submitted jobs and their current statuses.

### 4. Retrieve a Specific Job

`GET /api/v1/jobs/:id`

Example:

```text
GET /api/v1/jobs/job-1
```

Returns the job details and current processing status.

## Job Lifecycle

```text
             SUBMITTED
                 |
                 v
              PENDING
                 |
                 v
             PROCESSING
              /      \
             /        \
            v          v
       COMPLETED     FAILED
```

A failed job can be retried up to the configured retry limit before being marked as Failed.

## Running Tests

Run all tests:

```bash
go test ./... -v
```

Run tests with the race detector:

```bash
go test ./... -race
```

## Build

```bash
go build ./...
```

## Future Improvements

- Persistent storage using PostgreSQL.
- Job prioritization.
- Scheduled and delayed jobs.
- Distributed workers.
- Authentication and authorization.
- Metrics and monitoring.

## Author

**Divya Priya R K**

B.Tech Computer Science and Engineering

GitHub: [Divyapriya382006](https://github.com/Divyapriya382006)