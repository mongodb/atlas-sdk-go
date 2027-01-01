// Code based on the AtlasAPI V2 OpenAPI file
package admin

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
)

type InvoicesAPI interface {

	/*
		CreateCostExplorerProcess Create One Cost Explorer Query Process

		Creates a query process within the Cost Explorer for the given parameters. A token is returned that can be used to poll the status of the query and eventually retrieve the results.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@param costExplorerFilterRequestBody Filter parameters for the Cost Explorer query.
		@return CreateCostExplorerProcessApiRequest
	*/
	CreateCostExplorerProcess(ctx context.Context, orgId string, costExplorerFilterRequestBody *CostExplorerFilterRequestBody) CreateCostExplorerProcessApiRequest
	/*
		CreateCostExplorerProcess Create One Cost Explorer Query Process


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param CreateCostExplorerProcessApiParams - Parameters for the request
		@return CreateCostExplorerProcessApiRequest
	*/
	CreateCostExplorerProcessWithParams(ctx context.Context, args *CreateCostExplorerProcessApiParams) CreateCostExplorerProcessApiRequest

	// Method available only for mocking purposes
	CreateCostExplorerProcessExecute(r CreateCostExplorerProcessApiRequest) (*CostExplorerFilterResponse, *http.Response, error)

	/*
		CreateOrgInvoiceReport Create One Invoice Report

		Requests asynchronous generation of a report for the specified invoice. Returns a report identifier that can be used to poll the report status.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@param invoiceId Unique string that identifies the invoice for which to generate the report.
		@param invoiceReportRequest Create Invoice Report request body.
		@return CreateOrgInvoiceReportApiRequest
	*/
	CreateOrgInvoiceReport(ctx context.Context, orgId string, invoiceId string, invoiceReportRequest *InvoiceReportRequest) CreateOrgInvoiceReportApiRequest
	/*
		CreateOrgInvoiceReport Create One Invoice Report


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param CreateOrgInvoiceReportApiParams - Parameters for the request
		@return CreateOrgInvoiceReportApiRequest
	*/
	CreateOrgInvoiceReportWithParams(ctx context.Context, args *CreateOrgInvoiceReportApiParams) CreateOrgInvoiceReportApiRequest

	// Method available only for mocking purposes
	CreateOrgInvoiceReportExecute(r CreateOrgInvoiceReportApiRequest) (*InvoiceReportResponse, *http.Response, error)

	/*
			GenerateInvoiceReport Generate and Download Invoice Report

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Generates and downloads a report for the specified invoice.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
			@param invoiceId Unique string that identifies the invoice for which to generate the report.
			@param reportGenerationRequest Generate and Download Invoice Report request body.
			@return GenerateInvoiceReportApiRequest
	*/
	GenerateInvoiceReport(ctx context.Context, orgId string, invoiceId string, reportGenerationRequest *ReportGenerationRequest) GenerateInvoiceReportApiRequest
	/*
		GenerateInvoiceReport Generate and Download Invoice Report


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GenerateInvoiceReportApiParams - Parameters for the request
		@return GenerateInvoiceReportApiRequest
	*/
	GenerateInvoiceReportWithParams(ctx context.Context, args *GenerateInvoiceReportApiParams) GenerateInvoiceReportApiRequest

	// Method available only for mocking purposes
	GenerateInvoiceReportExecute(r GenerateInvoiceReportApiRequest) (string, *http.Response, error)

	/*
		GetCostExplorerUsage Return Usage Details for One Cost Explorer Query

		Returns the usage details for a Cost Explorer query, if the query is finished and the data is ready to be viewed. If the data is not ready, a 'processing' response will indicate that another request should be sent later to view the data.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@param token Unique 64 digit string that identifies the Cost Explorer query.
		@return GetCostExplorerUsageApiRequest
	*/
	GetCostExplorerUsage(ctx context.Context, orgId string, token string) GetCostExplorerUsageApiRequest
	/*
		GetCostExplorerUsage Return Usage Details for One Cost Explorer Query


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetCostExplorerUsageApiParams - Parameters for the request
		@return GetCostExplorerUsageApiRequest
	*/
	GetCostExplorerUsageWithParams(ctx context.Context, args *GetCostExplorerUsageApiParams) GetCostExplorerUsageApiRequest

	// Method available only for mocking purposes
	GetCostExplorerUsageExecute(r GetCostExplorerUsageApiRequest) (any, *http.Response, error)

	/*
			GetInvoice Return One Invoice for One Organization

			Returns one invoice that MongoDB issued to the specified organization. A unique 24-hexadecimal digit string identifies the invoice. You can choose to receive this invoice in JSON or CSV format. If you have a cross-organization setup, you can query for a linked invoice if you have the Organization Billing Admin or Organization Owner role.
		To compute the total owed amount of the invoice - sum up total owed amount of each payment included into the invoice. To compute payment's owed amount - use formula `totalBilledCents` * `unitPrice` + `salesTax` - `startingBalanceCents`.
		In CSV format, each tag key on the invoice adds a `Tags/<key>` column after the fixed columns. Tag columns can differ between invoices, so read them by header name, not by position.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
			@param invoiceId Unique 24-hexadecimal digit string that identifies the invoice submitted to the specified organization. Charges typically post the next day.
			@return GetInvoiceApiRequest
	*/
	GetInvoice(ctx context.Context, orgId string, invoiceId string) GetInvoiceApiRequest
	/*
		GetInvoice Return One Invoice for One Organization


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetInvoiceApiParams - Parameters for the request
		@return GetInvoiceApiRequest
	*/
	GetInvoiceWithParams(ctx context.Context, args *GetInvoiceApiParams) GetInvoiceApiRequest

	// Method available only for mocking purposes
	GetInvoiceExecute(r GetInvoiceApiRequest) (*BillingInvoice, *http.Response, error)

	/*
			GetInvoiceCsv Return One Invoice as CSV for One Organization

			Returns one invoice that MongoDB issued to the specified organization in CSV format. A unique 24-hexadecimal digit string identifies the invoice. If you have a cross-organization setup, you can query for a linked invoice if you have the Organization Billing Admin or Organization Owner Role.
		 To compute the total owed amount of the invoice - sum up total owed amount of each payment included into the invoice. To compute payment's owed amount - use formula `totalBilledCents` * `unitPrice` + `salesTax` - `startingBalanceCents`.
		Each tag key on the invoice adds a `Tags/<key>` column after the fixed columns. Tag columns can differ between invoices, so read them by header name, not by position.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
			@param invoiceId Unique 24-hexadecimal digit string that identifies the invoice submitted to the specified organization. Charges typically post the next day.
			@return GetInvoiceCsvApiRequest
	*/
	GetInvoiceCsv(ctx context.Context, orgId string, invoiceId string) GetInvoiceCsvApiRequest
	/*
		GetInvoiceCsv Return One Invoice as CSV for One Organization


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetInvoiceCsvApiParams - Parameters for the request
		@return GetInvoiceCsvApiRequest
	*/
	GetInvoiceCsvWithParams(ctx context.Context, args *GetInvoiceCsvApiParams) GetInvoiceCsvApiRequest

	// Method available only for mocking purposes
	GetInvoiceCsvExecute(r GetInvoiceCsvApiRequest) (string, *http.Response, error)

	/*
			GetOrgAssociatedInvoices Return Associated Invoices

			This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

		 Returns a list of invoice IDs for the specified organization and month/year. Optionally includes invoices from linked organizations. Deprecated versions: v2-{2025-03-12}

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
			@return GetOrgAssociatedInvoicesApiRequest

			Deprecated: this method has been deprecated. Please check the latest resource version for InvoicesAPI
	*/
	GetOrgAssociatedInvoices(ctx context.Context, orgId string) GetOrgAssociatedInvoicesApiRequest
	/*
		GetOrgAssociatedInvoices Return Associated Invoices


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetOrgAssociatedInvoicesApiParams - Parameters for the request
		@return GetOrgAssociatedInvoicesApiRequest

		Deprecated: this method has been deprecated. Please check the latest resource version for InvoicesAPI
	*/
	GetOrgAssociatedInvoicesWithParams(ctx context.Context, args *GetOrgAssociatedInvoicesApiParams) GetOrgAssociatedInvoicesApiRequest

	// Method available only for mocking purposes
	GetOrgAssociatedInvoicesExecute(r GetOrgAssociatedInvoicesApiRequest) (*OrgAssociatedInvoiceResponse, *http.Response, error)

	/*
		GetOrgInvoiceReport Return One Invoice Report

		Returns the status and details of a previously requested invoice report.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@param invoiceId Unique string that identifies the invoice the report was generated for.
		@param reportId Unique string that identifies the report to retrieve.
		@return GetOrgInvoiceReportApiRequest
	*/
	GetOrgInvoiceReport(ctx context.Context, orgId string, invoiceId string, reportId string) GetOrgInvoiceReportApiRequest
	/*
		GetOrgInvoiceReport Return One Invoice Report


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetOrgInvoiceReportApiParams - Parameters for the request
		@return GetOrgInvoiceReportApiRequest
	*/
	GetOrgInvoiceReportWithParams(ctx context.Context, args *GetOrgInvoiceReportApiParams) GetOrgInvoiceReportApiRequest

	// Method available only for mocking purposes
	GetOrgInvoiceReportExecute(r GetOrgInvoiceReportApiRequest) (*InvoiceReportResponse, *http.Response, error)

	/*
		GetSku Return One Stock Keeping Unit

		Returns details about a single SKU (Stock Keeping Unit) by its identifier. SKUs represent different products and services offered by MongoDB.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param skuId Unique identifier of the SKU to retrieve.
		@return GetSkuApiRequest
	*/
	GetSku(ctx context.Context, skuId string) GetSkuApiRequest
	/*
		GetSku Return One Stock Keeping Unit


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param GetSkuApiParams - Parameters for the request
		@return GetSkuApiRequest
	*/
	GetSkuWithParams(ctx context.Context, args *GetSkuApiParams) GetSkuApiRequest

	// Method available only for mocking purposes
	GetSkuExecute(r GetSkuApiRequest) (*SkuResponse, *http.Response, error)

	/*
		ListInvoicePending Return All Pending Invoices for One Organization

		Returns all invoices accruing charges for the current billing cycle for the specified organization. If you have a cross-organization setup, you can view linked invoices if you have the Organization Billing Admin or Organization Owner Role.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@return ListInvoicePendingApiRequest
	*/
	ListInvoicePending(ctx context.Context, orgId string) ListInvoicePendingApiRequest
	/*
		ListInvoicePending Return All Pending Invoices for One Organization


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListInvoicePendingApiParams - Parameters for the request
		@return ListInvoicePendingApiRequest
	*/
	ListInvoicePendingWithParams(ctx context.Context, args *ListInvoicePendingApiParams) ListInvoicePendingApiRequest

	// Method available only for mocking purposes
	ListInvoicePendingExecute(r ListInvoicePendingApiRequest) (*PaginatedApiInvoice, *http.Response, error)

	/*
			ListInvoices Return All Invoices for One Organization

			Returns all invoices that MongoDB issued to the specified organization. This list includes all invoices regardless of invoice status. If you have a cross-organization setup, you can view linked invoices if you have the Organization Billing Admin or Organization Owner role.
		To compute the total owed amount of the invoices - sum up total owed of each invoice. It could be computed as a sum of owed amount of each payment included into the invoice. To compute payment's owed amount - use formula `totalBilledCents` * `unitPrice` + `salesTax` - `startingBalanceCents`.

			@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
			@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
			@return ListInvoicesApiRequest
	*/
	ListInvoices(ctx context.Context, orgId string) ListInvoicesApiRequest
	/*
		ListInvoices Return All Invoices for One Organization


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListInvoicesApiParams - Parameters for the request
		@return ListInvoicesApiRequest
	*/
	ListInvoicesWithParams(ctx context.Context, args *ListInvoicesApiParams) ListInvoicesApiRequest

	// Method available only for mocking purposes
	ListInvoicesExecute(r ListInvoicesApiRequest) (*PaginatedApiInvoiceMetadata, *http.Response, error)

	/*
		ListOrgInvoiceReports Return All Invoice Reports for One Invoice

		Returns all unexpired reports for the specified invoice, newest first. Listed reports never include a download URL; retrieve a single report to obtain one.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@param invoiceId Unique string that identifies the invoice to list reports for.
		@return ListOrgInvoiceReportsApiRequest
	*/
	ListOrgInvoiceReports(ctx context.Context, orgId string, invoiceId string) ListOrgInvoiceReportsApiRequest
	/*
		ListOrgInvoiceReports Return All Invoice Reports for One Invoice


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListOrgInvoiceReportsApiParams - Parameters for the request
		@return ListOrgInvoiceReportsApiRequest
	*/
	ListOrgInvoiceReportsWithParams(ctx context.Context, args *ListOrgInvoiceReportsApiParams) ListOrgInvoiceReportsApiRequest

	// Method available only for mocking purposes
	ListOrgInvoiceReportsExecute(r ListOrgInvoiceReportsApiRequest) (*PaginatedInvoiceReport, *http.Response, error)

	/*
		ListSkuServices Return All Stock Keeping Unit Services

		Returns all launched SKU services. SKU services are the customer-facing categories that SKUs are grouped under on MongoDB invoices.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@return ListSkuServicesApiRequest
	*/
	ListSkuServices(ctx context.Context) ListSkuServicesApiRequest
	/*
		ListSkuServices Return All Stock Keeping Unit Services


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListSkuServicesApiParams - Parameters for the request
		@return ListSkuServicesApiRequest
	*/
	ListSkuServicesWithParams(ctx context.Context, args *ListSkuServicesApiParams) ListSkuServicesApiRequest

	// Method available only for mocking purposes
	ListSkuServicesExecute(r ListSkuServicesApiRequest) (*PaginatedApiSkuService, *http.Response, error)

	/*
		ListSkus Return All Stock Keeping Units

		Returns all available SKUs (Stock Keeping Units) that can appear on MongoDB invoices. SKUs represent different products and services offered by MongoDB.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@return ListSkusApiRequest
	*/
	ListSkus(ctx context.Context) ListSkusApiRequest
	/*
		ListSkus Return All Stock Keeping Units


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param ListSkusApiParams - Parameters for the request
		@return ListSkusApiRequest
	*/
	ListSkusWithParams(ctx context.Context, args *ListSkusApiParams) ListSkusApiRequest

	// Method available only for mocking purposes
	ListSkusExecute(r ListSkusApiRequest) (*PaginatedApiSKU, *http.Response, error)

	/*
		SearchInvoiceLineItems Return All Line Items for One Invoice by Invoice ID

		Query the `lineItems` of the specified invoice and return the result JSON. A unique 24-hexadecimal digit string identifies the invoice.

		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
		@param invoiceId Unique 24-hexadecimal digit string that identifies the invoice submitted to the specified organization. Charges typically post the next day.
		@param apiPublicUsageDetailsQueryRequest Filter parameters for the `lineItems` query. Send a request with an empty JSON body to retrieve all line items for a given `invoiceID` without applying any filters.
		@return SearchInvoiceLineItemsApiRequest
	*/
	SearchInvoiceLineItems(ctx context.Context, orgId string, invoiceId string, apiPublicUsageDetailsQueryRequest *ApiPublicUsageDetailsQueryRequest) SearchInvoiceLineItemsApiRequest
	/*
		SearchInvoiceLineItems Return All Line Items for One Invoice by Invoice ID


		@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
		@param SearchInvoiceLineItemsApiParams - Parameters for the request
		@return SearchInvoiceLineItemsApiRequest
	*/
	SearchInvoiceLineItemsWithParams(ctx context.Context, args *SearchInvoiceLineItemsApiParams) SearchInvoiceLineItemsApiRequest

	// Method available only for mocking purposes
	SearchInvoiceLineItemsExecute(r SearchInvoiceLineItemsApiRequest) (*PaginatedPublicApiUsageDetailsLineItem, *http.Response, error)
}

