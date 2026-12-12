# ObjectStoragePrivateEndpointResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Human-readable label that identifies the cloud provider. | [optional] 
**ErrorMessage** | Pointer to **string** | Error message for failures associated with the Object Storage private endpoint. | [optional] [readonly] 
**Id** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the Private Endpoint Service. | [optional] [readonly] 
**Status** | Pointer to **string** | State of the Object Storage private endpoint. | [optional] [readonly] 
**PrivateEndpointConnectionName** | Pointer to **string** | Connection name of the Private Endpoint. | [optional] [readonly] 
**RegionName** | Pointer to **string** | Physical location where MongoDB Cloud deploys your AWS-hosted MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. MongoDB Cloud assigns the VPC a CIDR block. To limit a new VPC peering connection to one CIDR block and region, create the connection first. Deploy the cluster after the connection starts. | [optional] 
**VpcRegionName** | Pointer to **string** | Physical location where MongoDB Cloud deploys your Azure-hosted MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. MongoDB Cloud assigns the VPC a CIDR block. To limit a new VPC peering connection to one CIDR block and region, create the connection first. Deploy the cluster after the connection starts. Contact MongoDB to become an early adopter. | [optional] 
**PrivateEndpointResourceId** | Pointer to **string** | Cloud provider resource ID of the private endpoint. Returned for Azure private endpoints once the endpoint has been provisioned. | [optional] [readonly] 
**RoleId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the Cloud Provider Access role used to provision the private endpoint and re-validate storage account access. Returned for Azure private endpoints only. | [optional] 
**ServiceUrl** | Pointer to **string** | URL of the Azure Storage Account for the private endpoint, exactly as supplied at creation. Returned for Azure private endpoints only. | [optional] 
**StorageAccountName** | Pointer to **string** | Name of the Azure Storage Account the private endpoint is attached to. Returned for Azure private endpoints only. | [optional] [readonly] 
**StorageAccountResourceId** | Pointer to **string** | ARM resource ID of the Azure Storage Account that the private endpoint connects to. Returned for Azure private endpoints only. | [optional] 

## Methods

### NewObjectStoragePrivateEndpointResponse

`func NewObjectStoragePrivateEndpointResponse() *ObjectStoragePrivateEndpointResponse`

NewObjectStoragePrivateEndpointResponse instantiates a new ObjectStoragePrivateEndpointResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObjectStoragePrivateEndpointResponseWithDefaults

`func NewObjectStoragePrivateEndpointResponseWithDefaults() *ObjectStoragePrivateEndpointResponse`

NewObjectStoragePrivateEndpointResponseWithDefaults instantiates a new ObjectStoragePrivateEndpointResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *ObjectStoragePrivateEndpointResponse) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *ObjectStoragePrivateEndpointResponse) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *ObjectStoragePrivateEndpointResponse) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### HasCloudProvider

`func (o *ObjectStoragePrivateEndpointResponse) HasCloudProvider() bool`

HasCloudProvider returns a boolean if a field has been set.

### SetCloudProviderNil

`func (o *ObjectStoragePrivateEndpointResponse) SetCloudProviderNil()`

SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCloudProvider. Calling SetCloudProvider again clears the null override.

### GetErrorMessage

`func (o *ObjectStoragePrivateEndpointResponse) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *ObjectStoragePrivateEndpointResponse) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *ObjectStoragePrivateEndpointResponse) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *ObjectStoragePrivateEndpointResponse) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### SetErrorMessageNil

`func (o *ObjectStoragePrivateEndpointResponse) SetErrorMessageNil()`

SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled, overriding any value previously set with SetErrorMessage. Calling SetErrorMessage again clears the null override.

### GetId

`func (o *ObjectStoragePrivateEndpointResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObjectStoragePrivateEndpointResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObjectStoragePrivateEndpointResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ObjectStoragePrivateEndpointResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *ObjectStoragePrivateEndpointResponse) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetStatus

