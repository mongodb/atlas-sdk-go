# AdvancedComputeAutoScaling

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Flag that indicates whether instance size reactive auto-scaling is enabled.  - Set to &#x60;true&#x60; to enable instance size reactive auto-scaling. If enabled, you must specify a value for &#x60;replicationSpecs[n].regionConfigs[m].autoScaling.compute.maxInstanceSize&#x60;. - Set to &#x60;false&#x60; to disable instance size reactive auto-scaling. | [optional] 
**MaxInstanceSize** | Pointer to **string** | Instance size boundary to which your cluster can automatically scale. Possible values are &#x60;M10&#x60;, &#x60;M20&#x60;, &#x60;M30&#x60;, &#x60;M40&#x60;, &#x60;M50&#x60;, &#x60;M60&#x60;, &#x60;M80&#x60;, &#x60;M100&#x60;, &#x60;M140&#x60;, &#x60;M200&#x60;, &#x60;M300&#x60;, &#x60;R40&#x60;, &#x60;R50&#x60;, &#x60;R60&#x60;, &#x60;R80&#x60;, &#x60;R200&#x60;, &#x60;R300&#x60;, &#x60;R400&#x60;, &#x60;R700&#x60;, &#x60;M40_NVME&#x60;, &#x60;M50_NVME&#x60;, &#x60;M60_NVME&#x60;, &#x60;M80_NVME&#x60;, &#x60;M200_NVME&#x60;, &#x60;M400_NVME&#x60;, &#x60;M30_GEN_2&#x60;, &#x60;M40_GEN_2&#x60;, &#x60;M50_GEN_2&#x60;, &#x60;M60_GEN_2&#x60;, &#x60;M80_GEN_2&#x60;, &#x60;M140_GEN_2&#x60;, &#x60;M200_GEN_2&#x60;, &#x60;M300_GEN_2&#x60;, &#x60;M700_GEN_2&#x60;, &#x60;R40_GEN_2&#x60;, &#x60;R50_GEN_2&#x60;, &#x60;R60_GEN_2&#x60;, &#x60;R80_GEN_2&#x60;, &#x60;R200_GEN_2&#x60;, &#x60;R300_GEN_2&#x60;, &#x60;R400_GEN_2&#x60;, &#x60;R700_GEN_2&#x60;, &#x60;M40_NVME_GEN_2&#x60;, &#x60;M50_NVME_GEN_2&#x60;, &#x60;M60_NVME_GEN_2&#x60;, &#x60;M80_NVME_GEN_2&#x60;, &#x60;M200_NVME_GEN_2&#x60;, &#x60;M400_NVME_GEN_2&#x60;, &#x60;M90&#x60;, &#x60;M300_NVME&#x60;, &#x60;M600_NVME&#x60;, &#x60;M250&#x60;, &#x60;M400&#x60;, and &#x60;R600&#x60;. | [optional] [readonly] 
**MinInstanceSize** | Pointer to **string** | Instance size boundary to which your cluster can automatically scale. Possible values are &#x60;M10&#x60;, &#x60;M20&#x60;, &#x60;M30&#x60;, &#x60;M40&#x60;, &#x60;M50&#x60;, &#x60;M60&#x60;, &#x60;M80&#x60;, &#x60;M100&#x60;, &#x60;M140&#x60;, &#x60;M200&#x60;, &#x60;M300&#x60;, &#x60;R40&#x60;, &#x60;R50&#x60;, &#x60;R60&#x60;, &#x60;R80&#x60;, &#x60;R200&#x60;, &#x60;R300&#x60;, &#x60;R400&#x60;, &#x60;R700&#x60;, &#x60;M40_NVME&#x60;, &#x60;M50_NVME&#x60;, &#x60;M60_NVME&#x60;, &#x60;M80_NVME&#x60;, &#x60;M200_NVME&#x60;, &#x60;M400_NVME&#x60;, &#x60;M30_GEN_2&#x60;, &#x60;M40_GEN_2&#x60;, &#x60;M50_GEN_2&#x60;, &#x60;M60_GEN_2&#x60;, &#x60;M80_GEN_2&#x60;, &#x60;M140_GEN_2&#x60;, &#x60;M200_GEN_2&#x60;, &#x60;M300_GEN_2&#x60;, &#x60;M700_GEN_2&#x60;, &#x60;R40_GEN_2&#x60;, &#x60;R50_GEN_2&#x60;, &#x60;R60_GEN_2&#x60;, &#x60;R80_GEN_2&#x60;, &#x60;R200_GEN_2&#x60;, &#x60;R300_GEN_2&#x60;, &#x60;R400_GEN_2&#x60;, &#x60;R700_GEN_2&#x60;, &#x60;M40_NVME_GEN_2&#x60;, &#x60;M50_NVME_GEN_2&#x60;, &#x60;M60_NVME_GEN_2&#x60;, &#x60;M80_NVME_GEN_2&#x60;, &#x60;M200_NVME_GEN_2&#x60;, &#x60;M400_NVME_GEN_2&#x60;, &#x60;M90&#x60;, &#x60;M300_NVME&#x60;, &#x60;M600_NVME&#x60;, &#x60;M250&#x60;, &#x60;M400&#x60;, and &#x60;R600&#x60;. | [optional] [readonly] 
**ScaleDownEnabled** | Pointer to **bool** | Flag that indicates whether the instance size may scale down via reactive auto-scaling. MongoDB Cloud requires this parameter if &#x60;replicationSpecs[n].regionConfigs[m].autoScaling.compute.enabled&#x60; is &#x60;true&#x60;. If you enable this option, specify a value for &#x60;replicationSpecs[n].regionConfigs[m].autoScaling.compute.minInstanceSize&#x60;. | [optional] 

