package fixture

import (
	"testing"
)

func TestPracticalTaskStoreListsImmutableAuditEvents(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(`[
	  {
	    "id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"closed",
	    "auditTrail":[
	      {"type":"submission_created","actorId":"EMP-1","actorRole":"employee","at":"2026-07-22T10:00:00Z","evidenceCount":2},
	      {"type":"review_created","actorId":"MASTER-1","actorRole":"master","at":"2026-07-22T11:00:00Z","score":9}
	    ]
	  }
	]`))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	events, err := store.ListAuditEvents(AuditEventFilter{ActorID: "MASTER-1", Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(events) != 1 || events[0].Action != "review_created" || events[0].EntityID != "PT-1" {
		t.Fatalf("unexpected events: %+v", events)
	}
	if events[0].Metadata["score"] != float64(9) {
		t.Fatalf("unexpected metadata: %+v", events[0].Metadata)
	}
}