// InvoicesAPIService InvoicesAPI service
type InvoicesAPIService service

type CreateCostExplorerProcessApiRequest struct {
	ctx                           context.Context
	ApiService                    InvoicesAPI
	orgId                         string
	costExplorerFilterRequestBody *CostExplorerFilterRequestBody
}

type CreateCostExplorerProcessApiParams struct {
	OrgId                         string
	CostExplorerFilterRequestBody *CostExplorerFilterRequestBody
}

func (a *InvoicesAPIService) CreateCostExplorerProcessWithParams(ctx context.Context, args *CreateCostExplorerProcessApiParams) CreateCostExplorerProcessApiRequest {
	return CreateCostExplorerProcessApiRequest{
		ApiService:                    a,
		ctx:                           ctx,
		orgId:                         args.OrgId,
		costExplorerFilterRequestBody: args.CostExplorerFilterRequestBody,
	}
}

func (r CreateCostExplorerProcessApiRequest) Execute() (*CostExplorerFilterResponse, *http.Response, error) {
	return r.ApiService.CreateCostExplorerProcessExecute(r)
}

/*
CreateCostExplorerProcess Create One Cost Explorer Query Process

Creates a query process within the Cost Explorer for the given parameters. A token is returned that can be used to poll the status of the query and eventually retrieve the results.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@return CreateCostExplorerProcessApiRequest
*/
func (a *InvoicesAPIService) CreateCostExplorerProcess(ctx context.Context, orgId string, costExplorerFilterRequestBody *CostExplorerFilterRequestBody) CreateCostExplorerProcessApiRequest {
	return CreateCostExplorerProcessApiRequest{
		ApiService:                    a,
		ctx:                           ctx,
		orgId:                         orgId,
		costExplorerFilterRequestBody: costExplorerFilterRequestBody,
	}
}

