package duckdbstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wearminsk-collab/wrapper/backend/internal/fixture"
)

func (store *Store) ListLearningMaterials(filter fixture.LearningMaterialFilter) ([]fixture.LearningMaterial, error) {
	rows, err := store.db.QueryContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM learning_material_catalog
		WHERE tenant_id = ?
		ORDER BY position, id`, store.tenantID)
	if err != nil {
		return nil, fmt.Errorf("list learning materials: %w", err)
	}
	defer rows.Close()
	view := fixture.NewLearningMaterialStoreWithItems(nil)
	items := make([]fixture.LearningMaterial, 0)
	for rows.Next() {
		var payload string
		var item fixture.LearningMaterial
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("scan learning material: %w", err)
		}
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return nil, fmt.Errorf("decode learning material: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate learning materials: %w", err)
	}
	view = fixture.NewLearningMaterialStoreWithItems(items)
	return view.ListLearningMaterials(filter)
}

func (store *Store) GetLearningMaterial(id string) (fixture.LearningMaterial, bool, error) {
	var payload string
	err := store.db.QueryRowContext(context.Background(), `
		SELECT payload::VARCHAR
		FROM learning_material_catalog
		WHERE tenant_id = ? AND id = ?`, store.tenantID, strings.TrimSpace(id)).Scan(&payload)
	if err == sql.ErrNoRows {
		return fixture.LearningMaterial{}, false, nil
	}
	if err != nil {
		return fixture.LearningMaterial{}, false, fmt.Errorf("get learning material: %w", err)
	}
	var item fixture.LearningMaterial
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		return fixture.LearningMaterial{}, false, fmt.Errorf("decode learning material: %w", err)
	}
	return item, true, nil
}
