// Code based on the AtlasAPI V2 OpenAPI file
package admin

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type FreeClusterRestoreJobsAPI interface {

	/*
		GetFreeRestoreJob Return One Restore Job for One Free Cluster

		Returns one restore job of one free (M0) cluster from the specified project.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
		@param name Human-readable label that identifies the free (M0) cluster.
		@param restoreJobId Unique 24-hexadecimal digit string that identifies the restore job to return.
		@return GetFreeRestoreJobApiRequest
	*/
	GetFreeRestoreJob(ctx context.Context, groupId string, name string, restoreJobId string) GetFreeRestoreJobApiRequest
	/*
		GetFreeRestoreJob Return One Restore Job for One Free Cluster


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetFreeRestoreJobApiParams - Parameters for the request
		@return GetFreeRestoreJobApiRequest
	*/
	GetFreeRestoreJobWithParams(ctx context.Context, args *GetFreeRestoreJobApiParams) GetFreeRestoreJobApiRequest

	// Method available only for mocking purposes
	GetFreeRestoreJobExecute(r GetFreeRestoreJobApiRequest) (*FreeClusterBackupRestoreJob20261209Response, *http.Response, error)

	/*
		ListFreeRestoreJobs Return All Restore Jobs for One Free Cluster

		Returns all restore jobs of one free (M0) cluster from the specified project.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
		@param name Human-readable label that identifies the free (M0) cluster.
		@return ListFreeRestoreJobsApiRequest
	*/
	ListFreeRestoreJobs(ctx context.Context, groupId string, name string) ListFreeRestoreJobsApiRequest
	/*
		ListFreeRestoreJobs Return All Restore Jobs for One Free Cluster


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListFreeRestoreJobsApiParams - Parameters for the request
		@return ListFreeRestoreJobsApiRequest
	*/
	ListFreeRestoreJobsWithParams(ctx context.Context, args *ListFreeRestoreJobsApiParams) ListFreeRestoreJobsApiRequest

	// Method available only for mocking purposes
	ListFreeRestoreJobsExecute(r ListFreeRestoreJobsApiRequest) (*PaginatedApiAtlasFreeClusterBackupRestoreJob20261209, *http.Response, error)
}

// FreeClusterRestoreJobsAPIService FreeClusterRestoreJobsAPI service
type FreeClusterRestoreJobsAPIService service

type GetFreeRestoreJobApiRequest struct {
	ctx          context.Context
	ApiService   FreeClusterRestoreJobsAPI
	groupId      string
	name         string
	restoreJobId string
}

type GetFreeRestoreJobApiParams struct {
	GroupId      string
	Name         string
	RestoreJobId string
}

func (a *FreeClusterRestoreJobsAPIService) GetFreeRestoreJobWithParams(ctx context.Context, args *GetFreeRestoreJobApiParams) GetFreeRestoreJobApiRequest {
	return GetFreeRestoreJobApiRequest{
		ApiService:   a,
		ctx:          ctx,
		groupId:      args.GroupId,
		name:         args.Name,
		restoreJobId: args.RestoreJobId,
	}
}

func (r GetFreeRestoreJobApiRequest) Execute() (*FreeClusterBackupRestoreJob20261209Response, *http.Response, error) {
	return r.ApiService.GetFreeRestoreJobExecute(r)
}

/*
GetFreeRestoreJob Return One Restore Job for One Free Cluster

Returns one restore job of one free (M0) cluster from the specified project.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param name Human-readable label that identifies the free (M0) cluster.
	@param restoreJobId Unique 24-hexadecimal digit string that identifies the restore job to return.
	@return GetFreeRestoreJobApiRequest
*/
func (a *FreeClusterRestoreJobsAPIService) GetFreeRestoreJob(ctx context.Context, groupId string, name string, restoreJobId string) GetFreeRestoreJobApiRequest {
	return GetFreeRestoreJobApiRequest{
		ApiService:   a,
		ctx:          ctx,
		groupId:      groupId,
		name:         name,
		restoreJobId: restoreJobId,
	}
}

// GetFreeRestoreJobExecute executes the request
//
//	@return FreeClusterBackupRestoreJob20261209Response
func (a *FreeClusterRestoreJobsAPIService) GetFreeRestoreJobExecute(r GetFreeRestoreJobApiRequest) (*FreeClusterBackupRestoreJob20261209Response, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *FreeClusterBackupRestoreJob20261209Response
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FreeClusterRestoreJobsAPIService.GetFreeRestoreJob")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/freeClusters/{name}/backupRestoreJobs/{restoreJobId}"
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
	if r.restoreJobId == "" {
		return localVarReturnValue, nil, reportError("restoreJobId is empty and must be specified")
	}
	if r.restoreJobId == "." || r.restoreJobId == ".." {
		return localVarReturnValue, nil, reportError("restoreJobId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"restoreJobId"+"}", url.PathEscape(r.restoreJobId), -1)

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

type ListFreeRestoreJobsApiRequest struct {
	ctx          context.Context
	ApiService   FreeClusterRestoreJobsAPI
	groupId      string
	name         string
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListFreeRestoreJobsApiParams struct {
	GroupId      string
	Name         string
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *FreeClusterRestoreJobsAPIService) ListFreeRestoreJobsWithParams(ctx context.Context, args *ListFreeRestoreJobsApiParams) ListFreeRestoreJobsApiRequest {
	return ListFreeRestoreJobsApiRequest{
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
func (r ListFreeRestoreJobsApiRequest) IncludeCount(includeCount bool) ListFreeRestoreJobsApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListFreeRestoreJobsApiRequest) ItemsPerPage(itemsPerPage int) ListFreeRestoreJobsApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListFreeRestoreJobsApiRequest) PageNum(pageNum int) ListFreeRestoreJobsApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListFreeRestoreJobsApiRequest) Execute() (*PaginatedApiAtlasFreeClusterBackupRestoreJob20261209, *http.Response, error) {
	return r.ApiService.ListFreeRestoreJobsExecute(r)
}

/*
ListFreeRestoreJobs Return All Restore Jobs for One Free Cluster

Returns all restore jobs of one free (M0) cluster from the specified project.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param name Human-readable label that identifies the free (M0) cluster.
	@return ListFreeRestoreJobsApiRequest
*/
func (a *FreeClusterRestoreJobsAPIService) ListFreeRestoreJobs(ctx context.Context, groupId string, name string) ListFreeRestoreJobsApiRequest {
	return ListFreeRestoreJobsApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    groupId,
		name:       name,
	}
}

// ListFreeRestoreJobsExecute executes the request
//
//	@return PaginatedApiAtlasFreeClusterBackupRestoreJob20261209
func (a *FreeClusterRestoreJobsAPIService) ListFreeRestoreJobsExecute(r ListFreeRestoreJobsApiRequest) (*PaginatedApiAtlasFreeClusterBackupRestoreJob20261209, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "FreeClusterRestoreJobsAPIService.ListFreeRestoreJobs")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/freeClusters/{name}/backupRestoreJobs"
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
