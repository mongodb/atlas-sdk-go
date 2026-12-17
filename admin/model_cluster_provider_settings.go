// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ClusterProviderSettings Group of cloud provider settings that configure the provisioned MongoDB hosts.
type ClusterProviderSettings struct {
	ProviderName string                  `json:"providerName"`
	AutoScaling  *ClusterFreeAutoScaling `json:"autoScaling,omitempty"`
	// Maximum Disk Input/Output Operations per Second (IOPS) that the database host can perform.
	DiskIOPS *int `json:"diskIOPS,omitempty"`
	// Deprecated: Flag that indicates whether the Amazon Elastic Block Store (EBS) encryption feature encrypts the host's root volume for both data at rest within the volume and for data moving between the volume and the cluster. Clusters always have this setting enabled.
	// Deprecated
	EncryptEBSVolume *bool `json:"encryptEBSVolume,omitempty"`
	// Cluster tier, with a default storage and memory capacity, that applies to all the data-bearing hosts in your cluster. You must set `providerSettings.providerName` to `FLEX` and specify the cloud service provider in `providerSettings.backingProviderName`. Additional possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, `R600`, `M0`, `M2`, and `M5`.
	InstanceSizeName *string `json:"instanceSizeName,omitempty"`
	// Human-readable label that identifies the geographic location of your MongoDB cluster. The region you choose can affect network latency for clients accessing your databases. For a complete list of region names, see [AWS](https://docs.atlas.mongodb.com/reference/amazon-aws/#std-label-amazon-aws), [GCP](https://docs.atlas.mongodb.com/reference/google-gcp/), and [Azure](https://docs.atlas.mongodb.com/reference/microsoft-azure/).
	RegionName *string `json:"regionName,omitempty"`
	// Disk Input/Output Operations per Second (IOPS) setting for Amazon Web Services (AWS) storage that you configure only for AWS. Specify whether Disk Input/Output Operations per Second (IOPS) must not exceed the default Input/Output Operations per Second (IOPS) rate for the selected volume size (`STANDARD`), or must fall within the allowable Input/Output Operations per Second (IOPS) range for the selected volume size (`PROVISIONED` or `HIGH_PERFORMANCE`). NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.
	VolumeType *string `json:"volumeType,omitempty"`
	// Disk type that corresponds to the host's root volume for Azure instances. If omitted, the default disk type for the selected `providerSettings.instanceSizeName` applies. Possible values are `P2`, `P3`, `P4`, `P6`, `P10`, `P15`, `P20`, `P30`, `P40`, and `P50`.
	DiskTypeName *string `json:"diskTypeName,omitempty"`
	// Cloud service provider on which MongoDB Cloud provisioned the multi-tenant host. The resource returns this parameter when `providerSettings.providerName` is `FLEX` and `providerSetting.instanceSizeName` is `FLEX`. Possible values are `AWS`, `GCP`, and `AZURE`.
	BackingProviderName *string `json:"backingProviderName,omitempty"`
	// The true tenant instance size. This is present to support backwards compatibility for deprecated provider types and/or instance sizes. Possible values are `FLEX`, `M2`, `M5`, and `M0`.
	// Read only field.
	EffectiveInstanceSizeName *string `json:"effectiveInstanceSizeName,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ClusterProviderSettings) MarshalJSON() ([]byte, error) {
	type noMethod ClusterProviderSettings
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewClusterProviderSettings instantiates a new ClusterProviderSettings object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewClusterProviderSettings(providerName string) *ClusterProviderSettings {
	this := ClusterProviderSettings{}
	this.ProviderName = providerName
	var encryptEBSVolume bool = true
	this.EncryptEBSVolume = &encryptEBSVolume
	return &this
}

// NewClusterProviderSettingsWithDefaults instantiates a new ClusterProviderSettings object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewClusterProviderSettingsWithDefaults() *ClusterProviderSettings {
	this := ClusterProviderSettings{}
	var encryptEBSVolume bool = true
	this.EncryptEBSVolume = &encryptEBSVolume
	return &this
}

// GetProviderName returns the ProviderName field value
func (o *ClusterProviderSettings) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value
func (o *ClusterProviderSettings) SetProviderName(v string) {
	o.ProviderName = v
}

// GetAutoScaling returns the AutoScaling field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetAutoScaling() ClusterFreeAutoScaling {
	if o == nil || IsNil(o.AutoScaling) {
		var ret ClusterFreeAutoScaling
		return ret
	}
	return *o.AutoScaling
}

// GetAutoScalingOk returns a tuple with the AutoScaling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetAutoScalingOk() (*ClusterFreeAutoScaling, bool) {
	if o == nil || IsNil(o.AutoScaling) {
		return nil, false
	}

	return o.AutoScaling, true
}

// HasAutoScaling returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasAutoScaling() bool {
	if o != nil && !IsNil(o.AutoScaling) {
		return true
	}

	return false
}

// SetAutoScaling gets a reference to the given ClusterFreeAutoScaling and assigns it to the AutoScaling field.
func (o *ClusterProviderSettings) SetAutoScaling(v ClusterFreeAutoScaling) {
	o.AutoScaling = &v
	o.NullFields = removeNullField(o.NullFields, "AutoScaling")
}

// SetAutoScalingNil sets AutoScaling to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetAutoScalingNil() {
	o.AutoScaling = nil
	o.NullFields = addNullField(o.NullFields, "AutoScaling")
}

// GetDiskIOPS returns the DiskIOPS field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetDiskIOPS() int {
	if o == nil || IsNil(o.DiskIOPS) {
		var ret int
		return ret
	}
	return *o.DiskIOPS
}

// GetDiskIOPSOk returns a tuple with the DiskIOPS field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetDiskIOPSOk() (*int, bool) {
	if o == nil || IsNil(o.DiskIOPS) {
		return nil, false
	}

	return o.DiskIOPS, true
}

// HasDiskIOPS returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasDiskIOPS() bool {
	if o != nil && !IsNil(o.DiskIOPS) {
		return true
	}

	return false
}

// SetDiskIOPS gets a reference to the given int and assigns it to the DiskIOPS field.
func (o *ClusterProviderSettings) SetDiskIOPS(v int) {
	o.DiskIOPS = &v
	o.NullFields = removeNullField(o.NullFields, "DiskIOPS")
}

// SetDiskIOPSNil sets DiskIOPS to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetDiskIOPSNil() {
	o.DiskIOPS = nil
	o.NullFields = addNullField(o.NullFields, "DiskIOPS")
}

// GetEncryptEBSVolume returns the EncryptEBSVolume field value if set, zero value otherwise
// Deprecated
func (o *ClusterProviderSettings) GetEncryptEBSVolume() bool {
	if o == nil || IsNil(o.EncryptEBSVolume) {
		var ret bool
		return ret
	}
	return *o.EncryptEBSVolume
}

// GetEncryptEBSVolumeOk returns a tuple with the EncryptEBSVolume field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *ClusterProviderSettings) GetEncryptEBSVolumeOk() (*bool, bool) {
	if o == nil || IsNil(o.EncryptEBSVolume) {
		return nil, false
	}

	return o.EncryptEBSVolume, true
}

// HasEncryptEBSVolume returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasEncryptEBSVolume() bool {
	if o != nil && !IsNil(o.EncryptEBSVolume) {
		return true
	}

	return false
}

// SetEncryptEBSVolume gets a reference to the given bool and assigns it to the EncryptEBSVolume field.
// Deprecated
func (o *ClusterProviderSettings) SetEncryptEBSVolume(v bool) {
	o.EncryptEBSVolume = &v
	o.NullFields = removeNullField(o.NullFields, "EncryptEBSVolume")
}

// SetEncryptEBSVolumeNil sets EncryptEBSVolume to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetEncryptEBSVolumeNil() {
	o.EncryptEBSVolume = nil
	o.NullFields = addNullField(o.NullFields, "EncryptEBSVolume")
}

// GetInstanceSizeName returns the InstanceSizeName field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetInstanceSizeName() string {
	if o == nil || IsNil(o.InstanceSizeName) {
		var ret string
		return ret
	}
	return *o.InstanceSizeName
}

// GetInstanceSizeNameOk returns a tuple with the InstanceSizeName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetInstanceSizeNameOk() (*string, bool) {
	if o == nil || IsNil(o.InstanceSizeName) {
		return nil, false
	}

	return o.InstanceSizeName, true
}

// HasInstanceSizeName returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasInstanceSizeName() bool {
	if o != nil && !IsNil(o.InstanceSizeName) {
		return true
	}

	return false
}

// SetInstanceSizeName gets a reference to the given string and assigns it to the InstanceSizeName field.
func (o *ClusterProviderSettings) SetInstanceSizeName(v string) {
	o.InstanceSizeName = &v
	o.NullFields = removeNullField(o.NullFields, "InstanceSizeName")
}

// SetInstanceSizeNameNil sets InstanceSizeName to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetInstanceSizeNameNil() {
	o.InstanceSizeName = nil
	o.NullFields = addNullField(o.NullFields, "InstanceSizeName")
}

// GetRegionName returns the RegionName field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetRegionName() string {
	if o == nil || IsNil(o.RegionName) {
		var ret string
		return ret
	}
	return *o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetRegionNameOk() (*string, bool) {
	if o == nil || IsNil(o.RegionName) {
		return nil, false
	}

	return o.RegionName, true
}

// HasRegionName returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasRegionName() bool {
	if o != nil && !IsNil(o.RegionName) {
		return true
	}

	return false
}

// SetRegionName gets a reference to the given string and assigns it to the RegionName field.
func (o *ClusterProviderSettings) SetRegionName(v string) {
	o.RegionName = &v
	o.NullFields = removeNullField(o.NullFields, "RegionName")
}

// SetRegionNameNil sets RegionName to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetRegionNameNil() {
	o.RegionName = nil
	o.NullFields = addNullField(o.NullFields, "RegionName")
}

// GetVolumeType returns the VolumeType field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetVolumeType() string {
	if o == nil || IsNil(o.VolumeType) {
		var ret string
		return ret
	}
	return *o.VolumeType
}

// GetVolumeTypeOk returns a tuple with the VolumeType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetVolumeTypeOk() (*string, bool) {
	if o == nil || IsNil(o.VolumeType) {
		return nil, false
	}

	return o.VolumeType, true
}

// HasVolumeType returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasVolumeType() bool {
	if o != nil && !IsNil(o.VolumeType) {
		return true
	}

	return false
}

// SetVolumeType gets a reference to the given string and assigns it to the VolumeType field.
func (o *ClusterProviderSettings) SetVolumeType(v string) {
	o.VolumeType = &v
	o.NullFields = removeNullField(o.NullFields, "VolumeType")
}

// SetVolumeTypeNil sets VolumeType to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetVolumeTypeNil() {
	o.VolumeType = nil
	o.NullFields = addNullField(o.NullFields, "VolumeType")
}

// GetDiskTypeName returns the DiskTypeName field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetDiskTypeName() string {
	if o == nil || IsNil(o.DiskTypeName) {
		var ret string
		return ret
	}
	return *o.DiskTypeName
}

// GetDiskTypeNameOk returns a tuple with the DiskTypeName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetDiskTypeNameOk() (*string, bool) {
	if o == nil || IsNil(o.DiskTypeName) {
		return nil, false
	}

	return o.DiskTypeName, true
}

// HasDiskTypeName returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasDiskTypeName() bool {
	if o != nil && !IsNil(o.DiskTypeName) {
		return true
	}

	return false
}

// SetDiskTypeName gets a reference to the given string and assigns it to the DiskTypeName field.
func (o *ClusterProviderSettings) SetDiskTypeName(v string) {
	o.DiskTypeName = &v
	o.NullFields = removeNullField(o.NullFields, "DiskTypeName")
}

// SetDiskTypeNameNil sets DiskTypeName to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetDiskTypeNameNil() {
	o.DiskTypeName = nil
	o.NullFields = addNullField(o.NullFields, "DiskTypeName")
}

// GetBackingProviderName returns the BackingProviderName field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetBackingProviderName() string {
	if o == nil || IsNil(o.BackingProviderName) {
		var ret string
		return ret
	}
	return *o.BackingProviderName
}

// GetBackingProviderNameOk returns a tuple with the BackingProviderName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetBackingProviderNameOk() (*string, bool) {
	if o == nil || IsNil(o.BackingProviderName) {
		return nil, false
	}

	return o.BackingProviderName, true
}

// HasBackingProviderName returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasBackingProviderName() bool {
	if o != nil && !IsNil(o.BackingProviderName) {
		return true
	}

	return false
}

// SetBackingProviderName gets a reference to the given string and assigns it to the BackingProviderName field.
func (o *ClusterProviderSettings) SetBackingProviderName(v string) {
	o.BackingProviderName = &v
	o.NullFields = removeNullField(o.NullFields, "BackingProviderName")
}

// SetBackingProviderNameNil sets BackingProviderName to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetBackingProviderNameNil() {
	o.BackingProviderName = nil
	o.NullFields = addNullField(o.NullFields, "BackingProviderName")
}

// GetEffectiveInstanceSizeName returns the EffectiveInstanceSizeName field value if set, zero value otherwise
func (o *ClusterProviderSettings) GetEffectiveInstanceSizeName() string {
	if o == nil || IsNil(o.EffectiveInstanceSizeName) {
		var ret string
		return ret
	}
	return *o.EffectiveInstanceSizeName
}

// GetEffectiveInstanceSizeNameOk returns a tuple with the EffectiveInstanceSizeName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ClusterProviderSettings) GetEffectiveInstanceSizeNameOk() (*string, bool) {
	if o == nil || IsNil(o.EffectiveInstanceSizeName) {
		return nil, false
	}

	return o.EffectiveInstanceSizeName, true
}

// HasEffectiveInstanceSizeName returns a boolean if a field has been set.
func (o *ClusterProviderSettings) HasEffectiveInstanceSizeName() bool {
	if o != nil && !IsNil(o.EffectiveInstanceSizeName) {
		return true
	}

	return false
}

// SetEffectiveInstanceSizeName gets a reference to the given string and assigns it to the EffectiveInstanceSizeName field.
func (o *ClusterProviderSettings) SetEffectiveInstanceSizeName(v string) {
	o.EffectiveInstanceSizeName = &v
	o.NullFields = removeNullField(o.NullFields, "EffectiveInstanceSizeName")
}

// SetEffectiveInstanceSizeNameNil sets EffectiveInstanceSizeName to an explicit JSON null when marshaled.
func (o *ClusterProviderSettings) SetEffectiveInstanceSizeNameNil() {
	o.EffectiveInstanceSizeName = nil
	o.NullFields = addNullField(o.NullFields, "EffectiveInstanceSizeName")
}
