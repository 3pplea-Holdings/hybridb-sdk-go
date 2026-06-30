package hybridb

import "fmt"

// HybriDBError is returned by all SDK methods on API or network failure.
type HybriDBError struct {
	Code    string         // machine-readable code, e.g. "POLICY_DENIED"
	Message string         // human-readable description
	Status  int            // HTTP status code; 0 if the request never completed
	Details map[string]any // optional structured details from the API
}

func (e *HybriDBError) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("hybridb [%s] HTTP %d: %s", e.Code, e.Status, e.Message)
	}
	return fmt.Sprintf("hybridb [%s]: %s", e.Code, e.Message)
}

// IsRateLimited reports whether err is a rate-limit (429) error.
func IsRateLimited(err error) bool {
	if e, ok := err.(*HybriDBError); ok {
		return e.Status == 429 || e.Code == "RATE_LIMITED"
	}
	return false
}

// IsPolicyDenied reports whether err is a policy-denial error.
func IsPolicyDenied(err error) bool {
	if e, ok := err.(*HybriDBError); ok {
		return e.Code == "POLICY_DENIED" || e.Code == "DECISION_BLOCKED"
	}
	return false
}
