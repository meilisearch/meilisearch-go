<p align="center">
  <img src="https://raw.githubusercontent.com/meilisearch/integration-guides/main/assets/logos/meilisearch_go.svg" alt="Meilisearch-Go" width="200" height="200" />
</p>

<h1 align="center">Meilisearch Go</h1>

<h4 align="center">
  <a href="https://github.com/meilisearch/meilisearch">Meilisearch</a> |
  <a href="https://www.meilisearch.com/cloud?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=nav">Meilisearch Cloud</a> |
  <a href="https://www.meilisearch.com/docs?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=nav">Documentation</a> |
  <a href="https://discord.meilisearch.com">Discord</a> |
  <a href="https://www.meilisearch.com/roadmap">Roadmap</a> |
  <a href="https://www.meilisearch.com/?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=nav">Website</a> |
  <a href="https://www.meilisearch.com/docs/faq?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=nav">FAQ</a>
</h4>

<p align="center">
  <a href="https://github.com/meilisearch/meilisearch-go/actions"><img src="https://github.com/meilisearch/meilisearch-go/workflows/Tests/badge.svg" alt="GitHub Workflow Status"></a>
  <a href="https://goreportcard.com/report/github.com/meilisearch/meilisearch-go"><img src="https://goreportcard.com/badge/github.com/meilisearch/meilisearch-go" alt="Test"></a>
  <a href="https://codecov.io/gh/meilisearch/meilisearch-go"><img src="https://codecov.io/gh/meilisearch/meilisearch-go/branch/main/graph/badge.svg?token=8N6N60D5UI" alt="CodeCov"></a>
  <a href="https://pkg.go.dev/github.com/meilisearch/meilisearch-go"><img src="https://pkg.go.dev/badge/github.com/meilisearch/meilisearch-go.svg" alt="Go Reference"></a>
  <a href="https://github.com/meilisearch/meilisearch-go/blob/main/LICENSE"><img src="https://img.shields.io/badge/license-MIT-informational" alt="License"></a>
</p>

<p align="center">⚡ The Meilisearch API client written for Golang</p>

**Meilisearch Go** is the Meilisearch API client for Go developers.

