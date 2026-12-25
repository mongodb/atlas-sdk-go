// Code based on the AtlasAPI V2 OpenAPI file
package admin

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type AnalyticsAPI interface {

	/*
			CreateGroupAnalyticsWorkspace Create One Analytics Workspace

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Creates an Analytics Workspace in the specified project, cloud provider and region. A project has at most one live workspace in each AWS or Azure region, and one on GCP. The workspace starts in the CREATING state while Atlas provisions it.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@param analyticsWorkspaceRequest The Analytics Workspace to create.
			@return CreateGroupAnalyticsWorkspaceApiRequest
	*/
	CreateGroupAnalyticsWorkspace(ctx context.Context, groupId string, analyticsWorkspaceRequest *AnalyticsWorkspaceRequest) CreateGroupAnalyticsWorkspaceApiRequest
	/*
		CreateGroupAnalyticsWorkspace Create One Analytics Workspace


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param CreateGroupAnalyticsWorkspaceApiParams - Parameters for the request
		@return CreateGroupAnalyticsWorkspaceApiRequest
	*/
	CreateGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *CreateGroupAnalyticsWorkspaceApiParams) CreateGroupAnalyticsWorkspaceApiRequest

	// Method available only for mocking purposes
	CreateGroupAnalyticsWorkspaceExecute(r CreateGroupAnalyticsWorkspaceApiRequest) (*AnalyticsWorkspaceResponse, *http.Response, error)

	/*
			DeleteGroupAnalyticsWorkspace Delete One Analytics Workspace

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Deletes an Analytics Workspace in the specified project. The workspace shows the DELETING state while Atlas removes it, and returns 404 once it is gone. Delete the workspace's syncs and compute groups first.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
			@return DeleteGroupAnalyticsWorkspaceApiRequest
	*/
	DeleteGroupAnalyticsWorkspace(ctx context.Context, groupId string, workspaceId string) DeleteGroupAnalyticsWorkspaceApiRequest
	/*
		DeleteGroupAnalyticsWorkspace Delete One Analytics Workspace


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param DeleteGroupAnalyticsWorkspaceApiParams - Parameters for the request
		@return DeleteGroupAnalyticsWorkspaceApiRequest
	*/
	DeleteGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *DeleteGroupAnalyticsWorkspaceApiParams) DeleteGroupAnalyticsWorkspaceApiRequest

	// Method available only for mocking purposes
	DeleteGroupAnalyticsWorkspaceExecute(r DeleteGroupAnalyticsWorkspaceApiRequest) (*http.Response, error)

	/*
			GetGroupAnalyticsWorkspace Return One Analytics Workspace

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Returns an existing Analytics Workspace in the specified project.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
			@return GetGroupAnalyticsWorkspaceApiRequest
	*/
	GetGroupAnalyticsWorkspace(ctx context.Context, groupId string, workspaceId string) GetGroupAnalyticsWorkspaceApiRequest
	/*
		GetGroupAnalyticsWorkspace Return One Analytics Workspace


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetGroupAnalyticsWorkspaceApiParams - Parameters for the request
		@return GetGroupAnalyticsWorkspaceApiRequest
	*/
	GetGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *GetGroupAnalyticsWorkspaceApiParams) GetGroupAnalyticsWorkspaceApiRequest

	// Method available only for mocking purposes
	GetGroupAnalyticsWorkspaceExecute(r GetGroupAnalyticsWorkspaceApiRequest) (*AnalyticsWorkspaceResponse, *http.Response, error)

	/*
			ListGroupAnalyticsWorkspaces Return All Analytics Workspaces in One Project

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Returns the Analytics Workspaces in the specified project. Deleted workspaces are not returned.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@return ListGroupAnalyticsWorkspacesApiRequest
	*/
	ListGroupAnalyticsWorkspaces(ctx context.Context, groupId string) ListGroupAnalyticsWorkspacesApiRequest
	/*
		ListGroupAnalyticsWorkspaces Return All Analytics Workspaces in One Project


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListGroupAnalyticsWorkspacesApiParams - Parameters for the request
		@return ListGroupAnalyticsWorkspacesApiRequest
	*/
	ListGroupAnalyticsWorkspacesWithParams(ctx context.Context, args *ListGroupAnalyticsWorkspacesApiParams) ListGroupAnalyticsWorkspacesApiRequest

	// Method available only for mocking purposes
	ListGroupAnalyticsWorkspacesExecute(r ListGroupAnalyticsWorkspacesApiRequest) (*PaginatedAnalyticsWorkspaceResponse, *http.Response, error)
}

// AnalyticsAPIService AnalyticsAPI service
type AnalyticsAPIService service

type CreateGroupAnalyticsWorkspaceApiRequest struct {
	ctx                       context.Context
	ApiService                AnalyticsAPI
	groupId                   string
	analyticsWorkspaceRequest *AnalyticsWorkspaceRequest
}

type CreateGroupAnalyticsWorkspaceApiParams struct {
	GroupId                   string
	AnalyticsWorkspaceRequest *AnalyticsWorkspaceRequest
}

