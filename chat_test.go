package meilisearch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChatCompletionStream_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"chat completions are not enabled","code":"feature_not_enabled","type":"invalid_request","link":"https://docs.meilisearch.com/errors#feature_not_enabled"}`))
	}))
	defer srv.Close()

	tests := []struct {
		name    string
		options []Option
	}{
		{name: "plain"},
		{name: "gzip", options: []Option{WithContentEncoding(GzipEncoding, DefaultCompression)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := New(srv.URL, tt.options...)
			stream, err := client.ChatCompletionStream(context.Background(), "my-workspace", &ChatCompletionQuery{
				Model:    "gpt-4o-mini",
				Messages: []*ChatCompletionMessage{{Role: ChatRoleUser, Content: "Hello"}},
			})
			require.Nil(t, stream)

			var meiliErr *Error
			require.ErrorAs(t, err, &meiliErr)
			require.Equal(t, APIError, meiliErr.ErrCode)
			require.Equal(t, http.StatusBadRequest, meiliErr.StatusCode)
			require.Equal(t, APIErrCodeFeatureNotEnabled, meiliErr.APIError.Code)
			require.Equal(t, "ChatCompletionStream", meiliErr.Function)
		})
	}
}

func TestChatCompletionStream_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data: {\"id\":\"chatcmpl-1\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Hi\"}}]}\n\ndata: [DONE]\n\n"))
	}))
	defer srv.Close()

	stream, err := New(srv.URL).ChatCompletionStream(context.Background(), "my-workspace", &ChatCompletionQuery{
		Model:    "gpt-4o-mini",
		Messages: []*ChatCompletionMessage{{Role: ChatRoleUser, Content: "Hello"}},
	})
	require.NoError(t, err)
	require.NotNil(t, stream)
	defer func() { _ = stream.Close() }()

	var chunks []*ChatCompletionStreamChunk
	for stream.Next() {
		chunks = append(chunks, stream.Current())
	}
	require.NoError(t, stream.Err())
	require.Len(t, chunks, 1)
	require.Equal(t, "chatcmpl-1", chunks[0].ID)
	require.Len(t, chunks[0].Choices, 1)
	require.Equal(t, "Hi", *chunks[0].Choices[0].Delta.Content)
}
