package meilisearch

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type sampleStructure struct {
	ImportantString string `json:"important_string"`
}

func Test_GolangJSONEncoder(t *testing.T) {
	t.Parallel()

	var (
		ss = &sampleStructure{
			ImportantString: "Hello World",
		}
		importantString             = `{"important_string":"Hello World"}`
		jsonEncoder     JSONMarshal = json.Marshal
	)

	raw, err := jsonEncoder(ss)
	require.NoError(t, err)

	require.Equal(t, string(raw), importantString)
}

func Test_DefaultJSONEncoder(t *testing.T) {
	t.Parallel()

	var (
		ss = &sampleStructure{
			ImportantString: "Hello World",
		}
		importantString             = `{"important_string":"Hello World"}`
		jsonEncoder     JSONMarshal = json.Marshal
	)

	raw, err := jsonEncoder(ss)
	require.NoError(t, err)

	require.Equal(t, string(raw), importantString)
}

func Test_DefaultJSONDecoder(t *testing.T) {
	t.Parallel()

	var (
		ss              sampleStructure
		importantString               = []byte(`{"important_string":"Hello World"}`)
		jsonDecoder     JSONUnmarshal = json.Unmarshal
	)

	err := jsonDecoder(importantString, &ss)
	require.NoError(t, err)
	require.Equal(t, "Hello World", ss.ImportantString)
}

func TestSearchRequest_validate(t *testing.T) {
	t.Parallel()

	t.Run("Hybrid is nil", func(t *testing.T) {
		sr := &SearchRequest{Hybrid: nil}
		sr.validate()
		// Should not panic or set anything
		require.Nil(t, sr.Hybrid)
	})

	t.Run("Hybrid non-nil, Embedder empty", func(t *testing.T) {
		sr := &SearchRequest{Hybrid: &SearchRequestHybrid{Embedder: ""}}
		sr.validate()
		require.NotNil(t, sr.Hybrid)
		require.Equal(t, "default", sr.Hybrid.Embedder)
	})

	t.Run("Hybrid non-nil, Embedder set", func(t *testing.T) {
		sr := &SearchRequest{Hybrid: &SearchRequestHybrid{Embedder: "custom"}}
		sr.validate()
		require.NotNil(t, sr.Hybrid)
		require.Equal(t, "custom", sr.Hybrid.Embedder)
	})
}

func TestSearchRequest_Personalize(t *testing.T) {
	t.Parallel()

	t.Run("Personalize is nil by default", func(t *testing.T) {
		sr := &SearchRequest{Query: "test"}
		data, err := json.Marshal(sr)
		require.NoError(t, err)
		require.NotContains(t, string(data), "personalize",
			"personalize should be omitted when nil")
	})

	t.Run("Personalize serializes to expected JSON shape", func(t *testing.T) {
		sr := &SearchRequest{
			Query: "keyboard",
			Personalize: &SearchRequestPersonalize{
				UserContext: "Prefers compact mechanical keyboards",
			},
		}
		data, err := json.Marshal(sr)
		require.NoError(t, err)

		var got map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(data, &got))
		require.Contains(t, got, "personalize", "personalize field must be present in JSON")

		var p map[string]string
		require.NoError(t, json.Unmarshal(got["personalize"], &p))
		require.Equal(t, "Prefers compact mechanical keyboards", p["userContext"])
	})

	t.Run("Personalize with empty UserContext still serializes the field", func(t *testing.T) {
		sr := &SearchRequest{
			Query:       "test",
			Personalize: &SearchRequestPersonalize{UserContext: ""},
		}
		data, err := json.Marshal(sr)
		require.NoError(t, err)

		var got map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(data, &got))
		require.Contains(t, got, "personalize", "personalize object must be present even when UserContext is empty")

		var p map[string]string
		require.NoError(t, json.Unmarshal(got["personalize"], &p))
		require.Equal(t, "", p["userContext"], "userContext must be present with empty value")
	})

	t.Run("Personalize round-trips through JSON unmarshal", func(t *testing.T) {
		original := &SearchRequest{
			Query: "roundtrip",
			Personalize: &SearchRequestPersonalize{
				UserContext: "Prefers lightweight trail running shoes",
			},
		}
		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded SearchRequest
		require.NoError(t, json.Unmarshal(data, &decoded))
		require.NotNil(t, decoded.Personalize, "Personalize must populate after unmarshal")
		require.Equal(t, "Prefers lightweight trail running shoes", decoded.Personalize.UserContext)
	})
}

