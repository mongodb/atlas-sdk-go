// Code based on the AtlasAPI V2 OpenAPI file

package admin

// RerankEffectiveInferenceScope Cloud and geographic dimensions that Atlas applies to this cluster.
type RerankEffectiveInferenceScope struct {
	// Effective cloud provider scope. Possible values are `ANY` and `AWS`.
	// Read only field.
	Cloud string `json:"cloud"`
	// Effective geographic scope. Possible values are `ANY`, `EU`, and `US`.
	// Read only field.
	Geography string `json:"geography"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o RerankEffectiveInferenceScope) MarshalJSON() ([]byte, error) {
	type noMethod RerankEffectiveInferenceScope
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewRerankEffectiveInferenceScope instantiates a new RerankEffectiveInferenceScope object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewRerankEffectiveInferenceScope(cloud string, geography string) *RerankEffectiveInferenceScope {
	this := RerankEffectiveInferenceScope{}
	this.Cloud = cloud
	this.Geography = geography
	return &this
}

// NewRerankEffectiveInferenceScopeWithDefaults instantiates a new RerankEffectiveInferenceScope object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewRerankEffectiveInferenceScopeWithDefaults() *RerankEffectiveInferenceScope {
	this := RerankEffectiveInferenceScope{}
	return &this
}

// GetCloud returns the Cloud field value
func (o *RerankEffectiveInferenceScope) GetCloud() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Cloud
}

// GetCloudOk returns a tuple with the Cloud field value
// and a boolean to check if the value has been set.
func (o *RerankEffectiveInferenceScope) GetCloudOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cloud, true
}

// SetCloud sets field value
func (o *RerankEffectiveInferenceScope) SetCloud(v string) {
	o.Cloud = v
}

// GetGeography returns the Geography field value
func (o *RerankEffectiveInferenceScope) GetGeography() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Geography
}

// GetGeographyOk returns a tuple with the Geography field value
// and a boolean to check if the value has been set.
func (o *RerankEffectiveInferenceScope) GetGeographyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Geography, true
}

// SetGeography sets field value
func (o *RerankEffectiveInferenceScope) SetGeography(v string) {
	o.Geography = v
}
