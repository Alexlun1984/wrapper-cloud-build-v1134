package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListEmployees(filter fixture.EmployeeFilter) ([]json.RawMessage, fixture.EmployeeSummary, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM employees
		WHERE tenant_id = ?
		ORDER BY display_order, id`, store.tenantID)
	if err != nil {
		return nil, fixture.EmployeeSummary{}, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()
	items := make([]json.RawMessage, 0)
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, fixture.EmployeeSummary{}, fmt.Errorf("scan employee: %w", err)
		}
		items = append(items, json.RawMessage(payload))
	}
	if err := rows.Err(); err != nil {
		return nil, fixture.EmployeeSummary{}, fmt.Errorf("iterate employees: %w", err)
	}
	if len(items) == 0 {
		scope := strings.ToLower(strings.TrimSpace(filter.Scope))
		if scope != "" && scope != "all" && scope != "risk" && scope != "ready" {
			return nil, fixture.EmployeeSummary{}, fixture.ErrInvalidScope
		}
		return items, fixture.EmployeeSummary{}, nil
	}
	payload, err := json.Marshal(items)
	if err != nil {
		return nil, fixture.EmployeeSummary{}, fmt.Errorf("encode employee view: %w", err)
	}
	view, err := fixture.NewEmployeeStore(payload)
	if err != nil {
		return nil, fixture.EmployeeSummary{}, fmt.Errorf("build employee view: %w", err)
	}
	filtered, err := view.List(filter)
	if err != nil {
		return nil, fixture.EmployeeSummary{}, err
	}
	return filtered, view.Summary(), nil
}

func (store *Store) GetEmployee(id string) (json.RawMessage, bool, error) {
	return store.queryJSON(`
		SELECT payload::VARCHAR FROM employees WHERE tenant_id = ? AND id = ?`, store.tenantID, id)
}

func (store *Store) EmployeeAssessmentHistory(id string) (json.RawMessage, bool, error) {
	payload, ok, err := store.GetEmployee(id)
	if err != nil || !ok {
		return nil, ok, err
	}
	viewPayload, err := json.Marshal([]json.RawMessage{payload})
	if err != nil {
		return nil, false, fmt.Errorf("encode employee history view: %w", err)
	}
	view, err := fixture.NewEmployeeStore(viewPayload)
	if err != nil {
		return nil, false, fmt.Errorf("build employee history view: %w", err)
	}
	history, ok := view.AssessmentHistory(id)
	return history, ok, nil
}

func (store *Store) GetPracticalTask(id string) (json.RawMessage, bool, error) {
	return store.queryJSON(`
		SELECT payload::VARCHAR FROM practical_tasks WHERE tenant_id = ? AND id = ?`, store.tenantID, id)
}

func (store *Store) ListPracticalTasks(filter fixture.PracticalTaskFilter) ([]json.RawMessage, fixture.PracticalTaskSummary, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM practical_tasks
		WHERE tenant_id = ?
		ORDER BY created_at DESC, id DESC`, store.tenantID)
	if err != nil {
		return nil, fixture.PracticalTaskSummary{}, fmt.Errorf("list practical tasks: %w", err)
	}
	defer rows.Close()
	payloads := make([]json.RawMessage, 0)
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return nil, fixture.PracticalTaskSummary{}, fmt.Errorf("scan practical task: %w", err)
		}
		payloads = append(payloads, json.RawMessage(payload))
	}
	if err := rows.Err(); err != nil {
		return nil, fixture.PracticalTaskSummary{}, fmt.Errorf("iterate practical tasks: %w", err)
	}
	if len(payloads) == 0 {
		status := strings.ToLower(strings.TrimSpace(filter.Status))
		if status != "" && status != "all" && status != "assigned" && status != "in_progress" && status != "awaiting_review" && status != "closed" {
			return nil, fixture.PracticalTaskSummary{}, fixture.ErrInvalidPracticeStatus
		}
		return payloads, fixture.PracticalTaskSummary{}, nil
	}
	payload, err := json.Marshal(payloads)
	if err != nil {
		return nil, fixture.PracticalTaskSummary{}, fmt.Errorf("encode practical task view: %w", err)
	}
	view, err := fixture.NewPracticalTaskStore(payload)
	if err != nil {
		return nil, fixture.PracticalTaskSummary{}, fmt.Errorf("build practical task view: %w", err)
	}
	return view.ListPracticalTasks(filter)
}

func (store *Store) NextPracticalTaskForEmployee(employeeID string) (json.RawMessage, bool, error) {
	return store.queryJSON(`
		SELECT payload::VARCHAR
		FROM practical_tasks
		WHERE tenant_id = ? AND employee_id = ?
		ORDER BY CASE WHEN status <> 'closed' THEN 0 ELSE 1 END,
		         attempt_number DESC, id DESC
		LIMIT 1`, store.tenantID, employeeID)
}

func (store *Store) queryJSON(query string, args ...any) (json.RawMessage, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), query, args...).Scan(&payload)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !json.Valid([]byte(payload)) {
		return nil, false, fmt.Errorf("database returned invalid JSON")
	}
	return json.RawMessage(payload), true, nil
}
