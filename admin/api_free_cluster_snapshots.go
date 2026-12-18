// Code based on the AtlasAPI V2 OpenAPI file
package admin

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type FreeClusterSnapshotsAPI interface {

	/*
		DownloadFreeBackupSnapshot Download One Free Cluster Snapshot

		Requests one snapshot for the specified free (M0) cluster. This resource returns a `snapshotUrl` that you can use to download the snapshot. This `snapshotUrl` remains active for six hours after you make the request.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
		@param name Human-readable label that identifies the free (M0) cluster.
		@param snapshotId Unique 24-hexadecimal digit string that identifies the snapshot to download.
		@return DownloadFreeBackupSnapshotApiRequest
	*/
	DownloadFreeBackupSnapshot(ctx context.Context, groupId string, name string, snapshotId string) DownloadFreeBackupSnapshotApiRequest
	/*
		DownloadFreeBackupSnapshot Download One Free Cluster Snapshot


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param DownloadFreeBackupSnapshotApiParams - Parameters for the request
		@return DownloadFreeBackupSnapshotApiRequest
	*/
	DownloadFreeBackupSnapshotWithParams(ctx context.Context, args *DownloadFreeBackupSnapshotApiParams) DownloadFreeBackupSnapshotApiRequest

	// Method available only for mocking purposes
	DownloadFreeBackupSnapshotExecute(r DownloadFreeBackupSnapshotApiRequest) (*FreeClusterBackupRestoreJob20261209Response, *http.Response, error)

	/*
		GetFreeBackupSnapshot Return One Snapshot for One Free Cluster

		Returns one snapshot of one free (M0) cluster from the specified project.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
		@param name Human-readable label that identifies the free (M0) cluster.
		@param snapshotId Unique 24-hexadecimal digit string that identifies the desired snapshot.
		@return GetFreeBackupSnapshotApiRequest
	*/
	GetFreeBackupSnapshot(ctx context.Context, groupId string, name string, snapshotId string) GetFreeBackupSnapshotApiRequest
	/*
		GetFreeBackupSnapshot Return One Snapshot for One Free Cluster


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetFreeBackupSnapshotApiParams - Parameters for the request
		@return GetFreeBackupSnapshotApiRequest
	*/
	GetFreeBackupSnapshotWithParams(ctx context.Context, args *GetFreeBackupSnapshotApiParams) GetFreeBackupSnapshotApiRequest

	// Method available only for mocking purposes
	GetFreeBackupSnapshotExecute(r GetFreeBackupSnapshotApiRequest) (*FreeClusterBackupSnapshot20261209Response, *http.Response, error)

	/*
		ListFreeBackupSnapshots Return All Snapshots for One Free Cluster

		Returns all snapshots of one free (M0) cluster from the specified project.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
		@param name Human-readable label that identifies the free (M0) cluster.
		@return ListFreeBackupSnapshotsApiRequest
	*/
	ListFreeBackupSnapshots(ctx context.Context, groupId string, name string) ListFreeBackupSnapshotsApiRequest
	/*
		ListFreeBackupSnapshots Return All Snapshots for One Free Cluster


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListFreeBackupSnapshotsApiParams - Parameters for the request
		@return ListFreeBackupSnapshotsApiRequest
	*/
	ListFreeBackupSnapshotsWithParams(ctx context.Context, args *ListFreeBackupSnapshotsApiParams) ListFreeBackupSnapshotsApiRequest

	// Method available only for mocking purposes
	ListFreeBackupSnapshotsExecute(r ListFreeBackupSnapshotsApiRequest) (*PaginatedApiAtlasFreeClusterBackupSnapshot20261209, *http.Response, error)
}

// FreeClusterSnapshotsAPIService FreeClusterSnapshotsAPI service
type FreeClusterSnapshotsAPIService service

type DownloadFreeBackupSnapshotApiRequest struct {
	ctx        context.Context
	ApiService FreeClusterSnapshotsAPI
	groupId    string
	name       string
	snapshotId string
}

type DownloadFreeBackupSnapshotApiParams struct {
	GroupId    string
	Name       string
	SnapshotId string
}

func (a *FreeClusterSnapshotsAPIService) DownloadFreeBackupSnapshotWithParams(ctx context.Context, args *DownloadFreeBackupSnapshotApiParams) DownloadFreeBackupSnapshotApiRequest {
	return DownloadFreeBackupSnapshotApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    args.GroupId,
		name:       args.Name,
		snapshotId: args.SnapshotId,
	}
}

func (r DownloadFreeBackupSnapshotApiRequest) Execute() (*FreeClusterBackupRestoreJob20261209Response, *http.Response, error) {
	return r.ApiService.DownloadFreeBackupSnapshotExecute(r)
}

