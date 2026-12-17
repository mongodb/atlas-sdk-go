# ClusterProviderSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProviderName** | **string** |  | 
**AutoScaling** | Pointer to [**ClusterFreeAutoScaling**](ClusterFreeAutoScaling.md) |  | [optional] 
**DiskIOPS** | Pointer to **int** | Maximum Disk Input/Output Operations per Second (IOPS) that the database host can perform. | [optional] 
**EncryptEBSVolume** | Pointer to **bool** | Deprecated: Flag that indicates whether the Amazon Elastic Block Store (EBS) encryption feature encrypts the host&#39;s root volume for both data at rest within the volume and for data moving between the volume and the cluster. Clusters always have this setting enabled. | [optional] [default to true]
**InstanceSizeName** | Pointer to **string** | Cluster tier, with a default storage and memory capacity, that applies to all the data-bearing hosts in your cluster. You must set &#x60;providerSettings.providerName&#x60; to &#x60;FLEX&#x60; and specify the cloud service provider in &#x60;providerSettings.backingProviderName&#x60;. Additional possible values are &#x60;M10&#x60;, &#x60;M20&#x60;, &#x60;M30&#x60;, &#x60;M40&#x60;, &#x60;M50&#x60;, &#x60;M60&#x60;, &#x60;M80&#x60;, &#x60;M100&#x60;, &#x60;M140&#x60;, &#x60;M200&#x60;, &#x60;M300&#x60;, &#x60;R40&#x60;, &#x60;R50&#x60;, &#x60;R60&#x60;, &#x60;R80&#x60;, &#x60;R200&#x60;, &#x60;R300&#x60;, &#x60;R400&#x60;, &#x60;R700&#x60;, &#x60;M40_NVME&#x60;, &#x60;M50_NVME&#x60;, &#x60;M60_NVME&#x60;, &#x60;M80_NVME&#x60;, &#x60;M200_NVME&#x60;, &#x60;M400_NVME&#x60;, &#x60;M30_GEN_2&#x60;, &#x60;M40_GEN_2&#x60;, &#x60;M50_GEN_2&#x60;, &#x60;M60_GEN_2&#x60;, &#x60;M80_GEN_2&#x60;, &#x60;M140_GEN_2&#x60;, &#x60;M200_GEN_2&#x60;, &#x60;M300_GEN_2&#x60;, &#x60;M700_GEN_2&#x60;, &#x60;R40_GEN_2&#x60;, &#x60;R50_GEN_2&#x60;, &#x60;R60_GEN_2&#x60;, &#x60;R80_GEN_2&#x60;, &#x60;R200_GEN_2&#x60;, &#x60;R300_GEN_2&#x60;, &#x60;R400_GEN_2&#x60;, &#x60;R700_GEN_2&#x60;, &#x60;M40_NVME_GEN_2&#x60;, &#x60;M50_NVME_GEN_2&#x60;, &#x60;M60_NVME_GEN_2&#x60;, &#x60;M80_NVME_GEN_2&#x60;, &#x60;M200_NVME_GEN_2&#x60;, &#x60;M400_NVME_GEN_2&#x60;, &#x60;M90&#x60;, &#x60;M300_NVME&#x60;, &#x60;M600_NVME&#x60;, &#x60;M250&#x60;, &#x60;M400&#x60;, &#x60;R600&#x60;, &#x60;M0&#x60;, &#x60;M2&#x60;, and &#x60;M5&#x60;. | [optional] 
**RegionName** | Pointer to **string** | Human-readable label that identifies the geographic location of your MongoDB cluster. The region you choose can affect network latency for clients accessing your databases. For a complete list of region names, see [AWS](https://docs.atlas.mongodb.com/reference/amazon-aws/#std-label-amazon-aws), [GCP](https://docs.atlas.mongodb.com/reference/google-gcp/), and [Azure](https://docs.atlas.mongodb.com/reference/microsoft-azure/). | [optional] 
**VolumeType** | Pointer to **string** | Disk Input/Output Operations per Second (IOPS) setting for Amazon Web Services (AWS) storage that you configure only for AWS. Specify whether Disk Input/Output Operations per Second (IOPS) must not exceed the default Input/Output Operations per Second (IOPS) rate for the selected volume size (&#x60;STANDARD&#x60;), or must fall within the allowable Input/Output Operations per Second (IOPS) range for the selected volume size (&#x60;PROVISIONED&#x60; or &#x60;HIGH_PERFORMANCE&#x60;). NVMe clusters require either &#x60;PROVISIONED&#x60; or &#x60;HIGH_PERFORMANCE&#x60;. | [optional] 
**DiskTypeName** | Pointer to **string** | Disk type that corresponds to the host&#39;s root volume for Azure instances. If omitted, the default disk type for the selected &#x60;providerSettings.instanceSizeName&#x60; applies. Possible values are &#x60;P2&#x60;, &#x60;P3&#x60;, &#x60;P4&#x60;, &#x60;P6&#x60;, &#x60;P10&#x60;, &#x60;P15&#x60;, &#x60;P20&#x60;, &#x60;P30&#x60;, &#x60;P40&#x60;, and &#x60;P50&#x60;. | [optional] 
**BackingProviderName** | Pointer to **string** | Cloud service provider on which MongoDB Cloud provisioned the multi-tenant host. The resource returns this parameter when &#x60;providerSettings.providerName&#x60; is &#x60;FLEX&#x60; and &#x60;providerSetting.instanceSizeName&#x60; is &#x60;FLEX&#x60;. Possible values are &#x60;AWS&#x60;, &#x60;GCP&#x60;, and &#x60;AZURE&#x60;. | [optional] 
**EffectiveInstanceSizeName** | Pointer to **string** | The true tenant instance size. This is present to support backwards compatibility for deprecated provider types and/or instance sizes. Possible values are &#x60;FLEX&#x60;, &#x60;M2&#x60;, &#x60;M5&#x60;, and &#x60;M0&#x60;. | [optional] [readonly] 

## Methods

### NewClusterProviderSettings

`func NewClusterProviderSettings(providerName string, ) *ClusterProviderSettings`

NewClusterProviderSettings instantiates a new ClusterProviderSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClusterProviderSettingsWithDefaults

`func NewClusterProviderSettingsWithDefaults() *ClusterProviderSettings`

NewClusterProviderSettingsWithDefaults instantiates a new ClusterProviderSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProviderName

`func (o *ClusterProviderSettings) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ClusterProviderSettings) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ClusterProviderSettings) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### GetAutoScaling

`func (o *ClusterProviderSettings) GetAutoScaling() ClusterFreeAutoScaling`

GetAutoScaling returns the AutoScaling field if non-nil, zero value otherwise.

### GetAutoScalingOk

`func (o *ClusterProviderSettings) GetAutoScalingOk() (*ClusterFreeAutoScaling, bool)`

GetAutoScalingOk returns a tuple with the AutoScaling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoScaling

`func (o *ClusterProviderSettings) SetAutoScaling(v ClusterFreeAutoScaling)`

SetAutoScaling sets AutoScaling field to given value.

### HasAutoScaling

`func (o *ClusterProviderSettings) HasAutoScaling() bool`

HasAutoScaling returns a boolean if a field has been set.

### SetAutoScalingNil

`func (o *ClusterProviderSettings) SetAutoScalingNil()`

SetAutoScalingNil sets AutoScaling to an explicit JSON null when marshaled, overriding any value previously set with SetAutoScaling. Calling SetAutoScaling again clears the null override.

### GetDiskIOPS

`func (o *ClusterProviderSettings) GetDiskIOPS() int`

GetDiskIOPS returns the DiskIOPS field if non-nil, zero value otherwise.

### GetDiskIOPSOk

`func (o *ClusterProviderSettings) GetDiskIOPSOk() (*int, bool)`

GetDiskIOPSOk returns a tuple with the DiskIOPS field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiskIOPS

`func (o *ClusterProviderSettings) SetDiskIOPS(v int)`

SetDiskIOPS sets DiskIOPS field to given value.

### HasDiskIOPS

`func (o *ClusterProviderSettings) HasDiskIOPS() bool`

HasDiskIOPS returns a boolean if a field has been set.

### SetDiskIOPSNil

`func (o *ClusterProviderSettings) SetDiskIOPSNil()`

SetDiskIOPSNil sets DiskIOPS to an explicit JSON null when marshaled, overriding any value previously set with SetDiskIOPS. Calling SetDiskIOPS again clears the null override.

### GetEncryptEBSVolume

`func (o *ClusterProviderSettings) GetEncryptEBSVolume() bool`

GetEncryptEBSVolume returns the EncryptEBSVolume field if non-nil, zero value otherwise.

### GetEncryptEBSVolumeOk

`func (o *ClusterProviderSettings) GetEncryptEBSVolumeOk() (*bool, bool)`

GetEncryptEBSVolumeOk returns a tuple with the EncryptEBSVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptEBSVolume

`func (o *ClusterProviderSettings) SetEncryptEBSVolume(v bool)`

SetEncryptEBSVolume sets EncryptEBSVolume field to given value.

### HasEncryptEBSVolume

`func (o *ClusterProviderSettings) HasEncryptEBSVolume() bool`

HasEncryptEBSVolume returns a boolean if a field has been set.

### SetEncryptEBSVolumeNil

`func (o *ClusterProviderSettings) SetEncryptEBSVolumeNil()`

SetEncryptEBSVolumeNil sets EncryptEBSVolume to an explicit JSON null when marshaled, overriding any value previously set with SetEncryptEBSVolume. Calling SetEncryptEBSVolume again clears the null override.

### GetInstanceSizeName

`func (o *ClusterProviderSettings) GetInstanceSizeName() string`

GetInstanceSizeName returns the InstanceSizeName field if non-nil, zero value otherwise.

### GetInstanceSizeNameOk

`func (o *ClusterProviderSettings) GetInstanceSizeNameOk() (*string, bool)`

GetInstanceSizeNameOk returns a tuple with the InstanceSizeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceSizeName

`func (o *ClusterProviderSettings) SetInstanceSizeName(v string)`

SetInstanceSizeName sets InstanceSizeName field to given value.

### HasInstanceSizeName

`func (o *ClusterProviderSettings) HasInstanceSizeName() bool`

HasInstanceSizeName returns a boolean if a field has been set.

### SetInstanceSizeNameNil

`func (o *ClusterProviderSettings) SetInstanceSizeNameNil()`

SetInstanceSizeNameNil sets InstanceSizeName to an explicit JSON null when marshaled, overriding any value previously set with SetInstanceSizeName. Calling SetInstanceSizeName again clears the null override.

### GetRegionName

`func (o *ClusterProviderSettings) GetRegionName() string`

GetRegionName returns the RegionName field if non-nil, zero value otherwise.

### GetRegionNameOk

`func (o *ClusterProviderSettings) GetRegionNameOk() (*string, bool)`

GetRegionNameOk returns a tuple with the RegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionName

`func (o *ClusterProviderSettings) SetRegionName(v string)`

SetRegionName sets RegionName field to given value.

### HasRegionName

`func (o *ClusterProviderSettings) HasRegionName() bool`

HasRegionName returns a boolean if a field has been set.

### SetRegionNameNil

`func (o *ClusterProviderSettings) SetRegionNameNil()`

SetRegionNameNil sets RegionName to an explicit JSON null when marshaled, overriding any value previously set with SetRegionName. Calling SetRegionName again clears the null override.

### GetVolumeType

`func (o *ClusterProviderSettings) GetVolumeType() string`

GetVolumeType returns the VolumeType field if non-nil, zero value otherwise.

### GetVolumeTypeOk

`func (o *ClusterProviderSettings) GetVolumeTypeOk() (*string, bool)`

GetVolumeTypeOk returns a tuple with the VolumeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolumeType

`func (o *ClusterProviderSettings) SetVolumeType(v string)`

SetVolumeType sets VolumeType field to given value.

### HasVolumeType

`func (o *ClusterProviderSettings) HasVolumeType() bool`

HasVolumeType returns a boolean if a field has been set.

### SetVolumeTypeNil

`func (o *ClusterProviderSettings) SetVolumeTypeNil()`

SetVolumeTypeNil sets VolumeType to an explicit JSON null when marshaled, overriding any value previously set with SetVolumeType. Calling SetVolumeType again clears the null override.

### GetDiskTypeName

`func (o *ClusterProviderSettings) GetDiskTypeName() string`

GetDiskTypeName returns the DiskTypeName field if non-nil, zero value otherwise.

### GetDiskTypeNameOk

`func (o *ClusterProviderSettings) GetDiskTypeNameOk() (*string, bool)`

GetDiskTypeNameOk returns a tuple with the DiskTypeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiskTypeName

`func (o *ClusterProviderSettings) SetDiskTypeName(v string)`

SetDiskTypeName sets DiskTypeName field to given value.

### HasDiskTypeName

`func (o *ClusterProviderSettings) HasDiskTypeName() bool`

HasDiskTypeName returns a boolean if a field has been set.

### SetDiskTypeNameNil

`func (o *ClusterProviderSettings) SetDiskTypeNameNil()`

SetDiskTypeNameNil sets DiskTypeName to an explicit JSON null when marshaled, overriding any value previously set with SetDiskTypeName. Calling SetDiskTypeName again clears the null override.

### GetBackingProviderName

`func (o *ClusterProviderSettings) GetBackingProviderName() string`

GetBackingProviderName returns the BackingProviderName field if non-nil, zero value otherwise.

### GetBackingProviderNameOk

`func (o *ClusterProviderSettings) GetBackingProviderNameOk() (*string, bool)`

GetBackingProviderNameOk returns a tuple with the BackingProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackingProviderName

`func (o *ClusterProviderSettings) SetBackingProviderName(v string)`

SetBackingProviderName sets BackingProviderName field to given value.

### HasBackingProviderName

`func (o *ClusterProviderSettings) HasBackingProviderName() bool`

HasBackingProviderName returns a boolean if a field has been set.

### SetBackingProviderNameNil

`func (o *ClusterProviderSettings) SetBackingProviderNameNil()`

SetBackingProviderNameNil sets BackingProviderName to an explicit JSON null when marshaled, overriding any value previously set with SetBackingProviderName. Calling SetBackingProviderName again clears the null override.

### GetEffectiveInstanceSizeName

`func (o *ClusterProviderSettings) GetEffectiveInstanceSizeName() string`

GetEffectiveInstanceSizeName returns the EffectiveInstanceSizeName field if non-nil, zero value otherwise.

### GetEffectiveInstanceSizeNameOk

`func (o *ClusterProviderSettings) GetEffectiveInstanceSizeNameOk() (*string, bool)`

GetEffectiveInstanceSizeNameOk returns a tuple with the EffectiveInstanceSizeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveInstanceSizeName

`func (o *ClusterProviderSettings) SetEffectiveInstanceSizeName(v string)`

SetEffectiveInstanceSizeName sets EffectiveInstanceSizeName field to given value.

### HasEffectiveInstanceSizeName

`func (o *ClusterProviderSettings) HasEffectiveInstanceSizeName() bool`

HasEffectiveInstanceSizeName returns a boolean if a field has been set.

### SetEffectiveInstanceSizeNameNil

`func (o *ClusterProviderSettings) SetEffectiveInstanceSizeNameNil()`

SetEffectiveInstanceSizeNameNil sets EffectiveInstanceSizeName to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveInstanceSizeName. Calling SetEffectiveInstanceSizeName again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


