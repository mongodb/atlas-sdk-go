// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingTargetResponse Configuration that the cluster scales to.
type ScalingTargetResponse struct {
	// List of cloud provider specific options to apply to all nodes in the cluster after scaling.
	CloudProviderOptions *[]ScalingTargetProviderOptionsResponse `json:"cloudProviderOptions,omitempty"`
	ElectableSpecs       ScalingTargetHardwareSpecResponse       `json:"electableSpecs"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingTargetResponse) MarshalJSON() ([]byte, error) {
	type noMethod ScalingTargetResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingTargetResponse instantiates a new ScalingTargetResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingTargetResponse(electableSpecs ScalingTargetHardwareSpecResponse) *ScalingTargetResponse {
	this := ScalingTargetResponse{}
	this.ElectableSpecs = electableSpecs
	return &this
}

// NewScalingTargetResponseWithDefaults instantiates a new ScalingTargetResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingTargetResponseWithDefaults() *ScalingTargetResponse {
	this := ScalingTargetResponse{}
	return &this
}

// GetCloudProviderOptions returns the CloudProviderOptions field value if set, zero value otherwise
func (o *ScalingTargetResponse) GetCloudProviderOptions() []ScalingTargetProviderOptionsResponse {
	if o == nil || IsNil(o.CloudProviderOptions) {
		var ret []ScalingTargetProviderOptionsResponse
		return ret
	}
	return *o.CloudProviderOptions
}

// GetCloudProviderOptionsOk returns a tuple with the CloudProviderOptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingTargetResponse) GetCloudProviderOptionsOk() (*[]ScalingTargetProviderOptionsResponse, bool) {
	if o == nil || IsNil(o.CloudProviderOptions) {
		return nil, false
	}

	return o.CloudProviderOptions, true
}

// HasCloudProviderOptions returns a boolean if a field has been set.
func (o *ScalingTargetResponse) HasCloudProviderOptions() bool {
	if o != nil && !IsNil(o.CloudProviderOptions) {
		return true
	}

	return false
}

// SetCloudProviderOptions gets a reference to the given []ScalingTargetProviderOptionsResponse and assigns it to the CloudProviderOptions field.
func (o *ScalingTargetResponse) SetCloudProviderOptions(v []ScalingTargetProviderOptionsResponse) {
	o.CloudProviderOptions = &v
	o.NullFields = removeNullField(o.NullFields, "CloudProviderOptions")
}

// SetCloudProviderOptionsNil sets CloudProviderOptions to an explicit JSON null when marshaled.
func (o *ScalingTargetResponse) SetCloudProviderOptionsNil() {
	o.CloudProviderOptions = nil
	o.NullFields = addNullField(o.NullFields, "CloudProviderOptions")
}

// GetElectableSpecs returns the ElectableSpecs field value
func (o *ScalingTargetResponse) GetElectableSpecs() ScalingTargetHardwareSpecResponse {
	if o == nil {
		var ret ScalingTargetHardwareSpecResponse
		return ret
	}

	return o.ElectableSpecs
}

// GetElectableSpecsOk returns a tuple with the ElectableSpecs field value
// and a boolean to check if the value has been set.
func (o *ScalingTargetResponse) GetElectableSpecsOk() (*ScalingTargetHardwareSpecResponse, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ElectableSpecs, true
}

// SetElectableSpecs sets field value
func (o *ScalingTargetResponse) SetElectableSpecs(v ScalingTargetHardwareSpecResponse) {
	o.ElectableSpecs = v
}
