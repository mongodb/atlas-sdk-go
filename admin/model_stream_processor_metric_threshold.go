// Code based on the AtlasAPI V2 OpenAPI file

package admin

// StreamProcessorMetricThreshold Threshold for the metric that, when exceeded, triggers an alert. The metric threshold pertains to event types which reflects changes of measurements and metrics in stream processors.
type StreamProcessorMetricThreshold struct {
	// Human-readable label that identifies the metric against which MongoDB Cloud checks the configured `metricThreshold.threshold`.
	MetricName *string `json:"metricName,omitempty"`
	// MongoDB Cloud computes the current metric value as an average. Possible values are `AVERAGE`.
	Mode *string `json:"mode,omitempty"`
	// Comparison operator to apply when checking the current metric value. Possible values are `LESS_THAN` and `GREATER_THAN`.
	Operator *string `json:"operator,omitempty"`
	// Value of metric that, when exceeded, triggers an alert.
	Threshold *float64 `json:"threshold,omitempty"`
	// Element used to express the quantity. This can be an element of time, storage capacity, and the like. Possible values are `RAW`.
	Units *string `json:"units,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o StreamProcessorMetricThreshold) MarshalJSON() ([]byte, error) {
	type noMethod StreamProcessorMetricThreshold
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewStreamProcessorMetricThreshold instantiates a new StreamProcessorMetricThreshold object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewStreamProcessorMetricThreshold() *StreamProcessorMetricThreshold {
	this := StreamProcessorMetricThreshold{}
	var units string = "RAW"
	this.Units = &units
	return &this
}

// NewStreamProcessorMetricThresholdWithDefaults instantiates a new StreamProcessorMetricThreshold object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewStreamProcessorMetricThresholdWithDefaults() *StreamProcessorMetricThreshold {
	this := StreamProcessorMetricThreshold{}
	var units string = "RAW"
	this.Units = &units
	return &this
}

// GetMetricName returns the MetricName field value if set, zero value otherwise
func (o *StreamProcessorMetricThreshold) GetMetricName() string {
	if o == nil || IsNil(o.MetricName) {
		var ret string
		return ret
	}
	return *o.MetricName
}

// GetMetricNameOk returns a tuple with the MetricName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamProcessorMetricThreshold) GetMetricNameOk() (*string, bool) {
	if o == nil || IsNil(o.MetricName) {
		return nil, false
	}

	return o.MetricName, true
}

// HasMetricName returns a boolean if a field has been set.
func (o *StreamProcessorMetricThreshold) HasMetricName() bool {
	if o != nil && !IsNil(o.MetricName) {
		return true
	}

	return false
}

// SetMetricName gets a reference to the given string and assigns it to the MetricName field.
func (o *StreamProcessorMetricThreshold) SetMetricName(v string) {
	o.MetricName = &v
	o.NullFields = removeNullField(o.NullFields, "MetricName")
}

// SetMetricNameNil sets MetricName to an explicit JSON null when marshaled.
func (o *StreamProcessorMetricThreshold) SetMetricNameNil() {
	o.MetricName = nil
	o.NullFields = addNullField(o.NullFields, "MetricName")
}

// GetMode returns the Mode field value if set, zero value otherwise
func (o *StreamProcessorMetricThreshold) GetMode() string {
	if o == nil || IsNil(o.Mode) {
		var ret string
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamProcessorMetricThreshold) GetModeOk() (*string, bool) {
	if o == nil || IsNil(o.Mode) {
		return nil, false
	}

	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *StreamProcessorMetricThreshold) HasMode() bool {
	if o != nil && !IsNil(o.Mode) {
		return true
	}

	return false
}

// SetMode gets a reference to the given string and assigns it to the Mode field.
func (o *StreamProcessorMetricThreshold) SetMode(v string) {
	o.Mode = &v
	o.NullFields = removeNullField(o.NullFields, "Mode")
}

// SetModeNil sets Mode to an explicit JSON null when marshaled.
func (o *StreamProcessorMetricThreshold) SetModeNil() {
	o.Mode = nil
	o.NullFields = addNullField(o.NullFields, "Mode")
}

// GetOperator returns the Operator field value if set, zero value otherwise
func (o *StreamProcessorMetricThreshold) GetOperator() string {
	if o == nil || IsNil(o.Operator) {
		var ret string
		return ret
	}
	return *o.Operator
}

// GetOperatorOk returns a tuple with the Operator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamProcessorMetricThreshold) GetOperatorOk() (*string, bool) {
	if o == nil || IsNil(o.Operator) {
		return nil, false
	}

	return o.Operator, true
}

// HasOperator returns a boolean if a field has been set.
func (o *StreamProcessorMetricThreshold) HasOperator() bool {
	if o != nil && !IsNil(o.Operator) {
		return true
	}

	return false
}

// SetOperator gets a reference to the given string and assigns it to the Operator field.
func (o *StreamProcessorMetricThreshold) SetOperator(v string) {
	o.Operator = &v
	o.NullFields = removeNullField(o.NullFields, "Operator")
}

// SetOperatorNil sets Operator to an explicit JSON null when marshaled.
func (o *StreamProcessorMetricThreshold) SetOperatorNil() {
	o.Operator = nil
	o.NullFields = addNullField(o.NullFields, "Operator")
}

// GetThreshold returns the Threshold field value if set, zero value otherwise
func (o *StreamProcessorMetricThreshold) GetThreshold() float64 {
	if o == nil || IsNil(o.Threshold) {
		var ret float64
		return ret
	}
	return *o.Threshold
}

// GetThresholdOk returns a tuple with the Threshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamProcessorMetricThreshold) GetThresholdOk() (*float64, bool) {
	if o == nil || IsNil(o.Threshold) {
		return nil, false
	}

	return o.Threshold, true
}

// HasThreshold returns a boolean if a field has been set.
func (o *StreamProcessorMetricThreshold) HasThreshold() bool {
	if o != nil && !IsNil(o.Threshold) {
		return true
	}

	return false
}

// SetThreshold gets a reference to the given float64 and assigns it to the Threshold field.
func (o *StreamProcessorMetricThreshold) SetThreshold(v float64) {
	o.Threshold = &v
	o.NullFields = removeNullField(o.NullFields, "Threshold")
}

// SetThresholdNil sets Threshold to an explicit JSON null when marshaled.
func (o *StreamProcessorMetricThreshold) SetThresholdNil() {
	o.Threshold = nil
	o.NullFields = addNullField(o.NullFields, "Threshold")
}

// GetUnits returns the Units field value if set, zero value otherwise
func (o *StreamProcessorMetricThreshold) GetUnits() string {
	if o == nil || IsNil(o.Units) {
		var ret string
		return ret
	}
	return *o.Units
}

// GetUnitsOk returns a tuple with the Units field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamProcessorMetricThreshold) GetUnitsOk() (*string, bool) {
	if o == nil || IsNil(o.Units) {
		return nil, false
	}

	return o.Units, true
}

// HasUnits returns a boolean if a field has been set.
func (o *StreamProcessorMetricThreshold) HasUnits() bool {
	if o != nil && !IsNil(o.Units) {
		return true
	}

	return false
}

// SetUnits gets a reference to the given string and assigns it to the Units field.
func (o *StreamProcessorMetricThreshold) SetUnits(v string) {
	o.Units = &v
	o.NullFields = removeNullField(o.NullFields, "Units")
}

// SetUnitsNil sets Units to an explicit JSON null when marshaled.
func (o *StreamProcessorMetricThreshold) SetUnitsNil() {
	o.Units = nil
	o.NullFields = addNullField(o.NullFields, "Units")
}
