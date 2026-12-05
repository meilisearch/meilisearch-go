package meilisearch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// An index handle is shared between goroutines, so calls that take a primary
// key must not write to it.
func TestIndex_ConcurrentCallsWithPrimaryKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"uid":"movies","primaryKey":"id"}`))
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"taskUid":1,"indexUid":"movies","status":"enqueued"}`))
	}))
	defer srv.Close()

	idx := New(srv.URL).Index("movies")
	opts := &DocumentOptions{PrimaryKey: StringPtr("id")}
	docs := []map[string]int{{"id": 1}}

	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				_, err := idx.AddDocuments(context.Background(), docs, opts)
				assert.NoError(t, err)
				_, err = idx.AddDocumentsNdjson(context.Background(), []byte(`{"id":1}`), opts)
				assert.NoError(t, err)
				_, err = idx.UpdateDocuments(context.Background(), docs, opts)
				assert.NoError(t, err)
				_, err = idx.FetchPrimaryKey(context.Background())
				assert.NoError(t, err)
			}
		}()
	}
	wg.Wait()
}
