# QueryShapeUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** | The rejection status of a query shape. Use REJECTED to prevent the query shape from executing on the cluster, or UNREJECTED to allow it to execute. Possible values are &#x60;REJECTED&#x60; and &#x60;UNREJECTED&#x60;. | 

## Methods

### NewQueryShapeUpdateRequest

`func NewQueryShapeUpdateRequest(status string, ) *QueryShapeUpdateRequest`

NewQueryShapeUpdateRequest instantiates a new QueryShapeUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryShapeUpdateRequestWithDefaults

`func NewQueryShapeUpdateRequestWithDefaults() *QueryShapeUpdateRequest`

NewQueryShapeUpdateRequestWithDefaults instantiates a new QueryShapeUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *QueryShapeUpdateRequest) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *QueryShapeUpdateRequest) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *QueryShapeUpdateRequest) SetStatus(v string)`

SetStatus sets Status field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


