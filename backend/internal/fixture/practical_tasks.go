package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type practicalTaskProjection struct {
	ID       string `json:"id"`
	Employee struct {
		ID string `json:"id"`
	} `json:"employee"`
	AttemptNumber int    `json:"attemptNumber"`
	Status        string `json:"status"`
}

type practicalTaskRecord struct {
	raw        json.RawMessage
	projection practicalTaskProjection
}

// PracticalTaskStore is an immutable in-memory view over synthetic task fixtures.
type PracticalTaskStore struct {
	tasks      []practicalTaskRecord
	byID       map[string]int
	byEmployee map[string][]int
}

// LoadPracticalTasks reads and validates practical-task fixtures from disk.
func LoadPracticalTasks(path string) (*PracticalTaskStore, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return NewPracticalTaskStore(payload)
}

// NewPracticalTaskStore validates a practical-task JSON array.
func NewPracticalTaskStore(payload []byte) (*PracticalTaskStore, error) {
	var rawTasks []json.RawMessage
	if err := json.Unmarshal(payload, &rawTasks); err != nil {
		return nil, fmt.Errorf("decode practical tasks fixture: %w", err)
	}
	if len(rawTasks) == 0 {
		return nil, errors.New("practical tasks fixture must not be empty")
	}

	records := make([]practicalTaskRecord, 0, len(rawTasks))
	byID := make(map[string]int, len(rawTasks))
	byEmployee := make(map[string][]int)
	for index, raw := range rawTasks {
		var projection practicalTaskProjection
		if err := json.Unmarshal(raw, &projection); err != nil {
			return nil, fmt.Errorf("decode practical task at index %d: %w", index, err)
		}
		if projection.ID == "" || projection.Employee.ID == "" {
			return nil, fmt.Errorf("practical task at index %d requires id and employee.id", index)
		}
		if _, exists := byID[projection.ID]; exists {
			return nil, fmt.Errorf("duplicate practical task id %q", projection.ID)
		}

		recordIndex := len(records)
		byID[projection.ID] = recordIndex
		byEmployee[projection.Employee.ID] = append(byEmployee[projection.Employee.ID], recordIndex)
		records = append(records, practicalTaskRecord{
			raw:        append(json.RawMessage(nil), raw...),
			projection: projection,
		})
	}

	return &PracticalTaskStore{tasks: records, byID: byID, byEmployee: byEmployee}, nil
}

// Get returns a defensive copy of a full practical-task DTO.
func (store *PracticalTaskStore) Get(id string) (json.RawMessage, bool) {
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	return append(json.RawMessage(nil), store.tasks[index].raw...), true
}

// NextForEmployee returns the latest open attempt, or the latest closed one when no open attempt exists.
func (store *PracticalTaskStore) NextForEmployee(employeeID string) (json.RawMessage, bool) {
	indexes := store.byEmployee[employeeID]
	if len(indexes) == 0 {
		return nil, false
	}

	selected := indexes[0]
	selectedOpen := isOpenPracticeStatus(store.tasks[selected].projection.Status)
	for _, index := range indexes[1:] {
		candidate := store.tasks[index].projection
		current := store.tasks[selected].projection
		candidateOpen := isOpenPracticeStatus(candidate.Status)
		if (candidateOpen && !selectedOpen) || (candidateOpen == selectedOpen && candidate.AttemptNumber > current.AttemptNumber) {
			selected = index
			selectedOpen = candidateOpen
		}
	}

	return append(json.RawMessage(nil), store.tasks[selected].raw...), true
}

func isOpenPracticeStatus(status string) bool {
	return status != "confirmed" && status != "check_failed"
}
