// Code based on the AtlasAPI V2 OpenAPI file

package admin

// CollStatsLatencyNamespaceMetric Coll Stats Latency metric name and its unit of measurement.
type CollStatsLatencyNamespaceMetric struct {
	// Human-readable label that identifies this metric. Possible values are `READS_OPS`, `READS_LATENCY`, `AVERAGE_READS_LATENCY`, `READS_P50_VALUE`, `READS_P95_VALUE`, `READS_P99_VALUE`, `WRITES_OPS`, `WRITES_LATENCY`, `AVERAGE_WRITES_LATENCY`, `WRITES_P50_VALUE`, `WRITES_P95_VALUE`, `WRITES_P99_VALUE`, `COMMANDS_OPS`, `COMMANDS_LATENCY`, `AVERAGE_COMMANDS_LATENCY`, `COMMANDS_P50_VALUE`, `COMMANDS_P95_VALUE`, `COMMANDS_P99_VALUE`, `TOTAL_OPS`, `TOTAL_LATENCY`, `AVERAGE_TOTAL_OPS_LATENCY`, `TOTAL_OPS_P50_VALUE`, `TOTAL_OPS_P95_VALUE`, and `TOTAL_OPS_P99_VALUE`.
	// Read only field.
	MetricName string `json:"metricName"`
	// Unit of measurement that applies to this metric. Possible values are `MILLISECONDS`.
	// Read only field.
	Units string `json:"units"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o CollStatsLatencyNamespaceMetric) MarshalJSON() ([]byte, error) {
	type noMethod CollStatsLatencyNamespaceMetric
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewCollStatsLatencyNamespaceMetric instantiates a new CollStatsLatencyNamespaceMetric object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCollStatsLatencyNamespaceMetric(metricName string, units string) *CollStatsLatencyNamespaceMetric {
	this := CollStatsLatencyNamespaceMetric{}
	this.MetricName = metricName
	this.Units = units
	return &this
}

// NewCollStatsLatencyNamespaceMetricWithDefaults instantiates a new CollStatsLatencyNamespaceMetric object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCollStatsLatencyNamespaceMetricWithDefaults() *CollStatsLatencyNamespaceMetric {
	this := CollStatsLatencyNamespaceMetric{}
	return &this
}

// GetMetricName returns the MetricName field value
func (o *CollStatsLatencyNamespaceMetric) GetMetricName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.MetricName
}

// GetMetricNameOk returns a tuple with the MetricName field value
// and a boolean to check if the value has been set.
func (o *CollStatsLatencyNamespaceMetric) GetMetricNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MetricName, true
}

// SetMetricName sets field value
func (o *CollStatsLatencyNamespaceMetric) SetMetricName(v string) {
	o.MetricName = v
}

// GetUnits returns the Units field value
func (o *CollStatsLatencyNamespaceMetric) GetUnits() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Units
}

// GetUnitsOk returns a tuple with the Units field value
// and a boolean to check if the value has been set.
func (o *CollStatsLatencyNamespaceMetric) GetUnitsOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Units, true
}

// SetUnits sets field value
func (o *CollStatsLatencyNamespaceMetric) SetUnits(v string) {
	o.Units = v
}
