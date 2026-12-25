// Code based on the AtlasAPI V2 OpenAPI file

package admin

// RerankInferenceScopeUpdateRequest Request to update the configured inference scope for reranking queries.
type RerankInferenceScopeUpdateRequest struct {
	Configured *RerankInferenceScopeUpdateRequestConfigured `json:"configured,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o RerankInferenceScopeUpdateRequest) MarshalJSON() ([]byte, error) {
	type noMethod RerankInferenceScopeUpdateRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewRerankInferenceScopeUpdateRequest instantiates a new RerankInferenceScopeUpdateRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewRerankInferenceScopeUpdateRequest() *RerankInferenceScopeUpdateRequest {
	this := RerankInferenceScopeUpdateRequest{}
	return &this
}

// NewRerankInferenceScopeUpdateRequestWithDefaults instantiates a new RerankInferenceScopeUpdateRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewRerankInferenceScopeUpdateRequestWithDefaults() *RerankInferenceScopeUpdateRequest {
	this := RerankInferenceScopeUpdateRequest{}
	return &this
}

// GetConfigured returns the Configured field value if set, zero value otherwise
func (o *RerankInferenceScopeUpdateRequest) GetConfigured() RerankInferenceScopeUpdateRequestConfigured {
	if o == nil || IsNil(o.Configured) {
		var ret RerankInferenceScopeUpdateRequestConfigured
		return ret
	}
	return *o.Configured
}

// GetConfiguredOk returns a tuple with the Configured field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeUpdateRequest) GetConfiguredOk() (*RerankInferenceScopeUpdateRequestConfigured, bool) {
	if o == nil || IsNil(o.Configured) {
		return nil, false
	}

	return o.Configured, true
}

// HasConfigured returns a boolean if a field has been set.
func (o *RerankInferenceScopeUpdateRequest) HasConfigured() bool {
	if o != nil && !IsNil(o.Configured) {
		return true
	}

	return false
}

// SetConfigured gets a reference to the given RerankInferenceScopeUpdateRequestConfigured and assigns it to the Configured field.
func (o *RerankInferenceScopeUpdateRequest) SetConfigured(v RerankInferenceScopeUpdateRequestConfigured) {
	o.Configured = &v
	o.NullFields = removeNullField(o.NullFields, "Configured")
}

// SetConfiguredNil sets Configured to an explicit JSON null when marshaled.
func (o *RerankInferenceScopeUpdateRequest) SetConfiguredNil() {
	o.Configured = nil
	o.NullFields = addNullField(o.NullFields, "Configured")
}
