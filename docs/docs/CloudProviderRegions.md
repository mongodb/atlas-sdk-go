# CloudProviderRegions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InstanceSizes** | Pointer to [**[]ClusterCloudProviderInstanceSize**](ClusterCloudProviderInstanceSize.md) | List of instances sizes that this cloud provider supports. | [optional] [readonly] 
**Provider** | Pointer to **string** | Human-readable label that identifies the Cloud provider. Possible values are &#x60;AWS&#x60;, &#x60;GCP&#x60;, and &#x60;AZURE&#x60;. | [optional] 

## Methods

### NewCloudProviderRegions

`func NewCloudProviderRegions() *CloudProviderRegions`

NewCloudProviderRegions instantiates a new CloudProviderRegions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudProviderRegionsWithDefaults

`func NewCloudProviderRegionsWithDefaults() *CloudProviderRegions`

NewCloudProviderRegionsWithDefaults instantiates a new CloudProviderRegions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInstanceSizes

`func (o *CloudProviderRegions) GetInstanceSizes() []ClusterCloudProviderInstanceSize`

GetInstanceSizes returns the InstanceSizes field if non-nil, zero value otherwise.

### GetInstanceSizesOk

`func (o *CloudProviderRegions) GetInstanceSizesOk() (*[]ClusterCloudProviderInstanceSize, bool)`

GetInstanceSizesOk returns a tuple with the InstanceSizes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceSizes

`func (o *CloudProviderRegions) SetInstanceSizes(v []ClusterCloudProviderInstanceSize)`

SetInstanceSizes sets InstanceSizes field to given value.

### HasInstanceSizes

`func (o *CloudProviderRegions) HasInstanceSizes() bool`

HasInstanceSizes returns a boolean if a field has been set.

### SetInstanceSizesNil

`func (o *CloudProviderRegions) SetInstanceSizesNil()`

SetInstanceSizesNil sets InstanceSizes to an explicit JSON null when marshaled, overriding any value previously set with SetInstanceSizes. Calling SetInstanceSizes again clears the null override.

### GetProvider

`func (o *CloudProviderRegions) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *CloudProviderRegions) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *CloudProviderRegions) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *CloudProviderRegions) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### SetProviderNil

`func (o *CloudProviderRegions) SetProviderNil()`

SetProviderNil sets Provider to an explicit JSON null when marshaled, overriding any value previously set with SetProvider. Calling SetProvider again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


