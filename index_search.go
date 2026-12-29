package meilisearch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

func (i *index) Search(ctx context.Context, query string, request *SearchRequest) (*SearchResponse, error) {
	if request == nil {
		return nil, ErrNoSearchRequest
	}

	if query != "" {
		request.Query = query
	}

	if request.IndexUID != "" {
		request.IndexUID = ""
	}

	request.validate()

	resp := new(SearchResponse)

	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid) + "/search",
		method:              http.MethodPost,
		contentType:         contentTypeJSON,
		withRequest:         request,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusOK},
		functionName:        "Search",
	}

	if request.IncludeMetadata {
		req.withHeaders = map[string]string{"Meili-Include-Metadata": "true"}
	}

	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}

	return resp, nil
}

func (i *index) SearchRaw(ctx context.Context, query string, request *SearchRequest) (*json.RawMessage, error) {
	if request == nil {
		return nil, ErrNoSearchRequest
	}

	if query != "" {
		request.Query = query
	}

	if request.IndexUID != "" {
		request.IndexUID = ""
	}

	request.validate()

	resp := new(json.RawMessage)

	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid) + "/search",
		method:              http.MethodPost,
		contentType:         contentTypeJSON,
		withRequest:         request,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusOK},
		functionName:        "SearchRaw",
	}

	if request.IncludeMetadata {
		req.withHeaders = map[string]string{"Meili-Include-Metadata": "true"}
	}

	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}

	return resp, nil
}

func (i *index) FacetSearch(ctx context.Context, request *FacetSearchRequest) (*json.RawMessage, error) {
	if request == nil {
		return nil, ErrNoFacetSearchRequest
	}

	resp := new(json.RawMessage)

	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid) + "/facet-search",
		method:              http.MethodPost,
		contentType:         contentTypeJSON,
		withRequest:         request,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusOK},
		functionName:        "FacetSearch",
	}

	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}

	return resp, nil
}

func (i *index) SearchSimilarDocuments(ctx context.Context, param *SimilarDocumentQuery, resp *SimilarDocumentResult) error {
	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid) + "/similar",
		method:              http.MethodPost,
		withRequest:         param,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusOK},
		functionName:        "SearchSimilarDocuments",
		contentType:         contentTypeJSON,
	}

	if err := i.client.executeRequest(ctx, req); err != nil {
		return err
	}
	return nil
}
