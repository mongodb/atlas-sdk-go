# CloudProviderEndpointServiceRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PortMappingEnabled** | Pointer to **bool** | Flag that indicates whether this endpoint service uses PSC port-mapping. This is only applicable for GCP Private Endpoint Services. | [optional] [default to false]
**ProviderName** | **string** | Human-readable label that identifies the cloud service provider for which you want to create the private endpoint service. Possible values are &#x60;AWS&#x60;, &#x60;AZURE&#x60;, and &#x60;GCP&#x60;. | 
**Region** | **string** | Cloud provider region in which you want to create the private endpoint service. Regions accepted as values differ for [Amazon Web Services](https://docs.atlas.mongodb.com/reference/amazon-aws/), [Google Cloud Platform](https://docs.atlas.mongodb.com/reference/google-gcp/), and [Microsoft Azure](https://docs.atlas.mongodb.com/reference/microsoft-azure/). | 
**SupportedRemoteRegions** | Pointer to **[]string** | List of regions that the endpoint service supports. Native cross region support is implemented for AWS only. | [optional] 

## Methods

### NewCloudProviderEndpointServiceRequest

`func NewCloudProviderEndpointServiceRequest(providerName string, region string, ) *CloudProviderEndpointServiceRequest`

NewCloudProviderEndpointServiceRequest instantiates a new CloudProviderEndpointServiceRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudProviderEndpointServiceRequestWithDefaults

`func NewCloudProviderEndpointServiceRequestWithDefaults() *CloudProviderEndpointServiceRequest`

NewCloudProviderEndpointServiceRequestWithDefaults instantiates a new CloudProviderEndpointServiceRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPortMappingEnabled

`func (o *CloudProviderEndpointServiceRequest) GetPortMappingEnabled() bool`

GetPortMappingEnabled returns the PortMappingEnabled field if non-nil, zero value otherwise.

### GetPortMappingEnabledOk

`func (o *CloudProviderEndpointServiceRequest) GetPortMappingEnabledOk() (*bool, bool)`

GetPortMappingEnabledOk returns a tuple with the PortMappingEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortMappingEnabled

`func (o *CloudProviderEndpointServiceRequest) SetPortMappingEnabled(v bool)`

SetPortMappingEnabled sets PortMappingEnabled field to given value.

### HasPortMappingEnabled

`func (o *CloudProviderEndpointServiceRequest) HasPortMappingEnabled() bool`

HasPortMappingEnabled returns a boolean if a field has been set.

### SetPortMappingEnabledNil

`func (o *CloudProviderEndpointServiceRequest) SetPortMappingEnabledNil()`

SetPortMappingEnabledNil sets PortMappingEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetPortMappingEnabled. Calling SetPortMappingEnabled again clears the null override.

### GetProviderName

`func (o *CloudProviderEndpointServiceRequest) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *CloudProviderEndpointServiceRequest) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *CloudProviderEndpointServiceRequest) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### GetRegion

`func (o *CloudProviderEndpointServiceRequest) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *CloudProviderEndpointServiceRequest) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *CloudProviderEndpointServiceRequest) SetRegion(v string)`

SetRegion sets Region field to given value.

### GetSupportedRemoteRegions

`func (o *CloudProviderEndpointServiceRequest) GetSupportedRemoteRegions() []string`

GetSupportedRemoteRegions returns the SupportedRemoteRegions field if non-nil, zero value otherwise.

### GetSupportedRemoteRegionsOk

`func (o *CloudProviderEndpointServiceRequest) GetSupportedRemoteRegionsOk() (*[]string, bool)`

GetSupportedRemoteRegionsOk returns a tuple with the SupportedRemoteRegions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportedRemoteRegions

`func (o *CloudProviderEndpointServiceRequest) SetSupportedRemoteRegions(v []string)`

SetSupportedRemoteRegions sets SupportedRemoteRegions field to given value.

### HasSupportedRemoteRegions

`func (o *CloudProviderEndpointServiceRequest) HasSupportedRemoteRegions() bool`

HasSupportedRemoteRegions returns a boolean if a field has been set.

### SetSupportedRemoteRegionsNil

`func (o *CloudProviderEndpointServiceRequest) SetSupportedRemoteRegionsNil()`

SetSupportedRemoteRegionsNil sets SupportedRemoteRegions to an explicit JSON null when marshaled, overriding any value previously set with SetSupportedRemoteRegions. Calling SetSupportedRemoteRegions again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


