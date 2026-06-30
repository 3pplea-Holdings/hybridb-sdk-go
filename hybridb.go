// Package hybridb is the official Go SDK for the Stellrai governed execution runtime.
//
// Install:
//
//	go get go.stellrai.com/sdk
//
// Quick start:
//
//	hdb, err := hybridb.New(hybridb.Config{
//	    APIKey: os.Getenv("HDB_API_KEY"),
//	})
//
//	dec, err := hdb.RequestDecision(ctx, hybridb.DecisionInput{
//	    DecisionType: "payment.authorize",
//	    Action:       "payment.initiate",
//	    InputData:    map[string]any{"amount": 15000, "currency": "USD"},
//	})
//
//	exec, err := hdb.TriggerPipelineByName(ctx, "payment.execute.standard", hybridb.TriggerInput{
//	    DecisionID: dec.DecisionID,
//	})
//
//	_, err = hdb.Reversibility.Rollback(ctx, exec.ID, hybridb.RollbackInput{
//	    Reason: "user_request",
//	})
package hybridb

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

const DefaultBaseURL = "https://hybridb.stellrai.com"

// Config holds all configuration for the HybriDB client.
type Config struct {
	// APIKey is your hybriDB API key. Required.
	APIKey string
	// BaseURL overrides the default API base URL.
	BaseURL string
	// Timeout is the HTTP request timeout in seconds. Default: 10.
	Timeout int
	// MaxRetries for 429 / 5xx responses. Default: 3.
	MaxRetries int
}

// HybriDB is the hybriDB client. Create one with New().
type HybriDB struct {
	// Reversibility groups rollback, replay, and circuit-breaker operations.
	Reversibility *ReversibilityService
	t             *transport
}

