// Code based on the AtlasAPI V2 OpenAPI file

package admin

// FTSMetric Measurement of one MongoDB Search status when MongoDB Atlas received this request.
type FTSMetric struct {
	// Human-readable label that identifies this MongoDB Search hardware, status, or index measurement. Possible values are `INDEX_SIZE_ON_DISK`, `NUMBER_OF_DELETES`, `NUMBER_OF_ERROR_QUERIES`, `NUMBER_OF_GETMORE_COMMANDS`, `NUMBER_OF_INDEX_FIELDS`, `NUMBER_OF_INSERTS`, `NUMBER_OF_SUCCESS_QUERIES`, `NUMBER_OF_UPDATES`, `REPLICATION_LAG`, `TOTAL_NUMBER_OF_QUERIES`, `FTS_DISK_USAGE`, `FTS_PROCESS_CPU_KERNEL`, `FTS_PROCESS_CPU_USER`, `FTS_PROCESS_NORMALIZED_CPU_KERNEL`, `FTS_PROCESS_NORMALIZED_CPU_USER`, `FTS_PROCESS_RESIDENT_MEMORY`, `FTS_PROCESS_SHARED_MEMORY`, `FTS_PROCESS_VIRTUAL_MEMORY`, `JVM_CURRENT_MEMORY`, `JVM_MAX_MEMORY`, and `PAGE_FAULTS`.
	// Read only field.
	MetricName string `json:"metricName"`
	// Unit of measurement that applies to this MongoDB Search metric. Possible values are `BYTES`, `BYTES_PER_SECOND`, `GIGABYTES`, `GIGABYTES_PER_HOUR`, `KILOBYTES`, `MEGABYTES`, `MEGABYTES_PER_SECOND`, `MILLISECONDS`, `MILLISECONDS_LOGSCALE`, `PERCENT`, `SCALAR`, `SCALAR_PER_SECOND`, and `SECONDS`.
	// Read only field.
	Units string `json:"units"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o FTSMetric) MarshalJSON() ([]byte, error) {
	type noMethod FTSMetric
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewFTSMetric instantiates a new FTSMetric object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewFTSMetric(metricName string, units string) *FTSMetric {
	this := FTSMetric{}
	this.MetricName = metricName
	this.Units = units
	return &this
}

// NewFTSMetricWithDefaults instantiates a new FTSMetric object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewFTSMetricWithDefaults() *FTSMetric {
	this := FTSMetric{}
	return &this
}

// GetMetricName returns the MetricName field value
func (o *FTSMetric) GetMetricName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.MetricName
}

// GetMetricNameOk returns a tuple with the MetricName field value
// and a boolean to check if the value has been set.
func (o *FTSMetric) GetMetricNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MetricName, true
}

// SetMetricName sets field value
func (o *FTSMetric) SetMetricName(v string) {
	o.MetricName = v
}

// GetUnits returns the Units field value
func (o *FTSMetric) GetUnits() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Units
}

// GetUnitsOk returns a tuple with the Units field value
// and a boolean to check if the value has been set.
func (o *FTSMetric) GetUnitsOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Units, true
}

// SetUnits sets field value
func (o *FTSMetric) SetUnits(v string) {
	o.Units = v
}
