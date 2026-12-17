// Code based on the AtlasAPI V2 OpenAPI file

package admin

// StreamsTenantUpdateRequest Details to update a stream tenant, optionally accompanied by a processor status change (for example, triggering bulk regional failover).
type StreamsTenantUpdateRequest struct {
	// Human-readable label that identifies the cloud provider. Possible values are `AWS`, `GCP`, `AZURE`, `TENANT`, and `SERVERLESS`.
	CloudProvider *string `json:"cloudProvider,omitempty"`
	// Failover regions for the stream workspace.
	FailoverRegions *[]StreamsDataProcessRegion `json:"failoverRegions,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links           *[]Link                 `json:"links,omitempty"`
	ProcessorStatus *StreamsProcessorStatus `json:"processorStatus,omitempty"`
	// Name of the cloud provider region hosting Atlas Stream Processing. Possible values are `SYDNEY_AUS`, `MUMBAI_IND`, `FRANKFURT_DEU`, `DUBLIN_IRL`, `LONDON_GBR`, `VIRGINIA_USA`, `OHIO_USA`, `OREGON_USA`, `SAOPAULO_BRA`, `MONTREAL_CAN`, `TOKYO_JPN`, `SINGAPORE_SGP`, `PARIS_FRA`, `SEOUL_KOR`, `eastus`, `westus`, `eastus2`, `westeurope`, `brazilsouth`, `australiaeast`, `northeurope`, `eastasia`, `southeastasia`, `US_CENTRAL1`, `EUROPE_WEST1`, `US_EAST4`, `US_WEST1`, and `ASIA_SOUTH1`.
	Region       *string       `json:"region,omitempty"`
	StreamConfig *StreamConfig `json:"streamConfig,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o StreamsTenantUpdateRequest) MarshalJSON() ([]byte, error) {
	type noMethod StreamsTenantUpdateRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewStreamsTenantUpdateRequest instantiates a new StreamsTenantUpdateRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewStreamsTenantUpdateRequest() *StreamsTenantUpdateRequest {
	this := StreamsTenantUpdateRequest{}
	return &this
}

// NewStreamsTenantUpdateRequestWithDefaults instantiates a new StreamsTenantUpdateRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewStreamsTenantUpdateRequestWithDefaults() *StreamsTenantUpdateRequest {
	this := StreamsTenantUpdateRequest{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value if set, zero value otherwise
func (o *StreamsTenantUpdateRequest) GetCloudProvider() string {
	if o == nil || IsNil(o.CloudProvider) {
		var ret string
		return ret
	}
	return *o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsTenantUpdateRequest) GetCloudProviderOk() (*string, bool) {
	if o == nil || IsNil(o.CloudProvider) {
		return nil, false
	}

	return o.CloudProvider, true
}

// HasCloudProvider returns a boolean if a field has been set.
func (o *StreamsTenantUpdateRequest) HasCloudProvider() bool {
	if o != nil && !IsNil(o.CloudProvider) {
		return true
	}

	return false
}

// SetCloudProvider gets a reference to the given string and assigns it to the CloudProvider field.
func (o *StreamsTenantUpdateRequest) SetCloudProvider(v string) {
	o.CloudProvider = &v
	o.NullFields = removeNullField(o.NullFields, "CloudProvider")
}

// SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled.
func (o *StreamsTenantUpdateRequest) SetCloudProviderNil() {
	o.CloudProvider = nil
	o.NullFields = addNullField(o.NullFields, "CloudProvider")
}

// GetFailoverRegions returns the FailoverRegions field value if set, zero value otherwise
func (o *StreamsTenantUpdateRequest) GetFailoverRegions() []StreamsDataProcessRegion {
	if o == nil || IsNil(o.FailoverRegions) {
		var ret []StreamsDataProcessRegion
		return ret
	}
	return *o.FailoverRegions
}

// GetFailoverRegionsOk returns a tuple with the FailoverRegions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsTenantUpdateRequest) GetFailoverRegionsOk() (*[]StreamsDataProcessRegion, bool) {
	if o == nil || IsNil(o.FailoverRegions) {
		return nil, false
	}

	return o.FailoverRegions, true
}

// HasFailoverRegions returns a boolean if a field has been set.
func (o *StreamsTenantUpdateRequest) HasFailoverRegions() bool {
	if o != nil && !IsNil(o.FailoverRegions) {
		return true
	}

	return false
}

// SetFailoverRegions gets a reference to the given []StreamsDataProcessRegion and assigns it to the FailoverRegions field.
func (o *StreamsTenantUpdateRequest) SetFailoverRegions(v []StreamsDataProcessRegion) {
	o.FailoverRegions = &v
	o.NullFields = removeNullField(o.NullFields, "FailoverRegions")
}

// SetFailoverRegionsNil sets FailoverRegions to an explicit JSON null when marshaled.
func (o *StreamsTenantUpdateRequest) SetFailoverRegionsNil() {
	o.FailoverRegions = nil
	o.NullFields = addNullField(o.NullFields, "FailoverRegions")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *StreamsTenantUpdateRequest) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsTenantUpdateRequest) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *StreamsTenantUpdateRequest) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *StreamsTenantUpdateRequest) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *StreamsTenantUpdateRequest) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetProcessorStatus returns the ProcessorStatus field value if set, zero value otherwise
