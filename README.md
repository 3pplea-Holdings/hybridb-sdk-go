# hybriDB Go SDK

Official Go SDK for the [Stellrai](https://stellrai.com) governed execution runtime.

## Install

```bash
go get go.stellrai.com/sdk
```

## Quick start

```go
package main

import (
    "context"
    "log"
    "os"

    hybridb "go.stellrai.com/sdk"
)

func main() {
    hdb, err := hybridb.New(hybridb.Config{
        APIKey: os.Getenv("HDB_API_KEY"),
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // 1. Request a policy decision
    dec, err := hdb.RequestDecision(ctx, hybridb.DecisionInput{
        DecisionType: "payment.authorize",
        Action:       "payment.initiate",
        InputData:    map[string]any{"amount": 15000, "currency": "USD"},
    })
    if err != nil {
        log.Fatal(err)
    }

    if dec.Outcome != "approved" {
        log.Fatalf("blocked: %s", dec.Rationale)
    }

    // 2. Execute a governed pipeline
    exec, err := hdb.TriggerPipelineByName(ctx, "payment.execute.standard", hybridb.TriggerInput{
        DecisionID: dec.DecisionID,
        Input:      map[string]any{"amount": 15000},
    })
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("executed: %s (status: %s)", exec.ID, exec.Status)

    // 3. Rollback if needed
    _, err = hdb.Reversibility.Rollback(ctx, exec.ID, hybridb.RollbackInput{
        Reason: "user_request",
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

## Configuration

```go
hdb, err := hybridb.New(hybridb.Config{
    APIKey:     os.Getenv("HDB_API_KEY"), // required
    BaseURL:    "https://hybridb.stellrai.com", // default
    Timeout:    10,  // seconds, default 10
    MaxRetries: 3,   // for 429 / 5xx, default 3
})
```

## API

### Decisions

```go
dec, err := hdb.RequestDecision(ctx, hybridb.DecisionInput{...})
dec, err := hdb.GetDecision(ctx, decisionID)
```

### Pipelines

```go
exec, err := hdb.TriggerPipelineByName(ctx, "pipeline-name", hybridb.TriggerInput{...})
exec, err := hdb.GetPipelineExecution(ctx, executionID)
```

### Reversibility

```go
result, err := hdb.Reversibility.Rollback(ctx, executionID, hybridb.RollbackInput{Reason: "user_request"})
result, err := hdb.Reversibility.Replay(ctx, executionID, hybridb.ReplayInput{FromCheckpoint: checkpointID})
cps,   err  := hdb.Reversibility.GetCheckpoints(ctx, executionID)
cb,    err  := hdb.Reversibility.GetCircuitBreaker(ctx, pipelineID)
cb,    err  := hdb.Reversibility.SetCircuitBreaker(ctx, pipelineID, hybridb.SetCircuitBreakerInput{State: "open"})
```

### Audit

```go
log, err := hdb.QueryAuditLog(ctx, hybridb.AuditQueryParams{
    Outcome: "blocked",
    Limit:   50,
})
```

### Events

```go
ev, err := hdb.PublishEvent(ctx, hybridb.PublishEventInput{
    EventType: "payment.initiated",
    SourceApp: "my-app",
    ActorID:   "user:alice",
    Payload:   map[string]any{"amount": 15000},
})
```

### Health

```go
health, err := hdb.Health(ctx)
```

## Error handling

```go
_, err := hdb.RequestDecision(ctx, input)
if hybridb.IsPolicyDenied(err) {
    // handle policy block
}
if hybridb.IsRateLimited(err) {
    // handle 429
}
if e, ok := err.(*hybridb.HybriDBError); ok {
    fmt.Println(e.Code, e.Status, e.Message)
}
```

## Requirements

- Go 1.21+
- No external dependencies

## Links

- [Documentation](https://docs.stellrai.com)
- [API Reference](https://hybridb.stellrai.com/docs)
- [stellrai.com](https://stellrai.com)

## License

MIT © [3pplea Holdings LLC](https://stellrai.com)
