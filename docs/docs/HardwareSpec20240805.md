# HardwareSpec20240805

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DiskSizeGB** | Pointer to **float64** | Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.   This value must be equal for all shards and node types.   This value is not configurable on M0/M2/M5 clusters.   MongoDB Cloud requires this parameter if you set &#x60;replicationSpecs&#x60;.   If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value.    Storage charge calculations depend on whether you choose the default value or a custom value.   The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier. | [optional] 
**DiskIOPS** | Pointer to **int** | Target IOPS (Input/Output Operations Per Second) desired for storage attached to this hardware. Only configurable for Gen 2 instance sizes.   Change this parameter if you:  - set &#x60;\&quot;replicationSpecs[n].regionConfigs[m].providerName\&quot; : \&quot;GCP\&quot;&#x60;. - set &#x60;\&quot;replicationSpecs[n].regionConfigs[m].electableSpecs.instanceSize\&quot;&#x60; to a Gen 2 instance size (&#x60;\&quot;M30_GEN_2\&quot;&#x60; or greater).  The maximum input/output operations per second (IOPS) depend on the selected &#x60;.instanceSize&#x60; and &#x60;.diskSizeGB&#x60;. This parameter defaults to the standard IOPS value for the selected &#x60;.diskSizeGB&#x60;. Changing this value impacts cluster cost. | [optional] 
**DiskThroughput** | Pointer to **int** | Throughput (in MiB/s) provisioned for storage attached to this hardware. Only returned for Gen 2 instance sizes. | [optional] [readonly] 
**EbsVolumeType** | Pointer to **string** | Type of storage you want to attach to your AWS-provisioned cluster.  - &#x60;STANDARD&#x60; volume types can&#39;t exceed the default input/output operations per second (IOPS) rate for the selected volume size.   - &#x60;PROVISIONED&#x60; volume types must fall within the allowable IOPS range for the selected volume size.  - &#x60;HIGH_PERFORMANCE&#x60; volume types use IO2 EBS volumes and must fall within the allowable IOPS range for the selected volume size.  NVMe clusters require either &#x60;PROVISIONED&#x60; or &#x60;HIGH_PERFORMANCE&#x60;. | [optional] [default to "STANDARD"]
**InstanceSize** | Pointer to **string** | Hardware specification for the instances in this M0/M2/M5 tier cluster. Possible values are &#x60;M10&#x60;, &#x60;M20&#x60;, &#x60;M30&#x60;, &#x60;M40&#x60;, &#x60;M50&#x60;, &#x60;M60&#x60;, &#x60;M80&#x60;, &#x60;M100&#x60;, &#x60;M140&#x60;, &#x60;M200&#x60;, &#x60;M300&#x60;, &#x60;R40&#x60;, &#x60;R50&#x60;, &#x60;R60&#x60;, &#x60;R80&#x60;, &#x60;R200&#x60;, &#x60;R300&#x60;, &#x60;R400&#x60;, &#x60;R700&#x60;, &#x60;M40_NVME&#x60;, &#x60;M50_NVME&#x60;, &#x60;M60_NVME&#x60;, &#x60;M80_NVME&#x60;, &#x60;M200_NVME&#x60;, &#x60;M400_NVME&#x60;, &#x60;M30_GEN_2&#x60;, &#x60;M40_GEN_2&#x60;, &#x60;M50_GEN_2&#x60;, &#x60;M60_GEN_2&#x60;, &#x60;M80_GEN_2&#x60;, &#x60;M140_GEN_2&#x60;, &#x60;M200_GEN_2&#x60;, &#x60;M300_GEN_2&#x60;, &#x60;M700_GEN_2&#x60;, &#x60;R40_GEN_2&#x60;, &#x60;R50_GEN_2&#x60;, &#x60;R60_GEN_2&#x60;, &#x60;R80_GEN_2&#x60;, &#x60;R200_GEN_2&#x60;, &#x60;R300_GEN_2&#x60;, &#x60;R400_GEN_2&#x60;, &#x60;R700_GEN_2&#x60;, &#x60;M40_NVME_GEN_2&#x60;, &#x60;M50_NVME_GEN_2&#x60;, &#x60;M60_NVME_GEN_2&#x60;, &#x60;M80_NVME_GEN_2&#x60;, &#x60;M200_NVME_GEN_2&#x60;, &#x60;M400_NVME_GEN_2&#x60;, &#x60;M90&#x60;, &#x60;M300_NVME&#x60;, &#x60;M600_NVME&#x60;, &#x60;M250&#x60;, &#x60;M400&#x60;, &#x60;R600&#x60;, &#x60;M0&#x60;, &#x60;M2&#x60;, and &#x60;M5&#x60;. | [optional] 
**NodeCount** | Pointer to **int** | Number of nodes of the given type for MongoDB Cloud to deploy to the region. | [optional] 
**EffectiveInstanceSize** | Pointer to **string** | The true tenant instance size. This is present to support backwards compatibility for deprecated provider types and/or instance sizes. Possible values are &#x60;FLEX&#x60;, &#x60;M2&#x60;, &#x60;M5&#x60;, and &#x60;M0&#x60;. | [optional] [readonly] 

