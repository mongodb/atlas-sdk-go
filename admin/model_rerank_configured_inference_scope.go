// Code based on the AtlasAPI V2 OpenAPI file

package admin

// RerankConfiguredInferenceScope Configured cloud and geographic dimensions. Both values are AUTO when Atlas selects the scope.
type RerankConfiguredInferenceScope struct {
	// Configured cloud provider scope. Possible values are `AUTO`, `ANY`, and `AWS`.
	Cloud string `json:"cloud"`
	// Configured geographic scope. Possible values are `AUTO`, `ANY`, `EU`, and `US`.
	Geography string `json:"geography"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o RerankConfiguredInferenceScope) MarshalJSON() ([]byte, error) {
	type noMethod RerankConfiguredInferenceScope
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewRerankConfiguredInferenceScope instantiates a new RerankConfiguredInferenceScope object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewRerankConfiguredInferenceScope(cloud string, geography string) *RerankConfiguredInferenceScope {
	this := RerankConfiguredInferenceScope{}
	this.Cloud = cloud
	this.Geography = geography
	return &this
}

// NewRerankConfiguredInferenceScopeWithDefaults instantiates a new RerankConfiguredInferenceScope object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewRerankConfiguredInferenceScopeWithDefaults() *RerankConfiguredInferenceScope {
	this := RerankConfiguredInferenceScope{}
	return &this
}

// GetCloud returns the Cloud field value
func (o *RerankConfiguredInferenceScope) GetCloud() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Cloud
}

// GetCloudOk returns a tuple with the Cloud field value
// and a boolean to check if the value has been set.
func (o *RerankConfiguredInferenceScope) GetCloudOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cloud, true
}

// SetCloud sets field value
func (o *RerankConfiguredInferenceScope) SetCloud(v string) {
	o.Cloud = v
}

// GetGeography returns the Geography field value
func (o *RerankConfiguredInferenceScope) GetGeography() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Geography
}

// GetGeographyOk returns a tuple with the Geography field value
// and a boolean to check if the value has been set.
func (o *RerankConfiguredInferenceScope) GetGeographyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Geography, true
}

// SetGeography sets field value
func (o *RerankConfiguredInferenceScope) SetGeography(v string) {
	o.Geography = v
}
