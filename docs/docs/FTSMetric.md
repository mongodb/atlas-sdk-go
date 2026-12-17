# FTSMetric

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricName** | **string** | Human-readable label that identifies this MongoDB Search hardware, status, or index measurement. Possible values are &#x60;INDEX_SIZE_ON_DISK&#x60;, &#x60;NUMBER_OF_DELETES&#x60;, &#x60;NUMBER_OF_ERROR_QUERIES&#x60;, &#x60;NUMBER_OF_GETMORE_COMMANDS&#x60;, &#x60;NUMBER_OF_INDEX_FIELDS&#x60;, &#x60;NUMBER_OF_INSERTS&#x60;, &#x60;NUMBER_OF_SUCCESS_QUERIES&#x60;, &#x60;NUMBER_OF_UPDATES&#x60;, &#x60;REPLICATION_LAG&#x60;, &#x60;TOTAL_NUMBER_OF_QUERIES&#x60;, &#x60;FTS_DISK_USAGE&#x60;, &#x60;FTS_PROCESS_CPU_KERNEL&#x60;, &#x60;FTS_PROCESS_CPU_USER&#x60;, &#x60;FTS_PROCESS_NORMALIZED_CPU_KERNEL&#x60;, &#x60;FTS_PROCESS_NORMALIZED_CPU_USER&#x60;, &#x60;FTS_PROCESS_RESIDENT_MEMORY&#x60;, &#x60;FTS_PROCESS_SHARED_MEMORY&#x60;, &#x60;FTS_PROCESS_VIRTUAL_MEMORY&#x60;, &#x60;JVM_CURRENT_MEMORY&#x60;, &#x60;JVM_MAX_MEMORY&#x60;, and &#x60;PAGE_FAULTS&#x60;. | [readonly] 
**Units** | **string** | Unit of measurement that applies to this MongoDB Search metric. Possible values are &#x60;BYTES&#x60;, &#x60;BYTES_PER_SECOND&#x60;, &#x60;GIGABYTES&#x60;, &#x60;GIGABYTES_PER_HOUR&#x60;, &#x60;KILOBYTES&#x60;, &#x60;MEGABYTES&#x60;, &#x60;MEGABYTES_PER_SECOND&#x60;, &#x60;MILLISECONDS&#x60;, &#x60;MILLISECONDS_LOGSCALE&#x60;, &#x60;PERCENT&#x60;, &#x60;SCALAR&#x60;, &#x60;SCALAR_PER_SECOND&#x60;, and &#x60;SECONDS&#x60;. | [readonly] 

## Methods

### NewFTSMetric

`func NewFTSMetric(metricName string, units string, ) *FTSMetric`

NewFTSMetric instantiates a new FTSMetric object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFTSMetricWithDefaults

`func NewFTSMetricWithDefaults() *FTSMetric`

NewFTSMetricWithDefaults instantiates a new FTSMetric object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricName

`func (o *FTSMetric) GetMetricName() string`

GetMetricName returns the MetricName field if non-nil, zero value otherwise.

### GetMetricNameOk

`func (o *FTSMetric) GetMetricNameOk() (*string, bool)`

GetMetricNameOk returns a tuple with the MetricName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricName

`func (o *FTSMetric) SetMetricName(v string)`

SetMetricName sets MetricName field to given value.

### GetUnits

`func (o *FTSMetric) GetUnits() string`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *FTSMetric) GetUnitsOk() (*string, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *FTSMetric) SetUnits(v string)`

SetUnits sets Units field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


