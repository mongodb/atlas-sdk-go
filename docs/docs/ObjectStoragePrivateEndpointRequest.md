# ObjectStoragePrivateEndpointRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Human-readable label that identifies the cloud provider. | [optional] 
**RegionName** | Pointer to **string** | Physical location where MongoDB Cloud deploys your AWS-hosted MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. MongoDB Cloud assigns the VPC a CIDR block. To limit a new VPC peering connection to one CIDR block and region, create the connection first. Deploy the cluster after the connection starts. | [optional] 
**VpcRegionName** | Pointer to **string** | Physical location where MongoDB Cloud deploys your Azure-hosted MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. MongoDB Cloud assigns the VPC a CIDR block. To limit a new VPC peering connection to one CIDR block and region, create the connection first. Deploy the cluster after the connection starts. Contact MongoDB to become an early adopter. | [optional] 
**RoleId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the Azure Cloud Provider Access Service Principal that MongoDB Cloud uses to access the Azure Storage Account. This is a Cloud Provider Access role ID from your project&#39;s Cloud Provider Access configuration (returned by the Cloud Provider Access roles API). Enabled per project via a feature flag; see the Azure PrivateLink exports documentation for early access. Contact MongoDB to become an early adopter. | [optional] 
**ServiceUrl** | Pointer to **string** | URL of the Azure Storage Account for the private endpoint. For example: &#x60;https://examplestorageaccount.blob.core.windows.net/exportcontainer&#x60;. Only standard endpoints (with &#x60;blob.core.windows.net&#x60;) are supported. Enabled per project via a feature flag; see the Azure PrivateLink exports documentation for early access. Contact MongoDB to become an early adopter. | [optional] 
**StorageAccountResourceId** | Pointer to **string** | ARM resource ID of the Azure Storage Account that the private endpoint connects to. Optional: provide it when the Cloud Provider Access service principal is scoped to the storage account, so MongoDB Cloud reads the account directly by resource ID instead of enumerating subscriptions. Must reference the same storage account as &#x60;serviceUrl&#x60;. Enabled per project via a feature flag; see the Azure PrivateLink exports documentation for early access. Contact MongoDB to become an early adopter. | [optional] 

## Methods

### NewObjectStoragePrivateEndpointRequest

`func NewObjectStoragePrivateEndpointRequest() *ObjectStoragePrivateEndpointRequest`

NewObjectStoragePrivateEndpointRequest instantiates a new ObjectStoragePrivateEndpointRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObjectStoragePrivateEndpointRequestWithDefaults

`func NewObjectStoragePrivateEndpointRequestWithDefaults() *ObjectStoragePrivateEndpointRequest`

NewObjectStoragePrivateEndpointRequestWithDefaults instantiates a new ObjectStoragePrivateEndpointRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *ObjectStoragePrivateEndpointRequest) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *ObjectStoragePrivateEndpointRequest) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *ObjectStoragePrivateEndpointRequest) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### HasCloudProvider

`func (o *ObjectStoragePrivateEndpointRequest) HasCloudProvider() bool`

HasCloudProvider returns a boolean if a field has been set.

### SetCloudProviderNil

`func (o *ObjectStoragePrivateEndpointRequest) SetCloudProviderNil()`

SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCloudProvider. Calling SetCloudProvider again clears the null override.

### GetRegionName

`func (o *ObjectStoragePrivateEndpointRequest) GetRegionName() string`

GetRegionName returns the RegionName field if non-nil, zero value otherwise.

### GetRegionNameOk

`func (o *ObjectStoragePrivateEndpointRequest) GetRegionNameOk() (*string, bool)`

GetRegionNameOk returns a tuple with the RegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionName

`func (o *ObjectStoragePrivateEndpointRequest) SetRegionName(v string)`

SetRegionName sets RegionName field to given value.

### HasRegionName

`func (o *ObjectStoragePrivateEndpointRequest) HasRegionName() bool`

HasRegionName returns a boolean if a field has been set.

### SetRegionNameNil

`func (o *ObjectStoragePrivateEndpointRequest) SetRegionNameNil()`

SetRegionNameNil sets RegionName to an explicit JSON null when marshaled, overriding any value previously set with SetRegionName. Calling SetRegionName again clears the null override.

### GetVpcRegionName