## Methods

### NewHardwareSpec20240805

`func NewHardwareSpec20240805() *HardwareSpec20240805`

NewHardwareSpec20240805 instantiates a new HardwareSpec20240805 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHardwareSpec20240805WithDefaults

`func NewHardwareSpec20240805WithDefaults() *HardwareSpec20240805`

NewHardwareSpec20240805WithDefaults instantiates a new HardwareSpec20240805 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDiskSizeGB

`func (o *HardwareSpec20240805) GetDiskSizeGB() float64`

GetDiskSizeGB returns the DiskSizeGB field if non-nil, zero value otherwise.

### GetDiskSizeGBOk

`func (o *HardwareSpec20240805) GetDiskSizeGBOk() (*float64, bool)`

GetDiskSizeGBOk returns a tuple with the DiskSizeGB field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiskSizeGB

`func (o *HardwareSpec20240805) SetDiskSizeGB(v float64)`

SetDiskSizeGB sets DiskSizeGB field to given value.

### HasDiskSizeGB

`func (o *HardwareSpec20240805) HasDiskSizeGB() bool`

HasDiskSizeGB returns a boolean if a field has been set.

### SetDiskSizeGBNil

`func (o *HardwareSpec20240805) SetDiskSizeGBNil()`

SetDiskSizeGBNil sets DiskSizeGB to an explicit JSON null when marshaled, overriding any value previously set with SetDiskSizeGB. Calling SetDiskSizeGB again clears the null override.

### GetDiskIOPS

`func (o *HardwareSpec20240805) GetDiskIOPS() int`

GetDiskIOPS returns the DiskIOPS field if non-nil, zero value otherwise.

### GetDiskIOPSOk

`func (o *HardwareSpec20240805) GetDiskIOPSOk() (*int, bool)`

GetDiskIOPSOk returns a tuple with the DiskIOPS field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiskIOPS

`func (o *HardwareSpec20240805) SetDiskIOPS(v int)`

SetDiskIOPS sets DiskIOPS field to given value.

### HasDiskIOPS

`func (o *HardwareSpec20240805) HasDiskIOPS() bool`

HasDiskIOPS returns a boolean if a field has been set.

### SetDiskIOPSNil

`func (o *HardwareSpec20240805) SetDiskIOPSNil()`

SetDiskIOPSNil sets DiskIOPS to an explicit JSON null when marshaled, overriding any value previously set with SetDiskIOPS. Calling SetDiskIOPS again clears the null override.

### GetDiskThroughput

`func (o *HardwareSpec20240805) GetDiskThroughput() int`

GetDiskThroughput returns the DiskThroughput field if non-nil, zero value otherwise.

### GetDiskThroughputOk

`func (o *HardwareSpec20240805) GetDiskThroughputOk() (*int, bool)`

GetDiskThroughputOk returns a tuple with the DiskThroughput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiskThroughput

`func (o *HardwareSpec20240805) SetDiskThroughput(v int)`

SetDiskThroughput sets DiskThroughput field to given value.

### HasDiskThroughput

`func (o *HardwareSpec20240805) HasDiskThroughput() bool`

HasDiskThroughput returns a boolean if a field has been set.

### SetDiskThroughputNil