// CreateCostExplorerProcessExecute executes the request
//
//	@return CostExplorerFilterResponse
func (a *InvoicesAPIService) CreateCostExplorerProcessExecute(r CreateCostExplorerProcessApiRequest) (*CostExplorerFilterResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *CostExplorerFilterResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.CreateCostExplorerProcess")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/billing/costExplorer/usage"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.costExplorerFilterRequestBody == nil {
		return localVarReturnValue, nil, reportError("costExplorerFilterRequestBody is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/vnd.atlas.2023-01-01+json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2023-01-01+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.costExplorerFilterRequestBody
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

type CreateOrgInvoiceReportApiRequest struct {
	ctx                  context.Context
	ApiService           InvoicesAPI
	orgId                string
	invoiceId            string
	invoiceReportRequest *InvoiceReportRequest
}

type CreateOrgInvoiceReportApiParams struct {
	OrgId                string
	InvoiceId            string
	InvoiceReportRequest *InvoiceReportRequest
}

func (a *InvoicesAPIService) CreateOrgInvoiceReportWithParams(ctx context.Context, args *CreateOrgInvoiceReportApiParams) CreateOrgInvoiceReportApiRequest {
	return CreateOrgInvoiceReportApiRequest{
		ApiService:           a,
		ctx:                  ctx,
		orgId:                args.OrgId,
		invoiceId:            args.InvoiceId,
		invoiceReportRequest: args.InvoiceReportRequest,
	}
}

func (r CreateOrgInvoiceReportApiRequest) Execute() (*InvoiceReportResponse, *http.Response, error) {
	return r.ApiService.CreateOrgInvoiceReportExecute(r)
}

/*
CreateOrgInvoiceReport Create One Invoice Report

Requests asynchronous generation of a report for the specified invoice. Returns a report identifier that can be used to poll the report status.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique string that identifies the invoice for which to generate the report.
	@return CreateOrgInvoiceReportApiRequest
*/
func (a *InvoicesAPIService) CreateOrgInvoiceReport(ctx context.Context, orgId string, invoiceId string, invoiceReportRequest *InvoiceReportRequest) CreateOrgInvoiceReportApiRequest {
	return CreateOrgInvoiceReportApiRequest{
		ApiService:           a,
		ctx:                  ctx,
		orgId:                orgId,
		invoiceId:            invoiceId,
		invoiceReportRequest: invoiceReportRequest,
	}
}

// CreateOrgInvoiceReportExecute executes the request
//
//	@return InvoiceReportResponse
func (a *InvoicesAPIService) CreateOrgInvoiceReportExecute(r CreateOrgInvoiceReportApiRequest) (*InvoiceReportResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *InvoiceReportResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.CreateOrgInvoiceReport")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}/reports"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.invoiceReportRequest == nil {
		return localVarReturnValue, nil, reportError("invoiceReportRequest is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/vnd.atlas.2025-03-12+json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2025-03-12+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.invoiceReportRequest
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

type GenerateInvoiceReportApiRequest struct {
	ctx                     context.Context
	ApiService              InvoicesAPI
	orgId                   string
	invoiceId               string
	reportGenerationRequest *ReportGenerationRequest
}

type GenerateInvoiceReportApiParams struct {
	OrgId                   string
	InvoiceId               string
	ReportGenerationRequest *ReportGenerationRequest
}

func (a *InvoicesAPIService) GenerateInvoiceReportWithParams(ctx context.Context, args *GenerateInvoiceReportApiParams) GenerateInvoiceReportApiRequest {
	return GenerateInvoiceReportApiRequest{
		ApiService:              a,
		ctx:                     ctx,
		orgId:                   args.OrgId,
		invoiceId:               args.InvoiceId,
		reportGenerationRequest: args.ReportGenerationRequest,
	}
}

func (r GenerateInvoiceReportApiRequest) Execute() (string, *http.Response, error) {
	return r.ApiService.GenerateInvoiceReportExecute(r)
}

/*
GenerateInvoiceReport Generate and Download Invoice Report

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Generates and downloads a report for the specified invoice.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique string that identifies the invoice for which to generate the report.
	@return GenerateInvoiceReportApiRequest
*/
func (a *InvoicesAPIService) GenerateInvoiceReport(ctx context.Context, orgId string, invoiceId string, reportGenerationRequest *ReportGenerationRequest) GenerateInvoiceReportApiRequest {
	return GenerateInvoiceReportApiRequest{
		ApiService:              a,
		ctx:                     ctx,
		orgId:                   orgId,
		invoiceId:               invoiceId,
		reportGenerationRequest: reportGenerationRequest,
	}
}

// GenerateInvoiceReportExecute executes the request
//
//	@return string
func (a *InvoicesAPIService) GenerateInvoiceReportExecute(r GenerateInvoiceReportApiRequest) (string, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodPost
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue string
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GenerateInvoiceReport")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}:generateAndDownloadReport"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.reportGenerationRequest == nil {
		return localVarReturnValue, nil, reportError("reportGenerationRequest is required and must be specified")
	}

	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/vnd.atlas.preview+json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.preview+gzip"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.reportGenerationRequest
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

type GetCostExplorerUsageApiRequest struct {
	ctx        context.Context
	ApiService InvoicesAPI
	orgId      string
	token      string
}

type GetCostExplorerUsageApiParams struct {
	OrgId string
	Token string
}

func (a *InvoicesAPIService) GetCostExplorerUsageWithParams(ctx context.Context, args *GetCostExplorerUsageApiParams) GetCostExplorerUsageApiRequest {
	return GetCostExplorerUsageApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      args.OrgId,
		token:      args.Token,
	}
}

func (r GetCostExplorerUsageApiRequest) Execute() (any, *http.Response, error) {
	return r.ApiService.GetCostExplorerUsageExecute(r)
}

/*
GetCostExplorerUsage Return Usage Details for One Cost Explorer Query

Returns the usage details for a Cost Explorer query, if the query is finished and the data is ready to be viewed. If the data is not ready, a 'processing' response will indicate that another request should be sent later to view the data.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param token Unique 64 digit string that identifies the Cost Explorer query.
	@return GetCostExplorerUsageApiRequest
*/
func (a *InvoicesAPIService) GetCostExplorerUsage(ctx context.Context, orgId string, token string) GetCostExplorerUsageApiRequest {
	return GetCostExplorerUsageApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
		token:      token,
	}
}

// GetCostExplorerUsageExecute executes the request
//
//	@return any
func (a *InvoicesAPIService) GetCostExplorerUsageExecute(r GetCostExplorerUsageApiRequest) (any, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue any
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GetCostExplorerUsage")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/billing/costExplorer/usage/{token}"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.token == "" {
		return localVarReturnValue, nil, reportError("token is empty and must be specified")
	}
	if r.token == "." || r.token == ".." {
		return localVarReturnValue, nil, reportError("token must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"token"+"}", url.PathEscape(r.token), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2023-01-01+json"}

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

type GetInvoiceApiRequest struct {
	ctx        context.Context
	ApiService InvoicesAPI
	orgId      string
	invoiceId  string
}

type GetInvoiceApiParams struct {
	OrgId     string
	InvoiceId string
}

func (a *InvoicesAPIService) GetInvoiceWithParams(ctx context.Context, args *GetInvoiceApiParams) GetInvoiceApiRequest {
	return GetInvoiceApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      args.OrgId,
		invoiceId:  args.InvoiceId,
	}
}

func (r GetInvoiceApiRequest) Execute() (*BillingInvoice, *http.Response, error) {
	return r.ApiService.GetInvoiceExecute(r)
}

/*
GetInvoice Return One Invoice for One Organization

Returns one invoice that MongoDB issued to the specified organization. A unique 24-hexadecimal digit string identifies the invoice. You can choose to receive this invoice in JSON or CSV format. If you have a cross-organization setup, you can query for a linked invoice if you have the Organization Billing Admin or Organization Owner role.
To compute the total owed amount of the invoice - sum up total owed amount of each payment included into the invoice. To compute payment's owed amount - use formula `totalBilledCents` * `unitPrice` + `salesTax` - `startingBalanceCents`.
In CSV format, each tag key on the invoice adds a `Tags/<key>` column after the fixed columns. Tag columns can differ between invoices, so read them by header name, not by position.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique 24-hexadecimal digit string that identifies the invoice submitted to the specified organization. Charges typically post the next day.
	@return GetInvoiceApiRequest
*/
func (a *InvoicesAPIService) GetInvoice(ctx context.Context, orgId string, invoiceId string) GetInvoiceApiRequest {
	return GetInvoiceApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
		invoiceId:  invoiceId,
	}
}

// GetInvoiceExecute executes the request
//
//	@return BillingInvoice
func (a *InvoicesAPIService) GetInvoiceExecute(r GetInvoiceApiRequest) (*BillingInvoice, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *BillingInvoice
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GetInvoice")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2023-01-01+json"}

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

type GetInvoiceCsvApiRequest struct {
	ctx        context.Context
	ApiService InvoicesAPI
	orgId      string
	invoiceId  string
}

type GetInvoiceCsvApiParams struct {
	OrgId     string
	InvoiceId string
}

func (a *InvoicesAPIService) GetInvoiceCsvWithParams(ctx context.Context, args *GetInvoiceCsvApiParams) GetInvoiceCsvApiRequest {
	return GetInvoiceCsvApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      args.OrgId,
		invoiceId:  args.InvoiceId,
	}
}

func (r GetInvoiceCsvApiRequest) Execute() (string, *http.Response, error) {
	return r.ApiService.GetInvoiceCsvExecute(r)
}

/*
GetInvoiceCsv Return One Invoice as CSV for One Organization

Returns one invoice that MongoDB issued to the specified organization in CSV format. A unique 24-hexadecimal digit string identifies the invoice. If you have a cross-organization setup, you can query for a linked invoice if you have the Organization Billing Admin or Organization Owner Role.

	To compute the total owed amount of the invoice - sum up total owed amount of each payment included into the invoice. To compute payment's owed amount - use formula `totalBilledCents` * `unitPrice` + `salesTax` - `startingBalanceCents`.

Each tag key on the invoice adds a `Tags/<key>` column after the fixed columns. Tag columns can differ between invoices, so read them by header name, not by position.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique 24-hexadecimal digit string that identifies the invoice submitted to the specified organization. Charges typically post the next day.
	@return GetInvoiceCsvApiRequest
*/
func (a *InvoicesAPIService) GetInvoiceCsv(ctx context.Context, orgId string, invoiceId string) GetInvoiceCsvApiRequest {
	return GetInvoiceCsvApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
		invoiceId:  invoiceId,
	}
}

// GetInvoiceCsvExecute executes the request
//
//	@return string
func (a *InvoicesAPIService) GetInvoiceCsvExecute(r GetInvoiceCsvApiRequest) (string, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue string
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GetInvoiceCsv")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}/csv"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2023-01-01+csv"}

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

type GetOrgAssociatedInvoicesApiRequest struct {
	ctx               context.Context
	ApiService        InvoicesAPI
	orgId             string
	month             *int64
	year              *int64
	includeLinkedOrgs *bool
}

type GetOrgAssociatedInvoicesApiParams struct {
	OrgId             string
	Month             *int64
	Year              *int64
	IncludeLinkedOrgs *bool
}

func (a *InvoicesAPIService) GetOrgAssociatedInvoicesWithParams(ctx context.Context, args *GetOrgAssociatedInvoicesApiParams) GetOrgAssociatedInvoicesApiRequest {
	return GetOrgAssociatedInvoicesApiRequest{
		ApiService:        a,
		ctx:               ctx,
		orgId:             args.OrgId,
		month:             args.Month,
		year:              args.Year,
		includeLinkedOrgs: args.IncludeLinkedOrgs,
	}
}

// The month for which to retrieve invoices (1-12). Defaults to current month.
func (r GetOrgAssociatedInvoicesApiRequest) Month(month int64) GetOrgAssociatedInvoicesApiRequest {
	r.month = &month
	return r
}

// The year for which to retrieve invoices. Defaults to current year.
func (r GetOrgAssociatedInvoicesApiRequest) Year(year int64) GetOrgAssociatedInvoicesApiRequest {
	r.year = &year
	return r
}

// Whether to include invoices from linked organizations. Defaults to false.
func (r GetOrgAssociatedInvoicesApiRequest) IncludeLinkedOrgs(includeLinkedOrgs bool) GetOrgAssociatedInvoicesApiRequest {
	r.includeLinkedOrgs = &includeLinkedOrgs
	return r
}

func (r GetOrgAssociatedInvoicesApiRequest) Execute() (*OrgAssociatedInvoiceResponse, *http.Response, error) {
	return r.ApiService.GetOrgAssociatedInvoicesExecute(r)
}

/*
GetOrgAssociatedInvoices Return Associated Invoices

This API is in preview. Breaking changes might be introduced before it is released. Don't use preview APIs in production.

	Returns a list of invoice IDs for the specified organization and month/year. Optionally includes invoices from linked organizations. Deprecated versions: v2-{2025-03-12}

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@return GetOrgAssociatedInvoicesApiRequest

Deprecated
*/
func (a *InvoicesAPIService) GetOrgAssociatedInvoices(ctx context.Context, orgId string) GetOrgAssociatedInvoicesApiRequest {
	return GetOrgAssociatedInvoicesApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
	}
}

// GetOrgAssociatedInvoicesExecute executes the request
//
//	@return OrgAssociatedInvoiceResponse
//
// Deprecated
func (a *InvoicesAPIService) GetOrgAssociatedInvoicesExecute(r GetOrgAssociatedInvoicesApiRequest) (*OrgAssociatedInvoiceResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *OrgAssociatedInvoiceResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GetOrgAssociatedInvoices")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/associatedInvoices"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}

	if r.month != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "month", r.month, "")
	}
	if r.year != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "year", r.year, "")
	}
	if r.includeLinkedOrgs != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "includeLinkedOrgs", r.includeLinkedOrgs, "")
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