func (o *StreamsTenantUpdateRequest) GetProcessorStatus() StreamsProcessorStatus {
	if o == nil || IsNil(o.ProcessorStatus) {
		var ret StreamsProcessorStatus
		return ret
	}
	return *o.ProcessorStatus
}

// GetProcessorStatusOk returns a tuple with the ProcessorStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsTenantUpdateRequest) GetProcessorStatusOk() (*StreamsProcessorStatus, bool) {
	if o == nil || IsNil(o.ProcessorStatus) {
		return nil, false
	}

	return o.ProcessorStatus, true
}

// HasProcessorStatus returns a boolean if a field has been set.
func (o *StreamsTenantUpdateRequest) HasProcessorStatus() bool {
	if o != nil && !IsNil(o.ProcessorStatus) {
		return true
	}

	return false
}

// SetProcessorStatus gets a reference to the given StreamsProcessorStatus and assigns it to the ProcessorStatus field.
func (o *StreamsTenantUpdateRequest) SetProcessorStatus(v StreamsProcessorStatus) {
	o.ProcessorStatus = &v
	o.NullFields = removeNullField(o.NullFields, "ProcessorStatus")
}

// SetProcessorStatusNil sets ProcessorStatus to an explicit JSON null when marshaled.
func (o *StreamsTenantUpdateRequest) SetProcessorStatusNil() {
	o.ProcessorStatus = nil
	o.NullFields = addNullField(o.NullFields, "ProcessorStatus")
}

// GetRegion returns the Region field value if set, zero value otherwise
func (o *StreamsTenantUpdateRequest) GetRegion() string {
	if o == nil || IsNil(o.Region) {
		var ret string
		return ret
	}
	return *o.Region
}

// GetRegionOk returns a tuple with the Region field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsTenantUpdateRequest) GetRegionOk() (*string, bool) {
	if o == nil || IsNil(o.Region) {
		return nil, false
	}

	return o.Region, true
}

// HasRegion returns a boolean if a field has been set.
func (o *StreamsTenantUpdateRequest) HasRegion() bool {
	if o != nil && !IsNil(o.Region) {
		return true
	}

	return false
}

// SetRegion gets a reference to the given string and assigns it to the Region field.
func (o *StreamsTenantUpdateRequest) SetRegion(v string) {
	o.Region = &v
	o.NullFields = removeNullField(o.NullFields, "Region")
}

// SetRegionNil sets Region to an explicit JSON null when marshaled.
func (o *StreamsTenantUpdateRequest) SetRegionNil() {
	o.Region = nil
	o.NullFields = addNullField(o.NullFields, "Region")
}

// GetStreamConfig returns the StreamConfig field value if set, zero value otherwise
func (o *StreamsTenantUpdateRequest) GetStreamConfig() StreamConfig {
	if o == nil || IsNil(o.StreamConfig) {
		var ret StreamConfig
		return ret
	}
	return *o.StreamConfig
}

// GetStreamConfigOk returns a tuple with the StreamConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *StreamsTenantUpdateRequest) GetStreamConfigOk() (*StreamConfig, bool) {
	if o == nil || IsNil(o.StreamConfig) {
		return nil, false
	}

	return o.StreamConfig, true
}

// HasStreamConfig returns a boolean if a field has been set.
func (o *StreamsTenantUpdateRequest) HasStreamConfig() bool {
	if o != nil && !IsNil(o.StreamConfig) {
		return true
	}

	return false
}

// SetStreamConfig gets a reference to the given StreamConfig and assigns it to the StreamConfig field.
func (o *StreamsTenantUpdateRequest) SetStreamConfig(v StreamConfig) {
	o.StreamConfig = &v
	o.NullFields = removeNullField(o.NullFields, "StreamConfig")
}

// SetStreamConfigNil sets StreamConfig to an explicit JSON null when marshaled.
func (o *StreamsTenantUpdateRequest) SetStreamConfigNil() {
	o.StreamConfig = nil
	o.NullFields = addNullField(o.NullFields, "StreamConfig")
}
