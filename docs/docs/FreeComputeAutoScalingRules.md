# FreeComputeAutoScalingRules

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MaxInstanceSize** | Pointer to **string** | Maximum instance size to which your cluster can automatically scale. Possible values are &#x60;M0&#x60;, &#x60;M2&#x60;, and &#x60;M5&#x60;. | [optional] 
**MinInstanceSize** | Pointer to **string** | Minimum instance size to which your cluster can automatically scale. Possible values are &#x60;M0&#x60;, &#x60;M2&#x60;, and &#x60;M5&#x60;. | [optional] 

## Methods

### NewFreeComputeAutoScalingRules

`func NewFreeComputeAutoScalingRules() *FreeComputeAutoScalingRules`

NewFreeComputeAutoScalingRules instantiates a new FreeComputeAutoScalingRules object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFreeComputeAutoScalingRulesWithDefaults

`func NewFreeComputeAutoScalingRulesWithDefaults() *FreeComputeAutoScalingRules`

NewFreeComputeAutoScalingRulesWithDefaults instantiates a new FreeComputeAutoScalingRules object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMaxInstanceSize

`func (o *FreeComputeAutoScalingRules) GetMaxInstanceSize() string`

GetMaxInstanceSize returns the MaxInstanceSize field if non-nil, zero value otherwise.

### GetMaxInstanceSizeOk

`func (o *FreeComputeAutoScalingRules) GetMaxInstanceSizeOk() (*string, bool)`

GetMaxInstanceSizeOk returns a tuple with the MaxInstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxInstanceSize

`func (o *FreeComputeAutoScalingRules) SetMaxInstanceSize(v string)`

SetMaxInstanceSize sets MaxInstanceSize field to given value.

### HasMaxInstanceSize

`func (o *FreeComputeAutoScalingRules) HasMaxInstanceSize() bool`

HasMaxInstanceSize returns a boolean if a field has been set.

### SetMaxInstanceSizeNil

`func (o *FreeComputeAutoScalingRules) SetMaxInstanceSizeNil()`

SetMaxInstanceSizeNil sets MaxInstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetMaxInstanceSize. Calling SetMaxInstanceSize again clears the null override.

### GetMinInstanceSize

`func (o *FreeComputeAutoScalingRules) GetMinInstanceSize() string`

GetMinInstanceSize returns the MinInstanceSize field if non-nil, zero value otherwise.

### GetMinInstanceSizeOk

`func (o *FreeComputeAutoScalingRules) GetMinInstanceSizeOk() (*string, bool)`

GetMinInstanceSizeOk returns a tuple with the MinInstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinInstanceSize

`func (o *FreeComputeAutoScalingRules) SetMinInstanceSize(v string)`

SetMinInstanceSize sets MinInstanceSize field to given value.

### HasMinInstanceSize

`func (o *FreeComputeAutoScalingRules) HasMinInstanceSize() bool`

HasMinInstanceSize returns a boolean if a field has been set.

### SetMinInstanceSizeNil

`func (o *FreeComputeAutoScalingRules) SetMinInstanceSizeNil()`

SetMinInstanceSizeNil sets MinInstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetMinInstanceSize. Calling SetMinInstanceSize again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


