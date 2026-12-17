// Code based on the AtlasAPI V2 OpenAPI file

package admin

// StreamsStartProcessorFailover Failover options for starting a stream processor.
type StreamsStartProcessorFailover struct {
	// Deprecated: use the top-level `resumeFromCheckpoint` field set to `false` instead. If true, clears the checkpoint so the failover processor does not resume from it. Applies only to FORCED failover; clearing may cause duplicate or missing records in the output. If `resumeFromCheckpoint` is also set, it takes precedence; `resumeFromCheckpoint: true` together with `clearCheckpoint: true` on a FORCED failover is rejected as a conflict.
	// Deprecated
	ClearCheckpoint *bool `json:"clearCheckpoint,omitempty"`
	// If true, simulates the operation without making any changes.
	DryRun *bool `json:"dryRun,omitempty"`
	// Strategy for the processor: GRACEFUL - attempt to stop the processor, error if processor cannot be stopped. if stop was successful, start the processor in the new region with the latest checkpoint.  FORCED - attempt to stop the processor, proceed to starting the processor in the new region with checkpoints disabled regardless of whether or not the stop succeeds. Possible values are `GRACEFUL` and `FORCED`.
	Mode *string `json:"mode,omitempty"`
	// Cloud provider region where the stream processor should be started in failover mode. The region must be a valid region for the stream processor's cloud provider and must be included in the tenant's configured failover regions, or it may be the tenant's default (primary) region.
	Region string `json:"region"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o StreamsStartProcessorFailover) MarshalJSON() ([]byte, error) {
	type noMethod StreamsStartProcessorFailover
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewStreamsStartProcessorFailover instantiates a new StreamsStartProcessorFailover object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewStreamsStartProcessorFailover(region string) *StreamsStartProcessorFailover {
	this := StreamsStartProcessorFailover{}
	this.Region = region
	return &this
}

// NewStreamsStartProcessorFailoverWithDefaults instantiates a new StreamsStartProcessorFailover object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewStreamsStartProcessorFailoverWithDefaults() *StreamsStartProcessorFailover {
	this := StreamsStartProcessorFailover{}
	return &this
}

// GetClearCheckpoint returns the ClearCheckpoint field value if set, zero value otherwise
// Deprecated
func (o *StreamsStartProcessorFailover) GetClearCheckpoint() bool {
	if o == nil || IsNil(o.ClearCheckpoint) {
		var ret bool
		return ret
	}
	return *o.ClearCheckpoint
}

// GetClearCheckpointOk returns a tuple with the ClearCheckpoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *StreamsStartProcessorFailover) GetClearCheckpointOk() (*bool, bool) {
	if o == nil || IsNil(o.ClearCheckpoint) {
		return nil, false
	}

	return o.ClearCheckpoint, true
}

// HasClearCheckpoint returns a boolean if a field has been set.
func (o *StreamsStartProcessorFailover) HasClearCheckpoint() bool {
	if o != nil && !IsNil(o.ClearCheckpoint) {
		return true
	}

	return false
}

// SetClearCheckpoint gets a reference to the given bool and assigns it to the ClearCheckpoint field.
// Deprecated
func (o *StreamsStartProcessorFailover) SetClearCheckpoint(v bool) {
	o.ClearCheckpoint = &v
	o.NullFields = removeNullField(o.NullFields, "ClearCheckpoint")
}

// SetClearCheckpointNil sets ClearCheckpoint to an explicit JSON null when marshaled.
func (o *StreamsStartProcessorFailover) SetClearCheckpointNil() {
	o.ClearCheckpoint = nil
	o.NullFields = addNullField(o.NullFields, "ClearCheckpoint")
}

// GetDryRun returns the DryRun field value if set, zero value otherwise
func (o *StreamsStartProcessorFailover) GetDryRun() bool {
	if o == nil || IsNil(o.DryRun) {
		var ret bool
		return ret
	}
	return *o.DryRun
}

// GetDryRunOk returns a tuple with the DryRun field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsStartProcessorFailover) GetDryRunOk() (*bool, bool) {
	if o == nil || IsNil(o.DryRun) {
		return nil, false
	}

	return o.DryRun, true
}

// HasDryRun returns a boolean if a field has been set.
func (o *StreamsStartProcessorFailover) HasDryRun() bool {
	if o != nil && !IsNil(o.DryRun) {
		return true
	}

	return false
}

// SetDryRun gets a reference to the given bool and assigns it to the DryRun field.
func (o *StreamsStartProcessorFailover) SetDryRun(v bool) {
	o.DryRun = &v
	o.NullFields = removeNullField(o.NullFields, "DryRun")
}

// SetDryRunNil sets DryRun to an explicit JSON null when marshaled.
func (o *StreamsStartProcessorFailover) SetDryRunNil() {
	o.DryRun = nil
	o.NullFields = addNullField(o.NullFields, "DryRun")
}

// GetMode returns the Mode field value if set, zero value otherwise
func (o *StreamsStartProcessorFailover) GetMode() string {
	if o == nil || IsNil(o.Mode) {
		var ret string
		return ret
	}
	return *o.Mode
}

// GetModeOk returns a tuple with the Mode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsStartProcessorFailover) GetModeOk() (*string, bool) {
	if o == nil || IsNil(o.Mode) {
		return nil, false
	}

	return o.Mode, true
}

// HasMode returns a boolean if a field has been set.
func (o *StreamsStartProcessorFailover) HasMode() bool {
	if o != nil && !IsNil(o.Mode) {
		return true
	}

	return false
}

// SetMode gets a reference to the given string and assigns it to the Mode field.
func (o *StreamsStartProcessorFailover) SetMode(v string) {
	o.Mode = &v
	o.NullFields = removeNullField(o.NullFields, "Mode")
}

// SetModeNil sets Mode to an explicit JSON null when marshaled.
func (o *StreamsStartProcessorFailover) SetModeNil() {
	o.Mode = nil
	o.NullFields = addNullField(o.NullFields, "Mode")
}

// GetRegion returns the Region field value
func (o *StreamsStartProcessorFailover) GetRegion() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Region
}

// GetRegionOk returns a tuple with the Region field value
// and a boolean to check if the value has been set.
func (o *StreamsStartProcessorFailover) GetRegionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Region, true
}

// SetRegion sets field value
func (o *StreamsStartProcessorFailover) SetRegion(v string) {
	o.Region = v
}
