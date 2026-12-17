# CreateDataProcessRegion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Human-readable label that identifies the Cloud service provider where you wish to store your archived data. &#x60;AZURE&#x60; or &#x60;GCP&#x60; may be selected only if it is the Cloud service provider for the cluster and no archives for any other cloud provider have been created for the cluster. Additional possible values are &#x60;AWS&#x60;. | [optional] 
**Region** | Pointer to **string** | Human-readable label that identifies the geographic location of the region where you wish to store your archived data. Possible values are &#x60;US_EAST_1&#x60;, &#x60;US_WEST_2&#x60;, &#x60;SA_EAST_1&#x60;, &#x60;EU_WEST_1&#x60;, &#x60;EU_WEST_2&#x60;, &#x60;EU_CENTRAL_1&#x60;, &#x60;AP_SOUTH_1&#x60;, &#x60;AP_SOUTHEAST_1&#x60;, &#x60;AP_SOUTHEAST_2&#x60;, &#x60;AP_NORTHEAST_2&#x60;, &#x60;US_EAST_2&#x60;, &#x60;EUROPE_WEST&#x60;, &#x60;BRAZIL_SOUTH&#x60;, &#x60;CENTRAL_US&#x60;, and &#x60;WESTERN_EUROPE&#x60;. | [optional] 

## Methods

### NewCreateDataProcessRegion

`func NewCreateDataProcessRegion() *CreateDataProcessRegion`

NewCreateDataProcessRegion instantiates a new CreateDataProcessRegion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateDataProcessRegionWithDefaults

`func NewCreateDataProcessRegionWithDefaults() *CreateDataProcessRegion`

NewCreateDataProcessRegionWithDefaults instantiates a new CreateDataProcessRegion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *CreateDataProcessRegion) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *CreateDataProcessRegion) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *CreateDataProcessRegion) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### HasCloudProvider

`func (o *CreateDataProcessRegion) HasCloudProvider() bool`

HasCloudProvider returns a boolean if a field has been set.

### SetCloudProviderNil

`func (o *CreateDataProcessRegion) SetCloudProviderNil()`

SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCloudProvider. Calling SetCloudProvider again clears the null override.

### GetRegion

`func (o *CreateDataProcessRegion) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *CreateDataProcessRegion) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *CreateDataProcessRegion) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *CreateDataProcessRegion) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *CreateDataProcessRegion) SetRegionNil()`

SetRegionNil sets Region to an explicit JSON null when marshaled, overriding any value previously set with SetRegion. Calling SetRegion again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