func (a *AnalyticsAPIService) CreateGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *CreateGroupAnalyticsWorkspaceApiParams) CreateGroupAnalyticsWorkspaceApiRequest {
	return CreateGroupAnalyticsWorkspaceApiRequest{
		ApiService:                a,
		ctx:                       ctx,
		groupId:                   args.GroupId,
		analyticsWorkspaceRequest: args.AnalyticsWorkspaceRequest,
	}
}

func (r CreateGroupAnalyticsWorkspaceApiRequest) Execute() (*AnalyticsWorkspaceResponse, *http.Response, error) {
	return r.ApiService.CreateGroupAnalyticsWorkspaceExecute(r)
}

/*
CreateGroupAnalyticsWorkspace Create One Analytics Workspace

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Creates an Analytics Workspace in the specified project, cloud provider and region. A project has at most one live workspace in each AWS or Azure region, and one on GCP. The workspace starts in the CREATING state while Atlas provisions it.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@return CreateGroupAnalyticsWorkspaceApiRequest
*/
func (a *AnalyticsAPIService) CreateGroupAnalyticsWorkspace(ctx context.Context, groupId string, analyticsWorkspaceRequest *AnalyticsWorkspaceRequest) CreateGroupAnalyticsWorkspaceApiRequest {
	return CreateGroupAnalyticsWorkspaceApiRequest{
		ApiService:                a,
		ctx:                       ctx,
		groupId:                   groupId,
		analyticsWorkspaceRequest: analyticsWorkspaceRequest,
	}
}

