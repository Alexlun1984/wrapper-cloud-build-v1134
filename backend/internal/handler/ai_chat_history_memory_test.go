package handler

import (
	"context"
	"testing"
	"time"

	"github.com/wearminsk-collab/wrapper/backend/internal/rag"
)

func TestMemoryChatHistoryIsIsolatedLimitedAndClearable(t *testing.T) {
	store := NewMemoryChatHistoryStore()
	now := time.Date(2026, 7, 29, 12, 0, 0, 0, time.UTC)
	for index, question := range []string{"one", "two", "three"} {
		if _, err := store.AppendChatExchange(context.Background(), "EMP-1", question, rag.ChatAnswer{Answer: question}, now.Add(time.Duration(index)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.AppendChatExchange(context.Background(), "EMP-2", "private", rag.ChatAnswer{Answer: "private"}, now); err != nil {
		t.Fatal(err)
	}
	items, err := store.ListChatHistory(context.Background(), "EMP-1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Question != "two" || items[1].Question != "three" {
		t.Fatalf("unexpected limited history: %+v", items)
	}
	if err := store.ClearChatHistory(context.Background(), "EMP-1"); err != nil {
		t.Fatal(err)
	}
	items, err = store.ListChatHistory(context.Background(), "EMP-1", 10)
	if err != nil || len(items) != 0 {
		t.Fatalf("history was not cleared: items=%+v err=%v", items, err)
	}
	other, err := store.ListChatHistory(context.Background(), "EMP-2", 10)
	if err != nil || len(other) != 1 {
		t.Fatalf("other actor history changed: items=%+v err=%v", other, err)
	}
}
