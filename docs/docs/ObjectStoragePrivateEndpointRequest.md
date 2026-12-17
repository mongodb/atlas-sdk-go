# ObjectStoragePrivateEndpointRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Human-readable label that identifies the cloud provider. Possible values are &#x60;AWS&#x60; and &#x60;AZURE&#x60;. | [optional] 
**RegionName** | Pointer to **string** | Cloud provider region of the S3 bucket that the Object Storage private endpoint accesses. For same-region endpoints, this is also the region where the VPC interface endpoint is deployed. Possible values are &#x60;US_GOV_WEST_1&#x60;, &#x60;US_GOV_EAST_1&#x60;, &#x60;US_EAST_1&#x60;, &#x60;US_EAST_2&#x60;, &#x60;US_WEST_1&#x60;, &#x60;US_WEST_2&#x60;, &#x60;CA_CENTRAL_1&#x60;, &#x60;EU_NORTH_1&#x60;, &#x60;EU_WEST_1&#x60;, &#x60;EU_WEST_2&#x60;, &#x60;EU_WEST_3&#x60;, &#x60;EU_CENTRAL_1&#x60;, &#x60;AP_EAST_1&#x60;, &#x60;AP_NORTHEAST_1&#x60;, &#x60;AP_NORTHEAST_2&#x60;, &#x60;AP_NORTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_1&#x60;, &#x60;AP_SOUTHEAST_2&#x60;, &#x60;AP_SOUTHEAST_3&#x60;, &#x60;AP_SOUTH_1&#x60;, &#x60;SA_EAST_1&#x60;, &#x60;CN_NORTH_1&#x60;, &#x60;CN_NORTHWEST_1&#x60;, &#x60;ME_SOUTH_1&#x60;, &#x60;AF_SOUTH_1&#x60;, &#x60;EU_SOUTH_1&#x60;, and &#x60;GLOBAL&#x60;. | [optional] 
**VpcRegionName** | Pointer to **string** | Cloud provider region in which the private endpoint is deployed. Omit to deploy the endpoint in the same region as the storage account resolved from &#x60;serviceUrl&#x60; (same-region endpoint). Set to a region different from the storage account region to create a cross-region endpoint. The private endpoint serves exports only from clusters in the region it is deployed in; for a storage account in a different region from your clusters, set &#x60;vpcRegionName&#x60; to a cluster region. Possible values are &#x60;US_GOV_WEST_1&#x60;, &#x60;US_GOV_EAST_1&#x60;, &#x60;US_EAST_1&#x60;, &#x60;US_EAST_2&#x60;, &#x60;US_WEST_1&#x60;, &#x60;US_WEST_2&#x60;, &#x60;CA_CENTRAL_1&#x60;, &#x60;EU_NORTH_1&#x60;, &#x60;EU_WEST_1&#x60;, &#x60;EU_WEST_2&#x60;, &#x60;EU_WEST_3&#x60;, &#x60;EU_CENTRAL_1&#x60;, &#x60;AP_EAST_1&#x60;, &#x60;AP_NORTHEAST_1&#x60;, &#x60;AP_NORTHEAST_2&#x60;, &#x60;AP_NORTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_1&#x60;, &#x60;AP_SOUTHEAST_2&#x60;, &#x60;AP_SOUTHEAST_3&#x60;, &#x60;AP_SOUTH_1&#x60;, &#x60;SA_EAST_1&#x60;, &#x60;CN_NORTH_1&#x60;, &#x60;CN_NORTHWEST_1&#x60;, &#x60;ME_SOUTH_1&#x60;, &#x60;AF_SOUTH_1&#x60;, &#x60;EU_SOUTH_1&#x60;, &#x60;GLOBAL&#x60;, &#x60;US_CENTRAL&#x60;, &#x60;US_EAST&#x60;, &#x60;US_NORTH_CENTRAL&#x60;, &#x60;US_WEST&#x60;, &#x60;US_SOUTH_CENTRAL&#x60;, &#x60;EUROPE_NORTH&#x60;, &#x60;EUROPE_WEST&#x60;, &#x60;US_WEST_CENTRAL&#x60;, &#x60;US_WEST_3&#x60;, &#x60;CANADA_EAST&#x60;, &#x60;CANADA_CENTRAL&#x60;, &#x60;BRAZIL_SOUTH&#x60;, &#x60;BRAZIL_SOUTHEAST&#x60;, &#x60;AUSTRALIA_CENTRAL&#x60;, &#x60;AUSTRALIA_CENTRAL_2&#x60;, &#x60;AUSTRALIA_EAST&#x60;, &#x60;AUSTRALIA_SOUTH_EAST&#x60;, &#x60;GERMANY_WEST_CENTRAL&#x60;, &#x60;GERMANY_NORTH&#x60;, &#x60;SWEDEN_CENTRAL&#x60;, &#x60;SWEDEN_SOUTH&#x60;, &#x60;SWITZERLAND_NORTH&#x60;, &#x60;SWITZERLAND_WEST&#x60;, &#x60;UK_SOUTH&#x60;, &#x60;UK_WEST&#x60;, &#x60;NORWAY_EAST&#x60;, &#x60;NORWAY_WEST&#x60;, &#x60;INDIA_CENTRAL&#x60;, &#x60;INDIA_SOUTH&#x60;, &#x60;INDIA_WEST&#x60;, &#x60;CHINA_EAST&#x60;, &#x60;CHINA_NORTH&#x60;, &#x60;ASIA_EAST&#x60;, &#x60;JAPAN_EAST&#x60;, &#x60;JAPAN_WEST&#x60;, &#x60;ASIA_SOUTH_EAST&#x60;, &#x60;KOREA_CENTRAL&#x60;, &#x60;KOREA_SOUTH&#x60;, &#x60;FRANCE_CENTRAL&#x60;, &#x60;FRANCE_SOUTH&#x60;, &#x60;SOUTH_AFRICA_NORTH&#x60;, &#x60;SOUTH_AFRICA_WEST&#x60;, &#x60;UAE_CENTRAL&#x60;, &#x60;UAE_NORTH&#x60;, &#x60;QATAR_CENTRAL&#x60;, &#x60;POLAND_CENTRAL&#x60;, &#x60;ISRAEL_CENTRAL&#x60;, &#x60;ITALY_NORTH&#x60;, &#x60;SPAIN_CENTRAL&#x60;, &#x60;MEXICO_CENTRAL&#x60;, &#x60;NEW_ZEALAND_NORTH&#x60;, &#x60;INDONESIA_CENTRAL&#x60;, &#x60;MALAYSIA_WEST&#x60;, &#x60;CHILE_CENTRAL&#x60;, &#x60;US_GOV_VIRGINIA&#x60;, &#x60;US_GOV_ARIZONA&#x60;, and &#x60;US_GOV_TEXAS&#x60;. | [optional] 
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