// CreateGroupAnalyticsWorkspaceExecute executes the request
//
//	@return AnalyticsWorkspaceResponse
func (a *AnalyticsAPIService) CreateGroupAnalyticsWorkspaceExecute(r CreateGroupAnalyticsWorkspaceApiRequest) (*AnalyticsWorkspaceResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *AnalyticsWorkspaceResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.CreateGroupAnalyticsWorkspace")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/analyticsWorkspaces"
	if r.groupId == "" {
		return localVarReturnValue, nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return localVarReturnValue, nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.analyticsWorkspaceRequest == nil {
		return localVarReturnValue, nil, reportError("analyticsWorkspaceRequest is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/vnd.atlas.preview+json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.preview+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.analyticsWorkspaceRequest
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

type DeleteGroupAnalyticsWorkspaceApiRequest struct {
	ctx         context.Context
	ApiService  AnalyticsAPI
	groupId     string
	workspaceId string
}

type DeleteGroupAnalyticsWorkspaceApiParams struct {
	GroupId     string
	WorkspaceId string
}

func (a *AnalyticsAPIService) DeleteGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *DeleteGroupAnalyticsWorkspaceApiParams) DeleteGroupAnalyticsWorkspaceApiRequest {
	return DeleteGroupAnalyticsWorkspaceApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     args.GroupId,
		workspaceId: args.WorkspaceId,
	}
}

func (r DeleteGroupAnalyticsWorkspaceApiRequest) Execute() (*http.Response, error) {
	return r.ApiService.DeleteGroupAnalyticsWorkspaceExecute(r)
}

/*
DeleteGroupAnalyticsWorkspace Delete One Analytics Workspace

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Deletes an Analytics Workspace in the specified project. The workspace shows the DELETING state while Atlas removes it, and returns 404 once it is gone. Delete the workspace's syncs and compute groups first.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
	@return DeleteGroupAnalyticsWorkspaceApiRequest
*/
func (a *AnalyticsAPIService) DeleteGroupAnalyticsWorkspace(ctx context.Context, groupId string, workspaceId string) DeleteGroupAnalyticsWorkspaceApiRequest {
	return DeleteGroupAnalyticsWorkspaceApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     groupId,
		workspaceId: workspaceId,
	}
}

// DeleteGroupAnalyticsWorkspaceExecute executes the request
func (a *AnalyticsAPIService) DeleteGroupAnalyticsWorkspaceExecute(r DeleteGroupAnalyticsWorkspaceApiRequest) (*http.Response, error) {
	var (
		localVarHTTPMethod = http.MethodDelete
		localVarPostBody   any
		formFiles          []formFile
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.DeleteGroupAnalyticsWorkspace")
	if err != nil {
		return nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/analyticsWorkspaces/{workspaceId}"
	if r.groupId == "" {
		return nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)
	if r.workspaceId == "" {
		return nil, reportError("workspaceId is empty and must be specified")
	}
	if r.workspaceId == "." || r.workspaceId == ".." {
		return nil, reportError("workspaceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"workspaceId"+"}", url.PathEscape(r.workspaceId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.preview+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, localVarHTTPMethod, localVarPostBody, localVarHeaderParams, localVarQueryParams, localVarFormParams, formFiles)
	if err != nil {
		return nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		newErr := a.client.makeApiError(localVarHTTPResponse, localVarHTTPMethod, localVarPath)
		return localVarHTTPResponse, newErr
	}

	return localVarHTTPResponse, nil
}

type GetGroupAnalyticsWorkspaceApiRequest struct {
	ctx         context.Context
	ApiService  AnalyticsAPI
	groupId     string
	workspaceId string
}

type GetGroupAnalyticsWorkspaceApiParams struct {
	GroupId     string
	WorkspaceId string
}

func (a *AnalyticsAPIService) GetGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *GetGroupAnalyticsWorkspaceApiParams) GetGroupAnalyticsWorkspaceApiRequest {
	return GetGroupAnalyticsWorkspaceApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     args.GroupId,
		workspaceId: args.WorkspaceId,
	}
}

func (r GetGroupAnalyticsWorkspaceApiRequest) Execute() (*AnalyticsWorkspaceResponse, *http.Response, error) {
	return r.ApiService.GetGroupAnalyticsWorkspaceExecute(r)
}

/*
GetGroupAnalyticsWorkspace Return One Analytics Workspace

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Returns an existing Analytics Workspace in the specified project.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
	@return GetGroupAnalyticsWorkspaceApiRequest
*/
func (a *AnalyticsAPIService) GetGroupAnalyticsWorkspace(ctx context.Context, groupId string, workspaceId string) GetGroupAnalyticsWorkspaceApiRequest {
	return GetGroupAnalyticsWorkspaceApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     groupId,
		workspaceId: workspaceId,
	}
}

// GetGroupAnalyticsWorkspaceExecute executes the request
//
//	@return AnalyticsWorkspaceResponse
func (a *AnalyticsAPIService) GetGroupAnalyticsWorkspaceExecute(r GetGroupAnalyticsWorkspaceApiRequest) (*AnalyticsWorkspaceResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *AnalyticsWorkspaceResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.GetGroupAnalyticsWorkspace")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/analyticsWorkspaces/{workspaceId}"
	if r.groupId == "" {
		return localVarReturnValue, nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return localVarReturnValue, nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)
	if r.workspaceId == "" {
		return localVarReturnValue, nil, reportError("workspaceId is empty and must be specified")
	}
	if r.workspaceId == "." || r.workspaceId == ".." {
		return localVarReturnValue, nil, reportError("workspaceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"workspaceId"+"}", url.PathEscape(r.workspaceId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.preview+json"}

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

type ListGroupAnalyticsWorkspacesApiRequest struct {
	ctx          context.Context
	ApiService   AnalyticsAPI
	groupId      string
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListGroupAnalyticsWorkspacesApiParams struct {
	GroupId      string
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *AnalyticsAPIService) ListGroupAnalyticsWorkspacesWithParams(ctx context.Context, args *ListGroupAnalyticsWorkspacesApiParams) ListGroupAnalyticsWorkspacesApiRequest {
	return ListGroupAnalyticsWorkspacesApiRequest{
		ApiService:   a,
		ctx:          ctx,
		groupId:      args.GroupId,
		includeCount: args.IncludeCount,
		itemsPerPage: args.ItemsPerPage,
		pageNum:      args.PageNum,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListGroupAnalyticsWorkspacesApiRequest) IncludeCount(includeCount bool) ListGroupAnalyticsWorkspacesApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListGroupAnalyticsWorkspacesApiRequest) ItemsPerPage(itemsPerPage int) ListGroupAnalyticsWorkspacesApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListGroupAnalyticsWorkspacesApiRequest) PageNum(pageNum int) ListGroupAnalyticsWorkspacesApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListGroupAnalyticsWorkspacesApiRequest) Execute() (*PaginatedAnalyticsWorkspaceResponse, *http.Response, error) {
	return r.ApiService.ListGroupAnalyticsWorkspacesExecute(r)
}

/*
ListGroupAnalyticsWorkspaces Return All Analytics Workspaces in One Project

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Returns the Analytics Workspaces in the specified project. Deleted workspaces are not returned.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@return ListGroupAnalyticsWorkspacesApiRequest
*/
func (a *AnalyticsAPIService) ListGroupAnalyticsWorkspaces(ctx context.Context, groupId string) ListGroupAnalyticsWorkspacesApiRequest {
	return ListGroupAnalyticsWorkspacesApiRequest{
		ApiService: a,
		ctx:        ctx,
		groupId:    groupId,
	}
}

// ListGroupAnalyticsWorkspacesExecute executes the request
//
//	@return PaginatedAnalyticsWorkspaceResponse
func (a *AnalyticsAPIService) ListGroupAnalyticsWorkspacesExecute(r ListGroupAnalyticsWorkspacesApiRequest) (*PaginatedAnalyticsWorkspaceResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedAnalyticsWorkspaceResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.ListGroupAnalyticsWorkspaces")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/analyticsWorkspaces"
	if r.groupId == "" {
		return localVarReturnValue, nil, reportError("groupId is empty and must be specified")
	}
	if r.groupId == "." || r.groupId == ".." {
		return localVarReturnValue, nil, reportError("groupId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"groupId"+"}", url.PathEscape(r.groupId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.preview+json"}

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