func TestTimestampz_String(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input    Timestampz
		expected string
	}{
		{0, "1970-01-01T00:00:00Z"},
		{-1, "1969-12-31T23:59:59Z"},
	}

	for _, c := range cases {
		require.Equal(t, c.expected, c.input.String())
	}
}

func TestTimestampz_ToTime(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input    Timestampz
		expected time.Time
	}{
		{0, time.Unix(0, 0).UTC()},
		{-1, time.Unix(-1, 0).UTC()},
	}

	for _, c := range cases {
		require.Equal(t, c.expected, c.input.ToTime())
	}
}

func TestUpdateNetwork_MarshalJSON(t *testing.T) {
	t.Parallel()

	type R = Opt[UpdateRemote]

	tests := []struct {
		name     string
		in       UpdateNetworkRequest
		wantJSON string
	}{
		{
			name:     "omit all when both fields are zero value",
			in:       UpdateNetworkRequest{},
			wantJSON: `{}`,
		},
		{
			name: "self set, remotes omitted",
			in: UpdateNetworkRequest{
				Self: String("primary-node"),
			},
			wantJSON: `{"self":"primary-node"}`,
		},
		{
			name: "self null, remotes omitted",
			in: UpdateNetworkRequest{
				Self: Null[string](),
			},
			wantJSON: `{"self":null}`,
		},
		{
			name: "remotes set (one valid remote, one null), self omitted",
			in: UpdateNetworkRequest{
				Remotes: NewOpt(map[string]R{
					"east": NewOpt(UpdateRemote{
						URL: String("https://east.example.com"),
					}),
					"west": Null[UpdateRemote](),
				}),
			},
			wantJSON: `{
				"remotes": {
					"east": { "url": "https://east.example.com" },
					"west": null
				}
			}`,
		},
		{
			name: "self set and remotes set",
			in: UpdateNetworkRequest{
				Self: String("primary"),
				Remotes: NewOpt(map[string]R{
					"a": NewOpt(UpdateRemote{URL: String("https://a.example.com"), SearchAPIKey: String("sek_a")}),
					"b": NewOpt(UpdateRemote{URL: Null[string]()}),
				}),
			},
			wantJSON: `{
				"self":"primary",
				"remotes": {
					"a": {"url":"https://a.example.com","searchApiKey":"sek_a"},
					"b": {"url":null}
				}
			}`,
		},
		{
			name: "remotes explicitly null",
			in: UpdateNetworkRequest{
				Self:    String("primary"),
				Remotes: Null[map[string]R](),
			},
			wantJSON: `{"self":"primary","remotes":null}`,
		},
		{
			name: "leader set",
			in: UpdateNetworkRequest{
				Leader: String("uuid"),
			},
			wantJSON: `{"leader": "uuid"}`,
		},
		{
			name: "leader explicitly null",
			in: UpdateNetworkRequest{
				Leader: Null[string](),
			},
			wantJSON: `{"leader": null}`,
		},
		{
			name: "version set",
			in: UpdateNetworkRequest{
				Version: String("uuid"),
			},
			wantJSON: `{"version": "uuid"}`,
		},
		{
			name: "version explicitly null",
			in: UpdateNetworkRequest{
				Version: Null[string](),
			},
			wantJSON: `{"version": null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.MarshalJSON()
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}

func TestRemote_MarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       UpdateRemote
		wantJSON string
	}{
		{
			name:     "omit all when both fields are zero value",
			in:       UpdateRemote{},
			wantJSON: `{}`,
		},
		{
			name:     "url set, searchApiKey omitted",
			in:       UpdateRemote{URL: String("https://east.example.com")},
			wantJSON: `{"url":"https://east.example.com"}`,
		},
		{
			name:     "url null, searchApiKey omitted",
			in:       UpdateRemote{URL: Null[string]()},
			wantJSON: `{"url":null}`,
		},
		{
			name:     "url set, searchApiKey null",
			in:       UpdateRemote{URL: String("https://east.example.com"), SearchAPIKey: Null[string]()},
			wantJSON: `{"url":"https://east.example.com","searchApiKey":null}`,
		},
		{
			name:     "both set",
			in:       UpdateRemote{URL: String("https://east.example.com"), SearchAPIKey: String("sek_abc")},
			wantJSON: `{"url":"https://east.example.com","searchApiKey":"sek_abc"}`,
		},
		{
			name:     "writeApiKey set",
			in:       UpdateRemote{WriteAPIKey: String("TEST-API-KEY")},
			wantJSON: `{"writeApiKey": "TEST-API-KEY"}`,
		},
		{
			name:     "writeApiKey null",
			in:       UpdateRemote{WriteAPIKey: Null[string]()},
			wantJSON: `{"writeApiKey": null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.MarshalJSON()
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}

func TestUpdateRemoteShard_MarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       UpdateRemoteShard
		wantJSON string
	}{
		{
			name:     "omit all when all fields are zero value",
			in:       UpdateRemoteShard{},
			wantJSON: `{}`,
		},
		{
			name:     "remotes set",
			in:       UpdateRemoteShard{Remotes: NewOpt([]string{"remote1", "remote2"})},
			wantJSON: `{"remotes":["remote1","remote2"]}`,
		},
		{
			name:     "remotes null",
			in:       UpdateRemoteShard{Remotes: Null[[]string]()},
			wantJSON: `{"remotes":null}`,
		},
		{
			name:     "addRemotes set",
			in:       UpdateRemoteShard{AddRemotes: NewOpt([]string{"remote3"})},
			wantJSON: `{"addRemotes":["remote3"]}`,
		},
		{
			name:     "addRemotes null",
			in:       UpdateRemoteShard{AddRemotes: Null[[]string]()},
			wantJSON: `{"addRemotes":null}`,
		},
		{
			name:     "removeRemotes set",
			in:       UpdateRemoteShard{RemoveRemotes: NewOpt([]string{"remote1"})},
			wantJSON: `{"removeRemotes":["remote1"]}`,
		},
		{
			name:     "removeRemotes null",
			in:       UpdateRemoteShard{RemoveRemotes: Null[[]string]()},
			wantJSON: `{"removeRemotes":null}`,
		},
		{
			name: "all fields set",
			in: UpdateRemoteShard{
				Remotes:       NewOpt([]string{"remote1", "remote2"}),
				AddRemotes:    NewOpt([]string{"remote3"}),
				RemoveRemotes: NewOpt([]string{"remote4"}),
			},
			wantJSON: `{"remotes":["remote1","remote2"],"addRemotes":["remote3"],"removeRemotes":["remote4"]}`,
		},
		{
			name: "mixed null and set",
			in: UpdateRemoteShard{
				Remotes:       Null[[]string](),
				AddRemotes:    NewOpt([]string{"remote1"}),
				RemoveRemotes: Null[[]string](),
			},
			wantJSON: `{"remotes":null,"addRemotes":["remote1"],"removeRemotes":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.MarshalJSON()
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}

func TestUpdateNetwork_MarshalJSON_Shards(t *testing.T) {
	t.Parallel()

	type R = Opt[UpdateRemoteShard]

	tests := []struct {
		name     string
		in       UpdateNetworkRequest
		wantJSON string
	}{
		{
			name: "shards set with one shard",
			in: UpdateNetworkRequest{
				Shards: NewOpt(map[string]R{
					"shard1": NewOpt(UpdateRemoteShard{
						Remotes: NewOpt([]string{"remote1", "remote2"}),
					}),
				}),
			},
			wantJSON: `{"shards":{"shard1":{"remotes":["remote1","remote2"]}}}`,
		},
		{
			name: "shards set with multiple shards",
			in: UpdateNetworkRequest{
				Shards: NewOpt(map[string]R{
					"shard1": NewOpt(UpdateRemoteShard{
						Remotes: NewOpt([]string{"remote1"}),
					}),
					"shard2": NewOpt(UpdateRemoteShard{
						AddRemotes: NewOpt([]string{"remote2"}),
					}),
				}),
			},
			wantJSON: `{"shards":{"shard1":{"remotes":["remote1"]},"shard2":{"addRemotes":["remote2"]}}}`,
		},
		{
			name: "shards null",
			in: UpdateNetworkRequest{
				Shards: Null[map[string]R](),
			},
			wantJSON: `{"shards":null}`,
		},
		{
			name: "shards with null shard",
			in: UpdateNetworkRequest{
				Shards: NewOpt(map[string]R{
					"shard1": Null[UpdateRemoteShard](),
				}),
			},
			wantJSON: `{"shards":{"shard1":null}}`,
		},
		{
			name: "all fields including shards",
			in: UpdateNetworkRequest{
				Self:    String("primary"),
				Leader:  String("leader-uuid"),
				Version: String("v1"),
				Remotes: NewOpt(map[string]Opt[UpdateRemote]{
					"remote1": NewOpt(UpdateRemote{URL: String("https://remote1.example.com")}),
				}),
				Shards: NewOpt(map[string]R{
					"shard1": NewOpt(UpdateRemoteShard{
						Remotes: NewOpt([]string{"remote1"}),
					}),
				}),
			},
			wantJSON: `{
				"self":"primary",
				"leader":"leader-uuid",
				"remotes":{"remote1":{"url":"https://remote1.example.com"}},
				"shards":{"shard1":{"remotes":["remote1"]}},
				"version":"v1"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.MarshalJSON()
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}

func TestTimestampz_EdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		input          Timestampz
		expectedString string
		expectedTime   time.Time
	}{
		{
			name:           "positive timestamp",
			input:          1609459200, // 2021-01-01 00:00:00 UTC
			expectedString: "2021-01-01T00:00:00Z",
			expectedTime:   time.Unix(1609459200, 0).UTC(),
		},
		{
			name:           "large timestamp",
			input:          2147483647, // max int32
			expectedString: "2038-01-19T03:14:07Z",
			expectedTime:   time.Unix(2147483647, 0).UTC(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expectedString, tt.input.String())
			require.Equal(t, tt.expectedTime, tt.input.ToTime())
		})
	}
}

func TestSearchRequest_ValidateEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("Hybrid embedder already set to custom value", func(t *testing.T) {
		sr := &SearchRequest{
			Hybrid: &SearchRequestHybrid{
				Embedder:      "custom-embedder",
				SemanticRatio: FloatPtr(0.5),
			},
		}
		sr.validate()
		require.NotNil(t, sr.Hybrid)
		require.Equal(t, "custom-embedder", sr.Hybrid.Embedder)
		require.Equal(t, 0.5, *sr.Hybrid.SemanticRatio)
	})

	t.Run("SearchRequest with no hybrid", func(t *testing.T) {
		sr := &SearchRequest{
			Query: "test query",
			Limit: 10,
		}
		sr.validate()
		require.Nil(t, sr.Hybrid)
	})
}