// New creates a HybriDB client from the given Config.
func New(cfg Config) (*HybriDB, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("hybridb: Config.APIKey is required")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	if cfg.Timeout == 0 {
		cfg.Timeout = 10
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	t := newTransport(cfg)
	return &HybriDB{t: t, Reversibility: &ReversibilityService{t: t}}, nil
}

// ─── Decisions ────────────────────────────────────────────────────────────────

// RequestDecision requests a policy decision before executing a governed action.
func (c *HybriDB) RequestDecision(ctx context.Context, input DecisionInput) (*DecisionResponse, error) {
	var out DecisionResponse
	if err := c.t.post(ctx, "/api/v1/decisions", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDecision retrieves a decision record by ID.
func (c *HybriDB) GetDecision(ctx context.Context, decisionID string) (*DecisionResponse, error) {
	var out DecisionResponse
	if err := c.t.get(ctx, "/api/v1/decisions/"+decisionID, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ─── Pipelines ────────────────────────────────────────────────────────────────

// TriggerPipelineByName triggers a governed pipeline execution by its registered name.
func (c *HybriDB) TriggerPipelineByName(ctx context.Context, name string, input TriggerInput) (*PipelineExecution, error) {
	var out PipelineExecution
	path := "/api/v1/pipelines/" + url.PathEscape(name) + "/execute"
	if err := c.t.post(ctx, path, input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPipelineExecution retrieves the status and step trace of an execution.
func (c *HybriDB) GetPipelineExecution(ctx context.Context, executionID string) (*PipelineExecution, error) {
	var out PipelineExecution
	if err := c.t.get(ctx, "/api/v1/pipelines/executions/"+executionID, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ─── Events ───────────────────────────────────────────────────────────────────

// PublishEvent publishes a typed event to the hybriDB event bus.
func (c *HybriDB) PublishEvent(ctx context.Context, input PublishEventInput) (*HybriDBEvent, error) {
	var out HybriDBEvent
	if err := c.t.post(ctx, "/api/v1/events/publish", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ─── Audit ────────────────────────────────────────────────────────────────────

// QueryAuditLog queries the immutable audit trail.
func (c *HybriDB) QueryAuditLog(ctx context.Context, params AuditQueryParams) (*PaginatedAuditResponse, error) {
	var out PaginatedAuditResponse
	if err := c.t.get(ctx, "/api/v1/audit/actions"+params.toQueryString(), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (p AuditQueryParams) toQueryString() string {
	q := url.Values{}
	if p.ActorID != "" {
		q.Set("actorId", p.ActorID)
	}
	if p.Action != "" {
		q.Set("action", p.Action)
	}
	if p.Outcome != "" {
		q.Set("outcome", p.Outcome)
	}
	if p.DecisionID != "" {
		q.Set("decisionId", p.DecisionID)
	}
	if p.From != "" {
		q.Set("from", p.From)
	}
	if p.To != "" {
		q.Set("to", p.To)
	}
	if p.Page > 0 {
		q.Set("page", fmt.Sprintf("%d", p.Page))
	}
	if p.Limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", p.Limit))
	}
	if s := q.Encode(); s != "" {
		return "?" + s
	}
	return ""
}

// ─── Health ───────────────────────────────────────────────────────────────────

// Health checks API connectivity and returns version information.
func (c *HybriDB) Health(ctx context.Context) (*HealthResponse, error) {
	var out HealthResponse
	if err := c.t.getPublic(ctx, "/health", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ─── ReversibilityService ─────────────────────────────────────────────────────

// ReversibilityService groups rollback, replay, and circuit-breaker operations.
// Access via hdb.Reversibility.
type ReversibilityService struct {
	t *transport
}

// Rollback initiates a rollback for an execution.
// RollbackType: "full" (default), "selective" (set TargetSteps), "to_checkpoint" (set CheckpointID).
func (s *ReversibilityService) Rollback(ctx context.Context, executionID string, input RollbackInput) (*RollbackResult, error) {
	var out RollbackResult
	if input.RollbackType == "" {
		input.RollbackType = "full"
	}
	if err := s.t.post(ctx, "/api/v1/executions/"+executionID+"/rollback", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Replay initiates a replay from a checkpoint, creating a new child execution.
func (s *ReversibilityService) Replay(ctx context.Context, executionID string, input ReplayInput) (*ReplayResult, error) {
	var out ReplayResult
	if err := s.t.post(ctx, "/api/v1/executions/"+executionID+"/replay", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCheckpoints lists all checkpoints for an execution, ordered by step index.
func (s *ReversibilityService) GetCheckpoints(ctx context.Context, executionID string) ([]CheckpointSummary, error) {
	var out []CheckpointSummary
	if err := s.t.get(ctx, "/api/v1/executions/"+executionID+"/checkpoints", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCheckpoint retrieves a specific checkpoint including its state snapshot.
func (s *ReversibilityService) GetCheckpoint(ctx context.Context, executionID, checkpointID string) (*Checkpoint, error) {
	var out Checkpoint
	if err := s.t.get(ctx, "/api/v1/executions/"+executionID+"/checkpoints/"+checkpointID, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRollbackLog lists all rollback log entries for an execution.
func (s *ReversibilityService) GetRollbackLog(ctx context.Context, executionID string) ([]RollbackLog, error) {
	var out []RollbackLog
	if err := s.t.get(ctx, "/api/v1/executions/"+executionID+"/rollback-log", &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCircuitBreaker returns the circuit breaker status for a pipeline.
func (s *ReversibilityService) GetCircuitBreaker(ctx context.Context, pipelineID string) (*CircuitBreakerStatus, error) {
	var out CircuitBreakerStatus
	if err := s.t.get(ctx, "/api/v1/pipelines/"+pipelineID+"/circuit-breaker", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetCircuitBreaker opens or closes the circuit breaker for a pipeline.
// Opening halts all future executions immediately.
func (s *ReversibilityService) SetCircuitBreaker(ctx context.Context, pipelineID string, input SetCircuitBreakerInput) (*CircuitBreakerStatus, error) {
	var out CircuitBreakerStatus
	if err := s.t.post(ctx, "/api/v1/pipelines/"+pipelineID+"/circuit-breaker", input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
