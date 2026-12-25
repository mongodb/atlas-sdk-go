// Code based on the AtlasAPI V2 OpenAPI file

package admin

// RerankInferenceScopeUpdateRequestConfigured Cloud and geographic dimensions to configure atomically. Use \"AUTO\" on both cloud and geography together to return to Atlas-managed scope. Unsupported (cloud, geography) combinations return 400 Bad Request.
type RerankInferenceScopeUpdateRequestConfigured struct {
	// Cloud provider scope. Use \"AUTO\" with geography \"AUTO\" for Atlas-managed scope, or \"ANY\" for a cloud-agnostic explicit scope. Additional cloud values may be supported in future API versions. Possible values are `AUTO`, `ANY`, and `AWS`.
	Cloud string `json:"cloud"`
	// Geographic scope. Use \"AUTO\" with cloud \"AUTO\" for Atlas-managed scope, or \"ANY\" for a geography-agnostic explicit scope. Additional geography values may be supported in future API versions. Possible values are `AUTO`, `ANY`, `EU`, and `US`.
	Geography string `json:"geography"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o RerankInferenceScopeUpdateRequestConfigured) MarshalJSON() ([]byte, error) {
	type noMethod RerankInferenceScopeUpdateRequestConfigured
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewRerankInferenceScopeUpdateRequestConfigured instantiates a new RerankInferenceScopeUpdateRequestConfigured object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewRerankInferenceScopeUpdateRequestConfigured(cloud string, geography string) *RerankInferenceScopeUpdateRequestConfigured {
	this := RerankInferenceScopeUpdateRequestConfigured{}
	this.Cloud = cloud
	this.Geography = geography
	return &this
}

// NewRerankInferenceScopeUpdateRequestConfiguredWithDefaults instantiates a new RerankInferenceScopeUpdateRequestConfigured object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewRerankInferenceScopeUpdateRequestConfiguredWithDefaults() *RerankInferenceScopeUpdateRequestConfigured {
	this := RerankInferenceScopeUpdateRequestConfigured{}
	return &this
}

// GetCloud returns the Cloud field value
func (o *RerankInferenceScopeUpdateRequestConfigured) GetCloud() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Cloud
}

// GetCloudOk returns a tuple with the Cloud field value
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeUpdateRequestConfigured) GetCloudOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cloud, true
}

// SetCloud sets field value
func (o *RerankInferenceScopeUpdateRequestConfigured) SetCloud(v string) {
	o.Cloud = v
}

// GetGeography returns the Geography field value
func (o *RerankInferenceScopeUpdateRequestConfigured) GetGeography() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Geography
}

// GetGeographyOk returns a tuple with the Geography field value
// and a boolean to check if the value has been set.
func (o *RerankInferenceScopeUpdateRequestConfigured) GetGeographyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Geography, true
}

// SetGeography sets field value
func (o *RerankInferenceScopeUpdateRequestConfigured) SetGeography(v string) {
	o.Geography = v
}
