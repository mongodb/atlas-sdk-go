# EARPrivateEndpoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Human-readable label that identifies the cloud provider for the Encryption At Rest private endpoint. Possible values are &#x60;AZURE&#x60; and &#x60;AWS&#x60;. | [optional] [readonly] 
**ErrorMessage** | Pointer to **string** | Error message for failures associated with the Encryption At Rest private endpoint. | [optional] [readonly] 
**Id** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the Private Endpoint Service. | [optional] [readonly] 
**RegionName** | Pointer to **string** | Cloud provider region in which the Encryption At Rest private endpoint is located. Possible values are &#x60;US_CENTRAL&#x60;, &#x60;US_EAST&#x60;, &#x60;US_EAST_2&#x60;, &#x60;US_NORTH_CENTRAL&#x60;, &#x60;US_WEST&#x60;, &#x60;US_SOUTH_CENTRAL&#x60;, &#x60;EUROPE_NORTH&#x60;, &#x60;EUROPE_WEST&#x60;, &#x60;US_WEST_CENTRAL&#x60;, &#x60;US_WEST_2&#x60;, &#x60;US_WEST_3&#x60;, &#x60;CANADA_EAST&#x60;, &#x60;CANADA_CENTRAL&#x60;, &#x60;BRAZIL_SOUTH&#x60;, &#x60;BRAZIL_SOUTHEAST&#x60;, &#x60;AUSTRALIA_CENTRAL&#x60;, &#x60;AUSTRALIA_CENTRAL_2&#x60;, &#x60;AUSTRALIA_EAST&#x60;, &#x60;AUSTRALIA_SOUTH_EAST&#x60;, &#x60;GERMANY_WEST_CENTRAL&#x60;, &#x60;GERMANY_NORTH&#x60;, &#x60;SWEDEN_CENTRAL&#x60;, &#x60;SWEDEN_SOUTH&#x60;, &#x60;SWITZERLAND_NORTH&#x60;, &#x60;SWITZERLAND_WEST&#x60;, &#x60;UK_SOUTH&#x60;, &#x60;UK_WEST&#x60;, &#x60;NORWAY_EAST&#x60;, &#x60;NORWAY_WEST&#x60;, &#x60;INDIA_CENTRAL&#x60;, &#x60;INDIA_SOUTH&#x60;, &#x60;INDIA_WEST&#x60;, &#x60;CHINA_EAST&#x60;, &#x60;CHINA_NORTH&#x60;, &#x60;ASIA_EAST&#x60;, &#x60;JAPAN_EAST&#x60;, &#x60;JAPAN_WEST&#x60;, &#x60;ASIA_SOUTH_EAST&#x60;, &#x60;KOREA_CENTRAL&#x60;, &#x60;KOREA_SOUTH&#x60;, &#x60;FRANCE_CENTRAL&#x60;, &#x60;FRANCE_SOUTH&#x60;, &#x60;SOUTH_AFRICA_NORTH&#x60;, &#x60;SOUTH_AFRICA_WEST&#x60;, &#x60;UAE_CENTRAL&#x60;, &#x60;UAE_NORTH&#x60;, &#x60;QATAR_CENTRAL&#x60;, &#x60;POLAND_CENTRAL&#x60;, &#x60;ISRAEL_CENTRAL&#x60;, &#x60;ITALY_NORTH&#x60;, &#x60;SPAIN_CENTRAL&#x60;, &#x60;MEXICO_CENTRAL&#x60;, &#x60;NEW_ZEALAND_NORTH&#x60;, &#x60;US_GOV_VIRGINIA&#x60;, &#x60;US_GOV_ARIZONA&#x60;, &#x60;US_GOV_TEXAS&#x60;, &#x60;US_GOV_WEST_1&#x60;, &#x60;US_GOV_EAST_1&#x60;, &#x60;US_EAST_1&#x60;, &#x60;US_WEST_1&#x60;, &#x60;CA_CENTRAL_1&#x60;, &#x60;EU_NORTH_1&#x60;, &#x60;EU_WEST_1&#x60;, &#x60;EU_WEST_2&#x60;, &#x60;EU_WEST_3&#x60;, &#x60;EU_CENTRAL_1&#x60;, &#x60;EU_CENTRAL_2&#x60;, &#x60;AP_EAST_1&#x60;, &#x60;AP_EAST_2&#x60;, &#x60;AP_NORTHEAST_1&#x60;, &#x60;AP_NORTHEAST_2&#x60;, &#x60;AP_NORTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_1&#x60;, &#x60;AP_SOUTHEAST_2&#x60;, &#x60;AP_SOUTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_4&#x60;, &#x60;AP_SOUTHEAST_5&#x60;, &#x60;AP_SOUTHEAST_6&#x60;, &#x60;AP_SOUTHEAST_7&#x60;, &#x60;AP_SOUTH_1&#x60;, &#x60;AP_SOUTH_2&#x60;, &#x60;SA_EAST_1&#x60;, &#x60;CN_NORTH_1&#x60;, &#x60;CN_NORTHWEST_1&#x60;, &#x60;ME_SOUTH_1&#x60;, &#x60;ME_CENTRAL_1&#x60;, &#x60;AF_SOUTH_1&#x60;, &#x60;EU_SOUTH_1&#x60;, &#x60;EU_SOUTH_2&#x60;, &#x60;IL_CENTRAL_1&#x60;, &#x60;CA_WEST_1&#x60;, &#x60;MX_CENTRAL_1&#x60;, and &#x60;GLOBAL&#x60;. | [optional] 
**Status** | Pointer to **string** | State of the Encryption At Rest private endpoint. Possible values are &#x60;INITIATING&#x60;, &#x60;PENDING_ACCEPTANCE&#x60;, &#x60;ACTIVE&#x60;, &#x60;FAILED&#x60;, &#x60;PENDING_RECREATION&#x60;, and &#x60;DELETING&#x60;. | [optional] [readonly] 
**PrivateEndpointConnectionName** | Pointer to **string** | Resource Id of the Aws Private Endpoint. | [optional] [readonly] 

