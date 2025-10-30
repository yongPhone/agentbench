package core

import "fmt"

// ============================================================================
// Error Type Definitions
// ============================================================================

// ErrUnknownScorerType represents an error for unknown scorer type
type ErrUnknownScorerType struct {
	Type string
}

func (e *ErrUnknownScorerType) Error() string {
	return fmt.Sprintf("unknown scorer type: %s", e.Type)
}

// ErrTestCaseFailed represents a test case failure error
type ErrTestCaseFailed struct {
	TestCase string
	Reason   string
}

func (e *ErrTestCaseFailed) Error() string {
	return fmt.Sprintf("test case %s failed: %s", e.TestCase, e.Reason)
}