func TestUpdateNetworkRequest_RoundTrip(t *testing.T) {
	t.Parallel()

	original := UpdateNetworkRequest{
		Self:    String("primary-node"),
		Leader:  String("leader-uuid"),
		Version: String("v1.2.3"),
		Remotes: NewOpt(map[string]Opt[UpdateRemote]{
			"east": NewOpt(UpdateRemote{
				URL:          String("https://east.example.com"),
				SearchAPIKey: String("sek_east"),
				WriteAPIKey:  String("wek_east"),
			}),
			"west": NewOpt(UpdateRemote{
				URL:          String("https://west.example.com"),
				SearchAPIKey: Null[string](),
			}),
		}),
		Shards: NewOpt(map[string]Opt[UpdateRemoteShard]{
			"shard1": NewOpt(UpdateRemoteShard{
				Remotes: NewOpt([]string{"east", "west"}),
			}),
		}),
	}

	// Marshal
	data, err := original.MarshalJSON()
	require.NoError(t, err)

	// Verify JSON structure
	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	require.NoError(t, err)

	// Check top-level fields
	require.Equal(t, "primary-node", result["self"])
	require.Equal(t, "leader-uuid", result["leader"])
	require.Equal(t, "v1.2.3", result["version"])
	require.Contains(t, result, "remotes")
	require.Contains(t, result, "shards")
}