## Methods

### NewEARPrivateEndpoint

`func NewEARPrivateEndpoint() *EARPrivateEndpoint`

NewEARPrivateEndpoint instantiates a new EARPrivateEndpoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEARPrivateEndpointWithDefaults

`func NewEARPrivateEndpointWithDefaults() *EARPrivateEndpoint`

NewEARPrivateEndpointWithDefaults instantiates a new EARPrivateEndpoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *EARPrivateEndpoint) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *EARPrivateEndpoint) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *EARPrivateEndpoint) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### HasCloudProvider

`func (o *EARPrivateEndpoint) HasCloudProvider() bool`

HasCloudProvider returns a boolean if a field has been set.

### SetCloudProviderNil

`func (o *EARPrivateEndpoint) SetCloudProviderNil()`

SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCloudProvider. Calling SetCloudProvider again clears the null override.

### GetErrorMessage

`func (o *EARPrivateEndpoint) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *EARPrivateEndpoint) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *EARPrivateEndpoint) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *EARPrivateEndpoint) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### SetErrorMessageNil

`func (o *EARPrivateEndpoint) SetErrorMessageNil()`

SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled, overriding any value previously set with SetErrorMessage. Calling SetErrorMessage again clears the null override.

### GetId

`func (o *EARPrivateEndpoint) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EARPrivateEndpoint) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EARPrivateEndpoint) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EARPrivateEndpoint) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *EARPrivateEndpoint) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetRegionName

`func (o *EARPrivateEndpoint) GetRegionName() string`

GetRegionName returns the RegionName field if non-nil, zero value otherwise.

### GetRegionNameOk

`func (o *EARPrivateEndpoint) GetRegionNameOk() (*string, bool)`

GetRegionNameOk returns a tuple with the RegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionName

`func (o *EARPrivateEndpoint) SetRegionName(v string)`

SetRegionName sets RegionName field to given value.

### HasRegionName

`func (o *EARPrivateEndpoint) HasRegionName() bool`

HasRegionName returns a boolean if a field has been set.

### SetRegionNameNil

`func (o *EARPrivateEndpoint) SetRegionNameNil()`

SetRegionNameNil sets RegionName to an explicit JSON null when marshaled, overriding any value previously set with SetRegionName. Calling SetRegionName again clears the null override.

### GetStatus

`func (o *EARPrivateEndpoint) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EARPrivateEndpoint) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EARPrivateEndpoint) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *EARPrivateEndpoint) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### SetStatusNil

`func (o *EARPrivateEndpoint) SetStatusNil()`

SetStatusNil sets Status to an explicit JSON null when marshaled, overriding any value previously set with SetStatus. Calling SetStatus again clears the null override.

### GetPrivateEndpointConnectionName

`func (o *EARPrivateEndpoint) GetPrivateEndpointConnectionName() string`

GetPrivateEndpointConnectionName returns the PrivateEndpointConnectionName field if non-nil, zero value otherwise.

### GetPrivateEndpointConnectionNameOk

`func (o *EARPrivateEndpoint) GetPrivateEndpointConnectionNameOk() (*string, bool)`

GetPrivateEndpointConnectionNameOk returns a tuple with the PrivateEndpointConnectionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivateEndpointConnectionName

`func (o *EARPrivateEndpoint) SetPrivateEndpointConnectionName(v string)`

SetPrivateEndpointConnectionName sets PrivateEndpointConnectionName field to given value.

### HasPrivateEndpointConnectionName

`func (o *EARPrivateEndpoint) HasPrivateEndpointConnectionName() bool`

HasPrivateEndpointConnectionName returns a boolean if a field has been set.

### SetPrivateEndpointConnectionNameNil

`func (o *EARPrivateEndpoint) SetPrivateEndpointConnectionNameNil()`

SetPrivateEndpointConnectionNameNil sets PrivateEndpointConnectionName to an explicit JSON null when marshaled, overriding any value previously set with SetPrivateEndpointConnectionName. Calling SetPrivateEndpointConnectionName again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


