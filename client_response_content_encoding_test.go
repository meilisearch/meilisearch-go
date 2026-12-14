package meilisearch

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/andybalholm/brotli"
)

func TestClient_IdentityResponseWithConfiguredEncoding(t *testing.T) {
	const keyJSON = `{"name":"Regression key","uid":"key-1","actions":["search"],"indexes":["books"],"expiresAt":null}`
	type responseCase struct {
		name          string
		encoding      ContentEncoding
		encoded       bool
		customJSON    bool
		nullResponse  bool
		wantJSONCalls int
	}
	tests := []responseCase{
		{name: "plain/json"},
		{name: "plain/custom_json", customJSON: true, wantJSONCalls: 1},
		{name: "plain/null", customJSON: true, nullResponse: true},
	}
	for _, encoding := range []ContentEncoding{GzipEncoding, DeflateEncoding, BrotliEncoding} {
		tests = append(tests,
			responseCase{name: encoding.String() + "/identity", encoding: encoding},
			responseCase{name: encoding.String() + "/encoded", encoding: encoding, encoded: true},
			responseCase{name: encoding.String() + "/custom_json", encoding: encoding, customJSON: true, wantJSONCalls: 1},
			responseCase{name: encoding.String() + "/null", encoding: encoding, customJSON: true, nullResponse: true},
		)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := []byte(keyJSON)
			if test.nullResponse {
				payload = []byte("null")
			}
			responseHeaders := make(http.Header)
			responseHeaders.Set("Content-Type", "application/json")
			if test.encoded {
				payload = encodeKeyResponse(t, test.encoding, payload)
				responseHeaders.Set("Content-Encoding", test.encoding.String())
			}
			requests := 0
			customCalls := 0
			client := &http.Client{Transport: &mockRoundTripper{
				fn: func(request *http.Request) (*http.Response, error) {
					requests++
					if request.Method != http.MethodGet || request.URL.Path != "/keys/key-1" {
						t.Errorf("unexpected SDK request: %s %s", request.Method, request.URL.Path)
					}
					if got := request.Header.Get("Accept-Encoding"); got != test.encoding.String() {
						t.Errorf("Accept-Encoding = %q, want %q", got, test.encoding.String())
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     responseHeaders,
						Body:       io.NopCloser(bytes.NewReader(payload)),
					}, nil
				},
			}}
			options := []Option{WithCustomClient(client)}
			if !test.encoding.IsZero() {
				options = append(options, WithContentEncoding(test.encoding, DefaultCompression))
			}
			if test.customJSON {
				options = append(options, WithCustomJsonUnmarshaler(func(data []byte, value interface{}) error {
					customCalls++
					return json.Unmarshal(data, value)
				}))
			}
			key, err := New("http://sdk.invalid", options...).GetKey(context.Background(), "key-1")
			if err != nil {
				t.Fatalf("GetKey rejected a successful response: %v", err)
			}
			if requests != 1 {
				t.Errorf("SDK sent %d requests, want 1", requests)
			}
			if key == nil {
				t.Fatal("GetKey returned a nil key")
			}
			if test.nullResponse {
				if key.UID != "" || key.Name != "" {
					t.Errorf("null response populated a key: %+v", key)
				}
			} else if key.UID != "key-1" || key.Name != "Regression key" {
				t.Errorf("GetKey did not decode the successful response: %+v", key)
			}
			if test.customJSON && customCalls != test.wantJSONCalls {
				t.Errorf("custom JSON unmarshaller called %d times, want %d", customCalls, test.wantJSONCalls)
			}
		})
	}
}

func encodeKeyResponse(t *testing.T, encoding ContentEncoding, payload []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	var writer io.WriteCloser
	switch encoding {
	case GzipEncoding:
		writer = gzip.NewWriter(&buffer)
	case DeflateEncoding:
		writer = zlib.NewWriter(&buffer)
	case BrotliEncoding:
		writer = brotli.NewWriter(&buffer)
	default:
		t.Fatalf("unsupported response fixture encoding: %s", encoding)
	}
	if _, err := writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
