# PrivateLinkEndpoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | **string** | Cloud service provider that serves the requested endpoint. Possible values are &#x60;AWS&#x60;, &#x60;AZURE&#x60;, and &#x60;GCP&#x60;. | [readonly] 
**DeleteRequested** | Pointer to **bool** | Flag that indicates whether MongoDB Cloud received a request to remove the specified private endpoint from the private endpoint service. | [optional] [readonly] 
**ErrorMessage** | Pointer to **string** | Error message returned when requesting private connection resource. The resource returns &#x60;null&#x60; if the request succeeded. | [optional] [readonly] 
**RegionName** | Pointer to **string** | Region name of the private endpoint. | [optional] [readonly] 
**ConnectionStatus** | Pointer to **string** | State of the Amazon Web Service PrivateLink connection when MongoDB Cloud received this request. Possible values are &#x60;PENDING_ACCEPTANCE&#x60;, &#x60;PENDING&#x60;, &#x60;AVAILABLE&#x60;, &#x60;REJECTED&#x60;, and &#x60;DELETING&#x60;. | [optional] [readonly] 
**InterfaceEndpointId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the interface endpoint. | [optional] [readonly] 
**EndpointGroupName** | Pointer to **string** | Human-readable label that identifies a set of endpoints. If this private endpoint belongs to a port-mapped endpoint service, this field is the private endpoint name. | [optional] [readonly] 
**Endpoints** | Pointer to [**[]GCPConsumerForwardingRule**](GCPConsumerForwardingRule.md) | List of individual private endpoints that comprise this endpoint group. If this endpoint belongs to a port-mapped endpoint service, this field will only contain a list of one private endpoint. | [optional] [readonly] 
**GcpProjectId** | Pointer to **string** | Unique string that identifies the Google Cloud project in which you created the endpoints. | [optional] [readonly] 
**PortMappingEnabled** | Pointer to **bool** | Flag that indicates whether the endpoint service for this endpoint group uses PSC port-mapping. | [optional] 
**Status** | Pointer to **string** | State of the Azure Private Link Service connection when MongoDB Cloud received this request. Possible values are &#x60;INITIATING&#x60;, &#x60;VERIFIED&#x60;, &#x60;AVAILABLE&#x60;, &#x60;FAILED&#x60;, &#x60;DELETING&#x60;, and &#x60;DELETED&#x60;. | [optional] [readonly] 
**PrivateEndpointConnectionName** | Pointer to **string** | Human-readable label that MongoDB Cloud generates that identifies the private endpoint connection. | [optional] [readonly] 
**PrivateEndpointIPAddress** | Pointer to **string** | IPv4 address of the private endpoint in your Azure VNet that someone added to this private endpoint service. | [optional] 
**PrivateEndpointResourceId** | Pointer to **string** | Unique string that identifies the Azure private endpoint&#39;s network interface that someone added to this private endpoint service. | [optional] [readonly] 

## Methods

### NewPrivateLinkEndpoint

`func NewPrivateLinkEndpoint(cloudProvider string, ) *PrivateLinkEndpoint`

NewPrivateLinkEndpoint instantiates a new PrivateLinkEndpoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrivateLinkEndpointWithDefaults

`func NewPrivateLinkEndpointWithDefaults() *PrivateLinkEndpoint`

NewPrivateLinkEndpointWithDefaults instantiates a new PrivateLinkEndpoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *PrivateLinkEndpoint) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *PrivateLinkEndpoint) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *PrivateLinkEndpoint) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### GetDeleteRequested

`func (o *PrivateLinkEndpoint) GetDeleteRequested() bool`

GetDeleteRequested returns the DeleteRequested field if non-nil, zero value otherwise.

### GetDeleteRequestedOk

`func (o *PrivateLinkEndpoint) GetDeleteRequestedOk() (*bool, bool)`

GetDeleteRequestedOk returns a tuple with the DeleteRequested field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleteRequested

`func (o *PrivateLinkEndpoint) SetDeleteRequested(v bool)`

SetDeleteRequested sets DeleteRequested field to given value.

### HasDeleteRequested

`func (o *PrivateLinkEndpoint) HasDeleteRequested() bool`

