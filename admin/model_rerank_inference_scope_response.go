// Code based on the AtlasAPI V2 OpenAPI file

package admin

// RerankInferenceScopeResponse Configured and effective inference scope for reranking queries on one cluster.
type RerankInferenceScopeResponse struct {
	Configured RerankConfiguredInferenceScope `json:"configured"`
	Effective  RerankEffectiveInferenceScope  `json:"effective"`
	// Flag that indicates whether the inference scope can be configured.
	// Read only field.
	Mutable bool `json:"mutable"`
	// Reason code that explains why the inference scope cannot be configured. Possible values are `UNSUPPORTED_QUERY_TIER`, `UNSUPPORTED_CLUSTER_TYPE`, and `UNSUPPORTED_PAYMENT_METHOD`.
	// Read only field.
	Reason *string `json:"reason,omitempty"`
	// Source from which Atlas derived the effective inference scope. Possible values are `DEFAULT` and `CONFIGURED`.
	// Read only field.
	Source string `json:"source"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o RerankInferenceScopeResponse) MarshalJSON() ([]byte, error) {
	type noMethod RerankInferenceScopeResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewRerankInferenceScopeResponse instantiates a new RerankInferenceScopeResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewRerankInferenceScopeResponse(configured RerankConfiguredInferenceScope, effective RerankEffectiveInferenceScope, mutable bool, source string) *RerankInferenceScopeResponse {
	this := RerankInferenceScopeResponse{}
	this.Configured = configured
	this.Effective = effective
	this.Mutable = mutable
	this.Source = source
	return &this
}

// NewRerankInferenceScopeResponseWithDefaults instantiates a new RerankInferenceScopeResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewRerankInferenceScopeResponseWithDefaults() *RerankInferenceScopeResponse {
	this := RerankInferenceScopeResponse{}
	return &this
}

// GetConfigured returns the Configured field value
func (o *RerankInferenceScopeResponse) GetConfigured() RerankConfiguredInferenceScope {
	if o == nil {
		var ret RerankConfiguredInferenceScope
		return ret
	}

	return o.Configured
}

// GetConfiguredOk returns a tuple with the Configured field value
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeResponse) GetConfiguredOk() (*RerankConfiguredInferenceScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Configured, true
}

// SetConfigured sets field value
func (o *RerankInferenceScopeResponse) SetConfigured(v RerankConfiguredInferenceScope) {
	o.Configured = v
}

// GetEffective returns the Effective field value
func (o *RerankInferenceScopeResponse) GetEffective() RerankEffectiveInferenceScope {
	if o == nil {
		var ret RerankEffectiveInferenceScope
		return ret
	}

	return o.Effective
}

// GetEffectiveOk returns a tuple with the Effective field value
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeResponse) GetEffectiveOk() (*RerankEffectiveInferenceScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Effective, true
}

// SetEffective sets field value
func (o *RerankInferenceScopeResponse) SetEffective(v RerankEffectiveInferenceScope) {
	o.Effective = v
}

// GetMutable returns the Mutable field value
func (o *RerankInferenceScopeResponse) GetMutable() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.Mutable
}

// GetMutableOk returns a tuple with the Mutable field value
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeResponse) GetMutableOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mutable, true
}

// SetMutable sets field value
func (o *RerankInferenceScopeResponse) SetMutable(v bool) {
	o.Mutable = v
}

// GetReason returns the Reason field value if set, zero value otherwise
func (o *RerankInferenceScopeResponse) GetReason() string {
	if o == nil || IsNil(o.Reason) {
		var ret string
		return ret
	}
	return *o.Reason
}

// GetReasonOk returns a tuple with the Reason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeResponse) GetReasonOk() (*string, bool) {
	if o == nil || IsNil(o.Reason) {
		return nil, false
	}

	return o.Reason, true
}

// HasReason returns a boolean if a field has been set.
func (o *RerankInferenceScopeResponse) HasReason() bool {
	if o != nil && !IsNil(o.Reason) {
		return true
	}

	return false
}

// SetReason gets a reference to the given string and assigns it to the Reason field.
func (o *RerankInferenceScopeResponse) SetReason(v string) {
	o.Reason = &v
	o.NullFields = removeNullField(o.NullFields, "Reason")
}

// SetReasonNil sets Reason to an explicit JSON null when marshaled.
func (o *RerankInferenceScopeResponse) SetReasonNil() {
	o.Reason = nil
	o.NullFields = addNullField(o.NullFields, "Reason")
}

// GetSource returns the Source field value
func (o *RerankInferenceScopeResponse) GetSource() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeResponse) GetSourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value
func (o *RerankInferenceScopeResponse) SetSource(v string) {
	o.Source = v
}
