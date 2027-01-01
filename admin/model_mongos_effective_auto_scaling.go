// Code based on the AtlasAPI V2 OpenAPI file

package admin

// MongosEffectiveAutoScaling Autoscaling configuration in effect for the dedicated mongos tier. Resolves the defaults omitted from `autoScaling`.
type MongosEffectiveAutoScaling struct {
	// Maximum instance size the tier may scale up to (for example, `M80`).
	MaxInstanceSize *string `json:"maxInstanceSize,omitempty"`
	// Minimum instance size the tier may scale down to (for example, `M40`).
	MinInstanceSize *string `json:"minInstanceSize,omitempty"`
	// Utilization, from 0 to 1, of CPU and connections below which the tier scales down. Defaults to `0.40`.
	ScaleDownThreshold *float64 `json:"scaleDownThreshold,omitempty"`
	// Utilization, from 0 to 1, of CPU or connections above which the tier scales up. Defaults to `0.75`.
	ScaleUpThreshold *float64 `json:"scaleUpThreshold,omitempty"`
	// Controls both vertical and horizontal autoscaling. Accepted values are `AUTO` and `DISABLED`. Defaults to `AUTO`.
	ScalingMode *string `json:"scalingMode,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o MongosEffectiveAutoScaling) MarshalJSON() ([]byte, error) {
	type noMethod MongosEffectiveAutoScaling
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewMongosEffectiveAutoScaling instantiates a new MongosEffectiveAutoScaling object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMongosEffectiveAutoScaling() *MongosEffectiveAutoScaling {
	this := MongosEffectiveAutoScaling{}
	var scalingMode string = "AUTO"
	this.ScalingMode = &scalingMode
	return &this
}

// NewMongosEffectiveAutoScalingWithDefaults instantiates a new MongosEffectiveAutoScaling object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMongosEffectiveAutoScalingWithDefaults() *MongosEffectiveAutoScaling {
	this := MongosEffectiveAutoScaling{}
	var scalingMode string = "AUTO"
	this.ScalingMode = &scalingMode
	return &this
}

// GetMaxInstanceSize returns the MaxInstanceSize field value if set, zero value otherwise
func (o *MongosEffectiveAutoScaling) GetMaxInstanceSize() string {
	if o == nil || IsNil(o.MaxInstanceSize) {
		var ret string
		return ret
	}
	return *o.MaxInstanceSize
}

// GetMaxInstanceSizeOk returns a tuple with the MaxInstanceSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosEffectiveAutoScaling) GetMaxInstanceSizeOk() (*string, bool) {
	if o == nil || IsNil(o.MaxInstanceSize) {
		return nil, false
	}

	return o.MaxInstanceSize, true
}

// HasMaxInstanceSize returns a boolean if a field has been set.
func (o *MongosEffectiveAutoScaling) HasMaxInstanceSize() bool {
	if o != nil && !IsNil(o.MaxInstanceSize) {
		return true
	}

	return false
}

// SetMaxInstanceSize gets a reference to the given string and assigns it to the MaxInstanceSize field.
func (o *MongosEffectiveAutoScaling) SetMaxInstanceSize(v string) {
	o.MaxInstanceSize = &v
	o.NullFields = removeNullField(o.NullFields, "MaxInstanceSize")
}

// SetMaxInstanceSizeNil sets MaxInstanceSize to an explicit JSON null when marshaled.
func (o *MongosEffectiveAutoScaling) SetMaxInstanceSizeNil() {
	o.MaxInstanceSize = nil
	o.NullFields = addNullField(o.NullFields, "MaxInstanceSize")
}

// GetMinInstanceSize returns the MinInstanceSize field value if set, zero value otherwise
func (o *MongosEffectiveAutoScaling) GetMinInstanceSize() string {
	if o == nil || IsNil(o.MinInstanceSize) {
		var ret string
		return ret
	}
	return *o.MinInstanceSize
}

// GetMinInstanceSizeOk returns a tuple with the MinInstanceSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosEffectiveAutoScaling) GetMinInstanceSizeOk() (*string, bool) {
	if o == nil || IsNil(o.MinInstanceSize) {
		return nil, false
	}

	return o.MinInstanceSize, true
}

// HasMinInstanceSize returns a boolean if a field has been set.
func (o *MongosEffectiveAutoScaling) HasMinInstanceSize() bool {
	if o != nil && !IsNil(o.MinInstanceSize) {
		return true
	}

	return false
}

// SetMinInstanceSize gets a reference to the given string and assigns it to the MinInstanceSize field.
func (o *MongosEffectiveAutoScaling) SetMinInstanceSize(v string) {
	o.MinInstanceSize = &v
	o.NullFields = removeNullField(o.NullFields, "MinInstanceSize")
}

// SetMinInstanceSizeNil sets MinInstanceSize to an explicit JSON null when marshaled.
func (o *MongosEffectiveAutoScaling) SetMinInstanceSizeNil() {
	o.MinInstanceSize = nil
	o.NullFields = addNullField(o.NullFields, "MinInstanceSize")
}

// GetScaleDownThreshold returns the ScaleDownThreshold field value if set, zero value otherwise
func (o *MongosEffectiveAutoScaling) GetScaleDownThreshold() float64 {
	if o == nil || IsNil(o.ScaleDownThreshold) {
		var ret float64
		return ret
	}
	return *o.ScaleDownThreshold
}

// GetScaleDownThresholdOk returns a tuple with the ScaleDownThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosEffectiveAutoScaling) GetScaleDownThresholdOk() (*float64, bool) {
	if o == nil || IsNil(o.ScaleDownThreshold) {
		return nil, false
	}

	return o.ScaleDownThreshold, true
}

// HasScaleDownThreshold returns a boolean if a field has been set.
func (o *MongosEffectiveAutoScaling) HasScaleDownThreshold() bool {
	if o != nil && !IsNil(o.ScaleDownThreshold) {
		return true
	}

	return false
}

// SetScaleDownThreshold gets a reference to the given float64 and assigns it to the ScaleDownThreshold field.
func (o *MongosEffectiveAutoScaling) SetScaleDownThreshold(v float64) {
	o.ScaleDownThreshold = &v
	o.NullFields = removeNullField(o.NullFields, "ScaleDownThreshold")
}

// SetScaleDownThresholdNil sets ScaleDownThreshold to an explicit JSON null when marshaled.
func (o *MongosEffectiveAutoScaling) SetScaleDownThresholdNil() {
	o.ScaleDownThreshold = nil
	o.NullFields = addNullField(o.NullFields, "ScaleDownThreshold")
}

// GetScaleUpThreshold returns the ScaleUpThreshold field value if set, zero value otherwise
func (o *MongosEffectiveAutoScaling) GetScaleUpThreshold() float64 {
	if o == nil || IsNil(o.ScaleUpThreshold) {
		var ret float64
		return ret
	}
	return *o.ScaleUpThreshold
}

// GetScaleUpThresholdOk returns a tuple with the ScaleUpThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosEffectiveAutoScaling) GetScaleUpThresholdOk() (*float64, bool) {
	if o == nil || IsNil(o.ScaleUpThreshold) {
		return nil, false
	}

	return o.ScaleUpThreshold, true
}

// HasScaleUpThreshold returns a boolean if a field has been set.
func (o *MongosEffectiveAutoScaling) HasScaleUpThreshold() bool {
	if o != nil && !IsNil(o.ScaleUpThreshold) {
		return true
	}

	return false
}

// SetScaleUpThreshold gets a reference to the given float64 and assigns it to the ScaleUpThreshold field.
func (o *MongosEffectiveAutoScaling) SetScaleUpThreshold(v float64) {
	o.ScaleUpThreshold = &v
	o.NullFields = removeNullField(o.NullFields, "ScaleUpThreshold")
}

// SetScaleUpThresholdNil sets ScaleUpThreshold to an explicit JSON null when marshaled.
func (o *MongosEffectiveAutoScaling) SetScaleUpThresholdNil() {
	o.ScaleUpThreshold = nil
	o.NullFields = addNullField(o.NullFields, "ScaleUpThreshold")
}

// GetScalingMode returns the ScalingMode field value if set, zero value otherwise
func (o *MongosEffectiveAutoScaling) GetScalingMode() string {
	if o == nil || IsNil(o.ScalingMode) {
		var ret string
		return ret
	}
	return *o.ScalingMode
}

// GetScalingModeOk returns a tuple with the ScalingMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosEffectiveAutoScaling) GetScalingModeOk() (*string, bool) {
	if o == nil || IsNil(o.ScalingMode) {
		return nil, false
	}

	return o.ScalingMode, true
}

// HasScalingMode returns a boolean if a field has been set.
func (o *MongosEffectiveAutoScaling) HasScalingMode() bool {
	if o != nil && !IsNil(o.ScalingMode) {
		return true
	}

	return false
}

// SetScalingMode gets a reference to the given string and assigns it to the ScalingMode field.
func (o *MongosEffectiveAutoScaling) SetScalingMode(v string) {
	o.ScalingMode = &v
	o.NullFields = removeNullField(o.NullFields, "ScalingMode")
}

// SetScalingModeNil sets ScalingMode to an explicit JSON null when marshaled.
func (o *MongosEffectiveAutoScaling) SetScalingModeNil() {
	o.ScalingMode = nil
	o.NullFields = addNullField(o.NullFields, "ScalingMode")
}