HasDeleteRequested returns a boolean if a field has been set.

### SetDeleteRequestedNil

`func (o *PrivateLinkEndpoint) SetDeleteRequestedNil()`

SetDeleteRequestedNil sets DeleteRequested to an explicit JSON null when marshaled, overriding any value previously set with SetDeleteRequested. Calling SetDeleteRequested again clears the null override.

### GetErrorMessage

`func (o *PrivateLinkEndpoint) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *PrivateLinkEndpoint) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *PrivateLinkEndpoint) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *PrivateLinkEndpoint) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### SetErrorMessageNil

`func (o *PrivateLinkEndpoint) SetErrorMessageNil()`

SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled, overriding any value previously set with SetErrorMessage. Calling SetErrorMessage again clears the null override.

### GetRegionName

`func (o *PrivateLinkEndpoint) GetRegionName() string`

GetRegionName returns the RegionName field if non-nil, zero value otherwise.

### GetRegionNameOk

`func (o *PrivateLinkEndpoint) GetRegionNameOk() (*string, bool)`

GetRegionNameOk returns a tuple with the RegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionName

`func (o *PrivateLinkEndpoint) SetRegionName(v string)`

SetRegionName sets RegionName field to given value.

### HasRegionName

`func (o *PrivateLinkEndpoint) HasRegionName() bool`

HasRegionName returns a boolean if a field has been set.

### SetRegionNameNil

`func (o *PrivateLinkEndpoint) SetRegionNameNil()`

SetRegionNameNil sets RegionName to an explicit JSON null when marshaled, overriding any value previously set with SetRegionName. Calling SetRegionName again clears the null override.

### GetConnectionStatus

`func (o *PrivateLinkEndpoint) GetConnectionStatus() string`

GetConnectionStatus returns the ConnectionStatus field if non-nil, zero value otherwise.

### GetConnectionStatusOk

`func (o *PrivateLinkEndpoint) GetConnectionStatusOk() (*string, bool)`

GetConnectionStatusOk returns a tuple with the ConnectionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionStatus

`func (o *PrivateLinkEndpoint) SetConnectionStatus(v string)`

SetConnectionStatus sets ConnectionStatus field to given value.

### HasConnectionStatus

`func (o *PrivateLinkEndpoint) HasConnectionStatus() bool`

HasConnectionStatus returns a boolean if a field has been set.

### SetConnectionStatusNil

`func (o *PrivateLinkEndpoint) SetConnectionStatusNil()`

SetConnectionStatusNil sets ConnectionStatus to an explicit JSON null when marshaled, overriding any value previously set with SetConnectionStatus. Calling SetConnectionStatus again clears the null override.

### GetInterfaceEndpointId

`func (o *PrivateLinkEndpoint) GetInterfaceEndpointId() string`

GetInterfaceEndpointId returns the InterfaceEndpointId field if non-nil, zero value otherwise.

### GetInterfaceEndpointIdOk

`func (o *PrivateLinkEndpoint) GetInterfaceEndpointIdOk() (*string, bool)`

GetInterfaceEndpointIdOk returns a tuple with the InterfaceEndpointId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceEndpointId

`func (o *PrivateLinkEndpoint) SetInterfaceEndpointId(v string)`

SetInterfaceEndpointId sets InterfaceEndpointId field to given value.

### HasInterfaceEndpointId

`func (o *PrivateLinkEndpoint) HasInterfaceEndpointId() bool`

HasInterfaceEndpointId returns a boolean if a field has been set.

### SetInterfaceEndpointIdNil

`func (o *PrivateLinkEndpoint) SetInterfaceEndpointIdNil()`

SetInterfaceEndpointIdNil sets InterfaceEndpointId to an explicit JSON null when marshaled, overriding any value previously set with SetInterfaceEndpointId. Calling SetInterfaceEndpointId again clears the null override.

### GetEndpointGroupName

`func (o *PrivateLinkEndpoint) GetEndpointGroupName() string`

GetEndpointGroupName returns the EndpointGroupName field if non-nil, zero value otherwise.

### GetEndpointGroupNameOk

`func (o *PrivateLinkEndpoint) GetEndpointGroupNameOk() (*string, bool)`

GetEndpointGroupNameOk returns a tuple with the EndpointGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointGroupName

`func (o *PrivateLinkEndpoint) SetEndpointGroupName(v string)`

SetEndpointGroupName sets EndpointGroupName field to given value.

### HasEndpointGroupName

`func (o *PrivateLinkEndpoint) HasEndpointGroupName() bool`

HasEndpointGroupName returns a boolean if a field has been set.

### SetEndpointGroupNameNil

`func (o *PrivateLinkEndpoint) SetEndpointGroupNameNil()`

SetEndpointGroupNameNil sets EndpointGroupName to an explicit JSON null when marshaled, overriding any value previously set with SetEndpointGroupName. Calling SetEndpointGroupName again clears the null override.

### GetEndpoints

`func (o *PrivateLinkEndpoint) GetEndpoints() []GCPConsumerForwardingRule`

GetEndpoints returns the Endpoints field if non-nil, zero value otherwise.

### GetEndpointsOk

`func (o *PrivateLinkEndpoint) GetEndpointsOk() (*[]GCPConsumerForwardingRule, bool)`

GetEndpointsOk returns a tuple with the Endpoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoints

`func (o *PrivateLinkEndpoint) SetEndpoints(v []GCPConsumerForwardingRule)`

SetEndpoints sets Endpoints field to given value.

### HasEndpoints

`func (o *PrivateLinkEndpoint) HasEndpoints() bool`

HasEndpoints returns a boolean if a field has been set.

### SetEndpointsNil

`func (o *PrivateLinkEndpoint) SetEndpointsNil()`

SetEndpointsNil sets Endpoints to an explicit JSON null when marshaled, overriding any value previously set with SetEndpoints. Calling SetEndpoints again clears the null override.

### GetGcpProjectId

`func (o *PrivateLinkEndpoint) GetGcpProjectId() string`

GetGcpProjectId returns the GcpProjectId field if non-nil, zero value otherwise.

### GetGcpProjectIdOk

`func (o *PrivateLinkEndpoint) GetGcpProjectIdOk() (*string, bool)`

GetGcpProjectIdOk returns a tuple with the GcpProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpProjectId

`func (o *PrivateLinkEndpoint) SetGcpProjectId(v string)`

SetGcpProjectId sets GcpProjectId field to given value.

### HasGcpProjectId

`func (o *PrivateLinkEndpoint) HasGcpProjectId() bool`

HasGcpProjectId returns a boolean if a field has been set.

### SetGcpProjectIdNil

`func (o *PrivateLinkEndpoint) SetGcpProjectIdNil()`

SetGcpProjectIdNil sets GcpProjectId to an explicit JSON null when marshaled, overriding any value previously set with SetGcpProjectId. Calling SetGcpProjectId again clears the null override.

### GetPortMappingEnabled

`func (o *PrivateLinkEndpoint) GetPortMappingEnabled() bool`

GetPortMappingEnabled returns the PortMappingEnabled field if non-nil, zero value otherwise.

### GetPortMappingEnabledOk

`func (o *PrivateLinkEndpoint) GetPortMappingEnabledOk() (*bool, bool)`

GetPortMappingEnabledOk returns a tuple with the PortMappingEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortMappingEnabled

`func (o *PrivateLinkEndpoint) SetPortMappingEnabled(v bool)`

SetPortMappingEnabled sets PortMappingEnabled field to given value.

### HasPortMappingEnabled

`func (o *PrivateLinkEndpoint) HasPortMappingEnabled() bool`

HasPortMappingEnabled returns a boolean if a field has been set.

### SetPortMappingEnabledNil

`func (o *PrivateLinkEndpoint) SetPortMappingEnabledNil()`

SetPortMappingEnabledNil sets PortMappingEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetPortMappingEnabled. Calling SetPortMappingEnabled again clears the null override.

### GetStatus

`func (o *PrivateLinkEndpoint) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *PrivateLinkEndpoint) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *PrivateLinkEndpoint) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *PrivateLinkEndpoint) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### SetStatusNil