`func (o *HardwareSpec20240805) SetDiskThroughputNil()`

SetDiskThroughputNil sets DiskThroughput to an explicit JSON null when marshaled, overriding any value previously set with SetDiskThroughput. Calling SetDiskThroughput again clears the null override.

### GetEbsVolumeType

`func (o *HardwareSpec20240805) GetEbsVolumeType() string`

GetEbsVolumeType returns the EbsVolumeType field if non-nil, zero value otherwise.

### GetEbsVolumeTypeOk

`func (o *HardwareSpec20240805) GetEbsVolumeTypeOk() (*string, bool)`

GetEbsVolumeTypeOk returns a tuple with the EbsVolumeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEbsVolumeType

`func (o *HardwareSpec20240805) SetEbsVolumeType(v string)`

SetEbsVolumeType sets EbsVolumeType field to given value.

### HasEbsVolumeType

`func (o *HardwareSpec20240805) HasEbsVolumeType() bool`

HasEbsVolumeType returns a boolean if a field has been set.

### SetEbsVolumeTypeNil

`func (o *HardwareSpec20240805) SetEbsVolumeTypeNil()`

SetEbsVolumeTypeNil sets EbsVolumeType to an explicit JSON null when marshaled, overriding any value previously set with SetEbsVolumeType. Calling SetEbsVolumeType again clears the null override.

### GetInstanceSize

`func (o *HardwareSpec20240805) GetInstanceSize() string`

GetInstanceSize returns the InstanceSize field if non-nil, zero value otherwise.

### GetInstanceSizeOk

`func (o *HardwareSpec20240805) GetInstanceSizeOk() (*string, bool)`

GetInstanceSizeOk returns a tuple with the InstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceSize

`func (o *HardwareSpec20240805) SetInstanceSize(v string)`

SetInstanceSize sets InstanceSize field to given value.

### HasInstanceSize

`func (o *HardwareSpec20240805) HasInstanceSize() bool`

HasInstanceSize returns a boolean if a field has been set.

### SetInstanceSizeNil

`func (o *HardwareSpec20240805) SetInstanceSizeNil()`

SetInstanceSizeNil sets InstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetInstanceSize. Calling SetInstanceSize again clears the null override.

### GetNodeCount

`func (o *HardwareSpec20240805) GetNodeCount() int`

GetNodeCount returns the NodeCount field if non-nil, zero value otherwise.

### GetNodeCountOk

`func (o *HardwareSpec20240805) GetNodeCountOk() (*int, bool)`

GetNodeCountOk returns a tuple with the NodeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeCount

`func (o *HardwareSpec20240805) SetNodeCount(v int)`

SetNodeCount sets NodeCount field to given value.

### HasNodeCount

`func (o *HardwareSpec20240805) HasNodeCount() bool`

HasNodeCount returns a boolean if a field has been set.

### SetNodeCountNil

`func (o *HardwareSpec20240805) SetNodeCountNil()`

SetNodeCountNil sets NodeCount to an explicit JSON null when marshaled, overriding any value previously set with SetNodeCount. Calling SetNodeCount again clears the null override.

### GetEffectiveInstanceSize

`func (o *HardwareSpec20240805) GetEffectiveInstanceSize() string`

GetEffectiveInstanceSize returns the EffectiveInstanceSize field if non-nil, zero value otherwise.

### GetEffectiveInstanceSizeOk

`func (o *HardwareSpec20240805) GetEffectiveInstanceSizeOk() (*string, bool)`

GetEffectiveInstanceSizeOk returns a tuple with the EffectiveInstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveInstanceSize

`func (o *HardwareSpec20240805) SetEffectiveInstanceSize(v string)`

SetEffectiveInstanceSize sets EffectiveInstanceSize field to given value.

### HasEffectiveInstanceSize

`func (o *HardwareSpec20240805) HasEffectiveInstanceSize() bool`

HasEffectiveInstanceSize returns a boolean if a field has been set.

### SetEffectiveInstanceSizeNil

`func (o *HardwareSpec20240805) SetEffectiveInstanceSizeNil()`

SetEffectiveInstanceSizeNil sets EffectiveInstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveInstanceSize. Calling SetEffectiveInstanceSize again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