type GetOrgInvoiceReportApiRequest struct {
	ctx        context.Context
	ApiService InvoicesAPI
	orgId      string
	invoiceId  string
	reportId   string
}

type GetOrgInvoiceReportApiParams struct {
	OrgId     string
	InvoiceId string
	ReportId  string
}

func (a *InvoicesAPIService) GetOrgInvoiceReportWithParams(ctx context.Context, args *GetOrgInvoiceReportApiParams) GetOrgInvoiceReportApiRequest {
	return GetOrgInvoiceReportApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      args.OrgId,
		invoiceId:  args.InvoiceId,
		reportId:   args.ReportId,
	}
}

func (r GetOrgInvoiceReportApiRequest) Execute() (*InvoiceReportResponse, *http.Response, error) {
	return r.ApiService.GetOrgInvoiceReportExecute(r)
}

/*
GetOrgInvoiceReport Return One Invoice Report

Returns the status and details of a previously requested invoice report.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique string that identifies the invoice the report was generated for.
	@param reportId Unique string that identifies the report to retrieve.
	@return GetOrgInvoiceReportApiRequest
*/
func (a *InvoicesAPIService) GetOrgInvoiceReport(ctx context.Context, orgId string, invoiceId string, reportId string) GetOrgInvoiceReportApiRequest {
	return GetOrgInvoiceReportApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
		invoiceId:  invoiceId,
		reportId:   reportId,
	}
}