`func (o *PrivateLinkEndpoint) SetStatusNil()`

SetStatusNil sets Status to an explicit JSON null when marshaled, overriding any value previously set with SetStatus. Calling SetStatus again clears the null override.

### GetPrivateEndpointConnectionName

`func (o *PrivateLinkEndpoint) GetPrivateEndpointConnectionName() string`

GetPrivateEndpointConnectionName returns the PrivateEndpointConnectionName field if non-nil, zero value otherwise.

### GetPrivateEndpointConnectionNameOk

`func (o *PrivateLinkEndpoint) GetPrivateEndpointConnectionNameOk() (*string, bool)`

GetPrivateEndpointConnectionNameOk returns a tuple with the PrivateEndpointConnectionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateEndpointConnectionName

`func (o *PrivateLinkEndpoint) SetPrivateEndpointConnectionName(v string)`

SetPrivateEndpointConnectionName sets PrivateEndpointConnectionName field to given value.

### HasPrivateEndpointConnectionName

`func (o *PrivateLinkEndpoint) HasPrivateEndpointConnectionName() bool`

HasPrivateEndpointConnectionName returns a boolean if a field has been set.

### SetPrivateEndpointConnectionNameNil

`func (o *PrivateLinkEndpoint) SetPrivateEndpointConnectionNameNil()`

