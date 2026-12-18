# Concurrent Log Processing System

A simple concurrent log processing system built using **Go**, exploring goroutines, channels, worker pools and synchronization.

## Overview

This project simulates a log processing pipeline where multiple workers concurrently process incoming log events using Go's concurrency primitives.

## Architecture

```text
       Producer
           |
           v
      Jobs Channel
           |
     +-----+-----+
     |     |     |
     v     v     v
    W1    W2    W3
     |     |     |
     +-----+-----+
           |
           v
     Results Channel
           |
           v
    Result Collector
```

## Concepts Used

- **Goroutines:** Concurrent log processing.
- **Channels:** Communication between producers and workers.
- **Worker Pool:** Fixed number of workers processing jobs.
- **WaitGroup:** Synchronizing worker completion.
- **Mutex:** Protecting shared statistics.
- **Graceful Shutdown:** Closing channels safely after processing.

## Project Structure

```text
concurrent-log-processing-system/
├── main.go
├── models/
│   └── log.go
├── worker/
│   └── worker.go
├── go.mod
└── README.md
```

## Run Locally

```bash
go run .
```

Run with the race detector:

```bash
go run -race .
```

## Future Improvements

- Context-based cancellation
- Configurable worker count
- Error handling and retries
- Performance benchmarking

---

**Built with Go | Learning Concurrent Systems Engineering**