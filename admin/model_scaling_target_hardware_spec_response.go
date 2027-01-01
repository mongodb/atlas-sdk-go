// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingTargetHardwareSpecResponse Hardware specification that a set of cluster nodes scales to.
type ScalingTargetHardwareSpecResponse struct {
	// Instance size for the nodes after scaling.
	InstanceSize string `json:"instanceSize"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingTargetHardwareSpecResponse) MarshalJSON() ([]byte, error) {
	type noMethod ScalingTargetHardwareSpecResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingTargetHardwareSpecResponse instantiates a new ScalingTargetHardwareSpecResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingTargetHardwareSpecResponse(instanceSize string) *ScalingTargetHardwareSpecResponse {
	this := ScalingTargetHardwareSpecResponse{}
	this.InstanceSize = instanceSize
	return &this
}

// NewScalingTargetHardwareSpecResponseWithDefaults instantiates a new ScalingTargetHardwareSpecResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingTargetHardwareSpecResponseWithDefaults() *ScalingTargetHardwareSpecResponse {
	this := ScalingTargetHardwareSpecResponse{}
	return &this
}

// GetInstanceSize returns the InstanceSize field value
func (o *ScalingTargetHardwareSpecResponse) GetInstanceSize() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.InstanceSize
}

// GetInstanceSizeOk returns a tuple with the InstanceSize field value
// and a boolean to check if the value has been set.
func (o *ScalingTargetHardwareSpecResponse) GetInstanceSizeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceSize, true
}

// SetInstanceSize sets field value
func (o *ScalingTargetHardwareSpecResponse) SetInstanceSize(v string) {
	o.InstanceSize = v
}
