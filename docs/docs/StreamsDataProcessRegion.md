# StreamsDataProcessRegion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | **string** | Human-readable label that identifies the cloud provider. Possible values are &#x60;AWS&#x60;, &#x60;GCP&#x60;, &#x60;AZURE&#x60;, &#x60;TENANT&#x60;, and &#x60;SERVERLESS&#x60;. | 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**Region** | **string** | Name of the cloud provider region hosting Atlas Stream Processing. Possible values are &#x60;SYDNEY_AUS&#x60;, &#x60;MUMBAI_IND&#x60;, &#x60;FRANKFURT_DEU&#x60;, &#x60;DUBLIN_IRL&#x60;, &#x60;LONDON_GBR&#x60;, &#x60;VIRGINIA_USA&#x60;, &#x60;OHIO_USA&#x60;, &#x60;OREGON_USA&#x60;, &#x60;SAOPAULO_BRA&#x60;, &#x60;MONTREAL_CAN&#x60;, &#x60;TOKYO_JPN&#x60;, &#x60;SINGAPORE_SGP&#x60;, &#x60;PARIS_FRA&#x60;, &#x60;SEOUL_KOR&#x60;, &#x60;eastus&#x60;, &#x60;westus&#x60;, &#x60;eastus2&#x60;, &#x60;westeurope&#x60;, &#x60;brazilsouth&#x60;, &#x60;australiaeast&#x60;, &#x60;northeurope&#x60;, &#x60;eastasia&#x60;, &#x60;southeastasia&#x60;, &#x60;US_CENTRAL1&#x60;, &#x60;EUROPE_WEST1&#x60;, &#x60;US_EAST4&#x60;, &#x60;US_WEST1&#x60;, and &#x60;ASIA_SOUTH1&#x60;. | 

## Methods

### NewStreamsDataProcessRegion

`func NewStreamsDataProcessRegion(cloudProvider string, region string, ) *StreamsDataProcessRegion`

NewStreamsDataProcessRegion instantiates a new StreamsDataProcessRegion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamsDataProcessRegionWithDefaults

`func NewStreamsDataProcessRegionWithDefaults() *StreamsDataProcessRegion`

NewStreamsDataProcessRegionWithDefaults instantiates a new StreamsDataProcessRegion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *StreamsDataProcessRegion) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *StreamsDataProcessRegion) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *StreamsDataProcessRegion) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### GetLinks

`func (o *StreamsDataProcessRegion) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *StreamsDataProcessRegion) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *StreamsDataProcessRegion) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *StreamsDataProcessRegion) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *StreamsDataProcessRegion) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetRegion

`func (o *StreamsDataProcessRegion) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *StreamsDataProcessRegion) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *StreamsDataProcessRegion) SetRegion(v string)`

SetRegion sets Region field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


