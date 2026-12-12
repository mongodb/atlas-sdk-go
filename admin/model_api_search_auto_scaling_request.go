// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ApiSearchAutoScalingRequest Settings that let Atlas change the Search Node tier on its own. Bounds apply to the whole deployment, and Atlas scales each region and shard independently within them. Omit to preserve existing settings. Set to null to disable autoscaling and remove its settings. New deployments start with autoscaling off unless configured.
type ApiSearchAutoScalingRequest struct {
	Compute *ApiSearchComputeAutoScaling `json:"compute,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ApiSearchAutoScalingRequest) MarshalJSON() ([]byte, error) {
	type noMethod ApiSearchAutoScalingRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewApiSearchAutoScalingRequest instantiates a new ApiSearchAutoScalingRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiSearchAutoScalingRequest() *ApiSearchAutoScalingRequest {
	this := ApiSearchAutoScalingRequest{}
	return &this
}

// NewApiSearchAutoScalingRequestWithDefaults instantiates a new ApiSearchAutoScalingRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiSearchAutoScalingRequestWithDefaults() *ApiSearchAutoScalingRequest {
	this := ApiSearchAutoScalingRequest{}
	return &this
}

// GetCompute returns the Compute field value if set, zero value otherwise
func (o *ApiSearchAutoScalingRequest) GetCompute() ApiSearchComputeAutoScaling {
	if o == nil || IsNil(o.Compute) {
		var ret ApiSearchComputeAutoScaling
		return ret
	}
	return *o.Compute
}

// GetComputeOk returns a tuple with the Compute field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiSearchAutoScalingRequest) GetComputeOk() (*ApiSearchComputeAutoScaling, bool) {
	if o == nil || IsNil(o.Compute) {
		return nil, false
	}

	return o.Compute, true
}

// HasCompute returns a boolean if a field has been set.
func (o *ApiSearchAutoScalingRequest) HasCompute() bool {
	if o != nil && !IsNil(o.Compute) {
		return true
	}

	return false
}

// SetCompute gets a reference to the given ApiSearchComputeAutoScaling and assigns it to the Compute field.
func (o *ApiSearchAutoScalingRequest) SetCompute(v ApiSearchComputeAutoScaling) {
	o.Compute = &v
	o.NullFields = removeNullField(o.NullFields, "Compute")
}

// SetComputeNil sets Compute to an explicit JSON null when marshaled.
func (o *ApiSearchAutoScalingRequest) SetComputeNil() {
	o.Compute = nil
	o.NullFields = addNullField(o.NullFields, "Compute")
}
