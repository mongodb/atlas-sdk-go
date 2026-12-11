# StreamProcessorMetricThreshold

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricName** | Pointer to **string** | Human-readable label that identifies the metric against which MongoDB Cloud checks the configured &#x60;metricThreshold.threshold&#x60;. | [optional] 
**Mode** | Pointer to **string** | MongoDB Cloud computes the current metric value as an average. Possible values are &#x60;AVERAGE&#x60;. | [optional] 
**Operator** | Pointer to **string** | Comparison operator to apply when checking the current metric value. Possible values are &#x60;LESS_THAN&#x60; and &#x60;GREATER_THAN&#x60;. | [optional] 
**Threshold** | Pointer to **float64** | Value of metric that, when exceeded, triggers an alert. | [optional] 
**Units** | Pointer to **string** | Element used to express the quantity. This can be an element of time, storage capacity, and the like. Possible values are &#x60;RAW&#x60;. | [optional] [default to "RAW"]

## Methods

### NewStreamProcessorMetricThreshold

`func NewStreamProcessorMetricThreshold() *StreamProcessorMetricThreshold`

NewStreamProcessorMetricThreshold instantiates a new StreamProcessorMetricThreshold object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamProcessorMetricThresholdWithDefaults

`func NewStreamProcessorMetricThresholdWithDefaults() *StreamProcessorMetricThreshold`

NewStreamProcessorMetricThresholdWithDefaults instantiates a new StreamProcessorMetricThreshold object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricName

`func (o *StreamProcessorMetricThreshold) GetMetricName() string`

GetMetricName returns the MetricName field if non-nil, zero value otherwise.

### GetMetricNameOk

`func (o *StreamProcessorMetricThreshold) GetMetricNameOk() (*string, bool)`

GetMetricNameOk returns a tuple with the MetricName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricName

`func (o *StreamProcessorMetricThreshold) SetMetricName(v string)`

SetMetricName sets MetricName field to given value.

### HasMetricName

`func (o *StreamProcessorMetricThreshold) HasMetricName() bool`

HasMetricName returns a boolean if a field has been set.

### SetMetricNameNil

`func (o *StreamProcessorMetricThreshold) SetMetricNameNil()`

SetMetricNameNil sets MetricName to an explicit JSON null when marshaled, overriding any value previously set with SetMetricName. Calling SetMetricName again clears the null override.

### GetMode

`func (o *StreamProcessorMetricThreshold) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *StreamProcessorMetricThreshold) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *StreamProcessorMetricThreshold) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *StreamProcessorMetricThreshold) HasMode() bool`

HasMode returns a boolean if a field has been set.

### SetModeNil

`func (o *StreamProcessorMetricThreshold) SetModeNil()`

SetModeNil sets Mode to an explicit JSON null when marshaled, overriding any value previously set with SetMode. Calling SetMode again clears the null override.

### GetOperator

`func (o *StreamProcessorMetricThreshold) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *StreamProcessorMetricThreshold) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *StreamProcessorMetricThreshold) SetOperator(v string)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *StreamProcessorMetricThreshold) HasOperator() bool`

HasOperator returns a boolean if a field has been set.

### SetOperatorNil

`func (o *StreamProcessorMetricThreshold) SetOperatorNil()`

SetOperatorNil sets Operator to an explicit JSON null when marshaled, overriding any value previously set with SetOperator. Calling SetOperator again clears the null override.

### GetThreshold

`func (o *StreamProcessorMetricThreshold) GetThreshold() float64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *StreamProcessorMetricThreshold) GetThresholdOk() (*float64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *StreamProcessorMetricThreshold) SetThreshold(v float64)`

SetThreshold sets Threshold field to given value.

### HasThreshold

`func (o *StreamProcessorMetricThreshold) HasThreshold() bool`

HasThreshold returns a boolean if a field has been set.

### SetThresholdNil

`func (o *StreamProcessorMetricThreshold) SetThresholdNil()`

SetThresholdNil sets Threshold to an explicit JSON null when marshaled, overriding any value previously set with SetThreshold. Calling SetThreshold again clears the null override.

### GetUnits

`func (o *StreamProcessorMetricThreshold) GetUnits() string`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *StreamProcessorMetricThreshold) GetUnitsOk() (*string, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *StreamProcessorMetricThreshold) SetUnits(v string)`

SetUnits sets Units field to given value.

### HasUnits

`func (o *StreamProcessorMetricThreshold) HasUnits() bool`

HasUnits returns a boolean if a field has been set.

### SetUnitsNil

`func (o *StreamProcessorMetricThreshold) SetUnitsNil()`

SetUnitsNil sets Units to an explicit JSON null when marshaled, overriding any value previously set with SetUnits. Calling SetUnits again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


