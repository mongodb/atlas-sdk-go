// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingTargetHardwareSpecRequest Hardware specification that a set of cluster nodes scales to.
type ScalingTargetHardwareSpecRequest struct {
	// Instance size for the nodes after scaling.
	InstanceSize string `json:"instanceSize"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingTargetHardwareSpecRequest) MarshalJSON() ([]byte, error) {
	type noMethod ScalingTargetHardwareSpecRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingTargetHardwareSpecRequest instantiates a new ScalingTargetHardwareSpecRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingTargetHardwareSpecRequest(instanceSize string) *ScalingTargetHardwareSpecRequest {
	this := ScalingTargetHardwareSpecRequest{}
	this.InstanceSize = instanceSize
	return &this
}

// NewScalingTargetHardwareSpecRequestWithDefaults instantiates a new ScalingTargetHardwareSpecRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingTargetHardwareSpecRequestWithDefaults() *ScalingTargetHardwareSpecRequest {
	this := ScalingTargetHardwareSpecRequest{}
	return &this
}

// GetInstanceSize returns the InstanceSize field value
func (o *ScalingTargetHardwareSpecRequest) GetInstanceSize() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.InstanceSize
}

// GetInstanceSizeOk returns a tuple with the InstanceSize field value
// and a boolean to check if the value has been set.
func (o *ScalingTargetHardwareSpecRequest) GetInstanceSizeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceSize, true
}

// SetInstanceSize sets field value
func (o *ScalingTargetHardwareSpecRequest) SetInstanceSize(v string) {
	o.InstanceSize = v
}