`func (o *ObjectStoragePrivateEndpointRequest) GetVpcRegionName() string`

GetVpcRegionName returns the VpcRegionName field if non-nil, zero value otherwise.

### GetVpcRegionNameOk

`func (o *ObjectStoragePrivateEndpointRequest) GetVpcRegionNameOk() (*string, bool)`

GetVpcRegionNameOk returns a tuple with the VpcRegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpcRegionName

`func (o *ObjectStoragePrivateEndpointRequest) SetVpcRegionName(v string)`

SetVpcRegionName sets VpcRegionName field to given value.

### HasVpcRegionName

`func (o *ObjectStoragePrivateEndpointRequest) HasVpcRegionName() bool`

HasVpcRegionName returns a boolean if a field has been set.

### SetVpcRegionNameNil

`func (o *ObjectStoragePrivateEndpointRequest) SetVpcRegionNameNil()`

SetVpcRegionNameNil sets VpcRegionName to an explicit JSON null when marshaled, overriding any value previously set with SetVpcRegionName. Calling SetVpcRegionName again clears the null override.

### GetRoleId

`func (o *ObjectStoragePrivateEndpointRequest) GetRoleId() string`

GetRoleId returns the RoleId field if non-nil, zero value otherwise.

### GetRoleIdOk

`func (o *ObjectStoragePrivateEndpointRequest) GetRoleIdOk() (*string, bool)`

GetRoleIdOk returns a tuple with the RoleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleId

`func (o *ObjectStoragePrivateEndpointRequest) SetRoleId(v string)`

SetRoleId sets RoleId field to given value.

### HasRoleId

`func (o *ObjectStoragePrivateEndpointRequest) HasRoleId() bool`

HasRoleId returns a boolean if a field has been set.

### SetRoleIdNil

`func (o *ObjectStoragePrivateEndpointRequest) SetRoleIdNil()`

SetRoleIdNil sets RoleId to an explicit JSON null when marshaled, overriding any value previously set with SetRoleId. Calling SetRoleId again clears the null override.

### GetServiceUrl

`func (o *ObjectStoragePrivateEndpointRequest) GetServiceUrl() string`

GetServiceUrl returns the ServiceUrl field if non-nil, zero value otherwise.

### GetServiceUrlOk

`func (o *ObjectStoragePrivateEndpointRequest) GetServiceUrlOk() (*string, bool)`

GetServiceUrlOk returns a tuple with the ServiceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceUrl

`func (o *ObjectStoragePrivateEndpointRequest) SetServiceUrl(v string)`

SetServiceUrl sets ServiceUrl field to given value.

### HasServiceUrl

`func (o *ObjectStoragePrivateEndpointRequest) HasServiceUrl() bool`

HasServiceUrl returns a boolean if a field has been set.

### SetServiceUrlNil

`func (o *ObjectStoragePrivateEndpointRequest) SetServiceUrlNil()`

SetServiceUrlNil sets ServiceUrl to an explicit JSON null when marshaled, overriding any value previously set with SetServiceUrl. Calling SetServiceUrl again clears the null override.

### GetStorageAccountResourceId

`func (o *ObjectStoragePrivateEndpointRequest) GetStorageAccountResourceId() string`

GetStorageAccountResourceId returns the StorageAccountResourceId field if non-nil, zero value otherwise.

### GetStorageAccountResourceIdOk

`func (o *ObjectStoragePrivateEndpointRequest) GetStorageAccountResourceIdOk() (*string, bool)`

GetStorageAccountResourceIdOk returns a tuple with the StorageAccountResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageAccountResourceId

`func (o *ObjectStoragePrivateEndpointRequest) SetStorageAccountResourceId(v string)`

SetStorageAccountResourceId sets StorageAccountResourceId field to given value.

### HasStorageAccountResourceId

`func (o *ObjectStoragePrivateEndpointRequest) HasStorageAccountResourceId() bool`

HasStorageAccountResourceId returns a boolean if a field has been set.

### SetStorageAccountResourceIdNil

`func (o *ObjectStoragePrivateEndpointRequest) SetStorageAccountResourceIdNil()`

SetStorageAccountResourceIdNil sets StorageAccountResourceId to an explicit JSON null when marshaled, overriding any value previously set with SetStorageAccountResourceId. Calling SetStorageAccountResourceId again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