`func (o *ObjectStoragePrivateEndpointResponse) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ObjectStoragePrivateEndpointResponse) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ObjectStoragePrivateEndpointResponse) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ObjectStoragePrivateEndpointResponse) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### SetStatusNil

`func (o *ObjectStoragePrivateEndpointResponse) SetStatusNil()`

SetStatusNil sets Status to an explicit JSON null when marshaled, overriding any value previously set with SetStatus. Calling SetStatus again clears the null override.

### GetPrivateEndpointConnectionName

`func (o *ObjectStoragePrivateEndpointResponse) GetPrivateEndpointConnectionName() string`

GetPrivateEndpointConnectionName returns the PrivateEndpointConnectionName field if non-nil, zero value otherwise.

### GetPrivateEndpointConnectionNameOk

`func (o *ObjectStoragePrivateEndpointResponse) GetPrivateEndpointConnectionNameOk() (*string, bool)`

GetPrivateEndpointConnectionNameOk returns a tuple with the PrivateEndpointConnectionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateEndpointConnectionName

`func (o *ObjectStoragePrivateEndpointResponse) SetPrivateEndpointConnectionName(v string)`

SetPrivateEndpointConnectionName sets PrivateEndpointConnectionName field to given value.

### HasPrivateEndpointConnectionName

`func (o *ObjectStoragePrivateEndpointResponse) HasPrivateEndpointConnectionName() bool`

HasPrivateEndpointConnectionName returns a boolean if a field has been set.

### SetPrivateEndpointConnectionNameNil

`func (o *ObjectStoragePrivateEndpointResponse) SetPrivateEndpointConnectionNameNil()`

SetPrivateEndpointConnectionNameNil sets PrivateEndpointConnectionName to an explicit JSON null when marshaled, overriding any value previously set with SetPrivateEndpointConnectionName. Calling SetPrivateEndpointConnectionName again clears the null override.

### GetRegionName

`func (o *ObjectStoragePrivateEndpointResponse) GetRegionName() string`

GetRegionName returns the RegionName field if non-nil, zero value otherwise.

### GetRegionNameOk

`func (o *ObjectStoragePrivateEndpointResponse) GetRegionNameOk() (*string, bool)`

GetRegionNameOk returns a tuple with the RegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionName

`func (o *ObjectStoragePrivateEndpointResponse) SetRegionName(v string)`

SetRegionName sets RegionName field to given value.

### HasRegionName

`func (o *ObjectStoragePrivateEndpointResponse) HasRegionName() bool`

HasRegionName returns a boolean if a field has been set.

### SetRegionNameNil

`func (o *ObjectStoragePrivateEndpointResponse) SetRegionNameNil()`

SetRegionNameNil sets RegionName to an explicit JSON null when marshaled, overriding any value previously set with SetRegionName. Calling SetRegionName again clears the null override.

### GetVpcRegionName

`func (o *ObjectStoragePrivateEndpointResponse) GetVpcRegionName() string`

GetVpcRegionName returns the VpcRegionName field if non-nil, zero value otherwise.

### GetVpcRegionNameOk

`func (o *ObjectStoragePrivateEndpointResponse) GetVpcRegionNameOk() (*string, bool)`

GetVpcRegionNameOk returns a tuple with the VpcRegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpcRegionName

`func (o *ObjectStoragePrivateEndpointResponse) SetVpcRegionName(v string)`

SetVpcRegionName sets VpcRegionName field to given value.

### HasVpcRegionName

`func (o *ObjectStoragePrivateEndpointResponse) HasVpcRegionName() bool`

HasVpcRegionName returns a boolean if a field has been set.

### SetVpcRegionNameNil

`func (o *ObjectStoragePrivateEndpointResponse) SetVpcRegionNameNil()`

SetVpcRegionNameNil sets VpcRegionName to an explicit JSON null when marshaled, overriding any value previously set with SetVpcRegionName. Calling SetVpcRegionName again clears the null override.

### GetPrivateEndpointResourceId

`func (o *ObjectStoragePrivateEndpointResponse) GetPrivateEndpointResourceId() string`

GetPrivateEndpointResourceId returns the PrivateEndpointResourceId field if non-nil, zero value otherwise.

### GetPrivateEndpointResourceIdOk

`func (o *ObjectStoragePrivateEndpointResponse) GetPrivateEndpointResourceIdOk() (*string, bool)`

GetPrivateEndpointResourceIdOk returns a tuple with the PrivateEndpointResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateEndpointResourceId

`func (o *ObjectStoragePrivateEndpointResponse) SetPrivateEndpointResourceId(v string)`

SetPrivateEndpointResourceId sets PrivateEndpointResourceId field to given value.

### HasPrivateEndpointResourceId

`func (o *ObjectStoragePrivateEndpointResponse) HasPrivateEndpointResourceId() bool`

HasPrivateEndpointResourceId returns a boolean if a field has been set.

### SetPrivateEndpointResourceIdNil

`func (o *ObjectStoragePrivateEndpointResponse) SetPrivateEndpointResourceIdNil()`

SetPrivateEndpointResourceIdNil sets PrivateEndpointResourceId to an explicit JSON null when marshaled, overriding any value previously set with SetPrivateEndpointResourceId. Calling SetPrivateEndpointResourceId again clears the null override.

### GetRoleId

`func (o *ObjectStoragePrivateEndpointResponse) GetRoleId() string`

GetRoleId returns the RoleId field if non-nil, zero value otherwise.

### GetRoleIdOk

`func (o *ObjectStoragePrivateEndpointResponse) GetRoleIdOk() (*string, bool)`

GetRoleIdOk returns a tuple with the RoleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleId

`func (o *ObjectStoragePrivateEndpointResponse) SetRoleId(v string)`

SetRoleId sets RoleId field to given value.

### HasRoleId

`func (o *ObjectStoragePrivateEndpointResponse) HasRoleId() bool`

HasRoleId returns a boolean if a field has been set.

### SetRoleIdNil

`func (o *ObjectStoragePrivateEndpointResponse) SetRoleIdNil()`

SetRoleIdNil sets RoleId to an explicit JSON null when marshaled, overriding any value previously set with SetRoleId. Calling SetRoleId again clears the null override.

### GetServiceUrl

`func (o *ObjectStoragePrivateEndpointResponse) GetServiceUrl() string`

GetServiceUrl returns the ServiceUrl field if non-nil, zero value otherwise.

### GetServiceUrlOk

`func (o *ObjectStoragePrivateEndpointResponse) GetServiceUrlOk() (*string, bool)`

GetServiceUrlOk returns a tuple with the ServiceUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceUrl

`func (o *ObjectStoragePrivateEndpointResponse) SetServiceUrl(v string)`

SetServiceUrl sets ServiceUrl field to given value.

### HasServiceUrl

`func (o *ObjectStoragePrivateEndpointResponse) HasServiceUrl() bool`

HasServiceUrl returns a boolean if a field has been set.

### SetServiceUrlNil

`func (o *ObjectStoragePrivateEndpointResponse) SetServiceUrlNil()`

SetServiceUrlNil sets ServiceUrl to an explicit JSON null when marshaled, overriding any value previously set with SetServiceUrl. Calling SetServiceUrl again clears the null override.

### GetStorageAccountName

`func (o *ObjectStoragePrivateEndpointResponse) GetStorageAccountName() string`

GetStorageAccountName returns the StorageAccountName field if non-nil, zero value otherwise.

### GetStorageAccountNameOk

`func (o *ObjectStoragePrivateEndpointResponse) GetStorageAccountNameOk() (*string, bool)`

GetStorageAccountNameOk returns a tuple with the StorageAccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageAccountName

`func (o *ObjectStoragePrivateEndpointResponse) SetStorageAccountName(v string)`

SetStorageAccountName sets StorageAccountName field to given value.

### HasStorageAccountName

`func (o *ObjectStoragePrivateEndpointResponse) HasStorageAccountName() bool`

HasStorageAccountName returns a boolean if a field has been set.

### SetStorageAccountNameNil

`func (o *ObjectStoragePrivateEndpointResponse) SetStorageAccountNameNil()`

SetStorageAccountNameNil sets StorageAccountName to an explicit JSON null when marshaled, overriding any value previously set with SetStorageAccountName. Calling SetStorageAccountName again clears the null override.

### GetStorageAccountResourceId

`func (o *ObjectStoragePrivateEndpointResponse) GetStorageAccountResourceId() string`

GetStorageAccountResourceId returns the StorageAccountResourceId field if non-nil, zero value otherwise.

### GetStorageAccountResourceIdOk

`func (o *ObjectStoragePrivateEndpointResponse) GetStorageAccountResourceIdOk() (*string, bool)`

GetStorageAccountResourceIdOk returns a tuple with the StorageAccountResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStorageAccountResourceId

`func (o *ObjectStoragePrivateEndpointResponse) SetStorageAccountResourceId(v string)`

SetStorageAccountResourceId sets StorageAccountResourceId field to given value.

### HasStorageAccountResourceId

`func (o *ObjectStoragePrivateEndpointResponse) HasStorageAccountResourceId() bool`

HasStorageAccountResourceId returns a boolean if a field has been set.

### SetStorageAccountResourceIdNil

`func (o *ObjectStoragePrivateEndpointResponse) SetStorageAccountResourceIdNil()`

SetStorageAccountResourceIdNil sets StorageAccountResourceId to an explicit JSON null when marshaled, overriding any value previously set with SetStorageAccountResourceId. Calling SetStorageAccountResourceId again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