SetPrivateEndpointConnectionNameNil sets PrivateEndpointConnectionName to an explicit JSON null when marshaled, overriding any value previously set with SetPrivateEndpointConnectionName. Calling SetPrivateEndpointConnectionName again clears the null override.

### GetPrivateEndpointIPAddress

`func (o *PrivateLinkEndpoint) GetPrivateEndpointIPAddress() string`

GetPrivateEndpointIPAddress returns the PrivateEndpointIPAddress field if non-nil, zero value otherwise.

### GetPrivateEndpointIPAddressOk

`func (o *PrivateLinkEndpoint) GetPrivateEndpointIPAddressOk() (*string, bool)`

GetPrivateEndpointIPAddressOk returns a tuple with the PrivateEndpointIPAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateEndpointIPAddress

`func (o *PrivateLinkEndpoint) SetPrivateEndpointIPAddress(v string)`

SetPrivateEndpointIPAddress sets PrivateEndpointIPAddress field to given value.

### HasPrivateEndpointIPAddress

`func (o *PrivateLinkEndpoint) HasPrivateEndpointIPAddress() bool`

HasPrivateEndpointIPAddress returns a boolean if a field has been set.

### SetPrivateEndpointIPAddressNil

`func (o *PrivateLinkEndpoint) SetPrivateEndpointIPAddressNil()`

SetPrivateEndpointIPAddressNil sets PrivateEndpointIPAddress to an explicit JSON null when marshaled, overriding any value previously set with SetPrivateEndpointIPAddress. Calling SetPrivateEndpointIPAddress again clears the null override.

### GetPrivateEndpointResourceId

`func (o *PrivateLinkEndpoint) GetPrivateEndpointResourceId() string`

GetPrivateEndpointResourceId returns the PrivateEndpointResourceId field if non-nil, zero value otherwise.

### GetPrivateEndpointResourceIdOk

`func (o *PrivateLinkEndpoint) GetPrivateEndpointResourceIdOk() (*string, bool)`

GetPrivateEndpointResourceIdOk returns a tuple with the PrivateEndpointResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateEndpointResourceId

`func (o *PrivateLinkEndpoint) SetPrivateEndpointResourceId(v string)`

SetPrivateEndpointResourceId sets PrivateEndpointResourceId field to given value.

### HasPrivateEndpointResourceId

`func (o *PrivateLinkEndpoint) HasPrivateEndpointResourceId() bool`

HasPrivateEndpointResourceId returns a boolean if a field has been set.

### SetPrivateEndpointResourceIdNil

`func (o *PrivateLinkEndpoint) SetPrivateEndpointResourceIdNil()`

SetPrivateEndpointResourceIdNil sets PrivateEndpointResourceId to an explicit JSON null when marshaled, overriding any value previously set with SetPrivateEndpointResourceId. Calling SetPrivateEndpointResourceId again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


