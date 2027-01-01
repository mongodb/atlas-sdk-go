// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingTargetProviderOptionsRequest Cloud provider specific options for a scaling target.
type ScalingTargetProviderOptionsRequest struct {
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
func (o ScalingTargetProviderOptionsRequest) MarshalJSON() ([]byte, error) {
	type noMethod ScalingTargetProviderOptionsRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingTargetProviderOptionsRequest instantiates a new ScalingTargetProviderOptionsRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingTargetProviderOptionsRequest(providerName string) *ScalingTargetProviderOptionsRequest {
	this := ScalingTargetProviderOptionsRequest{}
	this.ProviderName = providerName
	return &this
}

// NewScalingTargetProviderOptionsRequestWithDefaults instantiates a new ScalingTargetProviderOptionsRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingTargetProviderOptionsRequestWithDefaults() *ScalingTargetProviderOptionsRequest {
	this := ScalingTargetProviderOptionsRequest{}
	return &this
}

// GetDiskIOPS returns the DiskIOPS field value if set, zero value otherwise
func (o *ScalingTargetProviderOptionsRequest) GetDiskIOPS() int {
	if o == nil || IsNil(o.DiskIOPS) {
		var ret int
		return ret
	}
	return *o.DiskIOPS
}

// GetDiskIOPSOk returns a tuple with the DiskIOPS field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingTargetProviderOptionsRequest) GetDiskIOPSOk() (*int, bool) {
	if o == nil || IsNil(o.DiskIOPS) {
		return nil, false
	}

	return o.DiskIOPS, true
}

// HasDiskIOPS returns a boolean if a field has been set.
func (o *ScalingTargetProviderOptionsRequest) HasDiskIOPS() bool {
	if o != nil && !IsNil(o.DiskIOPS) {
		return true
	}

	return false
}

// SetDiskIOPS gets a reference to the given int and assigns it to the DiskIOPS field.
func (o *ScalingTargetProviderOptionsRequest) SetDiskIOPS(v int) {
	o.DiskIOPS = &v
	o.NullFields = removeNullField(o.NullFields, "DiskIOPS")
}

// SetDiskIOPSNil sets DiskIOPS to an explicit JSON null when marshaled.
func (o *ScalingTargetProviderOptionsRequest) SetDiskIOPSNil() {
	o.DiskIOPS = nil
	o.NullFields = addNullField(o.NullFields, "DiskIOPS")
}

// GetEbsVolumeType returns the EbsVolumeType field value if set, zero value otherwise
func (o *ScalingTargetProviderOptionsRequest) GetEbsVolumeType() string {
	if o == nil || IsNil(o.EbsVolumeType) {
		var ret string
		return ret
	}
	return *o.EbsVolumeType
}

// GetEbsVolumeTypeOk returns a tuple with the EbsVolumeType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingTargetProviderOptionsRequest) GetEbsVolumeTypeOk() (*string, bool) {
	if o == nil || IsNil(o.EbsVolumeType) {
		return nil, false
	}

	return o.EbsVolumeType, true
}

// HasEbsVolumeType returns a boolean if a field has been set.
func (o *ScalingTargetProviderOptionsRequest) HasEbsVolumeType() bool {
	if o != nil && !IsNil(o.EbsVolumeType) {
		return true
	}

	return false
}

// SetEbsVolumeType gets a reference to the given string and assigns it to the EbsVolumeType field.
func (o *ScalingTargetProviderOptionsRequest) SetEbsVolumeType(v string) {
	o.EbsVolumeType = &v
	o.NullFields = removeNullField(o.NullFields, "EbsVolumeType")
}

// SetEbsVolumeTypeNil sets EbsVolumeType to an explicit JSON null when marshaled.
func (o *ScalingTargetProviderOptionsRequest) SetEbsVolumeTypeNil() {
	o.EbsVolumeType = nil
	o.NullFields = addNullField(o.NullFields, "EbsVolumeType")
}

// GetProviderName returns the ProviderName field value
func (o *ScalingTargetProviderOptionsRequest) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *ScalingTargetProviderOptionsRequest) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value
func (o *ScalingTargetProviderOptionsRequest) SetProviderName(v string) {
	o.ProviderName = v
}