func TestUpdateRemote_AllFieldsNull(t *testing.T) {
	t.Parallel()

	remote := UpdateRemote{
		URL:          Null[string](),
		SearchAPIKey: Null[string](),
		WriteAPIKey:  Null[string](),
	}

	data, err := remote.MarshalJSON()
	require.NoError(t, err)
	require.JSONEq(t, `{"url":null,"searchApiKey":null,"writeApiKey":null}`, string(data))
}

func TestUpdateRemoteShard_EmptySlices(t *testing.T) {
	t.Parallel()

	shard := UpdateRemoteShard{
		Remotes:       NewOpt([]string{}),
		AddRemotes:    NewOpt([]string{}),
		RemoveRemotes: NewOpt([]string{}),
	}

	data, err := shard.MarshalJSON()
	require.NoError(t, err)
	require.JSONEq(t, `{"remotes":[],"addRemotes":[],"removeRemotes":[]}`, string(data))
}

func TestMultiSearchFederation_Distinct(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		in       MultiSearchFederation
		wantJSON string
	}{
		{
			name:     "distinct omitted when empty",
			in:       MultiSearchFederation{},
			wantJSON: `{}`,
		},
		{
			name: "distinct set to attribute name",
			in: MultiSearchFederation{
				Distinct: "product_id",
			},
			wantJSON: `{"distinct":"product_id"}`,
		},
		{
			name: "distinct set alongside other federation options",
			in: MultiSearchFederation{
				Offset:   0,
				Limit:    20,
				Distinct: "sku",
			},
			wantJSON: `{"limit":20,"distinct":"sku"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.in)
			require.NoError(t, err)
			require.JSONEq(t, tt.wantJSON, string(got))
		})
	}
}

// Task network payloads returned by Meilisearch Enterprise Edition v1.56.1 with replication enabled.
const (
	taskNetworkReplicatedJSON = `{"origin":{"remoteName":"ms-0","taskUid":2,"networkVersion":"01a1b63b-3123-7a70-9cb4-8ca067076c72"}}`
	taskNetworkLeaderJSON     = `{"remote_tasks":{"ms-1":{"taskUid":2,"error":null},"ms-2":{"error":{"message":"error sending request","code":"remote_could_not_send_request","type":"system","link":"https://docs.meilisearch.com/errors#remote_could_not_send_request"}}},"network_version":"01a1b63a-25cb-7b63-8511-3d245e0b9b9a"}`
	taskNetworkImportJSON     = `{"import_from":{"remoteName":"ms-1","indexName":"movies","documentCount":3},"network_change":{"remoteName":"ms-1","taskUid":0,"networkVersion":"01a1b63c-f2aa-7700-a550-ec92232c08df"}}`
)

func TestTaskNetwork_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want TaskNetwork
	}{
		{
			name: "task replicated from the leader",
			in:   taskNetworkReplicatedJSON,
			want: TaskNetwork{
				Origin: &Origin{RemoteName: "ms-0", TaskUID: 2, NetworkVersion: "01a1b63b-3123-7a70-9cb4-8ca067076c72"},
			},
		},
		{
			name: "task replicated to remotes, one of them failed",
			in:   taskNetworkLeaderJSON,
			want: TaskNetwork{
				RemoteTasks: map[string]*TaskRemote{
					"ms-1": {TaskUID: Int64Ptr(2)},
					"ms-2": {Error: &APIErrorDetails{
						Message: "error sending request",
						Code:    APIErrCodeRemoteCouldNotSendRequest,
						Type:    "system",
						Link:    "https://docs.meilisearch.com/errors#remote_could_not_send_request",
					}},
				},
				NetworkVersion: "01a1b63a-25cb-7b63-8511-3d245e0b9b9a",
			},
		},
		{
			name: "document import triggered by a network topology change",
			in:   taskNetworkImportJSON,
			want: TaskNetwork{
				ImportFrom:    &ImportFrom{RemoteName: "ms-1", IndexName: "movies", DocumentCount: 3},
				NetworkChange: &Origin{RemoteName: "ms-1", TaskUID: 0, NetworkVersion: "01a1b63c-f2aa-7700-a550-ec92232c08df"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TaskNetwork
			require.NoError(t, json.Unmarshal([]byte(tt.in), &got))
			require.Equal(t, tt.want, got)
		})
	}
}

func TestTaskResult_UnmarshalJSON_WithTaskNetworks(t *testing.T) {
	t.Parallel()

	payload := `{"results":[` +
		`{"uid":3,"indexUid":"movies","status":"succeeded","type":"documentAdditionOrUpdate","network":` + taskNetworkReplicatedJSON + `},` +
		`{"uid":2,"indexUid":"movies","status":"succeeded","type":"documentAdditionOrUpdate","network":` + taskNetworkLeaderJSON + `},` +
		`{"uid":1,"indexUid":"movies","status":"succeeded","type":"documentAdditionOrUpdate","network":` + taskNetworkImportJSON + `},` +
		`{"uid":0,"indexUid":null,"status":"succeeded","type":"networkTopologyChange"}` +
		`],"total":4,"limit":20,"from":3,"next":null}`

	var got TaskResult
	require.NoError(t, json.Unmarshal([]byte(payload), &got))
	require.Len(t, got.Results, 4)

	require.Equal(t, int64(2), got.Results[0].TaskNetwork.Origin.TaskUID)
	require.Equal(t, int64(2), *got.Results[1].TaskNetwork.RemoteTasks["ms-1"].TaskUID)
	require.Equal(t, APIErrCodeRemoteCouldNotSendRequest, got.Results[1].TaskNetwork.RemoteTasks["ms-2"].Error.Code)
	require.Equal(t, "movies", got.Results[2].TaskNetwork.ImportFrom.IndexName)
	require.Equal(t, TaskNetwork{}, got.Results[3].TaskNetwork)
}

func TestNetwork_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	payload := `{"self":"ms-0","remotes":{` +
		`"ms-0":{"url":"http://ms-0:7700","searchApiKey":"searchKey","writeApiKey":"writeKey","status":"available"},` +
		`"ms-2":{"url":"http://ms-2:7700","searchApiKey":"searchKey","writeApiKey":"writeKey","status":"unavailable"}},` +
		`"shards":{"s0":{"remotes":["ms-0","ms-2"]}},"leader":"ms-0","version":"01a1b624-b93d-7ef2-a3d0-908584daa4fe"}`

	var got Network
	require.NoError(t, json.Unmarshal([]byte(payload), &got))
	require.Equal(t, Network{
		Self:   "ms-0",
		Leader: "ms-0",
		Remotes: map[string]Remote{
			"ms-0": {URL: "http://ms-0:7700", SearchAPIKey: "searchKey", WriteAPIKey: "writeKey", Status: RemoteStatusAvailable},
			"ms-2": {URL: "http://ms-2:7700", SearchAPIKey: "searchKey", WriteAPIKey: "writeKey", Status: RemoteStatusUnavailable},
		},
		Shards:  map[string]Shard{"s0": {Remotes: []string{"ms-0", "ms-2"}}},
		Version: "01a1b624-b93d-7ef2-a3d0-908584daa4fe",
	}, got)
}

func TestRemote_MarshalJSON_OmitsEmptyStatus(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(Remote{URL: "http://ms-0:7700"})
	require.NoError(t, err)
	require.JSONEq(t, `{"url":"http://ms-0:7700","searchApiKey":"","writeApiKey":""}`, string(got))
}

func TestPartialUpdateRequests_MarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   interface{}
		want string
	}{
		{"TypoTolerance empty", &TypoTolerance{}, `{}`},
		{"TypoTolerance disabled", &TypoTolerance{Enabled: BoolPtr(false)}, `{"enabled":false}`},
		{"TypoTolerance partial", &TypoTolerance{DisableOnWords: []string{"shrek"}}, `{"disableOnWords":["shrek"]}`},
		{"TypoTolerance zero word sizes", &TypoTolerance{MinWordSizeForTypos: &MinWordSizeForTypos{}}, `{"minWordSizeForTypos":{"oneTypo":0,"twoTypos":0}}`},
		{"TypoTolerance full", &TypoTolerance{Enabled: BoolPtr(true), MinWordSizeForTypos: &MinWordSizeForTypos{OneTypo: 5, TwoTypos: 9}, DisableOnWords: []string{"a"}, DisableOnAttributes: []string{"b"}, DisableOnNumbers: BoolPtr(false)},
			`{"enabled":true,"minWordSizeForTypos":{"oneTypo":5,"twoTypos":9},"disableOnWords":["a"],"disableOnAttributes":["b"],"disableOnNumbers":false}`},
		{"Faceting only maxValuesPerFacet", &Faceting{MaxValuesPerFacet: 2}, `{"maxValuesPerFacet":2}`},
		{"Faceting only sortFacetValuesBy", &Faceting{SortFacetValuesBy: map[string]SortFacetType{"*": SortFacetTypeCount}}, `{"sortFacetValuesBy":{"*":"count"}}`},
		{"ChatWorkspaceSettings one prompt", &ChatWorkspaceSettings{Prompts: &ChatWorkspaceSettingsPrompts{System: "sys"}}, `{"prompts":{"system":"sys"}}`},
		{"Embedder without source", &Embedder{BinaryQuantized: true}, `{"binaryQuantized":true}`},
		{"SearchRequestHybrid semanticRatio 0", &SearchRequestHybrid{SemanticRatio: FloatPtr(0), Embedder: "default"}, `{"semanticRatio":0,"embedder":"default"}`},
		{"SearchRequestHybrid no semanticRatio", &SearchRequestHybrid{Embedder: "default"}, `{"embedder":"default"}`},
		{"SearchRulesParams empty", &SearchRulesParams{}, `{}`},
		{"UpdateWebhookRequest remove header", &UpdateWebhookRequest{Headers: map[string]*string{"a": StringPtr("1"), "b": nil}}, `{"headers":{"a":"1","b":null}}`},
		{"KeyParsed without name", convertKeyToParsedKey(Key{Actions: []string{"search"}}), `{"actions":["search"],"expiresAt":null}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.in)
			require.NoError(t, err)
			require.JSONEq(t, tt.want, string(got))
		})
	}
}
