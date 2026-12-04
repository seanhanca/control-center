package controlplane

import (
	"strings"
	"testing"
)

// A failed observation must not drain a ready machine whose configuration did not change.
func TestObservationFailureKeepsReadyWorkloadServing(t *testing.T) {
	s, _ := tunnelTestServer(t)
	c := enroll(t, s, ownerA, strings.Repeat("6", 64))
	readyTunnel(t, s, c)
	node := c["node_id"]
	before, _ := publishedMachineConfiguration(t, s, node)
	if before.DrainRequested {
		t.Fatal("machine was not ready")
	}

	tx, err := s.db.Begin()
	requireNoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(`LOCK TABLE lpcc.onchain_state IN ACCESS EXCLUSIVE MODE`)
	requireNoError(t, err)
	requireNoError(t, s.configs.Reconcile(t.Context()))
	requireNoError(t, tx.Rollback())

	for range 2 {
		requireNoError(t, s.reconcile(t.Context()))
		after, _ := publishedMachineConfiguration(t, s, node)
		if after.ConfigDigest != before.ConfigDigest || after.DrainRequested || after.Generation != before.Generation {
			t.Fatalf("drained an unchanged workload: drain=%t generation %d -> %d, same config=%t", after.DrainRequested, before.Generation, after.Generation, after.ConfigDigest == before.ConfigDigest)
		}
	}
	state, _, err := s.loadTunnel(t.Context(), node)
	requireNoError(t, err)
	if state.HeldOrchestrator != "" || state.RolloutReason != "" {
		t.Fatal("observation failure state was not cleared", state.RolloutReason)
	}
}
