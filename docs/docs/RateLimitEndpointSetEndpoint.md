# RateLimitEndpointSetEndpoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Method** | Pointer to **string** | The HTTP method of the endpoint. Possible values are &#x60;GET&#x60;, &#x60;POST&#x60;, &#x60;PUT&#x60;, &#x60;DELETE&#x60;, and &#x60;PATCH&#x60;. | [optional] 
**Path** | Pointer to **string** | The URL path of the endpoint. | [optional] 

## Methods

### NewRateLimitEndpointSetEndpoint

`func NewRateLimitEndpointSetEndpoint() *RateLimitEndpointSetEndpoint`

NewRateLimitEndpointSetEndpoint instantiates a new RateLimitEndpointSetEndpoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRateLimitEndpointSetEndpointWithDefaults

`func NewRateLimitEndpointSetEndpointWithDefaults() *RateLimitEndpointSetEndpoint`

NewRateLimitEndpointSetEndpointWithDefaults instantiates a new RateLimitEndpointSetEndpoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMethod

`func (o *RateLimitEndpointSetEndpoint) GetMethod() string`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *RateLimitEndpointSetEndpoint) GetMethodOk() (*string, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *RateLimitEndpointSetEndpoint) SetMethod(v string)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *RateLimitEndpointSetEndpoint) HasMethod() bool`

HasMethod returns a boolean if a field has been set.

### SetMethodNil

`func (o *RateLimitEndpointSetEndpoint) SetMethodNil()`

SetMethodNil sets Method to an explicit JSON null when marshaled, overriding any value previously set with SetMethod. Calling SetMethod again clears the null override.

### GetPath

`func (o *RateLimitEndpointSetEndpoint) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *RateLimitEndpointSetEndpoint) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *RateLimitEndpointSetEndpoint) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *RateLimitEndpointSetEndpoint) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *RateLimitEndpointSetEndpoint) SetPathNil()`

SetPathNil sets Path to an explicit JSON null when marshaled, overriding any value previously set with SetPath. Calling SetPath again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


