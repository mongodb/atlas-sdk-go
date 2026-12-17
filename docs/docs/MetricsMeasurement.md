# MetricsMeasurement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataPoints** | Pointer to [**[]MetricDataPoint**](MetricDataPoint.md) | List that contains the value of, and metadata provided for, one data point generated at a particular moment in time. If no data point exists for a particular moment in time, the &#x60;value&#x60; parameter returns &#x60;null&#x60;. | [optional] [readonly] 
**Name** | Pointer to **string** | Human-readable label of the measurement that this data point covers. | [optional] [readonly] 
**Units** | Pointer to **string** | Element used to quantify the measurement. The resource returns units of throughput, storage, and time. Possible values are &#x60;BYTES&#x60;, &#x60;BYTES_PER_SECOND&#x60;, &#x60;GIGABYTES&#x60;, &#x60;GIGABYTES_PER_HOUR&#x60;, &#x60;MEGABYTES_PER_SECOND&#x60;, &#x60;MICROSECONDS&#x60;, &#x60;MILLISECONDS&#x60;, &#x60;PERCENT&#x60;, &#x60;SCALAR&#x60;, and &#x60;SCALAR_PER_SECOND&#x60;. | [optional] [readonly] 

## Methods

### NewMetricsMeasurement

`func NewMetricsMeasurement() *MetricsMeasurement`

NewMetricsMeasurement instantiates a new MetricsMeasurement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricsMeasurementWithDefaults

`func NewMetricsMeasurementWithDefaults() *MetricsMeasurement`

NewMetricsMeasurementWithDefaults instantiates a new MetricsMeasurement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataPoints

`func (o *MetricsMeasurement) GetDataPoints() []MetricDataPoint`

GetDataPoints returns the DataPoints field if non-nil, zero value otherwise.

### GetDataPointsOk

`func (o *MetricsMeasurement) GetDataPointsOk() (*[]MetricDataPoint, bool)`

GetDataPointsOk returns a tuple with the DataPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataPoints

`func (o *MetricsMeasurement) SetDataPoints(v []MetricDataPoint)`

SetDataPoints sets DataPoints field to given value.

### HasDataPoints

`func (o *MetricsMeasurement) HasDataPoints() bool`

HasDataPoints returns a boolean if a field has been set.

### SetDataPointsNil

`func (o *MetricsMeasurement) SetDataPointsNil()`

SetDataPointsNil sets DataPoints to an explicit JSON null when marshaled, overriding any value previously set with SetDataPoints. Calling SetDataPoints again clears the null override.

### GetName

`func (o *MetricsMeasurement) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MetricsMeasurement) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MetricsMeasurement) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MetricsMeasurement) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *MetricsMeasurement) SetNameNil()`

SetNameNil sets Name to an explicit JSON null when marshaled, overriding any value previously set with SetName. Calling SetName again clears the null override.

### GetUnits

`func (o *MetricsMeasurement) GetUnits() string`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *MetricsMeasurement) GetUnitsOk() (*string, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *MetricsMeasurement) SetUnits(v string)`

SetUnits sets Units field to given value.

### HasUnits

`func (o *MetricsMeasurement) HasUnits() bool`

HasUnits returns a boolean if a field has been set.

### SetUnitsNil

`func (o *MetricsMeasurement) SetUnitsNil()`

SetUnitsNil sets Units to an explicit JSON null when marshaled, overriding any value previously set with SetUnits. Calling SetUnits again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