/*
DownloadFreeBackupSnapshot Download One Free Cluster Snapshot

Requests one snapshot for the specified free (M0) cluster. This resource returns a `snapshotUrl` that you can use to download the snapshot. This `snapshotUrl` remains active for six hours after you make the request.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param name Human-readable label that identifies the free (M0) cluster.
	@param snapshotId Unique 24-hexadecimal digit string that identifies the snapshot to download.
	@return DownloadFreeBackupSnapshotApiRequest
*/
func (a *FreeClusterSnapshotsAPIService) DownloadFreeBackupSnapshot(ctx context.Context, groupId string, name string, snapshotId string) DownloadFreeBackupSnapshotApiRequest {
	return DownloadFreeBackupSnapshotApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    groupId,
		name:       name,
		snapshotId: snapshotId,
	}
}

// DownloadFreeBackupSnapshotExecute executes the request
//
//	@return FreeClusterBackupRestoreJob20261209Response
func (a *FreeClusterSnapshotsAPIService) DownloadFreeBackupSnapshotExecute(r DownloadFreeBackupSnapshotApiRequest) (*FreeClusterBackupRestoreJob20261209Response, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *FreeClusterBackupRestoreJob20261209Response
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FreeClusterSnapshotsAPIService.DownloadFreeBackupSnapshot")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/freeClusters/{name}/backupSnapshots/{snapshotId}:download"
	if r.groupId == "" {
		return localVarReturnValue, nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return localVarReturnValue, nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)
	if r.name == "" {
		return localVarReturnValue, nil, reportError("name is empty and must be specified")
	}
	if r.name == "." || r.name == ".." {
		return localVarReturnValue, nil, reportError("name must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", url.PathEscape(r.name), -1)
	if r.snapshotId == "" {
		return localVarReturnValue, nil, reportError("snapshotId is empty and must be specified")
	}
	if r.snapshotId == "." || r.snapshotId == ".." {
		return localVarReturnValue, nil, reportError("snapshotId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"snapshotId"+"}", url.PathEscape(r.snapshotId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2026-12-09+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := a.client.makeApiError(localVarHTTPResponse, localVarHTTPMethod, localVarPath)
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarHTTPResponse.Body, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		defer localVarHTTPResponse.Body.Close()
		buf, readErr := io.ReadAll(localVarHTTPResponse.Body)
		if readErr != nil {
			err = readErr
		}
		newErr := &GenericOpenAPIError{
			body:  buf,
			error: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

type GetFreeBackupSnapshotApiRequest struct {
	ctx        context.Context
	ApiService FreeClusterSnapshotsAPI
	groupId    string
	name       string
	snapshotId string
}

type GetFreeBackupSnapshotApiParams struct {
	GroupId    string
	Name       string
	SnapshotId string
}

func (a *FreeClusterSnapshotsAPIService) GetFreeBackupSnapshotWithParams(ctx context.Context, args *GetFreeBackupSnapshotApiParams) GetFreeBackupSnapshotApiRequest {
	return GetFreeBackupSnapshotApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    args.GroupId,
		name:       args.Name,
		snapshotId: args.SnapshotId,
	}
}

func (r GetFreeBackupSnapshotApiRequest) Execute() (*FreeClusterBackupSnapshot20261209Response, *http.Response, error) {
	return r.ApiService.GetFreeBackupSnapshotExecute(r)
}

/*
GetFreeBackupSnapshot Return One Snapshot for One Free Cluster

Returns one snapshot of one free (M0) cluster from the specified project.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param name Human-readable label that identifies the free (M0) cluster.
	@param snapshotId Unique 24-hexadecimal digit string that identifies the desired snapshot.
	@return GetFreeBackupSnapshotApiRequest
*/
func (a *FreeClusterSnapshotsAPIService) GetFreeBackupSnapshot(ctx context.Context, groupId string, name string, snapshotId string) GetFreeBackupSnapshotApiRequest {
	return GetFreeBackupSnapshotApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    groupId,
		name:       name,
		snapshotId: snapshotId,
	}
}

// GetFreeBackupSnapshotExecute executes the request
//
//	@return FreeClusterBackupSnapshot20261209Response
func (a *FreeClusterSnapshotsAPIService) GetFreeBackupSnapshotExecute(r GetFreeBackupSnapshotApiRequest) (*FreeClusterBackupSnapshot20261209Response, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *FreeClusterBackupSnapshot20261209Response
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FreeClusterSnapshotsAPIService.GetFreeBackupSnapshot")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/freeClusters/{name}/backupSnapshots/{snapshotId}"
	if r.groupId == "" {
		return localVarReturnValue, nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return localVarReturnValue, nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)
	if r.name == "" {
		return localVarReturnValue, nil, reportError("name is empty and must be specified")
	}
	if r.name == "." || r.name == ".." {
		return localVarReturnValue, nil, reportError("name must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", url.PathEscape(r.name), -1)
	if r.snapshotId == "" {
		return localVarReturnValue, nil, reportError("snapshotId is empty and must be specified")
	}
	if r.snapshotId == "." || r.snapshotId == ".." {
		return localVarReturnValue, nil, reportError("snapshotId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"snapshotId"+"}", url.PathEscape(r.snapshotId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2026-12-09+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := a.client.makeApiError(localVarHTTPResponse, localVarHTTPMethod, localVarPath)
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarHTTPResponse.Body, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		defer localVarHTTPResponse.Body.Close()
		buf, readErr := io.ReadAll(localVarHTTPResponse.Body)
		if readErr != nil {
			err = readErr
		}
		newErr := &GenericOpenAPIError{
			body:  buf,
			error: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

type ListFreeBackupSnapshotsApiRequest struct {
	ctx          context.Context
	ApiService   FreeClusterSnapshotsAPI
	groupId      string
	name         string
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListFreeBackupSnapshotsApiParams struct {
	GroupId      string
	Name         string
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *FreeClusterSnapshotsAPIService) ListFreeBackupSnapshotsWithParams(ctx context.Context, args *ListFreeBackupSnapshotsApiParams) ListFreeBackupSnapshotsApiRequest {
	return ListFreeBackupSnapshotsApiRequest{
		ApiService:   a,
		ctx:          ctx,
		groupId:      args.GroupId,
		name:         args.Name,
		includeCount: args.IncludeCount,
		itemsPerPage: args.ItemsPerPage,
		pageNum:      args.PageNum,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListFreeBackupSnapshotsApiRequest) IncludeCount(includeCount bool) ListFreeBackupSnapshotsApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListFreeBackupSnapshotsApiRequest) ItemsPerPage(itemsPerPage int) ListFreeBackupSnapshotsApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListFreeBackupSnapshotsApiRequest) PageNum(pageNum int) ListFreeBackupSnapshotsApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListFreeBackupSnapshotsApiRequest) Execute() (*PaginatedApiAtlasFreeClusterBackupSnapshot20261209, *http.Response, error) {
	return r.ApiService.ListFreeBackupSnapshotsExecute(r)
}

/*
ListFreeBackupSnapshots Return All Snapshots for One Free Cluster

Returns all snapshots of one free (M0) cluster from the specified project.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param name Human-readable label that identifies the free (M0) cluster.
	@return ListFreeBackupSnapshotsApiRequest
*/
func (a *FreeClusterSnapshotsAPIService) ListFreeBackupSnapshots(ctx context.Context, groupId string, name string) ListFreeBackupSnapshotsApiRequest {
	return ListFreeBackupSnapshotsApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    groupId,
		name:       name,
	}
}

// ListFreeBackupSnapshotsExecute executes the request
//
//	@return PaginatedApiAtlasFreeClusterBackupSnapshot20261209
func (a *FreeClusterSnapshotsAPIService) ListFreeBackupSnapshotsExecute(r ListFreeBackupSnapshotsApiRequest) (*PaginatedApiAtlasFreeClusterBackupSnapshot20261209, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedApiAtlasFreeClusterBackupSnapshot20261209
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FreeClusterSnapshotsAPIService.ListFreeBackupSnapshots")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/freeClusters/{name}/backupSnapshots"
	if r.groupId == "" {
		return localVarReturnValue, nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return localVarReturnValue, nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)
	if r.name == "" {
		return localVarReturnValue, nil, reportError("name is empty and must be specified")
	}
	if r.name == "." || r.name == ".." {
		return localVarReturnValue, nil, reportError("name must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", url.PathEscape(r.name), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.includeCount != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "includeCount", r.includeCount, "")
	} else {
		var defaultValue bool = true
		r.includeCount = &defaultValue
		parameterAddToHeaderOrQuery(localVarQueryParams, "includeCount", r.includeCount, "")
	}
	if r.itemsPerPage != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "itemsPerPage", r.itemsPerPage, "")
	} else {
		var defaultValue int = 100
		r.itemsPerPage = &defaultValue
		parameterAddToHeaderOrQuery(localVarQueryParams, "itemsPerPage", r.itemsPerPage, "")
	}
	if r.pageNum != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "pageNum", r.pageNum, "")
	} else {
		var defaultValue int = 1
		r.pageNum = &defaultValue
		parameterAddToHeaderOrQuery(localVarQueryParams, "pageNum", r.pageNum, "")
	}
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2026-12-09+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return localVarReturnValue, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := a.client.makeApiError(localVarHTTPResponse, localVarHTTPMethod, localVarPath)
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	err = a.client.decode(&localVarReturnValue, localVarHTTPResponse.Body, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		defer localVarHTTPResponse.Body.Close()
		buf, readErr := io.ReadAll(localVarHTTPResponse.Body)
		if readErr != nil {
			err = readErr
		}
		newErr := &GenericOpenAPIError{
			body:  buf,
			error: err.Error(),
		}
		return localVarReturnValue, localVarHTTPResponse, newErr
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}
