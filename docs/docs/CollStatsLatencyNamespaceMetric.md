# CollStatsLatencyNamespaceMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricName** | **string** | Human-readable label that identifies this metric. Possible values are &#x60;READS_OPS&#x60;, &#x60;READS_LATENCY&#x60;, &#x60;AVERAGE_READS_LATENCY&#x60;, &#x60;READS_P50_VALUE&#x60;, &#x60;READS_P95_VALUE&#x60;, &#x60;READS_P99_VALUE&#x60;, &#x60;WRITES_OPS&#x60;, &#x60;WRITES_LATENCY&#x60;, &#x60;AVERAGE_WRITES_LATENCY&#x60;, &#x60;WRITES_P50_VALUE&#x60;, &#x60;WRITES_P95_VALUE&#x60;, &#x60;WRITES_P99_VALUE&#x60;, &#x60;COMMANDS_OPS&#x60;, &#x60;COMMANDS_LATENCY&#x60;, &#x60;AVERAGE_COMMANDS_LATENCY&#x60;, &#x60;COMMANDS_P50_VALUE&#x60;, &#x60;COMMANDS_P95_VALUE&#x60;, &#x60;COMMANDS_P99_VALUE&#x60;, &#x60;TOTAL_OPS&#x60;, &#x60;TOTAL_LATENCY&#x60;, &#x60;AVERAGE_TOTAL_OPS_LATENCY&#x60;, &#x60;TOTAL_OPS_P50_VALUE&#x60;, &#x60;TOTAL_OPS_P95_VALUE&#x60;, and &#x60;TOTAL_OPS_P99_VALUE&#x60;. | [readonly] 
**Units** | **string** | Unit of measurement that applies to this metric. Possible values are &#x60;MILLISECONDS&#x60;. | [readonly] 

## Methods

### NewCollStatsLatencyNamespaceMetric

`func NewCollStatsLatencyNamespaceMetric(metricName string, units string, ) *CollStatsLatencyNamespaceMetric`

NewCollStatsLatencyNamespaceMetric instantiates a new CollStatsLatencyNamespaceMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCollStatsLatencyNamespaceMetricWithDefaults

`func NewCollStatsLatencyNamespaceMetricWithDefaults() *CollStatsLatencyNamespaceMetric`

NewCollStatsLatencyNamespaceMetricWithDefaults instantiates a new CollStatsLatencyNamespaceMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricName

`func (o *CollStatsLatencyNamespaceMetric) GetMetricName() string`

GetMetricName returns the MetricName field if non-nil, zero value otherwise.

### GetMetricNameOk

`func (o *CollStatsLatencyNamespaceMetric) GetMetricNameOk() (*string, bool)`

GetMetricNameOk returns a tuple with the MetricName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricName

`func (o *CollStatsLatencyNamespaceMetric) SetMetricName(v string)`

SetMetricName sets MetricName field to given value.

### GetUnits

`func (o *CollStatsLatencyNamespaceMetric) GetUnits() string`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *CollStatsLatencyNamespaceMetric) GetUnitsOk() (*string, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *CollStatsLatencyNamespaceMetric) SetUnits(v string)`

SetUnits sets Units field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


