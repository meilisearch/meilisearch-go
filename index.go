package meilisearch

import (
	"context"
	"net/http"
	"net/url"
)

// index is the type that represent an index in meilisearch
type index struct {
	uid    string
	client *client
}

func newIndex(cli *client, uid string) IndexManager {
	return &index{
		client: cli,
		uid:    uid,
	}
}

func (i *index) GetTaskReader() TaskReader {
	return i
}

func (i *index) GetDocumentManager() DocumentManager {
	return i
}

func (i *index) GetDocumentReader() DocumentReader {
	return i
}

func (i *index) GetSettingsManager() SettingsManager {
	return i
}

func (i *index) GetSettingsReader() SettingsReader {
	return i
}

func (i *index) GetSearch() SearchReader {
	return i
}

func (i *index) GetIndexReader() IndexReader {
	return i
}

func (i *index) FetchInfo(ctx context.Context) (*IndexResult, error) {
	resp := new(IndexResult)
	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid),
		method:              http.MethodGet,
		withRequest:         nil,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusOK},
		functionName:        "FetchInfo",
	}
	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}
	resp.IndexManager = i
	return resp, nil
}

func (i *index) FetchPrimaryKey(ctx context.Context) (*string, error) {
	idx, err := i.FetchInfo(ctx)
	if err != nil {
		return nil, err
	}
	return &idx.PrimaryKey, nil
}

func (i *index) UpdateIndex(ctx context.Context, params *UpdateIndexRequestParams) (*TaskInfo, error) {
	resp := new(TaskInfo)

	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid),
		method:              http.MethodPatch,
		contentType:         contentTypeJSON,
		withRequest:         params,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusAccepted},
		functionName:        "UpdateIndex",
	}

	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}

	if params.UID != "" {
		i.uid = params.UID
	}

	return resp, nil
}

func (i *index) Delete(ctx context.Context, uid string) (bool, error) {
	resp := new(TaskInfo)
	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(uid),
		method:              http.MethodDelete,
		withRequest:         nil,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusAccepted},
		functionName:        "Delete",
	}
	// err is not nil if status code is not 204 StatusNoContent
	if err := i.client.executeRequest(ctx, req); err != nil {
		return false, err
	}
	return true, nil
}

func (i *index) GetStats(ctx context.Context, param *StatsParams) (*StatsIndex, error) {
	resp := new(StatsIndex)
	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid) + "/stats",
		method:              http.MethodGet,
		withRequest:         nil,
		withQueryParams:     map[string]string{},
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusOK},
		functionName:        "GetStats",
	}
	if param != nil && param.SizeFormat != "" {
		req.withQueryParams["sizeFormat"] = param.SizeFormat
	}
	if param != nil && param.ShowInternalDatabaseSizes {
		req.withQueryParams["showInternalDatabaseSizes"] = "true"
	}
	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}
	return resp, nil
}

func (i *index) Compact(ctx context.Context) (*TaskInfo, error) {
	resp := new(TaskInfo)
	req := &internalRequest{
		endpoint:            "/indexes/" + url.PathEscape(i.uid) + "/compact",
		method:              http.MethodPost,
		contentType:         contentTypeJSON,
		withRequest:         nil,
		withResponse:        resp,
		acceptedStatusCodes: []int{http.StatusAccepted},
		functionName:        "Compact",
	}
	if err := i.client.executeRequest(ctx, req); err != nil {
		return nil, err
	}
	return resp, nil
}
