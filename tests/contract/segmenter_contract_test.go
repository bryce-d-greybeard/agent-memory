package contract

import (
	"errors"
	"testing"

	"agent-memory/internal/retrieval"
)

func TestSegmenterContractRequiresPositiveTargetTokens(t *testing.T) {
	err := (retrieval.SegmenterConfig{}).Validate()
	if !errors.Is(err, retrieval.ErrInvalidTargetTokens) {
		t.Fatalf("expected invalid target token error, got %v", err)
	}
}

func TestSegmenterContractRejectsOverlapAtOrAboveTarget(t *testing.T) {
	err := (retrieval.SegmenterConfig{TargetTokens: 1024, OverlapTokens: 1024}).Validate()
	if !errors.Is(err, retrieval.ErrInvalidOverlap) {
		t.Fatalf("expected invalid overlap error, got %v", err)
	}
}

func TestSegmenterContractAcceptsDeterministicWindowPolicy(t *testing.T) {
	cfg := retrieval.SegmenterConfig{TargetTokens: 1024, OverlapTokens: 128, TokenizerName: "cl100k-like"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
	start, end := retrieval.NextWindow(0, cfg.TargetTokens, cfg.OverlapTokens)
	if start != 0 || end != 1024 {
		t.Fatalf("unexpected first window %d:%d", start, end)
	}
	next := retrieval.AdvanceWindow(start, cfg.TargetTokens, cfg.OverlapTokens)
	if next != 896 {
		t.Fatalf("expected next window start 896, got %d", next)
	}
}
