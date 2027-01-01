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
			GetWorkspaceLocation Return One Location of One Analytics Workspace

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Returns one location of the specified Analytics Workspace. The workspace's managed storage and deleted locations are not found.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
			@param locationId Unique 24-hexadecimal digit string that identifies the location.
			@return GetWorkspaceLocationApiRequest
	*/
	GetWorkspaceLocation(ctx context.Context, groupId string, workspaceId string, locationId string) GetWorkspaceLocationApiRequest
	/*
		GetWorkspaceLocation Return One Location of One Analytics Workspace


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetWorkspaceLocationApiParams - Parameters for the request
		@return GetWorkspaceLocationApiRequest
	*/
	GetWorkspaceLocationWithParams(ctx context.Context, args *GetWorkspaceLocationApiParams) GetWorkspaceLocationApiRequest

	// Method available only for mocking purposes
	GetWorkspaceLocationExecute(r GetWorkspaceLocationApiRequest) (*AnalyticsLocationResponse, *http.Response, error)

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

	/*
			ListWorkspaceLocations Return All Locations in One Analytics Workspace

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Returns the locations of the specified Analytics Workspace. The workspace's managed storage and deleted locations are not returned.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
			@return ListWorkspaceLocationsApiRequest
	*/
	ListWorkspaceLocations(ctx context.Context, groupId string, workspaceId string) ListWorkspaceLocationsApiRequest
	/*
		ListWorkspaceLocations Return All Locations in One Analytics Workspace


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListWorkspaceLocationsApiParams - Parameters for the request
		@return ListWorkspaceLocationsApiRequest
	*/
	ListWorkspaceLocationsWithParams(ctx context.Context, args *ListWorkspaceLocationsApiParams) ListWorkspaceLocationsApiRequest

	// Method available only for mocking purposes
	ListWorkspaceLocationsExecute(r ListWorkspaceLocationsApiRequest) (*PaginatedAnalyticsLocationResponse, *http.Response, error)

	/*
			UpdateGroupAnalyticsWorkspace Update One Analytics Workspace

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Renames an Analytics Workspace in the specified project. The name is only a label, so the workspace's state does not change.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
			@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
			@param analyticsWorkspaceUpdateRequest The changes to make to the Analytics Workspace.
			@return UpdateGroupAnalyticsWorkspaceApiRequest
	*/
	UpdateGroupAnalyticsWorkspace(ctx context.Context, groupId string, workspaceId string, analyticsWorkspaceUpdateRequest *AnalyticsWorkspaceUpdateRequest) UpdateGroupAnalyticsWorkspaceApiRequest
	/*
		UpdateGroupAnalyticsWorkspace Update One Analytics Workspace


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param UpdateGroupAnalyticsWorkspaceApiParams - Parameters for the request
		@return UpdateGroupAnalyticsWorkspaceApiRequest
	*/
	UpdateGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *UpdateGroupAnalyticsWorkspaceApiParams) UpdateGroupAnalyticsWorkspaceApiRequest

	// Method available only for mocking purposes
	UpdateGroupAnalyticsWorkspaceExecute(r UpdateGroupAnalyticsWorkspaceApiRequest) (*AnalyticsWorkspaceResponse, *http.Response, error)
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

type GetWorkspaceLocationApiRequest struct {
	ctx         context.Context
	ApiService  AnalyticsAPI
	groupId     string
	workspaceId string
	locationId  string
}

type GetWorkspaceLocationApiParams struct {
	GroupId     string
	WorkspaceId string
	LocationId  string
}

func (a *AnalyticsAPIService) GetWorkspaceLocationWithParams(ctx context.Context, args *GetWorkspaceLocationApiParams) GetWorkspaceLocationApiRequest {
	return GetWorkspaceLocationApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     args.GroupId,
		workspaceId: args.WorkspaceId,
		locationId:  args.LocationId,
	}
}

func (r GetWorkspaceLocationApiRequest) Execute() (*AnalyticsLocationResponse, *http.Response, error) {
	return r.ApiService.GetWorkspaceLocationExecute(r)
}

/*
GetWorkspaceLocation Return One Location of One Analytics Workspace

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Returns one location of the specified Analytics Workspace. The workspace's managed storage and deleted locations are not found.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
	@param locationId Unique 24-hexadecimal digit string that identifies the location.
	@return GetWorkspaceLocationApiRequest
*/
func (a *AnalyticsAPIService) GetWorkspaceLocation(ctx context.Context, groupId string, workspaceId string, locationId string) GetWorkspaceLocationApiRequest {
	return GetWorkspaceLocationApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     groupId,
		workspaceId: workspaceId,
		locationId:  locationId,
	}
}

