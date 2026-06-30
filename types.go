package hybridb

// ─── Decisions ────────────────────────────────────────────────────────────────

// DecisionInput is the request body for RequestDecision.
type DecisionInput struct {
	DecisionType   string         `json:"decisionType"`
	Action         string         `json:"action"`
	InputData      map[string]any `json:"inputData"`
	ResourceType   string         `json:"resourceType,omitempty"`
	ResourceID     string         `json:"resourceId,omitempty"`
	IdempotencyKey string         `json:"idempotencyKey,omitempty"`
}

// DecisionResponse is returned by RequestDecision and GetDecision.
type DecisionResponse struct {
	DecisionID    string  `json:"decisionId"`
	Outcome       string  `json:"outcome"` // "approved" | "blocked" | "escalated"
	Rationale     string  `json:"rationale,omitempty"`
	PolicyVersion int     `json:"policyVersion,omitempty"`
	Score         float64 `json:"score,omitempty"`
	DecidedAt     string  `json:"decidedAt,omitempty"`
}

// ─── Pipelines ────────────────────────────────────────────────────────────────

// TriggerInput is the request body for TriggerPipelineByName.
type TriggerInput struct {
	Input          map[string]any `json:"input,omitempty"`
	DecisionID     string         `json:"decisionId,omitempty"`
	TriggerEvent   string         `json:"triggerEvent,omitempty"`
	IdempotencyKey string         `json:"idempotencyKey,omitempty"`
}

// PipelineExecution is returned by trigger and get-execution calls.
type PipelineExecution struct {
	ID                string `json:"id"`
	PipelineID        string `json:"pipelineId"`
	Status            string `json:"status"`
	StartedAt         string `json:"startedAt"`
	CompletedAt       string `json:"completedAt,omitempty"`
	ParentExecutionID string `json:"parentExecutionId,omitempty"`
	Error             string `json:"error,omitempty"`
}

// ─── Reversibility ────────────────────────────────────────────────────────────

// RollbackInput is the request body for Reversibility.Rollback.
type RollbackInput struct {
	RollbackType string   `json:"rollbackType,omitempty"` // "full" | "selective" | "to_checkpoint"
	Reason       string   `json:"reason,omitempty"`
	TargetSteps  []string `json:"targetSteps,omitempty"`
	CheckpointID string   `json:"checkpointId,omitempty"`
}

// RollbackResult is returned by Reversibility.Rollback.
type RollbackResult struct {
	ExecutionID     string   `json:"executionId"`
	RollbackID      string   `json:"rollbackId"`
	Outcome         string   `json:"outcome"`
	StepsRolledBack []string `json:"stepsRolledBack"`
}

// ReplayInput is the request body for Reversibility.Replay.
type ReplayInput struct {
	FromCheckpoint string `json:"fromCheckpoint"`
	Reason         string `json:"reason,omitempty"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}

// ReplayResult is returned by Reversibility.Replay.
type ReplayResult struct {
	ParentExecutionID string `json:"parentExecutionId"`
	ChildExecutionID  string `json:"childExecutionId"`
	FromCheckpoint    string `json:"fromCheckpoint"`
}

// CheckpointSummary is a single checkpoint in a list.
type CheckpointSummary struct {
	ID        string `json:"id"`
	StepName  string `json:"stepName"`
	StepIndex int    `json:"stepIndex"`
	Checksum  string `json:"checksum"`
	CreatedAt string `json:"createdAt"`
}

// Checkpoint is the full checkpoint including state snapshot.
type Checkpoint struct {
	CheckpointSummary
	ExecutionID   string         `json:"executionId"`
	StateSnapshot map[string]any `json:"stateSnapshot"`
}

// RollbackLog is a single rollback log entry.
type RollbackLog struct {
	ID              string   `json:"id"`
	RollbackType    string   `json:"rollbackType"`
	InitiatedBy     string   `json:"initiatedBy"`
	Outcome         string   `json:"outcome"`
	StepsRolledBack []string `json:"stepsRolledBack"`
	DurationMs      int      `json:"durationMs,omitempty"`
	Reason          string   `json:"reason,omitempty"`
	CreatedAt       string   `json:"createdAt"`
}

// CircuitBreakerStatus is returned by GetCircuitBreaker and SetCircuitBreaker.
type CircuitBreakerStatus struct {
	PipelineID string `json:"pipelineId"`
	State      string `json:"state"` // "closed" | "open" | "half_open"
	OpenedAt   string `json:"openedAt,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// SetCircuitBreakerInput is the request body for Reversibility.SetCircuitBreaker.
type SetCircuitBreakerInput struct {
	State  string `json:"state"` // "open" | "closed"
	Reason string `json:"reason,omitempty"`
}

// ─── Events ───────────────────────────────────────────────────────────────────

// PublishEventInput is the request body for PublishEvent.
type PublishEventInput struct {
	EventType      string         `json:"eventType"`
	SourceApp      string         `json:"sourceApp"`
	ActorID        string         `json:"actorId"`
	Payload        map[string]any `json:"payload"`
	CorrelationID  string         `json:"correlationId,omitempty"`
	IdempotencyKey string         `json:"idempotencyKey,omitempty"`
}

// HybriDBEvent is returned by PublishEvent.
type HybriDBEvent struct {
	EventID       string         `json:"eventId"`
	EventType     string         `json:"eventType"`
	SourceApp     string         `json:"sourceApp"`
	ActorID       string         `json:"actorId"`
	Payload       map[string]any `json:"payload"`
	PublishedAt   string         `json:"publishedAt"`
	CorrelationID string         `json:"correlationId,omitempty"`
}

// ─── Audit ────────────────────────────────────────────────────────────────────

// AuditQueryParams filters for QueryAuditLog.
type AuditQueryParams struct {
	ActorID    string
	Action     string
	Outcome    string
	DecisionID string
	From       string
	To         string
	Page       int
	Limit      int
}

// AuditEntry is a single immutable audit log record.
type AuditEntry struct {
	ID         string         `json:"id"`
	ActorID    string         `json:"actorId"`
	Action     string         `json:"action"`
	Outcome    string         `json:"outcome"`
	DecisionID string         `json:"decisionId,omitempty"`
	Details    map[string]any `json:"details,omitempty"`
	CreatedAt  string         `json:"createdAt"`
}

// PaginatedAuditResponse wraps a page of AuditEntry results.
type PaginatedAuditResponse struct {
	Data  []AuditEntry `json:"data"`
	Total int          `json:"total"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
}

// ─── Health ───────────────────────────────────────────────────────────────────

// HealthResponse is returned by Health.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
	DB      string `json:"db"`
	Redis   string `json:"redis"`
	Uptime  int    `json:"uptime"`
}