// GetOrgInvoiceReportExecute executes the request
//
//	@return InvoiceReportResponse
func (a *InvoicesAPIService) GetOrgInvoiceReportExecute(r GetOrgInvoiceReportApiRequest) (*InvoiceReportResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *InvoiceReportResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GetOrgInvoiceReport")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}/reports/{reportId}"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)
	if r.reportId == "" {
		return localVarReturnValue, nil, reportError("reportId is empty and must be specified")
	}
	if r.reportId == "." || r.reportId == ".." {
		return localVarReturnValue, nil, reportError("reportId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"reportId"+"}", url.PathEscape(r.reportId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2025-03-12+json"}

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

type GetSkuApiRequest struct {
	ctx        context.Context
	ApiService InvoicesAPI
	skuId      string
}

type GetSkuApiParams struct {
	SkuId string
}

func (a *InvoicesAPIService) GetSkuWithParams(ctx context.Context, args *GetSkuApiParams) GetSkuApiRequest {
	return GetSkuApiRequest{
		ApiService: a,
		ctx:        ctx,
		skuId:      args.SkuId,
	}
}

func (r GetSkuApiRequest) Execute() (*SkuResponse, *http.Response, error) {
	return r.ApiService.GetSkuExecute(r)
}

/*
GetSku Return One Stock Keeping Unit

Returns details about a single SKU (Stock Keeping Unit) by its identifier. SKUs represent different products and services offered by MongoDB.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param skuId Unique identifier of the SKU to retrieve.
	@return GetSkuApiRequest
*/
func (a *InvoicesAPIService) GetSku(ctx context.Context, skuId string) GetSkuApiRequest {
	return GetSkuApiRequest{
		ApiService: a,
		ctx:        ctx,
		skuId:      skuId,
	}
}