// GetWorkspaceLocationExecute executes the request
//
//	@return AnalyticsLocationResponse
func (a *AnalyticsAPIService) GetWorkspaceLocationExecute(r GetWorkspaceLocationApiRequest) (*AnalyticsLocationResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *AnalyticsLocationResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.GetWorkspaceLocation")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/analyticsWorkspaces/{workspaceId}/locations/{locationId}"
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
	if r.locationId == "" {
		return localVarReturnValue, nil, reportError("locationId is empty and must be specified")
	}
	if r.locationId == "." || r.locationId == ".." {
		return localVarReturnValue, nil, reportError("locationId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"locationId"+"}", url.PathEscape(r.locationId), -1)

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

type ListWorkspaceLocationsApiRequest struct {
	ctx          context.Context
	ApiService   AnalyticsAPI
	groupId      string
	workspaceId  string
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListWorkspaceLocationsApiParams struct {
	GroupId      string
	WorkspaceId  string
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *AnalyticsAPIService) ListWorkspaceLocationsWithParams(ctx context.Context, args *ListWorkspaceLocationsApiParams) ListWorkspaceLocationsApiRequest {
	return ListWorkspaceLocationsApiRequest{
		ApiService:   a,
		ctx:          ctx,
		groupId:      args.GroupId,
		workspaceId:  args.WorkspaceId,
		includeCount: args.IncludeCount,
		itemsPerPage: args.ItemsPerPage,
		pageNum:      args.PageNum,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListWorkspaceLocationsApiRequest) IncludeCount(includeCount bool) ListWorkspaceLocationsApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListWorkspaceLocationsApiRequest) ItemsPerPage(itemsPerPage int) ListWorkspaceLocationsApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListWorkspaceLocationsApiRequest) PageNum(pageNum int) ListWorkspaceLocationsApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListWorkspaceLocationsApiRequest) Execute() (*PaginatedAnalyticsLocationResponse, *http.Response, error) {
	return r.ApiService.ListWorkspaceLocationsExecute(r)
}

/*
ListWorkspaceLocations Return All Locations in One Analytics Workspace

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Returns the locations of the specified Analytics Workspace. The workspace's managed storage and deleted locations are not returned.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
	@return ListWorkspaceLocationsApiRequest
*/
func (a *AnalyticsAPIService) ListWorkspaceLocations(ctx context.Context, groupId string, workspaceId string) ListWorkspaceLocationsApiRequest {
	return ListWorkspaceLocationsApiRequest{
		ApiService:  a,
		ctx:         ctx,
		groupId:     groupId,
		workspaceId: workspaceId,
	}
}

// ListWorkspaceLocationsExecute executes the request
//
//	@return PaginatedAnalyticsLocationResponse
func (a *AnalyticsAPIService) ListWorkspaceLocationsExecute(r ListWorkspaceLocationsApiRequest) (*PaginatedAnalyticsLocationResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedAnalyticsLocationResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.ListWorkspaceLocations")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/groups/{groupId}/analyticsWorkspaces/{workspaceId}/locations"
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

type UpdateGroupAnalyticsWorkspaceApiRequest struct {
	ctx                             context.Context
	ApiService                      AnalyticsAPI
	groupId                         string
	workspaceId                     string
	analyticsWorkspaceUpdateRequest *AnalyticsWorkspaceUpdateRequest
}

type UpdateGroupAnalyticsWorkspaceApiParams struct {
	GroupId                         string
	WorkspaceId                     string
	AnalyticsWorkspaceUpdateRequest *AnalyticsWorkspaceUpdateRequest
}

func (a *AnalyticsAPIService) UpdateGroupAnalyticsWorkspaceWithParams(ctx context.Context, args *UpdateGroupAnalyticsWorkspaceApiParams) UpdateGroupAnalyticsWorkspaceApiRequest {
	return UpdateGroupAnalyticsWorkspaceApiRequest{
		ApiService:                      a,
		ctx:                             ctx,
		groupId:                         args.GroupId,
		workspaceId:                     args.WorkspaceId,
		analyticsWorkspaceUpdateRequest: args.AnalyticsWorkspaceUpdateRequest,
	}
}

func (r UpdateGroupAnalyticsWorkspaceApiRequest) Execute() (*AnalyticsWorkspaceResponse, *http.Response, error) {
	return r.ApiService.UpdateGroupAnalyticsWorkspaceExecute(r)
}

/*
UpdateGroupAnalyticsWorkspace Update One Analytics Workspace

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Renames an Analytics Workspace in the specified project. The name is only a label, so the workspace's state does not change.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param groupId Unique 24-hexadecimal digit string that identifies your project. Use the [/groups](#tag/Projects/operation/listProjects) endpoint to retrieve all projects to which the authenticated user has access.  **NOTE**: Groups and projects are synonymous terms. Your group id is the same as your project id. For existing groups, your group/project id remains the same. The resource and corresponding endpoints use the term groups.
	@param workspaceId Unique 24-hexadecimal digit string that identifies the workspace.
	@return UpdateGroupAnalyticsWorkspaceApiRequest
*/
func (a *AnalyticsAPIService) UpdateGroupAnalyticsWorkspace(ctx context.Context, groupId string, workspaceId string, analyticsWorkspaceUpdateRequest *AnalyticsWorkspaceUpdateRequest) UpdateGroupAnalyticsWorkspaceApiRequest {
	return UpdateGroupAnalyticsWorkspaceApiRequest{
		ApiService:                      a,
		ctx:                             ctx,
		groupId:                         groupId,
		workspaceId:                     workspaceId,
		analyticsWorkspaceUpdateRequest: analyticsWorkspaceUpdateRequest,
	}
}

// UpdateGroupAnalyticsWorkspaceExecute executes the request
//
//	@return AnalyticsWorkspaceResponse
func (a *AnalyticsAPIService) UpdateGroupAnalyticsWorkspaceExecute(r UpdateGroupAnalyticsWorkspaceApiRequest) (*AnalyticsWorkspaceResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPatch
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *AnalyticsWorkspaceResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "AnalyticsAPIService.UpdateGroupAnalyticsWorkspace")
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
	if r.analyticsWorkspaceUpdateRequest == nil {
		return localVarReturnValue, nil, reportError("analyticsWorkspaceUpdateRequest is required and must be specified")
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
	localVarPostBody = r.analyticsWorkspaceUpdateRequest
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
