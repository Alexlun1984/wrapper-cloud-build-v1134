package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrInvalidScope = errors.New("scope must be one of: all, risk, ready")

// EmployeeFilter contains supported query parameters for the HR list.
type EmployeeFilter struct {
	Query string
	Scope string
}

// EmployeeSummary contains aggregate counters for the HR screen.
type EmployeeSummary struct {
	Total                 int `json:"total"`
	Risk                  int `json:"risk"`
	Overdue               int `json:"overdue"`
	ReadyAfterAttestation int `json:"readyAfterAttestation"`
}

type employeeProjection struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	BranchID    string `json:"branchId"`
	Stage       struct {
		Title  string `json:"title"`
		Status string `json:"status"`
	} `json:"stage"`
	Risk struct {
		IsInRiskZone bool `json:"isInRiskZone"`
	} `json:"risk"`
	Coefficient struct {
		EligibleAfterAttestation bool `json:"eligibleAfterAttestation"`
	} `json:"coefficient"`
	NextStep struct {
		Scenario string `json:"scenario"`
	} `json:"nextStep"`
	ReviewHistory json.RawMessage `json:"reviewHistory"`
}

type employeeRecord struct {
	raw        json.RawMessage
	projection employeeProjection
}

// EmployeeStore is an immutable in-memory view over synthetic JSON fixtures.
type EmployeeStore struct {
	employees []employeeRecord
	byID      map[string]int
}

// LoadEmployees reads and validates employee fixtures from disk.
func LoadEmployees(path string) (*EmployeeStore, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return NewEmployeeStore(payload)
}

// NewEmployeeStore validates an employees JSON array.
func NewEmployeeStore(payload []byte) (*EmployeeStore, error) {
	var rawEmployees []json.RawMessage
	if err := json.Unmarshal(payload, &rawEmployees); err != nil {
		return nil, fmt.Errorf("decode employees fixture: %w", err)
	}
	if len(rawEmployees) == 0 {
		return nil, errors.New("employees fixture must not be empty")
	}

	records := make([]employeeRecord, 0, len(rawEmployees))
	seenIDs := make(map[string]struct{}, len(rawEmployees))
	for index, raw := range rawEmployees {
		var projection employeeProjection
		if err := json.Unmarshal(raw, &projection); err != nil {
			return nil, fmt.Errorf("decode employee at index %d: %w", index, err)
		}
		if projection.ID == "" || projection.DisplayName == "" {
			return nil, fmt.Errorf("employee at index %d requires id and displayName", index)
		}
		if _, exists := seenIDs[projection.ID]; exists {
			return nil, fmt.Errorf("duplicate employee id %q", projection.ID)
		}
		seenIDs[projection.ID] = struct{}{}
		records = append(records, employeeRecord{raw: append(json.RawMessage(nil), raw...), projection: projection})
	}

	byID := make(map[string]int, len(records))
	for index, record := range records {
		byID[record.projection.ID] = index
	}

	return &EmployeeStore{employees: records, byID: byID}, nil
}

// Get returns a defensive copy of a full employee DTO.
func (store *EmployeeStore) Get(id string) (json.RawMessage, bool) {
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	return append(json.RawMessage(nil), store.employees[index].raw...), true
}

// AssessmentHistory returns the review history embedded in an employee DTO.
func (store *EmployeeStore) AssessmentHistory(id string) (json.RawMessage, bool) {
	index, exists := store.byID[id]
	if !exists {
		return nil, false
	}
	history := store.employees[index].projection.ReviewHistory
	if len(history) == 0 || string(history) == "null" {
		history = json.RawMessage("[]")
	}
	return append(json.RawMessage(nil), history...), true
}

// List returns employees matching query and scope while preserving fixture order.
func (store *EmployeeStore) List(filter EmployeeFilter) ([]json.RawMessage, error) {
	scope := strings.ToLower(strings.TrimSpace(filter.Scope))
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "risk" && scope != "ready" {
		return nil, ErrInvalidScope
	}

	query := strings.ToLower(strings.TrimSpace(filter.Query))
	result := make([]json.RawMessage, 0, len(store.employees))
	for _, employee := range store.employees {
		if query != "" && !matchesQuery(employee.projection, query) {
			continue
		}
		if scope == "risk" && !employee.projection.Risk.IsInRiskZone {
			continue
		}
		if scope == "ready" && !employee.projection.Coefficient.EligibleAfterAttestation {
			continue
		}
		result = append(result, append(json.RawMessage(nil), employee.raw...))
	}
	return result, nil
}

// Summary calculates unfiltered counters used by the HR list header.
func (store *EmployeeStore) Summary() EmployeeSummary {
	summary := EmployeeSummary{Total: len(store.employees)}
	for _, employee := range store.employees {
		if employee.projection.Risk.IsInRiskZone {
			summary.Risk++
		}
		if employee.projection.Stage.Status == "overdue" {
			summary.Overdue++
		}
		if employee.projection.Coefficient.EligibleAfterAttestation {
			summary.ReadyAfterAttestation++
		}
	}
	return summary
}

func matchesQuery(employee employeeProjection, query string) bool {
	return strings.Contains(strings.ToLower(employee.ID), query) ||
		strings.Contains(strings.ToLower(employee.DisplayName), query) ||
		strings.Contains(strings.ToLower(employee.BranchID), query) ||
		strings.Contains(strings.ToLower(employee.Stage.Title), query) ||
		strings.Contains(strings.ToLower(employee.NextStep.Scenario), query)
}