// GetSkuExecute executes the request
//
//	@return SkuResponse
func (a *InvoicesAPIService) GetSkuExecute(r GetSkuApiRequest) (*SkuResponse, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *SkuResponse
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.GetSku")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/skus/{skuId}"
	if r.skuId == "" {
		return localVarReturnValue, nil, reportError("skuId is empty and must be specified")
	}
	if r.skuId == "." || r.skuId == ".." {
		return localVarReturnValue, nil, reportError("skuId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"skuId"+"}", url.PathEscape(r.skuId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2025-03-12+json"}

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

type ListInvoicePendingApiRequest struct {
	ctx        context.Context
	ApiService InvoicesAPI
	orgId      string
}

type ListInvoicePendingApiParams struct {
	OrgId string
}

func (a *InvoicesAPIService) ListInvoicePendingWithParams(ctx context.Context, args *ListInvoicePendingApiParams) ListInvoicePendingApiRequest {
	return ListInvoicePendingApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      args.OrgId,
	}
}

func (r ListInvoicePendingApiRequest) Execute() (*PaginatedApiInvoice, *http.Response, error) {
	return r.ApiService.ListInvoicePendingExecute(r)
}

/*
ListInvoicePending Return All Pending Invoices for One Organization

Returns all invoices accruing charges for the current billing cycle for the specified organization. If you have a cross-organization setup, you can view linked invoices if you have the Organization Billing Admin or Organization Owner Role.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@return ListInvoicePendingApiRequest
*/
func (a *InvoicesAPIService) ListInvoicePending(ctx context.Context, orgId string) ListInvoicePendingApiRequest {
	return ListInvoicePendingApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
	}
}

// ListInvoicePendingExecute executes the request
//
//	@return PaginatedApiInvoice
func (a *InvoicesAPIService) ListInvoicePendingExecute(r ListInvoicePendingApiRequest) (*PaginatedApiInvoice, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedApiInvoice
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.ListInvoicePending")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/pending"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2023-01-01+json"}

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

type ListInvoicesApiRequest struct {
	ctx                context.Context
	ApiService         InvoicesAPI
	orgId              string
	includeCount       *bool
	itemsPerPage       *int
	pageNum            *int
	viewLinkedInvoices *bool
	statusNames        *[]string
	fromDate           *string
	toDate             *string
	sortBy             *string
	orderBy            *string
}

type ListInvoicesApiParams struct {
	OrgId              string
	IncludeCount       *bool
	ItemsPerPage       *int
	PageNum            *int
	ViewLinkedInvoices *bool
	StatusNames        *[]string
	FromDate           *string
	ToDate             *string
	SortBy             *string
	OrderBy            *string
}

func (a *InvoicesAPIService) ListInvoicesWithParams(ctx context.Context, args *ListInvoicesApiParams) ListInvoicesApiRequest {
	return ListInvoicesApiRequest{
		ApiService:         a,
		ctx:                ctx,
		orgId:              args.OrgId,
		includeCount:       args.IncludeCount,
		itemsPerPage:       args.ItemsPerPage,
		pageNum:            args.PageNum,
		viewLinkedInvoices: args.ViewLinkedInvoices,
		statusNames:        args.StatusNames,
		fromDate:           args.FromDate,
		toDate:             args.ToDate,
		sortBy:             args.SortBy,
		orderBy:            args.OrderBy,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListInvoicesApiRequest) IncludeCount(includeCount bool) ListInvoicesApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListInvoicesApiRequest) ItemsPerPage(itemsPerPage int) ListInvoicesApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListInvoicesApiRequest) PageNum(pageNum int) ListInvoicesApiRequest {
	r.pageNum = &pageNum
	return r
}

// Flag that indicates whether to return linked invoices in the `linkedInvoices` field.
func (r ListInvoicesApiRequest) ViewLinkedInvoices(viewLinkedInvoices bool) ListInvoicesApiRequest {
	r.viewLinkedInvoices = &viewLinkedInvoices
	return r
}

// Statuses of the invoice to be retrieved. Omit to return invoices of all statuses. Possible values are `PENDING`, `CLOSED`, `FORGIVEN`, `FAILED`, `PAID`, `FREE`, `PREPAID`, and `INVOICED`.
func (r ListInvoicesApiRequest) StatusNames(statusNames []string) ListInvoicesApiRequest {
	r.statusNames = &statusNames
	return r
}

// Retrieve the invoices the `startDates` of which are greater than or equal to the `fromDate`. If omit, the invoices return will go back to earliest `startDate`.
func (r ListInvoicesApiRequest) FromDate(fromDate string) ListInvoicesApiRequest {
	r.fromDate = &fromDate
	return r
}

// Retrieve the invoices the `endDates` of which are smaller than or equal to the `toDate`. If omit, the invoices return will go further to latest `endDate`.
func (r ListInvoicesApiRequest) ToDate(toDate string) ListInvoicesApiRequest {
	r.toDate = &toDate
	return r
}

// Field used to sort the returned invoices by. Use in combination with `orderBy` parameter to control the order of the result. Possible values are `START_DATE` and `END_DATE`.
func (r ListInvoicesApiRequest) SortBy(sortBy string) ListInvoicesApiRequest {
	r.sortBy = &sortBy
	return r
}

// Field used to order the returned invoices by. Use in combination of `sortBy` parameter to control the order of the result. Possible values are `desc` and `asc`.
func (r ListInvoicesApiRequest) OrderBy(orderBy string) ListInvoicesApiRequest {
	r.orderBy = &orderBy
	return r
}

func (r ListInvoicesApiRequest) Execute() (*PaginatedApiInvoiceMetadata, *http.Response, error) {
	return r.ApiService.ListInvoicesExecute(r)
}