[Meilisearch](https://www.meilisearch.com?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=intro) is a search engine for fast, relevant full-text, semantic, and hybrid search. The easiest way to get started and run it in production is [Meilisearch Cloud](https://cloud.meilisearch.com/register?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=intro): create a project and get your API credentials in minutes, with no servers to deploy, upgrade, or maintain. The engine is open source under the MIT license, so you can also self-host it.

## Table of Contents <!-- omit in TOC -->

- [📖 Documentation](#-documentation)
- [🔧 Installation (\>= 1.22)](#-installation--122)
- [☁️ Get a Meilisearch instance](#️-get-a-meilisearch-instance)
- [🚀 Getting started](#-getting-started)
    - [Add documents](#add-documents)
    - [Basic Search](#basic-search)
    - [Custom Search](#custom-search)
    - [Custom Search With Filters](#custom-search-with-filters)
    - [Customize Client](#customize-client)
    - [Make SDK Faster](#make-sdk-faster)
    - [Using mocks for testing](#using-mocks-for-testing)
      - [Available Mocks](#available-mocks)
- [🤖 Compatibility with Meilisearch](#-compatibility-with-meilisearch)
- [⚡️ Benchmark Performance](#️-benchmark-performance)
- [💡 Learn more](#-learn-more)
- [⚙️ Contributing](#️-contributing)

## 📖 Documentation

- [Meilisearch Go documentation](https://pkg.go.dev/github.com/meilisearch/meilisearch-go) — Go package reference.
- [Meilisearch documentation](https://www.meilisearch.com/docs/?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=docs) — API reference, guides, [Cloud quick start](https://www.meilisearch.com/docs/getting_started/first_project?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=docs), and [Go SDK quick start](https://www.meilisearch.com/docs/getting_started/sdks/go?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=docs).
- [llms.txt](https://www.meilisearch.com/docs/llms.txt) — machine-readable docs index for LLMs and coding agents.

## 🔧 Installation (>= 1.22)

With `go get` in command line:
```bash
go get github.com/meilisearch/meilisearch-go
```

## ☁️ Get a Meilisearch instance

Before using the client, you need a Meilisearch host URL and an API key:

- **Meilisearch Cloud (recommended):** Managed Meilisearch with no servers to deploy, upgrade, or maintain, plus monitoring, search analytics, and team management. [Start a 14-day trial](https://cloud.meilisearch.com/register?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=get-started), create a project, and copy your project URL and API key from project settings.

  From the terminal, the [Meilisearch CLI](https://www.meilisearch.com/docs/getting_started/cli?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=get-started) creates your account and a trial project in one command. It asks no questions, so an AI coding agent can run it for you:

  ```sh
  brew install meilisearch/tap/meili
  meili trial start
  ```

  See the [CLI quick start](https://www.meilisearch.com/docs/getting_started/cli?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=get-started) for other install methods.

- **Self-hosted (MIT / Enterprise):** Run the open-source engine on your own infrastructure, or scale with Enterprise Edition. See the [local installation guide](https://www.meilisearch.com/docs/resources/self_hosting/getting_started/install_locally?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=get-started).

Both options run the same engine and expose the same API, so this SDK works identically with either. To move a self-hosted instance to Meilisearch Cloud later, run `meili teleport` from the CLI. See [migrating to Meilisearch Cloud](https://www.meilisearch.com/docs/resources/migration/migrating_cloud?utm_campaign=oss&utm_source=github&utm_medium=meilisearch-go&utm_content=get-started).

## 🚀 Getting started

You can use the [examples](./examples) to get started quickly or follow the steps below.

#### Add documents

```go
package main

import (
	"fmt"
	"os"

	"github.com/meilisearch/meilisearch-go"
)

func main() {
	client := meilisearch.New("https://ms-url-example.meilisearch.io", meilisearch.WithAPIKey("YOUR_API_KEY"))

	// An index is where the documents are stored.
	index := client.Index("movies")

	// If the index 'movies' does not exist, Meilisearch creates it when you first add the documents.
	documents := []map[string]interface{}{
        { "id": 1, "title": "Carol", "genres": []string{"Romance", "Drama"} },
        { "id": 2, "title": "Wonder Woman", "genres": []string{"Action", "Adventure"} },
        { "id": 3, "title": "Life of Pi", "genres": []string{"Adventure", "Drama"} },
        { "id": 4, "title": "Mad Max: Fury Road", "genres": []string{"Adventure", "Science Fiction"} },
        { "id": 5, "title": "Moana", "genres": []string{"Fantasy", "Action"} },
        { "id": 6, "title": "Philadelphia", "genres": []string{"Drama"} },
	}
	task, err := index.AddDocuments(documents, nil)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println(task.TaskUID)
}
```

With the `taskUID`, you can check the status (`enqueued`, `canceled`, `processing`, `succeeded` or `failed`) of your documents addition using the [task endpoint](https://www.meilisearch.com/docs/reference/api/tasks).

#### Basic Search

```go
package main

import (
    "fmt"
    "os"

    "github.com/meilisearch/meilisearch-go"
)

func main() {
    // Meilisearch is typo-tolerant:
    searchRes, err := client.Index("movies").Search("philoudelphia",
        &meilisearch.SearchRequest{
            Limit: 10,
        })
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }

    fmt.Println(searchRes.Hits)
}
```

JSON output:
```json
{
  "hits": [{
    "id": 6,
    "title": "Philadelphia",
    "genres": ["Drama"]
  }],
  "offset": 0,
  "limit": 10,
  "processingTimeMs": 1,
  "query": "philoudelphia"
}
```

#### Custom Search

All the supported options are described in the [search parameters](https://www.meilisearch.com/docs/reference/api/search#search-parameters) section of the documentation.

```go
func main() {
    searchRes, err := client.Index("movies").Search("wonder",
        &meilisearch.SearchRequest{
            AttributesToHighlight: []string{"*"},
        })
    if err != nil {
        fmt.Println(err)
        os.Exit(1)
    }

    fmt.Println(searchRes.Hits)
}
```

JSON output:
```json
{
    "hits": [
        {
            "id": 2,
            "title": "Wonder Woman",
            "genres": ["Action", "Adventure"],
            "_formatted": {
                "id": 2,
                "title": "<em>Wonder</em> Woman"
            }
        }
    ],
    "offset": 0,
    "limit": 20,
    "processingTimeMs": 0,
    "query": "wonder"
}
```

#### Custom Search With Filters

If you want to enable filtering, you must add your attributes to the `filterableAttributes` index setting.

```go
task, err := index.UpdateFilterableAttributes(&[]any{"id", "genres"})
```

You only need to perform this operation once.

Note that Meilisearch will rebuild your index whenever you update `filterableAttributes`. Depending on the size of your dataset, this might take time. You can track the process using the [task status](https://www.meilisearch.com/docs/learn/advanced/asynchronous_operations).

Then, you can perform the search:

```go
searchRes, err := index.Search("wonder",
    &meilisearch.SearchRequest{
        Filter: "id > 1 AND genres = Action",
    })
```

```json
{
  "hits": [
    {
      "id": 2,
      "title": "Wonder Woman",
      "genres": ["Action","Adventure"]
    }
  ],
  "offset": 0,
  "limit": 20,
  "estimatedTotalHits": 1,
  "processingTimeMs": 0,
  "query": "wonder"
}
```

#### Customize Client

The client supports many customization options:

- `WithCustomClient` sets a custom `http.Client`.
- `WithCustomClientWithTLS` enables TLS for the HTTP client.
- `WithAPIKey` sets the API key or master [key](https://www.meilisearch.com/docs/reference/api/keys).
- `WithContentEncoding` configures [content encoding](https://www.meilisearch.com/docs/reference/api/overview#content-encoding) for requests and responses. Currently, gzip, deflate, and brotli are supported.
- `WithCustomRetries` customizes retry behavior based on specific HTTP status codes (`retryOnStatus`, defaults to 502, 503, and 504) and allows setting the maximum number of retries.
- `DisableRetries` disables the retry logic. By default, retries are enabled.

```go
package main

import (
    "net/http"
    "github.com/meilisearch/meilisearch-go"
)

func main() {
	client := meilisearch.New("https://ms-url-example.meilisearch.io",
        meilisearch.WithAPIKey("YOUR_API_KEY"),
        meilisearch.WithCustomClient(http.DefaultClient),
        meilisearch.WithContentEncoding(meilisearch.GzipEncoding, meilisearch.BestCompression),
        meilisearch.WithCustomRetries([]int{502}, 20),
    )
}
```

#### Make SDK Faster

We use encoding/json as default json library due to stability and producibility.
However, the standard library is a bit slow compared to 3rd party libraries. If you're not happy with the
performance of encoding/json, we recommend you to use these libraries:

- [goccy/go-json](https://github.com/goccy/go-json)
- [bytedance/sonic](https://github.com/bytedance/sonic)
- [segmentio/encoding](https://github.com/segmentio/encoding)
- [mailru/easyjson](https://github.com/mailru/easyjson)
- [minio/simdjson-go](https://github.com/minio/simdjson-go)
- [wI2L/jettison](https://github.com/wI2L/jettison)

```go
package main

import (
    "net/http"
    "github.com/meilisearch/meilisearch-go"
    "github.com/bytedance/sonic"
)

func main() {
	client := meilisearch.New("https://ms-url-example.meilisearch.io",
        meilisearch.WithAPIKey("YOUR_API_KEY"),
        meilisearch.WithCustomJsonMarshaler(sonic.Marshal),
        meilisearch.WithCustomJsonUnmarshaler(sonic.Unmarshal),
    )
}
```

## Using Mocks for Testing

This SDK provides generated mocks to facilitate unit testing of your
applications. These mocks are located in the `mocks` package and are generated
using [mockery](https://github.com/vektra/mockery), utilizing
[testify/mock](https://github.com/stretchr/testify) under the hood.

### Example

Here is an example demonstrating how to test a function that depends on
`meilisearch.ServiceManager`.

Suppose you have a function `CreateMyIndex` that interacts with the
Meilisearch client:

```go
func CreateMyIndex(client meilisearch.ServiceManager, uid string) error {
	_, err := client.CreateIndex(&meilisearch.IndexConfig{Uid: uid, PrimaryKey: "id"})
	return err
}
```

You can write a unit test for this function using the generated mock:

```go
package main

import (
	"testing"

	"github.com/meilisearch/meilisearch-go"
	"github.com/meilisearch/meilisearch-go/mocks"
	"github.com/stretchr/testify/assert"
)

func TestCreateMyIndex(t *testing.T) {
	// Create the mock object
	// The naming convention is Mock + PackageName + InterfaceName
	mockClient := mocks.NewMockmeilisearchServiceManager(t)

	// Set up expectations
	// Expect CreateIndex to be called with a specific config, and return a successful TaskInfo and nil error
	expectedConfig := &meilisearch.IndexConfig{Uid: "movies", PrimaryKey: "id"}
	mockClient.On("CreateIndex", expectedConfig).
		Return(&meilisearch.TaskInfo{TaskUID: 1}, nil)

	// Call the code under test
	err := CreateMyIndex(mockClient, "movies")

	// Assertions
	assert.NoError(t, err)

	// Verify that the expectations were met
	mockClient.AssertExpectations(t)
}
```

### Available Mocks

All interfaces in the `meilisearch` package have corresponding mocks in the `mocks` directory. Some common ones include:

- `ServiceManager`: `mocks.NewMockmeilisearchServiceManager(t)`
- `IndexManager`: `mocks.NewMockmeilisearchIndexManager(t)`
- `DocumentManager`: `mocks.NewMockmeilisearchDocumentManager(t)`

Ensure you add `github.com/stretchr/testify` to your test dependencies.

## 🤖 Compatibility with Meilisearch

This package guarantees compatibility with [version v1.x of Meilisearch](https://github.com/meilisearch/meilisearch/releases/latest), but some features may not be present. Please check the [issues](https://github.com/meilisearch/meilisearch-go/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22+label%3Aenhancement) for more info.

## ⚡️ Benchmark Performance

The Meilisearch client performance was tested in [client_bench_test.go](/client_bench_test.go).


```shell
BenchmarkClient_ExecuteRequest
BenchmarkClient_ExecuteRequest/GET_Simple
BenchmarkClient_ExecuteRequest/GET_Simple-12         	   32900	     34597 ns/op	    6944 B/op	      78 allocs/op
BenchmarkClient_ExecuteRequest/POST_SmallPayload_Uncompressed
BenchmarkClient_ExecuteRequest/POST_SmallPayload_Uncompressed-12         	   27028	     49757 ns/op	   16125 B/op	     106 allocs/op
BenchmarkClient_ExecuteRequest/POST_LargePayload_Uncompressed
BenchmarkClient_ExecuteRequest/POST_LargePayload_Uncompressed-12         	    3032	    434417 ns/op	 1092986 B/op	     149 allocs/op
BenchmarkClient_ExecuteRequest/POST_LargePayload_Gzip
BenchmarkClient_ExecuteRequest/POST_LargePayload_Gzip-12                 	    1849	    637963 ns/op	  571842 B/op	     129 allocs/op
BenchmarkClient_ExecuteRequest/GET_NDJSON_Decoding
BenchmarkClient_ExecuteRequest/GET_NDJSON_Decoding-12                    	    3943	    274207 ns/op	  200663 B/op	    2125 allocs/op
BenchmarkClient_ExecuteRequest/GET_WithRetries
BenchmarkClient_ExecuteRequest/GET_WithRetries-12                        	   10000	    103042 ns/op	   16267 B/op	     185 allocs/op
```

## 💡 Learn more

The following sections in our main documentation website may interest you:

- **Manipulate documents**: see the [API references](https://www.meilisearch.com/docs/reference/api/documents) or read more about [documents](https://www.meilisearch.com/docs/learn/core_concepts/documents).
- **Search**: see the [API references](https://www.meilisearch.com/docs/reference/api/search) or follow our guide on [search parameters](https://www.meilisearch.com/docs/reference/api/search#search-parameters).
- **Manage the indexes**: see the [API references](https://www.meilisearch.com/docs/reference/api/indexes) or read more about [indexes](https://www.meilisearch.com/docs/learn/core_concepts/indexes).
- **ClientConfigure the index settings**: see the [API references](https://www.meilisearch.com/docs/reference/api/settings) or follow our guide on [settings parameters](https://www.meilisearch.com/docs/reference/api/settings#settings_parameters).

## ⚙️ Contributing

Any new contribution is more than welcome in this project!

If you want to know more about the development workflow or want to contribute, please visit our [contributing guidelines](/CONTRIBUTING.md) for detailed instructions!

<hr>

**Meilisearch** provides and maintains many **SDKs and Integration tools** like this one. We want to provide everyone with an **amazing search experience for any kind of project**. If you want to contribute, make suggestions, or just know what's going on right now, visit us in the [integration-guides](https://github.com/meilisearch/integration-guides) repository.
