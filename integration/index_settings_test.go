package integration

import (
	"context"
	"crypto/tls"
	"testing"

	"github.com/meilisearch/meilisearch-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndex_GetFilterableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "TestIndexBasicGetFilterableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
		},
		{
			name: "TestIndexGetFilterableAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetFilterableAttributes(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_GetDisplayedAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicGetDisplayedAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &[]string{"*"},
		},
		{
			name: "TestIndexGetDisplayedAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: &[]string{"*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetDisplayedAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetDistinctAttribute(t *testing.T) {
	meili := setup(t, "")

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "TestIndexBasicGetDistinctAttribute",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
		},
		{
			name: "TestIndexBasicGetDistinctAttribute",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetDistinctAttribute(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_GetRankingRules(t *testing.T) {
	meili := setup(t, "")

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicGetRankingRules",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &defaultRankingRules,
		},
		{
			name: "TestIndexGetRankingRulesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &defaultRankingRules,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetRankingRules(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetSearchableAttributes(t *testing.T) {
	meili := setup(t, "")

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicGetSearchableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &[]string{"*"},
		},
		{
			name: "TestIndexGetSearchableAttributesCustomClient",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &[]string{"*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSearchableAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetSettings(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *meilisearch.Settings
	}{
		{
			name: "TestIndexBasicGetSettings",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				SearchCutoffMs:       0,
				ProximityPrecision:   meilisearch.ByWord,
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string{},
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				LocalizedAttributes:  nil,
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
			},
		},
		{
			name: "TestIndexGetSettingsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				SearchCutoffMs:       0,
				ProximityPrecision:   meilisearch.ByWord,
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string{},
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				LocalizedAttributes:  nil,
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetStopWords(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "TestIndexBasicGetStopWords",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
		},
		{
			name: "TestIndexGetStopWordsCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetStopWords(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_GetSynonyms(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "TestIndexBasicGetSynonyms",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
		},
		{
			name: "TestIndexGetSynonymsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSynonyms(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_GetSortableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name string
		args args
	}{
		{
			name: "TestIndexBasicGetSortableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
		},
		{
			name: "TestIndexGetSortableAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSortableAttributes(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_GetTypoTolerance(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *meilisearch.TypoTolerance
	}{
		{
			name: "TestIndexBasicGetTypoTolerance",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &defaultTypoTolerance,
		},
		{
			name: "TestIndexGetTypoToleranceWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: &defaultTypoTolerance,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetTypoTolerance(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetPagination(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *meilisearch.Pagination
	}{
		{
			name: "TestIndexBasicGetPagination",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &defaultPagination,
		},
		{
			name: "TestIndexGetPaginationWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: &defaultPagination,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetPagination(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetFaceting(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *meilisearch.Faceting
	}{
		{
			name: "TestIndexBasicGetFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &defaultFaceting,
		},
		{
			name: "TestIndexGetFacetingWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: &defaultFaceting,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetFaceting(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetFilterableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicResetFilterableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexResetFilterableAttributesCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetFilterableAttributes(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetFilterableAttributes(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_ResetDisplayedAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicResetDisplayedAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
		{
			name: "TestIndexResetDisplayedAttributesCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetDisplayedAttributes(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetDisplayedAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetDistinctAttribute(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicResetDistinctAttribute",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexResetDistinctAttributeWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetDistinctAttribute(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetDistinctAttribute(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_ResetRankingRules(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicResetRankingRules",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultRankingRules,
		},
		{
			name: "TestIndexResetRankingRulesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultRankingRules,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetRankingRules(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetRankingRules(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetSearchableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicResetSearchableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
		{
			name: "TestIndexResetSearchableAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetSearchableAttributes(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetSearchableAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetSettings(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Settings
	}{
		{
			name: "TestIndexBasicResetSettings",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string{},
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				LocalizedAttributes:  nil,
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
			},
		},
		{
			name: "TestIndexResetSettingsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string{},
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				LocalizedAttributes:  nil,
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetSettings(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetStopWords(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicResetStopWords",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexResetStopWordsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetStopWords(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetStopWords(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_ResetSynonyms(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicResetSynonyms",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexResetSynonymsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetSynonyms(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetSynonyms(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_ResetSortableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicResetSortableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexResetSortableAttributesCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetSortableAttributes(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetSortableAttributes(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)
		})
	}
}

func TestIndex_ResetTypoTolerance(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.TypoTolerance
	}{
		{
			name: "TestIndexBasicResetTypoTolerance",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultTypoTolerance,
		},
		{
			name: "TestIndexResetTypoToleranceWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultTypoTolerance,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetTypoTolerance(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetTypoTolerance(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetPagination(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Pagination
	}{
		{
			name: "TestIndexBasicResetPagination",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultPagination,
		},
		{
			name: "TestIndexResetPaginationWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultPagination,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetPagination(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetPagination(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetFaceting(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Faceting
	}{
		{
			name: "TestIndexBasicResetFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultFaceting,
		},
		{
			name: "TestIndexResetFacetingWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultFaceting,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.ResetFaceting(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetFaceting(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetFacetingAfterSampledCount(t *testing.T) {
	c := setup(t, "")
	setUpIndexForFaceting(c)
	i := c.Index("indexUID")
	t.Cleanup(cleanup(c))

	sampled := &meilisearch.Faceting{
		MaxValuesPerFacet: 100,
		SortFacetValuesBy: map[string]meilisearch.SortFacetType{
			"*":      meilisearch.SortFacetTypeAlpha,
			"genres": meilisearch.SortFacetTypeSampledCount,
		},
	}
	task, err := i.UpdateFaceting(context.Background(), sampled)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetFaceting(context.Background())
	require.NoError(t, err)
	require.Equal(t, sampled, got)

	task, err = i.ResetFaceting(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetFaceting(context.Background())
	require.NoError(t, err)
	require.Equal(t, &defaultFaceting, got)
}

func TestIndex_UpdateFilterableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request []interface{}
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicUpdateFilterableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []interface{}{
					"title",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateFilterableAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: []interface{}{
					"title",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateFilterableAttributesMixedRawAndObject",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []interface{}{
					"tag",
					map[string]interface{}{
						"attributePatterns": []interface{}{"year"},
						"features": map[string]interface{}{
							"facetSearch": false,
							"filter": map[string]interface{}{
								"equality":   true,
								"comparison": true,
							},
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateFilterableAttributesOnlyObject",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []interface{}{
					map[string]interface{}{
						"attributePatterns": []interface{}{"year"},
						"features": map[string]interface{}{
							"facetSearch": false,
							"filter": map[string]interface{}{
								"equality":   true,
								"comparison": true,
							},
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetFilterableAttributes(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)

			gotTask, err := i.UpdateFilterableAttributes(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetFilterableAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateDisplayedAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request []string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicUpdateDisplayedAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []string{
					"book_id", "tag", "title",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
		{
			name: "TestIndexUpdateDisplayedAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: []string{
					"book_id", "tag", "title",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetDisplayedAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)

			gotTask, err := i.UpdateDisplayedAttributes(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetDisplayedAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateDistinctAttribute(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicUpdateDistinctAttribute",
			args: args{
				UID:     "indexUID",
				client:  meili,
				request: "movie_id",
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateDistinctAttributeWithCustomClient",
			args: args{
				UID:     "indexUID",
				client:  customMeili,
				request: "movie_id",
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetDistinctAttribute(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)

			gotTask, err := i.UpdateDistinctAttribute(context.Background(), tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetDistinctAttribute(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateRankingRules(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request []string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicUpdateRankingRules",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []string{
					"typo", "words",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultRankingRules,
		},
		{
			name: "TestIndexUpdateRankingRulesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: []string{
					"typo", "words",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultRankingRules,
		},
		{
			name: "TestIndexUpdateRankingRulesAscending",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []string{
					"BookID:asc",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultRankingRules,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetRankingRules(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)

			gotTask, err := i.UpdateRankingRules(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetRankingRules(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateSettingsForeignKeys(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	ex, err := c.ExperimentalFeatures().SetForeignKeys(true).Update(context.Background())
	require.NoError(t, err)
	require.True(t, ex.ForeignKeys, "expected foreignKeys to be true")

	setUpIndexesWithForeignKeys(t, c)

	idx := c.Index("books")
	want := []meilisearch.ForeignKey{
		{
			FieldName:       "author",
			ForeignIndexUid: "authors",
		},
	}

	task, err := idx.UpdateSettings(context.Background(), &meilisearch.Settings{
		ForeignKeys: want,
	})
	require.NoError(t, err)
	testWaitForIndexTask(t, idx, task)

	got, err := idx.GetForeignKeys(context.Background())
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestIndex_UpdateSettingsWordPosition(t *testing.T) {
	tests := []struct {
		name   string
		before *meilisearch.WordPosition
		args   *meilisearch.WordPosition
		want   *meilisearch.WordPosition
	}{
		{
			name: "DisableWordPosition",
			args: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
			want: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
		},
		{
			name: "EnableWordPosition",
			before: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
			args: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(true),
			},
			want: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(true),
			},
		},
		{
			name: "NullEnabledResetsToDefault",
			before: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
			args: &meilisearch.WordPosition{
				Enabled: nil,
			},
			want: &defaultWordPosition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := setup(t, "")
			t.Cleanup(cleanup(c))
			setUpIndexForFaceting(c)
			idx := c.Index("indexUID")

			if tt.before != nil {
				task, err := idx.UpdateSettings(context.Background(), &meilisearch.Settings{
					WordPosition: tt.before,
				})
				require.NoError(t, err)
				testWaitForIndexTask(t, idx, task)
			}

			task, err := idx.UpdateSettings(context.Background(), &meilisearch.Settings{
				WordPosition: tt.args,
			})
			require.NoError(t, err)
			testWaitForIndexTask(t, idx, task)

			got, err := idx.GetWordPosition(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.want, got)

			settings, err := idx.GetSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.want, settings.WordPosition)
		})
	}
}

func TestIndex_UpdateSearchableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request []string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *[]string
	}{
		{
			name: "TestIndexBasicUpdateSearchableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []string{
					"title", "tag",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
		{
			name: "TestIndexUpdateSearchableAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: []string{
					"title", "tag",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &[]string{"*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSearchableAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)

			gotTask, err := i.UpdateSearchableAttributes(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetSearchableAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateSettings(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request meilisearch.Settings
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Settings
	}{
		{
			name: "TestIndexBasicUpdateSettings",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute: (*string)(nil),
					SearchableAttributes: []string{
						"title", "tag",
					},
					DisplayedAttributes: []string{
						"book_id", "tag", "title",
					},
					StopWords: []string{
						"of", "the",
					},
					Synonyms: map[string][]string{
						"hp": {"harry potter"},
					},
					FilterableAttributes: []string{
						"title",
					},
					SortableAttributes: []string{
						"title",
					},
					TypoTolerance: &meilisearch.TypoTolerance{
						Enabled: meilisearch.BoolPtr(true),
						MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
							OneTypo:  7,
							TwoTypos: 10,
						},
						DisableOnWords:      []string{},
						DisableOnAttributes: []string{},
						DisableOnNumbers:    meilisearch.BoolPtr(true),
					},
					Pagination: &meilisearch.Pagination{
						MaxTotalHits: 1200,
					},
					WordPosition: &defaultWordPosition,
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 200,
						SortFacetValuesBy: map[string]meilisearch.SortFacetType{
							"*": meilisearch.SortFacetTypeAlpha,
						},
					},
					SearchCutoffMs:     150,
					ProximityPrecision: meilisearch.ByAttribute,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					LocalizedAttributes: []*meilisearch.LocalizedAttributes{
						{
							Locales:           []string{"jpn", "eng"},
							AttributePatterns: []string{"*_ja"},
						},
					},
					PrefixSearch: stringPtr("indexingTime"),
					FacetSearch:  true,
					Embedders:    make(map[string]meilisearch.Embedder),
					Chat:         &defaultChat,
					ForeignKeys:  make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string(nil),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				SearchCutoffMs:       150,
				ProximityPrecision:   meilisearch.ByAttribute,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				LocalizedAttributes: []*meilisearch.LocalizedAttributes{
					{
						Locales:           []string{"jpn", "eng"},
						AttributePatterns: []string{"*_ja"},
					},
				},
				PrefixSearch: stringPtr("indexingTime"),
				FacetSearch:  true,
				Embedders:    make(map[string]meilisearch.Embedder),
				Chat:         &defaultChat,
				ForeignKeys:  make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateSettingsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute: (*string)(nil),
					SearchableAttributes: []string{
						"title", "tag",
					},
					DisplayedAttributes: []string{
						"book_id", "tag", "title",
					},
					StopWords: []string{
						"of", "the",
					},
					Synonyms: map[string][]string{
						"hp": {"harry potter"},
					},
					FilterableAttributes: []string{
						"title",
					},
					SortableAttributes: []string{
						"title",
					},
					TypoTolerance: &meilisearch.TypoTolerance{
						Enabled: meilisearch.BoolPtr(true),
						MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
							OneTypo:  7,
							TwoTypos: 10,
						},
						DisableOnWords:      []string{},
						DisableOnAttributes: []string{},
						DisableOnNumbers:    meilisearch.BoolPtr(true),
					},
					Pagination: &meilisearch.Pagination{
						MaxTotalHits: 1200,
					},
					WordPosition: &defaultWordPosition,
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 200,
						SortFacetValuesBy: map[string]meilisearch.SortFacetType{
							"*": meilisearch.SortFacetTypeAlpha,
						},
					},
					SearchCutoffMs:     150,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string(nil),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				SearchCutoffMs:       150,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.UpdateSettings(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateSettingsOneByOne(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID            string
		client         meilisearch.ServiceManager
		firstRequest   meilisearch.Settings
		firstResponse  meilisearch.Settings
		secondRequest  meilisearch.Settings
		secondResponse meilisearch.Settings
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Settings
	}{
		{
			name: "TestIndexUpdateJustSynonyms",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					Synonyms: map[string][]string{
						"hp": {"harry potter"},
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms: map[string][]string{
						"hp": {"harry potter"},
					},
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					Synonyms: map[string][]string{
						"al": {"alice"},
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms: map[string][]string{
						"al": {"alice"},
					},
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string(nil),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustSynonymsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					Synonyms: map[string][]string{
						"hp": {"harry potter"},
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms: map[string][]string{
						"hp": {"harry potter"},
					},
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					Synonyms: map[string][]string{
						"al": {"alice"},
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms: map[string][]string{
						"al": {"alice"},
					},
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             map[string][]string(nil),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustSearchableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					SearchableAttributes: []string{
						"tag",
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute: (*string)(nil),
					SearchableAttributes: []string{
						"tag",
					},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					SearchableAttributes: []string{
						"title",
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute: (*string)(nil),
					SearchableAttributes: []string{
						"title",
					},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustDisplayedAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DisplayedAttributes: []string{
						"book_id", "tag", "title",
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes: []string{
						"book_id", "tag", "title",
					},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					DisplayedAttributes: []string{
						"book_id", "tag",
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes: []string{
						"book_id", "tag",
					},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustStopWords",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					StopWords: []string{
						"of", "the",
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords: []string{
						"of", "the",
					},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					StopWords: []string{
						"of", "the",
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords: []string{
						"of", "the",
					},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustFilterableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					FilterableAttributes: []string{
						"title",
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{
						"title",
					},
					SortableAttributes: []string{},
					TypoTolerance:      &defaultTypoTolerance,
					Pagination:         &defaultPagination,
					WordPosition:       &defaultWordPosition,
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					FilterableAttributes: []string{
						"title",
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{
						"title",
					},
					SortableAttributes: []string{},
					TypoTolerance:      &defaultTypoTolerance,
					Pagination:         &defaultPagination,
					WordPosition:       &defaultWordPosition,
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustSortableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					SortableAttributes: []string{
						"title",
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes: []string{
						"title",
					},
					TypoTolerance:      &defaultTypoTolerance,
					Pagination:         &defaultPagination,
					WordPosition:       &defaultWordPosition,
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					SortableAttributes: []string{
						"title",
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes: []string{
						"title",
					},
					TypoTolerance:      &defaultTypoTolerance,
					Pagination:         &defaultPagination,
					WordPosition:       &defaultWordPosition,
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustTypoTolerance",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					TypoTolerance: &meilisearch.TypoTolerance{
						Enabled: meilisearch.BoolPtr(true),
						MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
							OneTypo:  7,
							TwoTypos: 10,
						},
						DisableOnWords:      []string{},
						DisableOnAttributes: []string{},
						DisableOnNumbers:    meilisearch.BoolPtr(false),
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					TypoTolerance: &meilisearch.TypoTolerance{
						Enabled: meilisearch.BoolPtr(true),
						MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
							OneTypo:  7,
							TwoTypos: 10,
						},
						DisableOnWords:      []string{},
						DisableOnAttributes: []string{},
						DisableOnNumbers:    meilisearch.BoolPtr(false),
					},
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat:                 &defaultChat,
					ForeignKeys:          make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					TypoTolerance: &meilisearch.TypoTolerance{
						Enabled: meilisearch.BoolPtr(true),
						MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
							OneTypo:  7,
							TwoTypos: 10,
						},
						DisableOnWords: []string{
							"and",
						},
						DisableOnAttributes: []string{
							"year",
						},
						DisableOnNumbers: meilisearch.BoolPtr(true),
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance: &meilisearch.TypoTolerance{
						Enabled: meilisearch.BoolPtr(true),
						MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
							OneTypo:  7,
							TwoTypos: 10,
						},
						DisableOnWords: []string{
							"and",
						},
						DisableOnAttributes: []string{
							"year",
						},
						DisableOnNumbers: meilisearch.BoolPtr(true),
					},
					Pagination:         &defaultPagination,
					WordPosition:       &defaultWordPosition,
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustPagination",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					Pagination: &meilisearch.Pagination{
						MaxTotalHits: 1200,
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination: &meilisearch.Pagination{
						MaxTotalHits: 1200,
					},
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
					WordPosition:       &defaultWordPosition,
				},
				secondRequest: meilisearch.Settings{
					Pagination: &meilisearch.Pagination{
						MaxTotalHits: 1200,
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination: &meilisearch.Pagination{
						MaxTotalHits: 1200,
					},
					Faceting:           &defaultFaceting,
					ProximityPrecision: meilisearch.ByWord,
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
					WordPosition:       &defaultWordPosition,
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 200,
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					ProximityPrecision:   meilisearch.ByWord,
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 200,
						SortFacetValuesBy: map[string]meilisearch.SortFacetType{
							"*": meilisearch.SortFacetTypeAlpha,
						},
					},
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 200,
					},
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					ProximityPrecision:   meilisearch.ByWord,
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 200,
						SortFacetValuesBy: map[string]meilisearch.SortFacetType{
							"*": meilisearch.SortFacetTypeAlpha,
						},
					},
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustProximityPrecision",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					ProximityPrecision: meilisearch.ByAttribute,
				},
				firstResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					ProximityPrecision:   meilisearch.ByAttribute,
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 100,
						SortFacetValuesBy: map[string]meilisearch.SortFacetType{
							"*": meilisearch.SortFacetTypeAlpha,
						},
					},
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					ProximityPrecision: meilisearch.ByWord,
				},
				secondResponse: meilisearch.Settings{
					RankingRules: []string{
						"typo", "words",
					},
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					ProximityPrecision:   meilisearch.ByWord,
					Faceting: &meilisearch.Faceting{
						MaxValuesPerFacet: 100,
						SortFacetValuesBy: map[string]meilisearch.SortFacetType{
							"*": meilisearch.SortFacetTypeAlpha,
						},
					},
					SeparatorTokens:    make([]string, 0),
					NonSeparatorTokens: make([]string, 0),
					Dictionary:         make([]string, 0),
					PrefixSearch:       stringPtr("indexingTime"),
					FacetSearch:        true,
					Embedders:          make(map[string]meilisearch.Embedder),
					Chat:               &defaultChat,
					ForeignKeys:        make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
		{
			name: "TestIndexUpdateJustChat",
			args: args{
				UID:    "indexUID",
				client: meili,
				firstRequest: meilisearch.Settings{
					Chat: &meilisearch.Chat{
						Description:              "A comprehensive movie database containing titles, descriptions, genres, and release dates to help users find movies",
						DocumentTemplate:         "{% for field in fields %}{% if field.is_searchable and field.value != nil %}{{ field.name }}: {{ field.value }}\n{% endif %}{% endfor %}",
						DocumentTemplateMaxBytes: 400,
					},
				},
				firstResponse: meilisearch.Settings{
					RankingRules:         defaultRankingRules,
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat: &meilisearch.Chat{
						Description:              "A comprehensive movie database containing titles, descriptions, genres, and release dates to help users find movies",
						DocumentTemplate:         "{% for field in fields %}{% if field.is_searchable and field.value != nil %}{{ field.name }}: {{ field.value }}\n{% endif %}{% endfor %}",
						DocumentTemplateMaxBytes: 400,
						SearchParameters:         defaultChat.SearchParameters,
					},
					ForeignKeys: make([]meilisearch.ForeignKey, 0),
				},
				secondRequest: meilisearch.Settings{
					Chat: &meilisearch.Chat{
						Description:              "A comprehensive movie database containing titles, descriptions, genres, and release dates to help users find movies",
						DocumentTemplate:         "{% for field in fields %}{% if field.is_searchable and field.value != nil %}{{ field.name }}: {{ field.value }}\n{% endif %}{% endfor %}",
						DocumentTemplateMaxBytes: 400,
						SearchParameters: &meilisearch.SearchParameters{
							Limit: 20,
						},
					},
					ForeignKeys: make([]meilisearch.ForeignKey, 0),
				},
				secondResponse: meilisearch.Settings{
					RankingRules:         defaultRankingRules,
					DistinctAttribute:    (*string)(nil),
					SearchableAttributes: []string{"*"},
					DisplayedAttributes:  []string{"*"},
					StopWords:            []string{},
					Synonyms:             make(map[string][]string),
					FilterableAttributes: []string{},
					SortableAttributes:   []string{},
					TypoTolerance:        &defaultTypoTolerance,
					Pagination:           &defaultPagination,
					WordPosition:         &defaultWordPosition,
					Faceting:             &defaultFaceting,
					ProximityPrecision:   meilisearch.ByWord,
					SeparatorTokens:      make([]string, 0),
					NonSeparatorTokens:   make([]string, 0),
					Dictionary:           make([]string, 0),
					PrefixSearch:         stringPtr("indexingTime"),
					FacetSearch:          true,
					Embedders:            make(map[string]meilisearch.Embedder),
					Chat: &meilisearch.Chat{
						Description:              "A comprehensive movie database containing titles, descriptions, genres, and release dates to help users find movies",
						DocumentTemplate:         "{% for field in fields %}{% if field.is_searchable and field.value != nil %}{{ field.name }}: {{ field.value }}\n{% endif %}{% endfor %}",
						DocumentTemplateMaxBytes: 400,
						SearchParameters: &meilisearch.SearchParameters{
							Limit: 20,
						},
					},
					ForeignKeys: make([]meilisearch.ForeignKey, 0),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Settings{
				RankingRules:         defaultRankingRules,
				DistinctAttribute:    (*string)(nil),
				SearchableAttributes: []string{"*"},
				DisplayedAttributes:  []string{"*"},
				StopWords:            []string{},
				Synonyms:             make(map[string][]string),
				FilterableAttributes: []string{},
				SortableAttributes:   []string{},
				TypoTolerance:        &defaultTypoTolerance,
				Pagination:           &defaultPagination,
				WordPosition:         &defaultWordPosition,
				Faceting:             &defaultFaceting,
				ProximityPrecision:   meilisearch.ByWord,
				SeparatorTokens:      make([]string, 0),
				NonSeparatorTokens:   make([]string, 0),
				Dictionary:           make([]string, 0),
				PrefixSearch:         stringPtr("indexingTime"),
				FacetSearch:          true,
				Embedders:            make(map[string]meilisearch.Embedder),
				Chat:                 &defaultChat,
				ForeignKeys:          make([]meilisearch.ForeignKey, 0),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			_, err := i.GetSettings(context.Background())
			require.NoError(t, err)

			gotTask, err := i.UpdateSettings(context.Background(), &tt.args.firstRequest)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.firstResponse, gotResp)

			gotTask, err = i.UpdateSettings(context.Background(), &tt.args.secondRequest)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)

			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetSettings(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.secondResponse, gotResp)
		})
	}
}

func TestIndex_UpdateStopWords(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request []string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicUpdateStopWords",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []string{
					"of", "the", "to",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateStopWordsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: []string{
					"of", "the", "to",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetStopWords(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)

			gotTask, err := i.UpdateStopWords(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetStopWords(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateSynonyms(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request map[string][]string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicUpdateSynonyms",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: map[string][]string{
					"wolverine": {"logan", "xmen"},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateSynonymsWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: map[string][]string{
					"wolverine": {"logan", "xmen"},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSynonyms(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)

			gotTask, err := i.UpdateSynonyms(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetSynonyms(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateSortableAttributes(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request []string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
	}{
		{
			name: "TestIndexBasicUpdateSortableAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: []string{
					"title",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateSortableAttributesWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: []string{
					"title",
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetSortableAttributes(context.Background())
			require.NoError(t, err)
			require.Empty(t, gotResp)

			gotTask, err := i.UpdateSortableAttributes(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetSortableAttributes(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateTypoTolerance(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))
	t.Cleanup(cleanup(meili))
	t.Cleanup(cleanup(customMeili))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request meilisearch.TypoTolerance
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.TypoTolerance
	}{
		{
			name: "TestIndexBasicUpdateTypoTolerance",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.TypoTolerance{
					Enabled: meilisearch.BoolPtr(true),
					MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
						OneTypo:  7,
						TwoTypos: 10,
					},
					DisableOnWords:      []string{},
					DisableOnAttributes: []string{},
					DisableOnNumbers:    meilisearch.BoolPtr(true),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.TypoTolerance{
				Enabled: meilisearch.BoolPtr(true),
				MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
					OneTypo:  7,
					TwoTypos: 10,
				},
				DisableOnWords:      []string{},
				DisableOnAttributes: []string{},
				DisableOnNumbers:    meilisearch.BoolPtr(true),
			},
		},
		{
			name: "TestIndexUpdateTypoToleranceWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: meilisearch.TypoTolerance{
					Enabled: meilisearch.BoolPtr(true),
					MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
						OneTypo:  7,
						TwoTypos: 10,
					},
					DisableOnWords:      []string{},
					DisableOnAttributes: []string{},
					DisableOnNumbers:    meilisearch.BoolPtr(false),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.TypoTolerance{
				Enabled: meilisearch.BoolPtr(true),
				MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
					OneTypo:  7,
					TwoTypos: 10,
				},
				DisableOnWords:      []string{},
				DisableOnAttributes: []string{},
				DisableOnNumbers:    meilisearch.BoolPtr(false),
			},
		},
		{
			name: "TestIndexUpdateTypoToleranceWithDisableOnWords",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.TypoTolerance{
					Enabled: meilisearch.BoolPtr(true),
					MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
						OneTypo:  7,
						TwoTypos: 10,
					},
					DisableOnWords: []string{
						"and",
					},
					DisableOnAttributes: []string{},
					DisableOnNumbers:    meilisearch.BoolPtr(true),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.TypoTolerance{
				Enabled: meilisearch.BoolPtr(true),
				MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
					OneTypo:  7,
					TwoTypos: 10,
				},
				DisableOnWords:      []string{"and"},
				DisableOnAttributes: []string{},
				DisableOnNumbers:    meilisearch.BoolPtr(true),
			},
		},
		{
			name: "TestIndexUpdateTypoToleranceWithDisableOnAttributes",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.TypoTolerance{
					Enabled: meilisearch.BoolPtr(true),
					MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
						OneTypo:  7,
						TwoTypos: 10,
					},
					DisableOnWords: []string{},
					DisableOnAttributes: []string{
						"year",
					},
					DisableOnNumbers: meilisearch.BoolPtr(true),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.TypoTolerance{
				Enabled: meilisearch.BoolPtr(true),
				MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
					OneTypo:  7,
					TwoTypos: 10,
				},
				DisableOnWords:      []string{},
				DisableOnAttributes: []string{"year"},
				DisableOnNumbers:    meilisearch.BoolPtr(true),
			},
		},
		{
			name: "TestIndexDisableTypoTolerance",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.TypoTolerance{
					Enabled: meilisearch.BoolPtr(false),
					MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
						OneTypo:  5,
						TwoTypos: 9,
					},
					DisableOnWords:      []string{},
					DisableOnAttributes: []string{},
					DisableOnNumbers:    meilisearch.BoolPtr(false),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.TypoTolerance{
				Enabled: meilisearch.BoolPtr(false),
				MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
					OneTypo:  5,
					TwoTypos: 9,
				},
				DisableOnWords:      []string{},
				DisableOnAttributes: []string{},
				DisableOnNumbers:    meilisearch.BoolPtr(false),
			},
		},
		{
			name: "TestIndexZeroMinWordSizeForTypos",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.TypoTolerance{
					Enabled: meilisearch.BoolPtr(true),
					MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
						OneTypo:  0,
						TwoTypos: 0,
					},
					DisableOnWords:      []string{},
					DisableOnAttributes: []string{},
					DisableOnNumbers:    meilisearch.BoolPtr(true),
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.TypoTolerance{
				Enabled: meilisearch.BoolPtr(true),
				MinWordSizeForTypos: &meilisearch.MinWordSizeForTypos{
					OneTypo:  0,
					TwoTypos: 0,
				},
				DisableOnWords:      []string{},
				DisableOnAttributes: []string{},
				DisableOnNumbers:    meilisearch.BoolPtr(true),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)

			// Unset fields are not sent, so start each case from the default settings.
			task, err := i.ResetTypoTolerance(context.Background())
			require.NoError(t, err)
			testWaitForIndexTask(t, i, task)

			gotTask, err := i.UpdateTypoTolerance(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetTypoTolerance(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_UpdatePagination(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request meilisearch.Pagination
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Pagination
	}{
		{
			name: "TestIndexBasicUpdatePagination",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Pagination{
					MaxTotalHits: 1200,
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultPagination,
		},
		{
			name: "TestIndexUpdatePaginationWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: meilisearch.Pagination{
					MaxTotalHits: 1200,
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultPagination,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetPagination(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)

			gotTask, err := i.UpdatePagination(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetPagination(context.Background())
			require.NoError(t, err)
			require.Equal(t, &tt.args.request, gotResp)
		})
	}
}

func TestIndex_UpdateFaceting(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request meilisearch.Faceting
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.Faceting
	}{
		{
			name: "TestIndexBasicUpdateFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Faceting{
					MaxValuesPerFacet: 200,
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*": meilisearch.SortFacetTypeAlpha,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 200,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*": meilisearch.SortFacetTypeAlpha,
				},
			},
		},
		{
			name: "TestIndexUpdateFacetingWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
				request: meilisearch.Faceting{
					MaxValuesPerFacet: 200,
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*": meilisearch.SortFacetTypeAlpha,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 200,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*": meilisearch.SortFacetTypeAlpha,
				},
			},
		},
		{
			name: "TestIndexGetStartedFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Faceting{
					MaxValuesPerFacet: 2,
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*": meilisearch.SortFacetTypeCount,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 2,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*": meilisearch.SortFacetTypeCount,
				},
			},
		},
		{
			name: "TestIndexSortFacetValuesByCountFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Faceting{
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*":        meilisearch.SortFacetTypeAlpha,
						"indexUID": meilisearch.SortFacetTypeCount,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 100,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*":        meilisearch.SortFacetTypeAlpha,
					"indexUID": meilisearch.SortFacetTypeCount,
				},
			},
		},
		{
			name: "TestIndexSortFacetValuesAllIndexFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Faceting{
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*": meilisearch.SortFacetTypeCount,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 100,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*": meilisearch.SortFacetTypeCount,
				},
			},
		},
		{
			name: "TestIndexSortFacetValuesBySampledCountFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Faceting{
					MaxValuesPerFacet: 2,
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*":      meilisearch.SortFacetTypeAlpha,
						"genres": meilisearch.SortFacetTypeSampledCount,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 2,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*":      meilisearch.SortFacetTypeAlpha,
					"genres": meilisearch.SortFacetTypeSampledCount,
				},
			},
		},
		{
			name: "TestIndexSortFacetValuesAllIndexBySampledCountFaceting",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Faceting{
					SortFacetValuesBy: map[string]meilisearch.SortFacetType{
						"*": meilisearch.SortFacetTypeSampledCount,
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &meilisearch.Faceting{
				MaxValuesPerFacet: 100,
				SortFacetValuesBy: map[string]meilisearch.SortFacetType{
					"*": meilisearch.SortFacetTypeSampledCount,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.UpdateFaceting(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetFaceting(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_UpdateSettingsEmbedders(t *testing.T) {
	meili := setup(t, "")

	type args struct {
		UID      string
		client   meilisearch.ServiceManager
		request  meilisearch.Settings
		newIndex bool
	}
	tests := []struct {
		name          string
		args          args
		wantTask      *meilisearch.TaskInfo
		wantEmbedders map[string]meilisearch.Embedder
		wantErr       string
	}{
		{
			name: "TestIndexUpdateSettingsEmbeddersErr",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source:           meilisearch.OpenaiEmbedderSource,
							DocumentTemplate: "{{doc.foobar}}",
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantErr: "foobar",
		},
		{
			name: "TestIndexUpdateSettingsEmbeddersErr",
			args: args{
				UID:    "indexUID",
				client: meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source:           meilisearch.OpenaiEmbedderSource,
							APIKey:           "xxx",
							Model:            "text-embedding-3-small",
							DocumentTemplate: "A movie titled '{{doc.title}}'",
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantErr: "Incorrect API key",
		},
		{
			name: "TestIndexUpdateSettingsEmbeddersHuggingFace",
			args: args{
				newIndex: true,
				UID:      "newIndexUID",
				client:   meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source:           meilisearch.HuggingFaceEmbedderSource,
							Model:            "sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2",
							DocumentTemplate: "A movie titled '{{doc.title}}' whose description starts with {{doc.overview|truncatewords: 20}}",
							Distribution: &meilisearch.Distribution{
								Mean:  0.7,
								Sigma: 0.3,
							},
							Pooling:                  meilisearch.UseModelEmbedderPooling,
							DocumentTemplateMaxBytes: 500,
							BinaryQuantized:          false,
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateSettingsEmbeddersUserProvided",
			args: args{
				newIndex: true,
				UID:      "newIndexUID",
				client:   meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source:     meilisearch.UserProvidedEmbedderSource,
							Dimensions: 3,
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateSettingsEmbeddersWithRestSource",
			args: args{
				newIndex: true,
				UID:      "newIndexUID",
				client:   meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source:           meilisearch.RestEmbedderSource,
							URL:              "https://api.openai.com/v1/embeddings",
							APIKey:           "<your-openai-api-key>",
							Dimensions:       1536,
							DocumentTemplate: "A movie titled '{{doc.title}}' whose description starts with {{doc.overview|truncatewords: 20}}",
							Distribution: &meilisearch.Distribution{
								Mean:  0.7,
								Sigma: 0.3,
							},
							Request: map[string]interface{}{
								"model": "text-embedding-3-small",
								"input": []string{"{{text}}", "{{..}}"},
							},
							Response: map[string]interface{}{
								"data": []interface{}{
									map[string]interface{}{
										"embedding": "{{embedding}}",
									},
									"{{..}}",
								},
							},
							Headers: map[string]string{
								"Custom-Header": "CustomValue",
							},
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateSettingsEmbeddersOllama",
			args: args{
				newIndex: true,
				UID:      "newIndexUID",
				client:   meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source:           meilisearch.OllamaEmbedderSource,
							URL:              "http://localhost:11434/api/embeddings",
							APIKey:           "<your-ollama-api-key>",
							Model:            "nomic-embed-text",
							DocumentTemplate: "blabla",
							Distribution: &meilisearch.Distribution{
								Mean:  0.7,
								Sigma: 0.3,
							},
							Dimensions:               512,
							DocumentTemplateMaxBytes: 500,
							BinaryQuantized:          false,
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
		{
			name: "TestIndexUpdateSettingsEmbeddersComposite",
			args: args{
				newIndex: true,
				UID:      "newIndexUID",
				client:   meili,
				request: meilisearch.Settings{
					Embedders: map[string]meilisearch.Embedder{
						"default": {
							Source: meilisearch.CompositeEmbedderSource,
							SearchEmbedder: &meilisearch.Embedder{
								Source:  meilisearch.HuggingFaceEmbedderSource,
								Model:   "sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2",
								Pooling: meilisearch.UseModelEmbedderPooling,
							},
							IndexingEmbedder: &meilisearch.Embedder{
								Source:                   meilisearch.HuggingFaceEmbedderSource,
								Model:                    "sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2",
								DocumentTemplate:         "{{doc.title}}",
								Pooling:                  meilisearch.UseModelEmbedderPooling,
								DocumentTemplateMaxBytes: 500,
							},
						},
					},
				},
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := tt.args.client
			i, err := setUpIndexWithVector(c, tt.args.UID)
			require.NoError(t, err)
			t.Cleanup(cleanup(c))

			feat := c.ExperimentalFeatures().SetCompositeEmbedders(true)
			resp, err := feat.Update(context.Background())
			require.NoError(t, err)
			require.True(t, resp.CompositeEmbedders)

			gotTask, err := i.UpdateSettings(context.Background(), &tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetEmbedders(context.Background())
			require.NoError(t, err)
			require.NotNil(t, gotResp)
			assert.Equal(t, gotResp["default"].Source, tt.args.request.Embedders["default"].Source)
		})
	}
}

func TestIndex_GetEmbedders(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	indexID := "newIndexUID"
	i := c.Index(indexID)
	task, err := c.CreateIndex(context.Background(), &meilisearch.IndexConfig{Uid: indexID})
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	expected := map[string]meilisearch.Embedder{
		"default": {
			Source:     "userProvided",
			Dimensions: 3,
		},
	}
	task, err = i.UpdateSettings(context.Background(), &meilisearch.Settings{
		Embedders: expected,
	})
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetEmbedders(context.Background())
	require.NoError(t, err)
	require.Equal(t, expected, got)
}

func TestIndex_UpdateEmbedders(t *testing.T) {
	tests := []struct {
		name         string
		indexID      string
		experimental bool
		initialEmbed map[string]meilisearch.Embedder
		updatedEmbed map[string]meilisearch.Embedder
	}{
		{
			name:         "update existing embedder dimensions",
			indexID:      "newIndexUID",
			experimental: false,
			initialEmbed: map[string]meilisearch.Embedder{
				"someEmbbeder": {
					Source:     "userProvided",
					Dimensions: 3,
				},
			},
			updatedEmbed: map[string]meilisearch.Embedder{
				"someEmbbeder": {
					Source:     "userProvided",
					Dimensions: 5,
				},
			},
		},
		{
			name:         "update indexingFragments & searchFragments",
			indexID:      "newIndexUID",
			experimental: true,
			initialEmbed: map[string]meilisearch.Embedder{
				"voyageAI": {
					Source: "rest",
					URL:    "https://api.voyageai.com/v1/multimodalembeddings",
					Request: map[string]any{
						"inputs": []string{
							"{{fragment}}",
							"{{..}}",
						},
						"model": "voyage-multimodal-3",
					},
					Response: map[string]any{
						"response": map[string]any{
							"data": []any{
								map[string]any{
									"embedding": "{{embedding}}",
								},
								"{{..}}",
							},
						},
					},
					Dimensions: 5,
					IndexingFragments: map[string]meilisearch.Fragment{
						"text": {
							Value: map[string]any{
								"content": []any{
									map[string]any{
										"type": "text",
										"text": "A movie titled {{doc.title}} whose description starts with {{doc.overview|truncatewords:20}}.",
									},
								},
							},
						},
					},
					SearchFragments: map[string]meilisearch.Fragment{
						"text": {
							Value: map[string]any{
								"content": []any{
									map[string]any{
										"type": "text",
										"text": "A movie titled {{doc.title}} whose description starts with {{doc.overview|truncatewords:20}}.",
									},
								},
							},
						},
					},
				},
			},
			updatedEmbed: map[string]meilisearch.Embedder{
				"voyageAI": {
					Source:  "rest",
					URL:     "https://api.voyageai.com/v1/multimodalembeddings",
					Headers: map[string]string{},
					Request: map[string]any{
						"inputs": []any{
							"{{fragment}}",
							"{{..}}",
						},
						"model": "voyage-multimodal-3",
					},
					Response: map[string]any{
						"response": map[string]any{
							"data": []any{
								map[string]any{
									"embedding": "{{embedding}}",
								},
								"{{..}}",
							},
						},
					},
					Dimensions: 5,
					IndexingFragments: map[string]meilisearch.Fragment{
						"text": {
							Value: map[string]any{
								"content": []any{
									map[string]any{
										"type": "text",
										"text": "A movie titled {{doc.title}} whose description starts with {{doc.overview|truncatewords:20}}.",
									},
								},
							},
						},
					},
					SearchFragments: map[string]meilisearch.Fragment{
						"text": {
							Value: map[string]any{
								"content": []any{
									map[string]any{
										"type": "text",
										"text": "{{q}}",
									},
								},
							},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := setup(t, "")
			t.Cleanup(cleanup(c))

			i := c.Index(tt.indexID)
			taskInfo, err := c.CreateIndex(context.Background(), &meilisearch.IndexConfig{Uid: tt.indexID})
			require.NoError(t, err)
			testWaitForIndexTask(t, i, taskInfo)

			if tt.experimental {
				result, err := c.ExperimentalFeatures().SetMultiModal(true).Update(context.Background())
				require.NoError(t, err)
				require.True(t, result.MultiModal)
			}

			taskInfo, err = i.UpdateSettings(context.Background(), &meilisearch.Settings{
				Embedders: tt.initialEmbed,
			})
			require.NoError(t, err)
			testWaitForIndexTask(t, i, taskInfo)

			taskInfo, err = i.UpdateEmbedders(context.Background(), tt.updatedEmbed)
			require.NoError(t, err)
			task, err := i.WaitForTask(context.Background(), taskInfo.TaskUID, 0)
			require.NoError(t, err)
			require.Equal(t, meilisearch.TaskStatusSucceeded, task.Status)

			got, err := i.GetEmbedders(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.updatedEmbed, got)
		})
	}
}

func TestIndex_ResetEmbedders(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	indexID := "newIndexUID"
	i := c.Index(indexID)
	taskInfo, err := c.CreateIndex(context.Background(), &meilisearch.IndexConfig{Uid: indexID})
	require.NoError(t, err)
	testWaitForIndexTask(t, i, taskInfo)

	taskInfo, err = i.UpdateSettings(context.Background(), &meilisearch.Settings{
		Embedders: map[string]meilisearch.Embedder{
			"default": {
				Source:     "userProvided",
				Dimensions: 3,
			},
		},
	})
	require.NoError(t, err)
	testWaitForIndexTask(t, i, taskInfo)

	taskInfo, err = i.ResetEmbedders(context.Background())
	require.NoError(t, err)
	task, err := i.WaitForTask(context.Background(), taskInfo.TaskUID, 0)
	require.NoError(t, err)
	require.Equal(t, meilisearch.TaskStatusSucceeded, task.Status)

	got, err := i.GetEmbedders(context.Background())
	require.NoError(t, err)
	require.Empty(t, got)
}

func Test_Dictionary(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	indexID := "newIndexUID"
	i := c.Index(indexID)

	words := []string{"J. R. R.", "W. E. B."}

	task, err := i.UpdateDictionary(context.Background(), words)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetDictionary(context.Background())
	require.NoError(t, err)
	require.Equal(t, words, got)

	task, err = i.ResetDictionary(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetDictionary(context.Background())
	require.NoError(t, err)
	require.Equal(t, got, []string{})
}

func Test_SearchCutoffMs(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	indexID := "newIndexUID"
	i := c.Index(indexID)
	taskInfo, err := c.CreateIndex(context.Background(), &meilisearch.IndexConfig{Uid: indexID})
	require.NoError(t, err)
	testWaitForIndexTask(t, i, taskInfo)

	n := int64(250)

	task, err := i.UpdateSearchCutoffMs(context.Background(), n)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetSearchCutoffMs(context.Background())
	require.NoError(t, err)
	require.Equal(t, n, got)

	task, err = i.ResetSearchCutoffMs(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetSearchCutoffMs(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(0), got)
}

func Test_SeparatorTokens(t *testing.T) {
	c := setup(t, "")

	indexID := "newIndexUID"
	i := c.Index(indexID)

	tokens := []string{"|", "&hellip;"}

	task, err := i.UpdateSeparatorTokens(context.Background(), tokens)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetSeparatorTokens(context.Background())
	require.NoError(t, err)
	require.ElementsMatchf(t, tokens, got, "tokens is not match with got")

	task, err = i.ResetSeparatorTokens(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetSeparatorTokens(context.Background())
	require.NoError(t, err)
	require.Equal(t, got, []string{})
}

func Test_NonSeparatorTokens(t *testing.T) {
	c := setup(t, "")

	indexID := "newIndexUID"
	i := c.Index(indexID)

	tokens := []string{"@", "#"}

	task, err := i.UpdateNonSeparatorTokens(context.Background(), tokens)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetNonSeparatorTokens(context.Background())
	require.NoError(t, err)
	require.ElementsMatchf(t, tokens, got, "tokens is not match with got")

	task, err = i.ResetNonSeparatorTokens(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetNonSeparatorTokens(context.Background())
	require.NoError(t, err)
	require.Equal(t, got, []string{})
}

func TestIndex_UpdateForeignKeys(t *testing.T) {
	tests := []struct {
		name string
		args []meilisearch.ForeignKey
		want []meilisearch.ForeignKey
	}{
		{
			name: "SetupForeignKeys",
			args: []meilisearch.ForeignKey{
				{
					FieldName:       "author",
					ForeignIndexUid: "authors",
				},
			},
			want: []meilisearch.ForeignKey{
				{
					FieldName:       "author",
					ForeignIndexUid: "authors",
				},
			},
		},
		{
			name: "ResetForeignKeys",
			args: nil,
			want: make([]meilisearch.ForeignKey, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := setup(t, "")
			t.Cleanup(cleanup(c))

			ex, err := c.ExperimentalFeatures().SetForeignKeys(true).Update(context.Background())
			require.NoError(t, err)
			require.True(t, ex.ForeignKeys, "expected foreignKeys to be true")

			setUpIndexesWithForeignKeys(t, c)

			i := c.Index("books")

			task, err := i.UpdateForeignKeys(context.Background(), tt.args)
			require.NoError(t, err)
			testWaitForIndexTask(t, i, task)

			got, err := i.GetForeignKeys(context.Background())
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIndex_ResetForeignKeys(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	ex, err := c.ExperimentalFeatures().SetForeignKeys(true).Update(context.Background())
	require.NoError(t, err)
	require.True(t, ex.ForeignKeys, "expected foreignKeys to be true")

	setUpIndexesWithForeignKeys(t, c)
	i := c.Index("books")

	foreignKeys := []meilisearch.ForeignKey{
		{
			FieldName:       "author",
			ForeignIndexUid: "authors",
		},
	}
	task, err := i.UpdateForeignKeys(context.Background(), foreignKeys)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err := i.GetForeignKeys(context.Background())
	require.NoError(t, err)
	assert.Equal(t, foreignKeys, got)

	task, err = i.ResetForeignKeys(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetForeignKeys(context.Background())
	require.NoError(t, err)
	assert.Empty(t, got)
}

func Test_ProximityPrecision(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	indexID := "newIndexUID"
	setUpBasicIndex(c, indexID)

	i := c.Index(indexID)

	got, err := i.GetProximityPrecision(context.Background())
	require.NoError(t, err)
	require.Equal(t, meilisearch.ByWord, got)

	task, err := i.UpdateProximityPrecision(context.Background(), meilisearch.ByAttribute)
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetProximityPrecision(context.Background())
	require.NoError(t, err)
	require.Equal(t, meilisearch.ByAttribute, got)

	task, err = i.ResetProximityPrecision(context.Background())
	require.NoError(t, err)
	testWaitForIndexTask(t, i, task)

	got, err = i.GetProximityPrecision(context.Background())
	require.NoError(t, err)
	require.Equal(t, meilisearch.ByWord, got)
}

func Test_LocalizedAttributes(t *testing.T) {
	c := setup(t, "")
	t.Cleanup(cleanup(c))

	indexID := "newIndexUID"
	i := c.Index(indexID)
	taskInfo, err := c.CreateIndex(context.Background(), &meilisearch.IndexConfig{Uid: indexID})
	require.NoError(t, err)
	testWaitForIndexTask(t, i, taskInfo)

	defer t.Cleanup(cleanup(c))

	t.Run("Test valid locate", func(t *testing.T) {
		got, err := i.GetLocalizedAttributes(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 0)

		localized := &meilisearch.LocalizedAttributes{
			Locales:           []string{"jpn", "eng"},
			AttributePatterns: []string{"*_ja"},
		}

		task, err := i.UpdateLocalizedAttributes(context.Background(), []*meilisearch.LocalizedAttributes{localized})
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		got, err = i.GetLocalizedAttributes(context.Background())
		require.NoError(t, err)
		require.NotNil(t, got)

		require.Equal(t, localized.Locales, got[0].Locales)
		require.Equal(t, localized.AttributePatterns, got[0].AttributePatterns)

		task, err = i.ResetLocalizedAttributes(context.Background())
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		got, err = i.GetLocalizedAttributes(context.Background())
		require.NoError(t, err)
		require.Len(t, got, 0)
	})

	t.Run("Test invalid locate", func(t *testing.T) {
		invalidLocalized := &meilisearch.LocalizedAttributes{
			Locales:           []string{"foo"},
			AttributePatterns: []string{"*_ja"},
		}

		_, err := i.UpdateLocalizedAttributes(context.Background(), []*meilisearch.LocalizedAttributes{invalidLocalized})
		require.Error(t, err)
	})
}

func TestIndex_GetPrefixSearch(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *string
	}{
		{
			name: "TestIndexBasicGetPrefixSearch",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: stringPtr("indexingTime"),
		},
		{
			name: "TestIndexGetPrefixSearchWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: stringPtr("indexingTime"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetPrefixSearch(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_UpdatePrefixSearch(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request string
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *string
	}{
		{
			name: "TestIndexBasicUpdatePrefixSearch",
			args: args{
				UID:     "indexUID",
				client:  meili,
				request: "disabled",
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: stringPtr("disabled"),
		},
		{
			name: "TestIndexUpdatePrefixSearchWithCustomClient",
			args: args{
				UID:     "indexUID",
				client:  customMeili,
				request: "disabled",
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: stringPtr("disabled"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.UpdatePrefixSearch(context.Background(), tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetPrefixSearch(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetPrefixSearch(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *string
	}{
		{
			name: "TestIndexBasicResetPrefixSearch",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: stringPtr("indexingTime"),
		},
		{
			name: "TestIndexResetPrefixSearchWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: stringPtr("indexingTime"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			// First update to a non-default value
			_, err := i.UpdatePrefixSearch(context.Background(), "disabled")
			require.NoError(t, err)

			gotTask, err := i.ResetPrefixSearch(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetPrefixSearch(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetFacetSearch(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp bool
	}{
		{
			name: "TestIndexBasicGetFacetSearch",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: true,
		},
		{
			name: "TestIndexGetFacetSearchWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetFacetSearch(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_UpdateFacetSearch(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID     string
		client  meilisearch.ServiceManager
		request bool
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp bool
	}{
		{
			name: "TestIndexBasicUpdateFacetSearch",
			args: args{
				UID:     "indexUID",
				client:  meili,
				request: false,
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: false,
		},
		{
			name: "TestIndexUpdateFacetSearchWithCustomClient",
			args: args{
				UID:     "indexUID",
				client:  customMeili,
				request: false,
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotTask, err := i.UpdateFacetSearch(context.Background(), tt.args.request)
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetFacetSearch(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_ResetFacetSearch(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp bool
	}{
		{
			name: "TestIndexBasicResetFacetSearch",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: true,
		},
		{
			name: "TestIndexResetFacetSearchWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{TaskUID: 1},
			wantResp: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			// First update to a non-default value
			_, err := i.UpdateFacetSearch(context.Background(), false)
			require.NoError(t, err)

			gotTask, err := i.ResetFacetSearch(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err := i.GetFacetSearch(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_GetWordPosition(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantResp *meilisearch.WordPosition
	}{
		{
			name: "TestIndexBasicGetWordPosition",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantResp: &defaultWordPosition,
		},
		{
			name: "TestIndexGetWordPositionWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantResp: &defaultWordPosition,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			gotResp, err := i.GetWordPosition(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

func TestIndex_UpdateWordPosition(t *testing.T) {
	tests := []struct {
		name   string
		before *meilisearch.WordPosition
		args   meilisearch.WordPosition
		want   *meilisearch.WordPosition
	}{
		{
			name: "DisableWordPosition",
			args: meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
			want: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
		},
		{
			name: "EnableWordPosition",
			before: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
			args: meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(true),
			},
			want: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(true),
			},
		},
		{
			name: "NullEnabledResetsToDefault",
			before: &meilisearch.WordPosition{
				Enabled: meilisearch.BoolPtr(false),
			},
			args: meilisearch.WordPosition{
				Enabled: nil,
			},
			want: &defaultWordPosition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := setup(t, "")
			t.Cleanup(cleanup(c))
			setUpIndexForFaceting(c)
			i := c.Index("indexUID")

			if tt.before != nil {
				task, err := i.UpdateWordPosition(context.Background(), tt.before)
				require.NoError(t, err)
				testWaitForIndexTask(t, i, task)
			}

			task, err := i.UpdateWordPosition(context.Background(), &tt.args)
			require.NoError(t, err)
			testWaitForIndexTask(t, i, task)

			got, err := i.GetWordPosition(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestIndex_ResetWordPosition(t *testing.T) {
	meili := setup(t, "")
	customMeili := setup(t, "", meilisearch.WithCustomClientWithTLS(&tls.Config{
		InsecureSkipVerify: true,
	}))

	type args struct {
		UID    string
		client meilisearch.ServiceManager
	}
	tests := []struct {
		name     string
		args     args
		wantTask *meilisearch.TaskInfo
		wantResp *meilisearch.WordPosition
	}{
		{
			name: "TestIndexBasicResetWordPosition",
			args: args{
				UID:    "indexUID",
				client: meili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultWordPosition,
		},
		{
			name: "TestIndexResetWordPositionWithCustomClient",
			args: args{
				UID:    "indexUID",
				client: customMeili,
			},
			wantTask: &meilisearch.TaskInfo{
				TaskUID: 1,
			},
			wantResp: &defaultWordPosition,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setUpIndexForFaceting(tt.args.client)
			c := tt.args.client
			i := c.Index(tt.args.UID)
			t.Cleanup(cleanup(c))

			// Move away from the default first, so the reset is actually observable.
			disabled := &meilisearch.WordPosition{Enabled: meilisearch.BoolPtr(false)}
			task, err := i.UpdateWordPosition(context.Background(), disabled)
			require.NoError(t, err)
			testWaitForIndexTask(t, i, task)

			gotResp, err := i.GetWordPosition(context.Background())
			require.NoError(t, err)
			require.Equal(t, disabled, gotResp)

			gotTask, err := i.ResetWordPosition(context.Background())
			require.NoError(t, err)
			require.GreaterOrEqual(t, gotTask.TaskUID, tt.wantTask.TaskUID)
			testWaitForIndexTask(t, i, gotTask)

			gotResp, err = i.GetWordPosition(context.Background())
			require.NoError(t, err)
			require.Equal(t, tt.wantResp, gotResp)
		})
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func boolPtr(b bool) *bool {
	return &b
}

func TestIndex_PartialSettingsUpdates(t *testing.T) {
	sv := setup(t, "")
	t.Cleanup(cleanup(sv))
	ctx := context.Background()

	indexUID := "indexUID"
	_, err := setUpEmptyIndex(sv, &meilisearch.IndexConfig{Uid: indexUID})
	require.NoError(t, err)
	i := sv.Index(indexUID)

	t.Run("typo tolerance", func(t *testing.T) {
		task, err := i.UpdateTypoTolerance(ctx, &meilisearch.TypoTolerance{DisableOnWords: []string{"shrek"}})
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		got, err := i.GetTypoTolerance(ctx)
		require.NoError(t, err)
		want := defaultTypoTolerance
		want.DisableOnWords = []string{"shrek"}
		require.Equal(t, &want, got)
	})

	t.Run("faceting", func(t *testing.T) {
		task, err := i.UpdateFaceting(ctx, &meilisearch.Faceting{
			SortFacetValuesBy: map[string]meilisearch.SortFacetType{"*": meilisearch.SortFacetTypeCount},
		})
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		task, err = i.UpdateFaceting(ctx, &meilisearch.Faceting{MaxValuesPerFacet: 2})
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		got, err := i.GetFaceting(ctx)
		require.NoError(t, err)
		require.Equal(t, &meilisearch.Faceting{
			MaxValuesPerFacet: 2,
			SortFacetValuesBy: map[string]meilisearch.SortFacetType{"*": meilisearch.SortFacetTypeCount},
		}, got)
	})

	t.Run("embedder without source", func(t *testing.T) {
		task, err := i.UpdateEmbedders(ctx, map[string]meilisearch.Embedder{
			"default": {Source: meilisearch.UserProvidedEmbedderSource, Dimensions: 3},
		})
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		task, err = i.UpdateEmbedders(ctx, map[string]meilisearch.Embedder{"default": {BinaryQuantized: true}})
		require.NoError(t, err)
		testWaitForIndexTask(t, i, task)

		got, err := i.GetEmbedders(ctx)
		require.NoError(t, err)
		require.Equal(t, meilisearch.UserProvidedEmbedderSource, got["default"].Source)
		require.True(t, got["default"].BinaryQuantized)
	})
}
