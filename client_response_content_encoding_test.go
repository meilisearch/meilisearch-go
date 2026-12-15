package meilisearch

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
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

func TestClient_ResponseDecodeEncoderFailure(t *testing.T) {
	tests := []struct {
		name            string
		endpoint        string
		contentEncoding string
		wantErr         bool
	}{
		{name: "identity bypasses failing decoder", endpoint: "/success-get"},
		{
			name:            "matching encoding calls failing decoder",
			endpoint:        "/encoded-response-decode-failure",
			contentEncoding: GzipEncoding.String(),
			wantErr:         true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			headers := make(http.Header)
			headers.Set("Content-Type", "application/json")
			if test.contentEncoding != "" {
				headers.Set("Content-Encoding", test.contentEncoding)
			}
			requests := 0
			transport := &mockRoundTripper{fn: func(request *http.Request) (*http.Response, error) {
				requests++
				if request.Method != http.MethodGet || request.URL.Path != test.endpoint {
					t.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     headers,
					Body:       io.NopCloser(strings.NewReader(`{"message":"get successful"}`)),
				}, nil
			}}
			c := newClient(&http.Client{Transport: transport}, "http://sdk.invalid", "testAPIKey", &clientConfig{
				contentEncoding: GzipEncoding,
				jsonMarshal:     json.Marshal,
				jsonUnmarshal:   json.Unmarshal,
				disableRetry:    true,
			})
			c.encoder = failingEncoder{}
			response := &mockResponse{}
			err := c.executeRequest(context.Background(), &internalRequest{
				endpoint:            test.endpoint,
				method:              http.MethodGet,
				withResponse:        response,
				acceptedStatusCodes: []int{http.StatusOK},
			})
			if requests != 1 {
				t.Errorf("sent %d requests, want 1", requests)
			}
			if test.wantErr {
				var apiError *Error
				if !errors.As(err, &apiError) || apiError.ErrCode != ErrCodeResponseUnmarshalBody {
					t.Fatalf("got %v, want response unmarshal error", err)
				}
				if !strings.Contains(err.Error(), "dummy decode failure") {
					t.Fatalf("got %v, want the injected decoder failure", err)
				}
			} else {
				if err != nil {
					t.Fatalf("identity response invoked the failing decoder: %v", err)
				}
				if response.Message != "get successful" {
					t.Errorf("decoded response = %+v", response)
				}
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
