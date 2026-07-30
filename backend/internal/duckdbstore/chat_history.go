package duckdbstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

func (store *Store) ListChatHistory(ctx context.Context, actorID string, limit int) ([]rag.ChatExchange, error) {
	if limit < 1 {
		limit = rag.DefaultHistoryLimit
	}
	rows, err := store.db.QueryContext(ctx, `
		SELECT id, question, answer, created_at FROM (
			SELECT id, question, answer, created_at FROM ai_chat_history
			WHERE tenant_id = ? AND actor_id = ?
			ORDER BY created_at DESC LIMIT ?
		) history ORDER BY created_at ASC`, store.tenantID, actorID, limit)
	if err != nil {
		return nil, fmt.Errorf("list chat history: %w", err)
	}
	defer rows.Close()
	items := make([]rag.ChatExchange, 0)
	for rows.Next() {
		var item rag.ChatExchange
		var answerJSON string
		if err := rows.Scan(&item.ID, &item.Question, &answerJSON, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan chat history: %w", err)
		}
		if err := json.Unmarshal([]byte(answerJSON), &item.Answer); err != nil {
			return nil, fmt.Errorf("decode chat answer: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (store *Store) AppendChatExchange(ctx context.Context, actorID, question string, answer rag.ChatAnswer, now time.Time) (rag.ChatExchange, error) {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	item := rag.ChatExchange{ID: fmt.Sprintf("CHAT-%d", now.UnixNano()), Question: question, Answer: answer, CreatedAt: now.UTC()}
	payload, err := json.Marshal(answer)
	if err != nil {
		return rag.ChatExchange{}, fmt.Errorf("encode chat answer: %w", err)
	}
	if _, err := store.db.ExecContext(ctx, `
		INSERT INTO ai_chat_history(tenant_id,id,actor_id,question,answer,created_at)
		VALUES(?,?,?,?,CAST(? AS JSON),?)`, store.tenantID, item.ID, actorID, question, string(payload), item.CreatedAt); err != nil {
		return rag.ChatExchange{}, fmt.Errorf("append chat exchange: %w", err)
	}
	return item, nil
}

func (store *Store) ClearChatHistory(ctx context.Context, actorID string) error {
	store.writeMu.Lock()
	defer store.writeMu.Unlock()
	if _, err := store.db.ExecContext(ctx, `DELETE FROM ai_chat_history WHERE tenant_id = ? AND actor_id = ?`, store.tenantID, actorID); err != nil {
		return fmt.Errorf("clear chat history: %w", err)
	}
	return nil
}
