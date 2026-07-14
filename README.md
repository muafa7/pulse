# Pulse

> A production-inspired analytics instrumentation platform built in Go.

Pulse is a backend engineering project that explores how modern analytics platforms are designed and built. The project focuses on event ingestion, event-driven architecture, observability, reliability, and production engineering practices using idiomatic Go.

Rather than building a simple CRUD application, Pulse aims to simulate a real-world analytics pipeline—from collecting client events to processing, storing, and visualizing analytics data.

> **Status:** 🚧 Work in Progress

---

## Overview

Modern applications collect millions of events such as page views, button clicks, purchases, and API requests. Pulse is designed to demonstrate how those events can be reliably collected, processed, and analyzed.

The project is being built incrementally, with each milestone introducing new backend engineering concepts and production-ready practices.

---

## Architecture

```text
Example Application
        │
        ▼
Client SDK
        │
        ▼
Instrumentation API (Go)
        │
        ▼
Kafka
        │
        ▼
Event Processor
        │
        ▼
PostgreSQL / ClickHouse
        │
        ▼
Analytics Dashboard
```

---

## Features

### Current

* Project foundation
* Go module and project structure

### Planned

* Configuration management
* HTTP API
* Health and readiness endpoints
* Structured logging
* Graceful shutdown
* Event validation
* Go SDK
* Kafka producer
* Kafka consumer
* Event processing pipeline
* PostgreSQL integration
* ClickHouse integration
* Prometheus metrics
* OpenTelemetry tracing
* Analytics dashboard

---

## Technology Stack

| Component        | Technology                |
| ---------------- | ------------------------- |
| Language         | Go                        |
| Messaging        | Apache Kafka              |
| Databases        | PostgreSQL, ClickHouse    |
| Logging          | slog                      |
| Observability    | Prometheus, OpenTelemetry |
| Containerization | Docker & Docker Compose   |

---

## Project Structure

```text
pulse/
├── cmd/                # Application entry points
├── internal/           # Internal application packages
├── deployments/        # Deployment and infrastructure
├── docs/               # Documentation
├── Makefile
├── go.mod
└── README.md
```

---

## Getting Started

### Prerequisites

* Go
* Make
* golangci-lint

### Development

```bash
make run
```

### Build

```bash
make build
```

### Test

```bash
make test
```

### Code Quality

```bash
make fmt
make vet
make lint
make check
```

---

## Learning Goals

Pulse is built to explore and practice:

* Idiomatic Go
* Clean project architecture
* REST API design
* Event-driven architecture
* Concurrent programming
* Distributed systems
* Observability
* Production engineering
* Testing strategies

---

## Roadmap

* [x] Project initialization
* [ ] Configuration management
* [ ] HTTP server
* [ ] Health & readiness endpoints
* [ ] Structured logging
* [ ] Graceful shutdown
* [ ] Event ingestion API
* [ ] Go SDK
* [ ] Kafka integration
* [ ] Event processor
* [ ] PostgreSQL persistence
* [ ] ClickHouse analytics storage
* [ ] Metrics & tracing
* [ ] Analytics dashboard

---

## License

This project is licensed under the MIT License.
