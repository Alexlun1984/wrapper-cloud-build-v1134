package handler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

type MemoryChatHistoryStore struct {
	mu    sync.RWMutex
	items map[string][]rag.ChatExchange
}

func NewMemoryChatHistoryStore() *MemoryChatHistoryStore {
	return &MemoryChatHistoryStore{items: make(map[string][]rag.ChatExchange)}
}

func (store *MemoryChatHistoryStore) ListChatHistory(_ context.Context, actorID string, limit int) ([]rag.ChatExchange, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	items := store.items[actorID]
	if limit > 0 && len(items) > limit {
		items = items[len(items)-limit:]
	}
	return append([]rag.ChatExchange(nil), items...), nil
}

func (store *MemoryChatHistoryStore) AppendChatExchange(_ context.Context, actorID, question string, answer rag.ChatAnswer, now time.Time) (rag.ChatExchange, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	item := rag.ChatExchange{ID: fmt.Sprintf("CHAT-%d", now.UnixNano()), Question: question, Answer: answer, CreatedAt: now.UTC()}
	store.items[actorID] = append(store.items[actorID], item)
	return item, nil
}

func (store *MemoryChatHistoryStore) ClearChatHistory(_ context.Context, actorID string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.items, actorID)
	return nil
}