/*
ListInvoices Return All Invoices for One Organization

Returns all invoices that MongoDB issued to the specified organization. This list includes all invoices regardless of invoice status. If you have a cross-organization setup, you can view linked invoices if you have the Organization Billing Admin or Organization Owner role.
To compute the total owed amount of the invoices - sum up total owed of each invoice. It could be computed as a sum of owed amount of each payment included into the invoice. To compute payment's owed amount - use formula `totalBilledCents` * `unitPrice` + `salesTax` - `startingBalanceCents`.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@return ListInvoicesApiRequest
*/
func (a *InvoicesAPIService) ListInvoices(ctx context.Context, orgId string) ListInvoicesApiRequest {
	return ListInvoicesApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
	}
}

// ListInvoicesExecute executes the request
//
//	@return PaginatedApiInvoiceMetadata
func (a *InvoicesAPIService) ListInvoicesExecute(r ListInvoicesApiRequest) (*PaginatedApiInvoiceMetadata, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedApiInvoiceMetadata
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.ListInvoices")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)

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
	if r.viewLinkedInvoices != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "viewLinkedInvoices", r.viewLinkedInvoices, "")
	} else {
		var defaultValue bool = true
		r.viewLinkedInvoices = &defaultValue
		parameterAddToHeaderOrQuery(localVarQueryParams, "viewLinkedInvoices", r.viewLinkedInvoices, "")
	}
	if r.statusNames != nil {
		t := *r.statusNames
		// Workaround for unused import
		_ = reflect.Append
		parameterAddToHeaderOrQuery(localVarQueryParams, "statusNames", t, "multi")

	}
	if r.fromDate != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "fromDate", r.fromDate, "")
	}
	if r.toDate != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "toDate", r.toDate, "")
	}
	if r.sortBy != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "sortBy", r.sortBy, "")
	} else {
		var defaultValue string = "END_DATE"
		r.sortBy = &defaultValue
		parameterAddToHeaderOrQuery(localVarQueryParams, "sortBy", r.sortBy, "")
	}
	if r.orderBy != nil {
		parameterAddToHeaderOrQuery(localVarQueryParams, "orderBy", r.orderBy, "")
	} else {
		var defaultValue string = "desc"
		r.orderBy = &defaultValue
		parameterAddToHeaderOrQuery(localVarQueryParams, "orderBy", r.orderBy, "")
	}
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2023-01-01+json"}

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

type ListOrgInvoiceReportsApiRequest struct {
	ctx          context.Context
	ApiService   InvoicesAPI
	orgId        string
	invoiceId    string
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListOrgInvoiceReportsApiParams struct {
	OrgId        string
	InvoiceId    string
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *InvoicesAPIService) ListOrgInvoiceReportsWithParams(ctx context.Context, args *ListOrgInvoiceReportsApiParams) ListOrgInvoiceReportsApiRequest {
	return ListOrgInvoiceReportsApiRequest{
		ApiService:   a,
		ctx:          ctx,
		orgId:        args.OrgId,
		invoiceId:    args.InvoiceId,
		includeCount: args.IncludeCount,
		itemsPerPage: args.ItemsPerPage,
		pageNum:      args.PageNum,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListOrgInvoiceReportsApiRequest) IncludeCount(includeCount bool) ListOrgInvoiceReportsApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListOrgInvoiceReportsApiRequest) ItemsPerPage(itemsPerPage int) ListOrgInvoiceReportsApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListOrgInvoiceReportsApiRequest) PageNum(pageNum int) ListOrgInvoiceReportsApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListOrgInvoiceReportsApiRequest) Execute() (*PaginatedInvoiceReport, *http.Response, error) {
	return r.ApiService.ListOrgInvoiceReportsExecute(r)
}

/*
ListOrgInvoiceReports Return All Invoice Reports for One Invoice

Returns all unexpired reports for the specified invoice, newest first. Listed reports never include a download URL; retrieve a single report to obtain one.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique string that identifies the invoice to list reports for.
	@return ListOrgInvoiceReportsApiRequest
*/
func (a *InvoicesAPIService) ListOrgInvoiceReports(ctx context.Context, orgId string, invoiceId string) ListOrgInvoiceReportsApiRequest {
	return ListOrgInvoiceReportsApiRequest{
		ApiService: a,
		ctx:        ctx,
		orgId:      orgId,
		invoiceId:  invoiceId,
	}
}

// ListOrgInvoiceReportsExecute executes the request
//
//	@return PaginatedInvoiceReport
func (a *InvoicesAPIService) ListOrgInvoiceReportsExecute(r ListOrgInvoiceReportsApiRequest) (*PaginatedInvoiceReport, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedInvoiceReport
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.ListOrgInvoiceReports")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}/reports"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2025-03-12+json"}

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

type ListSkuServicesApiRequest struct {
	ctx          context.Context
	ApiService   InvoicesAPI
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListSkuServicesApiParams struct {
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *InvoicesAPIService) ListSkuServicesWithParams(ctx context.Context, args *ListSkuServicesApiParams) ListSkuServicesApiRequest {
	return ListSkuServicesApiRequest{
		ApiService:   a,
		ctx:          ctx,
		includeCount: args.IncludeCount,
		itemsPerPage: args.ItemsPerPage,
		pageNum:      args.PageNum,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListSkuServicesApiRequest) IncludeCount(includeCount bool) ListSkuServicesApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListSkuServicesApiRequest) ItemsPerPage(itemsPerPage int) ListSkuServicesApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListSkuServicesApiRequest) PageNum(pageNum int) ListSkuServicesApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListSkuServicesApiRequest) Execute() (*PaginatedApiSkuService, *http.Response, error) {
	return r.ApiService.ListSkuServicesExecute(r)
}

/*
ListSkuServices Return All Stock Keeping Unit Services

Returns all launched SKU services. SKU services are the customer-facing categories that SKUs are grouped under on MongoDB invoices.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ListSkuServicesApiRequest
*/
func (a *InvoicesAPIService) ListSkuServices(ctx context.Context) ListSkuServicesApiRequest {
	return ListSkuServicesApiRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// ListSkuServicesExecute executes the request
//
//	@return PaginatedApiSkuService
func (a *InvoicesAPIService) ListSkuServicesExecute(r ListSkuServicesApiRequest) (*PaginatedApiSkuService, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedApiSkuService
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.ListSkuServices")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/skuServices"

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2025-03-12+json"}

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

type ListSkusApiRequest struct {
	ctx          context.Context
	ApiService   InvoicesAPI
	includeCount *bool
	itemsPerPage *int
	pageNum      *int
}

type ListSkusApiParams struct {
	IncludeCount *bool
	ItemsPerPage *int
	PageNum      *int
}

func (a *InvoicesAPIService) ListSkusWithParams(ctx context.Context, args *ListSkusApiParams) ListSkusApiRequest {
	return ListSkusApiRequest{
		ApiService:   a,
		ctx:          ctx,
		includeCount: args.IncludeCount,
		itemsPerPage: args.ItemsPerPage,
		pageNum:      args.PageNum,
	}
}

// Flag that indicates whether MongoDB Cloud calculates the total number of items for the response. When set to `false`, MongoDB Cloud may skip an additional count operation. The response may still include `totalCount` when the count is available without additional calculation.
func (r ListSkusApiRequest) IncludeCount(includeCount bool) ListSkusApiRequest {
	r.includeCount = &includeCount
	return r
}

// Number of items that the response returns per page.
func (r ListSkusApiRequest) ItemsPerPage(itemsPerPage int) ListSkusApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r ListSkusApiRequest) PageNum(pageNum int) ListSkusApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r ListSkusApiRequest) Execute() (*PaginatedApiSKU, *http.Response, error) {
	return r.ApiService.ListSkusExecute(r)
}

