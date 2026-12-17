# OrgLogIntegrationUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LogTypes** | **[]string** | Array of log types exported by this integration. Possible values are &#x60;EVENTS&#x60;. | 
**Type** | **string** | Human-readable label that identifies the service to which you want to integrate with Atlas. The value must match the log integration type. This value cannot be modified after the integration is created. Possible values are &#x60;OTEL_LOG_EXPORT&#x60;. | 
**EventBackfill** | Pointer to [**EventBackfillRequest**](EventBackfillRequest.md) | Requests a one-time backfill of historical events to this integration&#39;s sink. | [optional] 
**OtelEndpoint** | Pointer to **string** | OpenTelemetry collector endpoint URL. Must be HTTPS and not exceed 2048 characters. | [optional] 
**OtelSuppliedHeaders** | Pointer to [**[]OrgLogIntegrationHeader**](OrgLogIntegrationHeader.md) | HTTP headers for authentication and configuration. Maximum 10 headers, total size limit 2KB. | [optional] 

## Methods

### NewOrgLogIntegrationUpdateRequest

`func NewOrgLogIntegrationUpdateRequest(logTypes []string, type_ string, ) *OrgLogIntegrationUpdateRequest`

NewOrgLogIntegrationUpdateRequest instantiates a new OrgLogIntegrationUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrgLogIntegrationUpdateRequestWithDefaults

`func NewOrgLogIntegrationUpdateRequestWithDefaults() *OrgLogIntegrationUpdateRequest`

NewOrgLogIntegrationUpdateRequestWithDefaults instantiates a new OrgLogIntegrationUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLogTypes

`func (o *OrgLogIntegrationUpdateRequest) GetLogTypes() []string`

GetLogTypes returns the LogTypes field if non-nil, zero value otherwise.

### GetLogTypesOk

`func (o *OrgLogIntegrationUpdateRequest) GetLogTypesOk() (*[]string, bool)`

GetLogTypesOk returns a tuple with the LogTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogTypes

`func (o *OrgLogIntegrationUpdateRequest) SetLogTypes(v []string)`

SetLogTypes sets LogTypes field to given value.

### GetType

`func (o *OrgLogIntegrationUpdateRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OrgLogIntegrationUpdateRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OrgLogIntegrationUpdateRequest) SetType(v string)`

SetType sets Type field to given value.

### GetEventBackfill

`func (o *OrgLogIntegrationUpdateRequest) GetEventBackfill() EventBackfillRequest`

GetEventBackfill returns the EventBackfill field if non-nil, zero value otherwise.

### GetEventBackfillOk

`func (o *OrgLogIntegrationUpdateRequest) GetEventBackfillOk() (*EventBackfillRequest, bool)`

GetEventBackfillOk returns a tuple with the EventBackfill field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventBackfill

`func (o *OrgLogIntegrationUpdateRequest) SetEventBackfill(v EventBackfillRequest)`

SetEventBackfill sets EventBackfill field to given value.

### HasEventBackfill

`func (o *OrgLogIntegrationUpdateRequest) HasEventBackfill() bool`

HasEventBackfill returns a boolean if a field has been set.

### SetEventBackfillNil

`func (o *OrgLogIntegrationUpdateRequest) SetEventBackfillNil()`

SetEventBackfillNil sets EventBackfill to an explicit JSON null when marshaled, overriding any value previously set with SetEventBackfill. Calling SetEventBackfill again clears the null override.

### GetOtelEndpoint

`func (o *OrgLogIntegrationUpdateRequest) GetOtelEndpoint() string`

GetOtelEndpoint returns the OtelEndpoint field if non-nil, zero value otherwise.

### GetOtelEndpointOk

`func (o *OrgLogIntegrationUpdateRequest) GetOtelEndpointOk() (*string, bool)`

GetOtelEndpointOk returns a tuple with the OtelEndpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtelEndpoint

`func (o *OrgLogIntegrationUpdateRequest) SetOtelEndpoint(v string)`

SetOtelEndpoint sets OtelEndpoint field to given value.

### HasOtelEndpoint

`func (o *OrgLogIntegrationUpdateRequest) HasOtelEndpoint() bool`

HasOtelEndpoint returns a boolean if a field has been set.

### SetOtelEndpointNil

`func (o *OrgLogIntegrationUpdateRequest) SetOtelEndpointNil()`

SetOtelEndpointNil sets OtelEndpoint to an explicit JSON null when marshaled, overriding any value previously set with SetOtelEndpoint. Calling SetOtelEndpoint again clears the null override.

### GetOtelSuppliedHeaders

`func (o *OrgLogIntegrationUpdateRequest) GetOtelSuppliedHeaders() []OrgLogIntegrationHeader`

GetOtelSuppliedHeaders returns the OtelSuppliedHeaders field if non-nil, zero value otherwise.

### GetOtelSuppliedHeadersOk

`func (o *OrgLogIntegrationUpdateRequest) GetOtelSuppliedHeadersOk() (*[]OrgLogIntegrationHeader, bool)`

GetOtelSuppliedHeadersOk returns a tuple with the OtelSuppliedHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtelSuppliedHeaders

`func (o *OrgLogIntegrationUpdateRequest) SetOtelSuppliedHeaders(v []OrgLogIntegrationHeader)`

SetOtelSuppliedHeaders sets OtelSuppliedHeaders field to given value.

### HasOtelSuppliedHeaders

`func (o *OrgLogIntegrationUpdateRequest) HasOtelSuppliedHeaders() bool`

HasOtelSuppliedHeaders returns a boolean if a field has been set.

### SetOtelSuppliedHeadersNil

`func (o *OrgLogIntegrationUpdateRequest) SetOtelSuppliedHeadersNil()`

SetOtelSuppliedHeadersNil sets OtelSuppliedHeaders to an explicit JSON null when marshaled, overriding any value previously set with SetOtelSuppliedHeaders. Calling SetOtelSuppliedHeaders again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


