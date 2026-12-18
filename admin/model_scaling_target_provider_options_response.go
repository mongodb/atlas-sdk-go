// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingTargetProviderOptionsResponse Cloud provider specific options for a scaling target.
type ScalingTargetProviderOptionsResponse struct {
	// Maximum input/output operations per second (IOPS) for storage attached to the nodes after scaling.
	DiskIOPS *int `json:"diskIOPS,omitempty"`
	// Type of storage to attach to the nodes after scaling. Applies only to AWS. Possible values are `STANDARD`, `PROVISIONED`, and `HIGH_PERFORMANCE`.
	EbsVolumeType *string `json:"ebsVolumeType,omitempty"`
	// Cloud service provider that hosts dedicated cluster nodes. Possible values are `AWS`, `GCP`, and `AZURE`.
	ProviderName string `json:"providerName"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingTargetProviderOptionsResponse) MarshalJSON() ([]byte, error) {
	type noMethod ScalingTargetProviderOptionsResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingTargetProviderOptionsResponse instantiates a new ScalingTargetProviderOptionsResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingTargetProviderOptionsResponse(providerName string) *ScalingTargetProviderOptionsResponse {
	this := ScalingTargetProviderOptionsResponse{}
	this.ProviderName = providerName
	return &this
}

// NewScalingTargetProviderOptionsResponseWithDefaults instantiates a new ScalingTargetProviderOptionsResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingTargetProviderOptionsResponseWithDefaults() *ScalingTargetProviderOptionsResponse {
	this := ScalingTargetProviderOptionsResponse{}
	return &this
}

// GetDiskIOPS returns the DiskIOPS field value if set, zero value otherwise
func (o *ScalingTargetProviderOptionsResponse) GetDiskIOPS() int {
	if o == nil || IsNil(o.DiskIOPS) {
		var ret int
		return ret
	}
	return *o.DiskIOPS
}

// GetDiskIOPSOk returns a tuple with the DiskIOPS field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingTargetProviderOptionsResponse) GetDiskIOPSOk() (*int, bool) {
	if o == nil || IsNil(o.DiskIOPS) {
		return nil, false
	}

	return o.DiskIOPS, true
}

// HasDiskIOPS returns a boolean if a field has been set.
func (o *ScalingTargetProviderOptionsResponse) HasDiskIOPS() bool {
	if o != nil && !IsNil(o.DiskIOPS) {
		return true
	}

	return false
}

// SetDiskIOPS gets a reference to the given int and assigns it to the DiskIOPS field.
func (o *ScalingTargetProviderOptionsResponse) SetDiskIOPS(v int) {
	o.DiskIOPS = &v
	o.NullFields = removeNullField(o.NullFields, "DiskIOPS")
}

// SetDiskIOPSNil sets DiskIOPS to an explicit JSON null when marshaled.
func (o *ScalingTargetProviderOptionsResponse) SetDiskIOPSNil() {
	o.DiskIOPS = nil
	o.NullFields = addNullField(o.NullFields, "DiskIOPS")
}

// GetEbsVolumeType returns the EbsVolumeType field value if set, zero value otherwise
func (o *ScalingTargetProviderOptionsResponse) GetEbsVolumeType() string {
	if o == nil || IsNil(o.EbsVolumeType) {
		var ret string
		return ret
	}
	return *o.EbsVolumeType
}

// GetEbsVolumeTypeOk returns a tuple with the EbsVolumeType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingTargetProviderOptionsResponse) GetEbsVolumeTypeOk() (*string, bool) {
	if o == nil || IsNil(o.EbsVolumeType) {
		return nil, false
	}

	return o.EbsVolumeType, true
}

// HasEbsVolumeType returns a boolean if a field has been set.
func (o *ScalingTargetProviderOptionsResponse) HasEbsVolumeType() bool {
	if o != nil && !IsNil(o.EbsVolumeType) {
		return true
	}

	return false
}

// SetEbsVolumeType gets a reference to the given string and assigns it to the EbsVolumeType field.
func (o *ScalingTargetProviderOptionsResponse) SetEbsVolumeType(v string) {
	o.EbsVolumeType = &v
	o.NullFields = removeNullField(o.NullFields, "EbsVolumeType")
}

// SetEbsVolumeTypeNil sets EbsVolumeType to an explicit JSON null when marshaled.
func (o *ScalingTargetProviderOptionsResponse) SetEbsVolumeTypeNil() {
	o.EbsVolumeType = nil
	o.NullFields = addNullField(o.NullFields, "EbsVolumeType")
}

// GetProviderName returns the ProviderName field value
func (o *ScalingTargetProviderOptionsResponse) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *ScalingTargetProviderOptionsResponse) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value
func (o *ScalingTargetProviderOptionsResponse) SetProviderName(v string) {
	o.ProviderName = v
}
