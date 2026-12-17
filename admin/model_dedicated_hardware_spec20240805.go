// Code based on the AtlasAPI V2 OpenAPI file

package admin

// DedicatedHardwareSpec20240805 The current hardware specifications for read only nodes in the region.
type DedicatedHardwareSpec20240805 struct {
	// Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.   This value must be equal for all shards and node types.   This value is not configurable on M0/M2/M5 clusters.   MongoDB Cloud requires this parameter if you set `replicationSpecs`.   If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value.    Storage charge calculations depend on whether you choose the default value or a custom value.   The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.
	DiskSizeGB *float64 `json:"diskSizeGB,omitempty"`
	// Number of nodes of the given type for MongoDB Cloud to deploy to the region.
	NodeCount *int `json:"nodeCount,omitempty"`
	// Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.   Change this parameter if you:  - set `\"replicationSpecs[n].regionConfigs[m].providerName\" : \"GCP\"`. - set `\"replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize\"` to a Gen 2 instance size (`\"M30_GEN_2\"` or greater).  The maximum input/output operations per second (IOPS) depend on the selected `.instanceSize` and `.diskSizeGB`. This parameter defaults to the standard IOPS value for the selected `.diskSizeGB`. Changing this value impacts cluster cost.
	DiskIOPS *int `json:"diskIOPS,omitempty"`
	// Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes.
	// Read only field.
	DiskThroughput *int `json:"diskThroughput,omitempty"`
	// Type of storage you want to attach to your AWS-provisioned cluster.  - `STANDARD` volume types can't exceed the default input/output operations per second (IOPS) rate for the selected volume size.   - `PROVISIONED` volume types must fall within the allowable IOPS range for the selected volume size.  - `HIGH_PERFORMANCE` volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.  NVMe clusters require either `PROVISIONED` or `HIGH_PERFORMANCE`.
	EbsVolumeType *string `json:"ebsVolumeType,omitempty"`
	// Hardware specification for the instance sizes in this region in this shard. Each instance size has a default storage and memory capacity. Electable nodes and read-only nodes (known as \"base nodes\") within a single shard must use the same instance size. Analytics nodes can scale independently from base nodes within a shard. Both base nodes and analytics nodes can scale independently from their equivalents in other shards. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.
	InstanceSize *string `json:"instanceSize,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o DedicatedHardwareSpec20240805) MarshalJSON() ([]byte, error) {
	type noMethod DedicatedHardwareSpec20240805
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewDedicatedHardwareSpec20240805 instantiates a new DedicatedHardwareSpec20240805 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDedicatedHardwareSpec20240805() *DedicatedHardwareSpec20240805 {
	this := DedicatedHardwareSpec20240805{}
	var ebsVolumeType string = "STANDARD"
	this.EbsVolumeType = &ebsVolumeType
	return &this
}

// NewDedicatedHardwareSpec20240805WithDefaults instantiates a new DedicatedHardwareSpec20240805 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDedicatedHardwareSpec20240805WithDefaults() *DedicatedHardwareSpec20240805 {
	this := DedicatedHardwareSpec20240805{}
	var ebsVolumeType string = "STANDARD"
	this.EbsVolumeType = &ebsVolumeType
	return &this
}

// GetDiskSizeGB returns the DiskSizeGB field value if set, zero value otherwise
func (o *DedicatedHardwareSpec20240805) GetDiskSizeGB() float64 {
	if o == nil || IsNil(o.DiskSizeGB) {
		var ret float64
		return ret
	}
	return *o.DiskSizeGB
}

// GetDiskSizeGBOk returns a tuple with the DiskSizeGB field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DedicatedHardwareSpec20240805) GetDiskSizeGBOk() (*float64, bool) {
	if o == nil || IsNil(o.DiskSizeGB) {
		return nil, false
	}

	return o.DiskSizeGB, true
}

// HasDiskSizeGB returns a boolean if a field has been set.
func (o *DedicatedHardwareSpec20240805) HasDiskSizeGB() bool {
	if o != nil && !IsNil(o.DiskSizeGB) {
		return true
	}

	return false
}

// SetDiskSizeGB gets a reference to the given float64 and assigns it to the DiskSizeGB field.
func (o *DedicatedHardwareSpec20240805) SetDiskSizeGB(v float64) {
	o.DiskSizeGB = &v
	o.NullFields = removeNullField(o.NullFields, "DiskSizeGB")
}

// SetDiskSizeGBNil sets DiskSizeGB to an explicit JSON null when marshaled.
func (o *DedicatedHardwareSpec20240805) SetDiskSizeGBNil() {
	o.DiskSizeGB = nil
	o.NullFields = addNullField(o.NullFields, "DiskSizeGB")
}

// GetNodeCount returns the NodeCount field value if set, zero value otherwise
func (o *DedicatedHardwareSpec20240805) GetNodeCount() int {
	if o == nil || IsNil(o.NodeCount) {
		var ret int
		return ret
	}
	return *o.NodeCount
}

// GetNodeCountOk returns a tuple with the NodeCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DedicatedHardwareSpec20240805) GetNodeCountOk() (*int, bool) {
	if o == nil || IsNil(o.NodeCount) {
		return nil, false
	}

	return o.NodeCount, true
}

// HasNodeCount returns a boolean if a field has been set.
func (o *DedicatedHardwareSpec20240805) HasNodeCount() bool {
	if o != nil && !IsNil(o.NodeCount) {
		return true
	}

	return false
}

// SetNodeCount gets a reference to the given int and assigns it to the NodeCount field.
func (o *DedicatedHardwareSpec20240805) SetNodeCount(v int) {
	o.NodeCount = &v
	o.NullFields = removeNullField(o.NullFields, "NodeCount")
}

// SetNodeCountNil sets NodeCount to an explicit JSON null when marshaled.
func (o *DedicatedHardwareSpec20240805) SetNodeCountNil() {
	o.NodeCount = nil
	o.NullFields = addNullField(o.NullFields, "NodeCount")
}

// GetDiskIOPS returns the DiskIOPS field value if set, zero value otherwise
func (o *DedicatedHardwareSpec20240805) GetDiskIOPS() int {
	if o == nil || IsNil(o.DiskIOPS) {
		var ret int
		return ret
	}
	return *o.DiskIOPS
}

// GetDiskIOPSOk returns a tuple with the DiskIOPS field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DedicatedHardwareSpec20240805) GetDiskIOPSOk() (*int, bool) {
	if o == nil || IsNil(o.DiskIOPS) {
		return nil, false
	}

	return o.DiskIOPS, true
}

// HasDiskIOPS returns a boolean if a field has been set.
func (o *DedicatedHardwareSpec20240805) HasDiskIOPS() bool {
	if o != nil && !IsNil(o.DiskIOPS) {
		return true
	}

	return false
}

// SetDiskIOPS gets a reference to the given int and assigns it to the DiskIOPS field.
func (o *DedicatedHardwareSpec20240805) SetDiskIOPS(v int) {
	o.DiskIOPS = &v
	o.NullFields = removeNullField(o.NullFields, "DiskIOPS")
}

// SetDiskIOPSNil sets DiskIOPS to an explicit JSON null when marshaled.
func (o *DedicatedHardwareSpec20240805) SetDiskIOPSNil() {
	o.DiskIOPS = nil
	o.NullFields = addNullField(o.NullFields, "DiskIOPS")
}

// GetDiskThroughput returns the DiskThroughput field value if set, zero value otherwise
func (o *DedicatedHardwareSpec20240805) GetDiskThroughput() int {
	if o == nil || IsNil(o.DiskThroughput) {
		var ret int
		return ret
	}
	return *o.DiskThroughput
}

// GetDiskThroughputOk returns a tuple with the DiskThroughput field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DedicatedHardwareSpec20240805) GetDiskThroughputOk() (*int, bool) {
	if o == nil || IsNil(o.DiskThroughput) {
		return nil, false
	}

	return o.DiskThroughput, true
}

// HasDiskThroughput returns a boolean if a field has been set.
func (o *DedicatedHardwareSpec20240805) HasDiskThroughput() bool {
	if o != nil && !IsNil(o.DiskThroughput) {
		return true
	}

	return false
}

// SetDiskThroughput gets a reference to the given int and assigns it to the DiskThroughput field.
func (o *DedicatedHardwareSpec20240805) SetDiskThroughput(v int) {
	o.DiskThroughput = &v
	o.NullFields = removeNullField(o.NullFields, "DiskThroughput")
}

// SetDiskThroughputNil sets DiskThroughput to an explicit JSON null when marshaled.
func (o *DedicatedHardwareSpec20240805) SetDiskThroughputNil() {
	o.DiskThroughput = nil
	o.NullFields = addNullField(o.NullFields, "DiskThroughput")
}

// GetEbsVolumeType returns the EbsVolumeType field value if set, zero value otherwise
func (o *DedicatedHardwareSpec20240805) GetEbsVolumeType() string {
	if o == nil || IsNil(o.EbsVolumeType) {
		var ret string
		return ret
	}
	return *o.EbsVolumeType
}

// GetEbsVolumeTypeOk returns a tuple with the EbsVolumeType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DedicatedHardwareSpec20240805) GetEbsVolumeTypeOk() (*string, bool) {
	if o == nil || IsNil(o.EbsVolumeType) {
		return nil, false
	}

	return o.EbsVolumeType, true
}

// HasEbsVolumeType returns a boolean if a field has been set.
func (o *DedicatedHardwareSpec20240805) HasEbsVolumeType() bool {
	if o != nil && !IsNil(o.EbsVolumeType) {
		return true
	}

	return false
}

// SetEbsVolumeType gets a reference to the given string and assigns it to the EbsVolumeType field.
func (o *DedicatedHardwareSpec20240805) SetEbsVolumeType(v string) {
	o.EbsVolumeType = &v
	o.NullFields = removeNullField(o.NullFields, "EbsVolumeType")
}

// SetEbsVolumeTypeNil sets EbsVolumeType to an explicit JSON null when marshaled.
func (o *DedicatedHardwareSpec20240805) SetEbsVolumeTypeNil() {
	o.EbsVolumeType = nil
	o.NullFields = addNullField(o.NullFields, "EbsVolumeType")
}

// GetInstanceSize returns the InstanceSize field value if set, zero value otherwise
func (o *DedicatedHardwareSpec20240805) GetInstanceSize() string {
	if o == nil || IsNil(o.InstanceSize) {
		var ret string
		return ret
	}
	return *o.InstanceSize
}

// GetInstanceSizeOk returns a tuple with the InstanceSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DedicatedHardwareSpec20240805) GetInstanceSizeOk() (*string, bool) {
	if o == nil || IsNil(o.InstanceSize) {
		return nil, false
	}

	return o.InstanceSize, true
}

// HasInstanceSize returns a boolean if a field has been set.
func (o *DedicatedHardwareSpec20240805) HasInstanceSize() bool {
	if o != nil && !IsNil(o.InstanceSize) {
		return true
	}

	return false
}

// SetInstanceSize gets a reference to the given string and assigns it to the InstanceSize field.
func (o *DedicatedHardwareSpec20240805) SetInstanceSize(v string) {
	o.InstanceSize = &v
	o.NullFields = removeNullField(o.NullFields, "InstanceSize")
}

// SetInstanceSizeNil sets InstanceSize to an explicit JSON null when marshaled.
func (o *DedicatedHardwareSpec20240805) SetInstanceSizeNil() {
	o.InstanceSize = nil
	o.NullFields = addNullField(o.NullFields, "InstanceSize")
}
