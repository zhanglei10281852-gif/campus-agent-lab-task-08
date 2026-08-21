package domain

import "testing"

func TestReadinessSnapshotsDoNotShareBlockers(t *testing.T) {
	original := RunReadiness{ExecutionRequestID: "request-1", Blockers: []string{"pending approval", "open incident"}}
	snapshot := original.Clone()
	snapshot.Blockers[0] = "local display note"
	if original.Blockers[0] != "pending approval" {
		t.Fatalf("original blockers changed through snapshot: %v", original.Blockers)
	}
	again := original.Clone()
	if again.Blockers[0] != "pending approval" {
		t.Fatalf("later snapshot inherited local mutation: %v", again.Blockers)
	}
}