/*
ListSkus Return All Stock Keeping Units

Returns all available SKUs (Stock Keeping Units) that can appear on MongoDB invoices. SKUs represent different products and services offered by MongoDB.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@return ListSkusApiRequest
*/
func (a *InvoicesAPIService) ListSkus(ctx context.Context) ListSkusApiRequest {
	return ListSkusApiRequest{
		ApiService: a,
		ctx:        ctx,
	}
}

// ListSkusExecute executes the request
//
//	@return PaginatedApiSKU
func (a *InvoicesAPIService) ListSkusExecute(r ListSkusApiRequest) (*PaginatedApiSKU, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedApiSKU
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.ListSkus")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/skus"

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
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2025-03-12+json"}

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

type SearchInvoiceLineItemsApiRequest struct {
	ctx                               context.Context
	ApiService                        InvoicesAPI
	orgId                             string
	invoiceId                         string
	apiPublicUsageDetailsQueryRequest *ApiPublicUsageDetailsQueryRequest
	itemsPerPage                      *int
	pageNum                           *int
}

type SearchInvoiceLineItemsApiParams struct {
	OrgId                             string
	InvoiceId                         string
	ApiPublicUsageDetailsQueryRequest *ApiPublicUsageDetailsQueryRequest
	ItemsPerPage                      *int
	PageNum                           *int
}

func (a *InvoicesAPIService) SearchInvoiceLineItemsWithParams(ctx context.Context, args *SearchInvoiceLineItemsApiParams) SearchInvoiceLineItemsApiRequest {
	return SearchInvoiceLineItemsApiRequest{
		ApiService:                        a,
		ctx:                               ctx,
		orgId:                             args.OrgId,
		invoiceId:                         args.InvoiceId,
		apiPublicUsageDetailsQueryRequest: args.ApiPublicUsageDetailsQueryRequest,
		itemsPerPage:                      args.ItemsPerPage,
		pageNum:                           args.PageNum,
	}
}

// Number of items that the response returns per page.
func (r SearchInvoiceLineItemsApiRequest) ItemsPerPage(itemsPerPage int) SearchInvoiceLineItemsApiRequest {
	r.itemsPerPage = &itemsPerPage
	return r
}

// Number of the page that displays the current set of the total objects that the response returns.
func (r SearchInvoiceLineItemsApiRequest) PageNum(pageNum int) SearchInvoiceLineItemsApiRequest {
	r.pageNum = &pageNum
	return r
}

func (r SearchInvoiceLineItemsApiRequest) Execute() (*PaginatedPublicApiUsageDetailsLineItem, *http.Response, error) {
	return r.ApiService.SearchInvoiceLineItemsExecute(r)
}

/*
SearchInvoiceLineItems Return All Line Items for One Invoice by Invoice ID

Query the `lineItems` of the specified invoice and return the result JSON. A unique 24-hexadecimal digit string identifies the invoice.

	@param ctx context.Context - for authentication, logging, cancellation, deadlines, tracing, etc. Passed from http.Request or context.Background().
	@param orgId Unique 24-hexadecimal digit string that identifies the organization that contains your projects. Use the [`/orgs`](#tag/Organizations/operation/listOrganizations) endpoint to retrieve all organizations to which the authenticated user has access.
	@param invoiceId Unique 24-hexadecimal digit string that identifies the invoice submitted to the specified organization. Charges typically post the next day.
	@return SearchInvoiceLineItemsApiRequest
*/
func (a *InvoicesAPIService) SearchInvoiceLineItems(ctx context.Context, orgId string, invoiceId string, apiPublicUsageDetailsQueryRequest *ApiPublicUsageDetailsQueryRequest) SearchInvoiceLineItemsApiRequest {
	return SearchInvoiceLineItemsApiRequest{
		ApiService:                        a,
		ctx:                               ctx,
		orgId:                             orgId,
		invoiceId:                         invoiceId,
		apiPublicUsageDetailsQueryRequest: apiPublicUsageDetailsQueryRequest,
	}
}

// SearchInvoiceLineItemsExecute executes the request
//
//	@return PaginatedPublicApiUsageDetailsLineItem
func (a *InvoicesAPIService) SearchInvoiceLineItemsExecute(r SearchInvoiceLineItemsApiRequest) (*PaginatedPublicApiUsageDetailsLineItem, *http.Response, error) {
	var (
		localVarHTTPMethod  = http.MethodGet
		localVarPostBody    any
		formFiles           []formFile
		localVarReturnValue *PaginatedPublicApiUsageDetailsLineItem
	)

	localBasePath, err := a.client.cfg.ServerURLWithContext(r.ctx, "InvoicesAPIService.SearchInvoiceLineItems")
	if err != nil {
		return localVarReturnValue, nil, &GenericOpenAPIError{error: err.Error()}
	}

	localVarPath := localBasePath + "/api/atlas/v2/orgs/{orgId}/invoices/{invoiceId}/lineItems:search"
	if r.orgId == "" {
		return localVarReturnValue, nil, reportError("orgId is empty and must be specified")
	}
	if r.orgId == "." || r.orgId == ".." {
		return localVarReturnValue, nil, reportError("orgId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"orgId"+"}", url.PathEscape(r.orgId), -1)
	if r.invoiceId == "" {
		return localVarReturnValue, nil, reportError("invoiceId is empty and must be specified")
	}
	if r.invoiceId == "." || r.invoiceId == ".." {
		return localVarReturnValue, nil, reportError("invoiceId must not be a dot-segment path parameter")
	}
	localVarPath = strings.Replace(localVarPath, "{"+"invoiceId"+"}", url.PathEscape(r.invoiceId), -1)

	localVarHeaderParams := make(map[string]string)
	localVarQueryParams := url.Values{}
	localVarFormParams := url.Values{}
	if r.apiPublicUsageDetailsQueryRequest == nil {
		return localVarReturnValue, nil, reportError("apiPublicUsageDetailsQueryRequest is required and must be specified")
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
	localVarHTTPContentTypes := []string{"application/vnd.atlas.2024-08-05+json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header (only first one)
	localVarHTTPHeaderAccepts := []string{"application/vnd.atlas.2024-08-05+json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.apiPublicUsageDetailsQueryRequest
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
