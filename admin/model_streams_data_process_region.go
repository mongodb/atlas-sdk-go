// Code based on the AtlasAPI V2 OpenAPI file

package admin

// StreamsDataProcessRegion Information about the cloud provider region in which MongoDB Cloud processes the stream.
type StreamsDataProcessRegion struct {
	// Human-readable label that identifies the cloud provider. Possible values are `AWS`, `GCP`, `AZURE`, `TENANT`, and `SERVERLESS`.
	CloudProvider string `json:"cloudProvider"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]Link `json:"links,omitempty"`
	// Name of the cloud provider region hosting Atlas Stream Processing. Possible values are `SYDNEY_AUS`, `MUMBAI_IND`, `FRANKFURT_DEU`, `DUBLIN_IRL`, `LONDON_GBR`, `VIRGINIA_USA`, `OHIO_USA`, `OREGON_USA`, `SAOPAULO_BRA`, `MONTREAL_CAN`, `TOKYO_JPN`, `SINGAPORE_SGP`, `PARIS_FRA`, `SEOUL_KOR`, `eastus`, `westus`, `eastus2`, `westeurope`, `brazilsouth`, `australiaeast`, `northeurope`, `eastasia`, `southeastasia`, `US_CENTRAL1`, `EUROPE_WEST1`, `US_EAST4`, `US_WEST1`, and `ASIA_SOUTH1`.
	Region string `json:"region"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o StreamsDataProcessRegion) MarshalJSON() ([]byte, error) {
	type noMethod StreamsDataProcessRegion
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewStreamsDataProcessRegion instantiates a new StreamsDataProcessRegion object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewStreamsDataProcessRegion(cloudProvider string, region string) *StreamsDataProcessRegion {
	this := StreamsDataProcessRegion{}
	this.CloudProvider = cloudProvider
	this.Region = region
	return &this
}

// NewStreamsDataProcessRegionWithDefaults instantiates a new StreamsDataProcessRegion object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewStreamsDataProcessRegionWithDefaults() *StreamsDataProcessRegion {
	this := StreamsDataProcessRegion{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value
func (o *StreamsDataProcessRegion) GetCloudProvider() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value
// and a boolean to check if the value has been set.
func (o *StreamsDataProcessRegion) GetCloudProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CloudProvider, true
}

// SetCloudProvider sets field value
func (o *StreamsDataProcessRegion) SetCloudProvider(v string) {
	o.CloudProvider = v
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *StreamsDataProcessRegion) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsDataProcessRegion) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *StreamsDataProcessRegion) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *StreamsDataProcessRegion) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *StreamsDataProcessRegion) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetRegion returns the Region field value
func (o *StreamsDataProcessRegion) GetRegion() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Region
}

// GetRegionOk returns a tuple with the Region field value
// and a boolean to check if the value has been set.
func (o *StreamsDataProcessRegion) GetRegionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Region, true
}

// SetRegion sets field value
func (o *StreamsDataProcessRegion) SetRegion(v string) {
	o.Region = v
}
