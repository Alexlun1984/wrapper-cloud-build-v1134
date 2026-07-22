package fixture

import "testing"

const practicalTaskFixture = `[
  {"id":"PT-1","employee":{"id":"EMP-1"},"attemptNumber":1,"status":"check_failed"},
  {"id":"PT-2","employee":{"id":"EMP-1"},"attemptNumber":2,"status":"assigned"},
  {"id":"PT-3","employee":{"id":"EMP-2"},"attemptNumber":1,"status":"confirmed"}
]`

func TestPracticalTaskStoreGetAndNext(t *testing.T) {
	store, err := NewPracticalTaskStore([]byte(practicalTaskFixture))
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if _, ok := store.Get("PT-2"); !ok {
		t.Fatal("PT-2 must exist")
	}
	next, ok := store.NextForEmployee("EMP-1")
	if !ok || !containsJSONField(next, `"id":"PT-2"`) {
		t.Fatalf("unexpected next task: %s", next)
	}
	if _, ok := store.NextForEmployee("EMP-404"); ok {
		t.Fatal("unknown employee must not have a task")
	}
}

func TestPracticalTaskStoreRejectsInvalidData(t *testing.T) {
	for _, payload := range []string{
		`[]`,
		`[{"id":"PT-1"}]`,
		`[{"id":"PT-1","employee":{"id":"EMP-1"}},{"id":"PT-1","employee":{"id":"EMP-2"}}]`,
	} {
		if _, err := NewPracticalTaskStore([]byte(payload)); err == nil {
			t.Fatalf("payload must fail: %s", payload)
		}
	}
}

func containsJSONField(payload []byte, field string) bool {
	for index := 0; index+len(field) <= len(payload); index++ {
		if string(payload[index:index+len(field)]) == field {
			return true
		}
	}
	return false
}