## Methods

### NewAdvancedComputeAutoScaling

`func NewAdvancedComputeAutoScaling() *AdvancedComputeAutoScaling`

NewAdvancedComputeAutoScaling instantiates a new AdvancedComputeAutoScaling object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdvancedComputeAutoScalingWithDefaults

`func NewAdvancedComputeAutoScalingWithDefaults() *AdvancedComputeAutoScaling`

NewAdvancedComputeAutoScalingWithDefaults instantiates a new AdvancedComputeAutoScaling object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *AdvancedComputeAutoScaling) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *AdvancedComputeAutoScaling) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *AdvancedComputeAutoScaling) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *AdvancedComputeAutoScaling) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### SetEnabledNil

`func (o *AdvancedComputeAutoScaling) SetEnabledNil()`

SetEnabledNil sets Enabled to an explicit JSON null when marshaled, overriding any value previously set with SetEnabled. Calling SetEnabled again clears the null override.

### GetMaxInstanceSize

`func (o *AdvancedComputeAutoScaling) GetMaxInstanceSize() string`

GetMaxInstanceSize returns the MaxInstanceSize field if non-nil, zero value otherwise.

### GetMaxInstanceSizeOk

`func (o *AdvancedComputeAutoScaling) GetMaxInstanceSizeOk() (*string, bool)`

GetMaxInstanceSizeOk returns a tuple with the MaxInstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxInstanceSize

`func (o *AdvancedComputeAutoScaling) SetMaxInstanceSize(v string)`

SetMaxInstanceSize sets MaxInstanceSize field to given value.

### HasMaxInstanceSize

`func (o *AdvancedComputeAutoScaling) HasMaxInstanceSize() bool`

HasMaxInstanceSize returns a boolean if a field has been set.

### SetMaxInstanceSizeNil

`func (o *AdvancedComputeAutoScaling) SetMaxInstanceSizeNil()`

SetMaxInstanceSizeNil sets MaxInstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetMaxInstanceSize. Calling SetMaxInstanceSize again clears the null override.

### GetMinInstanceSize

`func (o *AdvancedComputeAutoScaling) GetMinInstanceSize() string`

GetMinInstanceSize returns the MinInstanceSize field if non-nil, zero value otherwise.

### GetMinInstanceSizeOk

`func (o *AdvancedComputeAutoScaling) GetMinInstanceSizeOk() (*string, bool)`

GetMinInstanceSizeOk returns a tuple with the MinInstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinInstanceSize

`func (o *AdvancedComputeAutoScaling) SetMinInstanceSize(v string)`

SetMinInstanceSize sets MinInstanceSize field to given value.

### HasMinInstanceSize

`func (o *AdvancedComputeAutoScaling) HasMinInstanceSize() bool`

HasMinInstanceSize returns a boolean if a field has been set.

### SetMinInstanceSizeNil

`func (o *AdvancedComputeAutoScaling) SetMinInstanceSizeNil()`

SetMinInstanceSizeNil sets MinInstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetMinInstanceSize. Calling SetMinInstanceSize again clears the null override.

### GetScaleDownEnabled

`func (o *AdvancedComputeAutoScaling) GetScaleDownEnabled() bool`

GetScaleDownEnabled returns the ScaleDownEnabled field if non-nil, zero value otherwise.

### GetScaleDownEnabledOk

`func (o *AdvancedComputeAutoScaling) GetScaleDownEnabledOk() (*bool, bool)`

GetScaleDownEnabledOk returns a tuple with the ScaleDownEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScaleDownEnabled

`func (o *AdvancedComputeAutoScaling) SetScaleDownEnabled(v bool)`

SetScaleDownEnabled sets ScaleDownEnabled field to given value.

### HasScaleDownEnabled

`func (o *AdvancedComputeAutoScaling) HasScaleDownEnabled() bool`

HasScaleDownEnabled returns a boolean if a field has been set.

### SetScaleDownEnabledNil

`func (o *AdvancedComputeAutoScaling) SetScaleDownEnabledNil()`

SetScaleDownEnabledNil sets ScaleDownEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetScaleDownEnabled. Calling SetScaleDownEnabled again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


