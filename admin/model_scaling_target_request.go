// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingTargetRequest Configuration that the cluster scales to.
type ScalingTargetRequest struct {
	// List of cloud provider specific options to apply to all nodes in the cluster after scaling.
	CloudProviderOptions *[]ScalingTargetProviderOptionsRequest `json:"cloudProviderOptions,omitempty"`
	ElectableSpecs       ScalingTargetHardwareSpecRequest       `json:"electableSpecs"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingTargetRequest) MarshalJSON() ([]byte, error) {
	type noMethod ScalingTargetRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingTargetRequest instantiates a new ScalingTargetRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingTargetRequest(electableSpecs ScalingTargetHardwareSpecRequest) *ScalingTargetRequest {
	this := ScalingTargetRequest{}
	this.ElectableSpecs = electableSpecs
	return &this
}

// NewScalingTargetRequestWithDefaults instantiates a new ScalingTargetRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingTargetRequestWithDefaults() *ScalingTargetRequest {
	this := ScalingTargetRequest{}
	return &this
}

// GetCloudProviderOptions returns the CloudProviderOptions field value if set, zero value otherwise
func (o *ScalingTargetRequest) GetCloudProviderOptions() []ScalingTargetProviderOptionsRequest {
	if o == nil || IsNil(o.CloudProviderOptions) {
		var ret []ScalingTargetProviderOptionsRequest
		return ret
	}
	return *o.CloudProviderOptions
}

// GetCloudProviderOptionsOk returns a tuple with the CloudProviderOptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingTargetRequest) GetCloudProviderOptionsOk() (*[]ScalingTargetProviderOptionsRequest, bool) {
	if o == nil || IsNil(o.CloudProviderOptions) {
		return nil, false
	}

	return o.CloudProviderOptions, true
}

// HasCloudProviderOptions returns a boolean if a field has been set.
func (o *ScalingTargetRequest) HasCloudProviderOptions() bool {
	if o != nil && !IsNil(o.CloudProviderOptions) {
		return true
	}

	return false
}

// SetCloudProviderOptions gets a reference to the given []ScalingTargetProviderOptionsRequest and assigns it to the CloudProviderOptions field.
func (o *ScalingTargetRequest) SetCloudProviderOptions(v []ScalingTargetProviderOptionsRequest) {
	o.CloudProviderOptions = &v
	o.NullFields = removeNullField(o.NullFields, "CloudProviderOptions")
}

// SetCloudProviderOptionsNil sets CloudProviderOptions to an explicit JSON null when marshaled.
func (o *ScalingTargetRequest) SetCloudProviderOptionsNil() {
	o.CloudProviderOptions = nil
	o.NullFields = addNullField(o.NullFields, "CloudProviderOptions")
}

// GetElectableSpecs returns the ElectableSpecs field value
func (o *ScalingTargetRequest) GetElectableSpecs() ScalingTargetHardwareSpecRequest {
	if o == nil {
		var ret ScalingTargetHardwareSpecRequest
		return ret
	}

	return o.ElectableSpecs
}

// GetElectableSpecsOk returns a tuple with the ElectableSpecs field value
// and a boolean to check if the value has been set.
func (o *ScalingTargetRequest) GetElectableSpecsOk() (*ScalingTargetHardwareSpecRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ElectableSpecs, true
}

// SetElectableSpecs sets field value
func (o *ScalingTargetRequest) SetElectableSpecs(v ScalingTargetHardwareSpecRequest) {
	o.ElectableSpecs = v
}
