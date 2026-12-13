# Job Processor API

Base URL: http://localhost:8080

## Health Check

GET /health

## Submit a Job

POST /api/v1/jobs

Request:
{
  "type": "email",
  "payload": "Send welcome email"
}

Response: 202 Accepted

## Get All Jobs

GET /api/v1/jobs

## Get Job by ID

GET /api/v1/jobs/:id

Example:
GET /api/v1/jobs/job-1

## Supported Job Types

- email
- report
- notification

## Job Statuses

- PENDING
- PROCESSING
- COMPLETED
- FAILED
