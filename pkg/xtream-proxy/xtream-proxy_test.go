package xtreamproxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetCachedAllLiveStreamsCategoryFallbackAndStaleCache(t *testing.T) {
	var bulkCalls int32
	var failAll int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		action := q.Get("action")
		catID := q.Get("category_id")

		w.Header().Set("Content-Type", "application/json")

		if action == "" {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"user_info": map[string]interface{}{
					"username": "u",
					"password": "p",
					"auth":     1,
					"status":   "Active",
				},
				"server_info": map[string]interface{}{
					"url": "127.0.0.1",
				},
			})
			return
		}

		if atomic.LoadInt32(&failAll) == 1 {
			http.Error(w, "upstream down", http.StatusBadGateway)
			return
		}

		switch action {
		case "get_live_categories":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{"category_id": "10", "category_name": "News"},
				{"category_id": "20", "category_name": "Sports"},
			})
		case "get_live_streams":
			if catID == "" {
				atomic.AddInt32(&bulkCalls, 1)
				http.Error(w, "bulk timeout", http.StatusGatewayTimeout)
				return
			}
			if catID == "10" {
				_ = json.NewEncoder(w).Encode([]map[string]interface{}{
					{"stream_id": 101, "name": "News 1", "category_id": "10"},
				})
				return
			}
			if catID == "20" {
				_ = json.NewEncoder(w).Encode([]map[string]interface{}{
					{"stream_id": 201, "name": "Sports 1", "category_id": "20"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode([]interface{}{})
		default:
			_ = json.NewEncoder(w).Encode([]interface{}{})
		}
	}))
	defer srv.Close()

	cli, err := New("u", "p", srv.URL, "TestAgent")
	if err != nil {
		t.Fatalf("New() failed: %v", err)
	}

	// 1. Bulk fails with 504 -> should fall back to category-by-category and return both channels
	streams, err := cli.GetCachedAllLiveStreams()
	if err != nil {
		t.Fatalf("GetCachedAllLiveStreams() fallback failed: %v", err)
	}
	if len(streams) != 2 {
		t.Fatalf("expected 2 streams from category fallback, got %d", len(streams))
	}
	if atomic.LoadInt32(&bulkCalls) == 0 {
		t.Fatalf("expected bulk get_live_streams to be attempted first")
	}

	// 2. Expire cache and simulate total upstream outage -> should serve stale cached streams
	cli.liveStreamsCacheMu.Lock()
	cli.liveStreamsCache.expiresAt = time.Now().Add(-1 * time.Minute)
	cli.liveStreamsCacheMu.Unlock()
	atomic.StoreInt32(&failAll, 1)

	staleStreams, err := cli.GetCachedAllLiveStreams()
	if err != nil {
		t.Fatalf("expected stale cache fallback on upstream failure, got error: %v", err)
	}
	if len(staleStreams) != 2 {
		t.Fatalf("expected 2 stale streams, got %d", len(staleStreams))
	}
}
