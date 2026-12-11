# CloudRegionConfig20240805

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ElectableSpecs** | Pointer to [**HardwareSpec20240805**](HardwareSpec20240805.md) |  | [optional] 
**Priority** | Pointer to **int** | Precedence is given to this region when a primary election occurs. If your &#x60;regionConfigs&#x60; has only &#x60;readOnlySpecs&#x60;, &#x60;analyticsSpecs&#x60;, or both, set this value to &#x60;0&#x60;. If you have multiple &#x60;regionConfigs&#x60; objects (your cluster is multi-region or multi-cloud), they must have priorities in descending order. The highest priority is &#x60;7&#x60;.  **Example:** If you have three regions, their priorities would be &#x60;7&#x60;, &#x60;6&#x60;, and &#x60;5&#x60; respectively. If you added two more regions for supporting electable nodes, the priorities of those regions would be &#x60;4&#x60; and &#x60;3&#x60; respectively. | [optional] 
**ProviderName** | Pointer to **string** | Cloud service provider on which MongoDB Cloud provisions the hosts. Set dedicated clusters to &#x60;AWS&#x60;, &#x60;GCP&#x60;, &#x60;AZURE&#x60; or &#x60;TENANT&#x60;. Possible values are &#x60;AWS&#x60;, &#x60;AZURE&#x60;, &#x60;GCP&#x60;, and &#x60;TENANT&#x60;. | [optional] 
**RegionName** | Pointer to **string** | Physical location of your MongoDB cluster nodes. The region you choose can affect network latency for clients accessing your databases. The region name is only returned in the response for single-region clusters. When MongoDB Cloud deploys a dedicated cluster, it checks if a VPC or VPC connection exists for that provider and region. If not, MongoDB Cloud creates them as part of the deployment. It assigns the VPC a Classless Inter-Domain Routing (CIDR) block. To limit a new VPC peering connection to one Classless Inter-Domain Routing (CIDR) block and region, create the connection first. Deploy the cluster after the connection starts. GCP Clusters and Multi-region clusters require one VPC peering connection for each region. MongoDB nodes can use only the peering connection that resides in the same region as the nodes to communicate with the peered VPC. Possible values are &#x60;US_GOV_WEST_1&#x60;, &#x60;US_GOV_EAST_1&#x60;, &#x60;US_EAST_1&#x60;, &#x60;US_EAST_2&#x60;, &#x60;US_WEST_1&#x60;, &#x60;US_WEST_2&#x60;, &#x60;CA_CENTRAL_1&#x60;, &#x60;EU_NORTH_1&#x60;, &#x60;EU_WEST_1&#x60;, &#x60;EU_WEST_2&#x60;, &#x60;EU_WEST_3&#x60;, &#x60;EU_CENTRAL_1&#x60;, &#x60;EU_CENTRAL_2&#x60;, &#x60;AP_EAST_1&#x60;, &#x60;AP_EAST_2&#x60;, &#x60;AP_NORTHEAST_1&#x60;, &#x60;AP_NORTHEAST_2&#x60;, &#x60;AP_NORTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_1&#x60;, &#x60;AP_SOUTHEAST_2&#x60;, &#x60;AP_SOUTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_4&#x60;, &#x60;AP_SOUTHEAST_5&#x60;, &#x60;AP_SOUTHEAST_6&#x60;, &#x60;AP_SOUTHEAST_7&#x60;, &#x60;AP_SOUTH_1&#x60;, &#x60;AP_SOUTH_2&#x60;, &#x60;SA_EAST_1&#x60;, &#x60;CN_NORTH_1&#x60;, &#x60;CN_NORTHWEST_1&#x60;, &#x60;ME_SOUTH_1&#x60;, &#x60;ME_CENTRAL_1&#x60;, &#x60;AF_SOUTH_1&#x60;, &#x60;EU_SOUTH_1&#x60;, &#x60;EU_SOUTH_2&#x60;, &#x60;IL_CENTRAL_1&#x60;, &#x60;CA_WEST_1&#x60;, &#x60;MX_CENTRAL_1&#x60;, &#x60;GLOBAL&#x60;, &#x60;US_CENTRAL&#x60;, &#x60;US_EAST&#x60;, &#x60;US_NORTH_CENTRAL&#x60;, &#x60;US_WEST&#x60;, &#x60;US_SOUTH_CENTRAL&#x60;, &#x60;EUROPE_NORTH&#x60;, &#x60;EUROPE_WEST&#x60;, &#x60;US_WEST_CENTRAL&#x60;, &#x60;US_WEST_3&#x60;, &#x60;CANADA_EAST&#x60;, &#x60;CANADA_CENTRAL&#x60;, &#x60;BRAZIL_SOUTH&#x60;, &#x60;BRAZIL_SOUTHEAST&#x60;, &#x60;AUSTRALIA_CENTRAL&#x60;, &#x60;AUSTRALIA_CENTRAL_2&#x60;, &#x60;AUSTRALIA_EAST&#x60;, &#x60;AUSTRALIA_SOUTH_EAST&#x60;, &#x60;GERMANY_WEST_CENTRAL&#x60;, &#x60;GERMANY_NORTH&#x60;, &#x60;SWEDEN_CENTRAL&#x60;, &#x60;SWEDEN_SOUTH&#x60;, &#x60;SWITZERLAND_NORTH&#x60;, &#x60;SWITZERLAND_WEST&#x60;, &#x60;UK_SOUTH&#x60;, &#x60;UK_WEST&#x60;, &#x60;NORWAY_EAST&#x60;, &#x60;NORWAY_WEST&#x60;, &#x60;INDIA_CENTRAL&#x60;, &#x60;INDIA_SOUTH&#x60;, &#x60;INDIA_WEST&#x60;, &#x60;CHINA_EAST&#x60;, &#x60;CHINA_NORTH&#x60;, &#x60;ASIA_EAST&#x60;, &#x60;JAPAN_EAST&#x60;, &#x60;JAPAN_WEST&#x60;, &#x60;ASIA_SOUTH_EAST&#x60;, &#x60;KOREA_CENTRAL&#x60;, &#x60;KOREA_SOUTH&#x60;, &#x60;FRANCE_CENTRAL&#x60;, &#x60;FRANCE_SOUTH&#x60;, &#x60;SOUTH_AFRICA_NORTH&#x60;, &#x60;SOUTH_AFRICA_WEST&#x60;, &#x60;UAE_CENTRAL&#x60;, &#x60;UAE_NORTH&#x60;, &#x60;QATAR_CENTRAL&#x60;, &#x60;POLAND_CENTRAL&#x60;, &#x60;ISRAEL_CENTRAL&#x60;, &#x60;ITALY_NORTH&#x60;, &#x60;SPAIN_CENTRAL&#x60;, &#x60;MEXICO_CENTRAL&#x60;, &#x60;NEW_ZEALAND_NORTH&#x60;, &#x60;US_GOV_VIRGINIA&#x60;, &#x60;US_GOV_ARIZONA&#x60;, &#x60;US_GOV_TEXAS&#x60;, &#x60;EASTERN_US&#x60;, &#x60;EASTERN_US_AW&#x60;, &#x60;US_EAST_4&#x60;, &#x60;US_EAST_4_AW&#x60;, &#x60;US_EAST_5&#x60;, &#x60;US_EAST_5_AW&#x60;, &#x60;US_WEST_2_AW&#x60;, &#x60;US_WEST_3_AW&#x60;, &#x60;US_WEST_4&#x60;, &#x60;US_WEST_4_AW&#x60;, &#x60;US_SOUTH_1&#x60;, &#x60;US_SOUTH_1_AW&#x60;, &#x60;CENTRAL_US&#x60;, &#x60;CENTRAL_US_AW&#x60;, &#x60;WESTERN_US&#x60;, &#x60;WESTERN_US_AW&#x60;, &#x60;NORTH_AMERICA_NORTHEAST_1&#x60;, &#x60;NORTH_AMERICA_NORTHEAST_2&#x60;, &#x60;NORTH_AMERICA_SOUTH_1&#x60;, &#x60;SOUTH_AMERICA_EAST_1&#x60;, &#x60;SOUTH_AMERICA_WEST_1&#x60;, &#x60;WESTERN_EUROPE&#x60;, &#x60;EUROPE_NORTH_1&#x60;, &#x60;EUROPE_WEST_2&#x60;, &#x60;EUROPE_WEST_3&#x60;, &#x60;EUROPE_WEST_4&#x60;, &#x60;EUROPE_WEST_6&#x60;, &#x60;EUROPE_WEST_8&#x60;, &#x60;EUROPE_WEST_9&#x60;, &#x60;EUROPE_WEST_10&#x60;, &#x60;EUROPE_WEST_12&#x60;, &#x60;EUROPE_SOUTHWEST_1&#x60;, &#x60;EUROPE_CENTRAL_2&#x60;, &#x60;MIDDLE_EAST_CENTRAL_1&#x60;, &#x60;MIDDLE_EAST_CENTRAL_2&#x60;, &#x60;MIDDLE_EAST_WEST_1&#x60;, &#x60;AUSTRALIA_SOUTHEAST_1&#x60;, &#x60;AUSTRALIA_SOUTHEAST_2&#x60;, &#x60;AFRICA_SOUTH_1&#x60;, &#x60;EASTERN_ASIA_PACIFIC&#x60;, &#x60;NORTHEASTERN_ASIA_PACIFIC&#x60;, &#x60;SOUTHEASTERN_ASIA_PACIFIC&#x60;, &#x60;ASIA_EAST_2&#x60;, &#x60;ASIA_NORTHEAST_2&#x60;, &#x60;ASIA_NORTHEAST_3&#x60;, &#x60;ASIA_SOUTH_1&#x60;, &#x60;ASIA_SOUTH_2&#x60;, and &#x60;ASIA_SOUTHEAST_2&#x60;. | [optional] 
**AnalyticsAutoScaling** | Pointer to [**AdvancedAutoScalingSettings**](AdvancedAutoScalingSettings.md) |  | [optional] 
**AnalyticsSpecs** | Pointer to [**DedicatedHardwareSpec20240805**](DedicatedHardwareSpec20240805.md) |  | [optional] 
**AutoScaling** | Pointer to [**AdvancedAutoScalingSettings**](AdvancedAutoScalingSettings.md) |  | [optional] 
**EffectiveAnalyticsSpecs** | Pointer to [**DedicatedHardwareSpec20240805**](DedicatedHardwareSpec20240805.md) |  | [optional] 
**EffectiveElectableSpecs** | Pointer to [**DedicatedHardwareSpec20240805**](DedicatedHardwareSpec20240805.md) |  | [optional] 
**EffectiveReadOnlySpecs** | Pointer to [**DedicatedHardwareSpec20240805**](DedicatedHardwareSpec20240805.md) |  | [optional] 
**ReadOnlySpecs** | Pointer to [**DedicatedHardwareSpec20240805**](DedicatedHardwareSpec20240805.md) |  | [optional] 
**BackingProviderName** | Pointer to **string** | Cloud service provider on which MongoDB Cloud provisioned the multi-tenant cluster. The resource returns this parameter when &#x60;providerName&#x60; is &#x60;TENANT&#x60; and &#x60;electableSpecs.instanceSize&#x60; is &#x60;M0&#x60;, &#x60;M2&#x60; or &#x60;M5&#x60;.   Please note that  using an &#x60;instanceSize&#x60; of &#x60;M2&#x60; or &#x60;M5&#x60; will create a Flex cluster instead. Support for the &#x60;instanceSize&#x60; of &#x60;M2&#x60; or &#x60;M5&#x60; will be discontinued in January 2026. We recommend using the Create Flex Cluster API for such configurations moving forward. Possible values are &#x60;AWS&#x60;, &#x60;GCP&#x60;, and &#x60;AZURE&#x60;. | [optional] 

## Methods

### NewCloudRegionConfig20240805

`func NewCloudRegionConfig20240805() *CloudRegionConfig20240805`

NewCloudRegionConfig20240805 instantiates a new CloudRegionConfig20240805 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudRegionConfig20240805WithDefaults

`func NewCloudRegionConfig20240805WithDefaults() *CloudRegionConfig20240805`

NewCloudRegionConfig20240805WithDefaults instantiates a new CloudRegionConfig20240805 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetElectableSpecs

`func (o *CloudRegionConfig20240805) GetElectableSpecs() HardwareSpec20240805`

GetElectableSpecs returns the ElectableSpecs field if non-nil, zero value otherwise.

### GetElectableSpecsOk

`func (o *CloudRegionConfig20240805) GetElectableSpecsOk() (*HardwareSpec20240805, bool)`

GetElectableSpecsOk returns a tuple with the ElectableSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElectableSpecs

`func (o *CloudRegionConfig20240805) SetElectableSpecs(v HardwareSpec20240805)`

SetElectableSpecs sets ElectableSpecs field to given value.

### HasElectableSpecs

`func (o *CloudRegionConfig20240805) HasElectableSpecs() bool`

HasElectableSpecs returns a boolean if a field has been set.

### SetElectableSpecsNil

`func (o *CloudRegionConfig20240805) SetElectableSpecsNil()`

SetElectableSpecsNil sets ElectableSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetElectableSpecs. Calling SetElectableSpecs again clears the null override.

### GetPriority

`func (o *CloudRegionConfig20240805) GetPriority() int`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *CloudRegionConfig20240805) GetPriorityOk() (*int, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *CloudRegionConfig20240805) SetPriority(v int)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *CloudRegionConfig20240805) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### SetPriorityNil

`func (o *CloudRegionConfig20240805) SetPriorityNil()`

SetPriorityNil sets Priority to an explicit JSON null when marshaled, overriding any value previously set with SetPriority. Calling SetPriority again clears the null override.

### GetProviderName

`func (o *CloudRegionConfig20240805) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *CloudRegionConfig20240805) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *CloudRegionConfig20240805) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *CloudRegionConfig20240805) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.

### SetProviderNameNil

`func (o *CloudRegionConfig20240805) SetProviderNameNil()`

SetProviderNameNil sets ProviderName to an explicit JSON null when marshaled, overriding any value previously set with SetProviderName. Calling SetProviderName again clears the null override.

### GetRegionName

`func (o *CloudRegionConfig20240805) GetRegionName() string`

GetRegionName returns the RegionName field if non-nil, zero value otherwise.

### GetRegionNameOk

`func (o *CloudRegionConfig20240805) GetRegionNameOk() (*string, bool)`

GetRegionNameOk returns a tuple with the RegionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionName

`func (o *CloudRegionConfig20240805) SetRegionName(v string)`

SetRegionName sets RegionName field to given value.

### HasRegionName

`func (o *CloudRegionConfig20240805) HasRegionName() bool`

HasRegionName returns a boolean if a field has been set.

### SetRegionNameNil

`func (o *CloudRegionConfig20240805) SetRegionNameNil()`

SetRegionNameNil sets RegionName to an explicit JSON null when marshaled, overriding any value previously set with SetRegionName. Calling SetRegionName again clears the null override.

### GetAnalyticsAutoScaling

`func (o *CloudRegionConfig20240805) GetAnalyticsAutoScaling() AdvancedAutoScalingSettings`

GetAnalyticsAutoScaling returns the AnalyticsAutoScaling field if non-nil, zero value otherwise.

### GetAnalyticsAutoScalingOk

`func (o *CloudRegionConfig20240805) GetAnalyticsAutoScalingOk() (*AdvancedAutoScalingSettings, bool)`

GetAnalyticsAutoScalingOk returns a tuple with the AnalyticsAutoScaling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnalyticsAutoScaling

`func (o *CloudRegionConfig20240805) SetAnalyticsAutoScaling(v AdvancedAutoScalingSettings)`

SetAnalyticsAutoScaling sets AnalyticsAutoScaling field to given value.

### HasAnalyticsAutoScaling

`func (o *CloudRegionConfig20240805) HasAnalyticsAutoScaling() bool`

HasAnalyticsAutoScaling returns a boolean if a field has been set.

### SetAnalyticsAutoScalingNil

`func (o *CloudRegionConfig20240805) SetAnalyticsAutoScalingNil()`

SetAnalyticsAutoScalingNil sets AnalyticsAutoScaling to an explicit JSON null when marshaled, overriding any value previously set with SetAnalyticsAutoScaling. Calling SetAnalyticsAutoScaling again clears the null override.

### GetAnalyticsSpecs

`func (o *CloudRegionConfig20240805) GetAnalyticsSpecs() DedicatedHardwareSpec20240805`

GetAnalyticsSpecs returns the AnalyticsSpecs field if non-nil, zero value otherwise.

### GetAnalyticsSpecsOk

`func (o *CloudRegionConfig20240805) GetAnalyticsSpecsOk() (*DedicatedHardwareSpec20240805, bool)`

GetAnalyticsSpecsOk returns a tuple with the AnalyticsSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnalyticsSpecs

`func (o *CloudRegionConfig20240805) SetAnalyticsSpecs(v DedicatedHardwareSpec20240805)`

SetAnalyticsSpecs sets AnalyticsSpecs field to given value.

### HasAnalyticsSpecs

`func (o *CloudRegionConfig20240805) HasAnalyticsSpecs() bool`

HasAnalyticsSpecs returns a boolean if a field has been set.

### SetAnalyticsSpecsNil

`func (o *CloudRegionConfig20240805) SetAnalyticsSpecsNil()`

SetAnalyticsSpecsNil sets AnalyticsSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetAnalyticsSpecs. Calling SetAnalyticsSpecs again clears the null override.

### GetAutoScaling

`func (o *CloudRegionConfig20240805) GetAutoScaling() AdvancedAutoScalingSettings`

GetAutoScaling returns the AutoScaling field if non-nil, zero value otherwise.

### GetAutoScalingOk

`func (o *CloudRegionConfig20240805) GetAutoScalingOk() (*AdvancedAutoScalingSettings, bool)`

GetAutoScalingOk returns a tuple with the AutoScaling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoScaling

`func (o *CloudRegionConfig20240805) SetAutoScaling(v AdvancedAutoScalingSettings)`

SetAutoScaling sets AutoScaling field to given value.

### HasAutoScaling

`func (o *CloudRegionConfig20240805) HasAutoScaling() bool`

HasAutoScaling returns a boolean if a field has been set.

### SetAutoScalingNil

`func (o *CloudRegionConfig20240805) SetAutoScalingNil()`

SetAutoScalingNil sets AutoScaling to an explicit JSON null when marshaled, overriding any value previously set with SetAutoScaling. Calling SetAutoScaling again clears the null override.

### GetEffectiveAnalyticsSpecs

`func (o *CloudRegionConfig20240805) GetEffectiveAnalyticsSpecs() DedicatedHardwareSpec20240805`

GetEffectiveAnalyticsSpecs returns the EffectiveAnalyticsSpecs field if non-nil, zero value otherwise.

### GetEffectiveAnalyticsSpecsOk

`func (o *CloudRegionConfig20240805) GetEffectiveAnalyticsSpecsOk() (*DedicatedHardwareSpec20240805, bool)`

GetEffectiveAnalyticsSpecsOk returns a tuple with the EffectiveAnalyticsSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveAnalyticsSpecs

`func (o *CloudRegionConfig20240805) SetEffectiveAnalyticsSpecs(v DedicatedHardwareSpec20240805)`

SetEffectiveAnalyticsSpecs sets EffectiveAnalyticsSpecs field to given value.

### HasEffectiveAnalyticsSpecs

`func (o *CloudRegionConfig20240805) HasEffectiveAnalyticsSpecs() bool`

HasEffectiveAnalyticsSpecs returns a boolean if a field has been set.

### SetEffectiveAnalyticsSpecsNil

`func (o *CloudRegionConfig20240805) SetEffectiveAnalyticsSpecsNil()`

SetEffectiveAnalyticsSpecsNil sets EffectiveAnalyticsSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveAnalyticsSpecs. Calling SetEffectiveAnalyticsSpecs again clears the null override.

### GetEffectiveElectableSpecs

`func (o *CloudRegionConfig20240805) GetEffectiveElectableSpecs() DedicatedHardwareSpec20240805`

GetEffectiveElectableSpecs returns the EffectiveElectableSpecs field if non-nil, zero value otherwise.

### GetEffectiveElectableSpecsOk

`func (o *CloudRegionConfig20240805) GetEffectiveElectableSpecsOk() (*DedicatedHardwareSpec20240805, bool)`

GetEffectiveElectableSpecsOk returns a tuple with the EffectiveElectableSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveElectableSpecs

`func (o *CloudRegionConfig20240805) SetEffectiveElectableSpecs(v DedicatedHardwareSpec20240805)`

SetEffectiveElectableSpecs sets EffectiveElectableSpecs field to given value.

### HasEffectiveElectableSpecs

`func (o *CloudRegionConfig20240805) HasEffectiveElectableSpecs() bool`

HasEffectiveElectableSpecs returns a boolean if a field has been set.

### SetEffectiveElectableSpecsNil

`func (o *CloudRegionConfig20240805) SetEffectiveElectableSpecsNil()`

SetEffectiveElectableSpecsNil sets EffectiveElectableSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveElectableSpecs. Calling SetEffectiveElectableSpecs again clears the null override.

### GetEffectiveReadOnlySpecs

`func (o *CloudRegionConfig20240805) GetEffectiveReadOnlySpecs() DedicatedHardwareSpec20240805`

GetEffectiveReadOnlySpecs returns the EffectiveReadOnlySpecs field if non-nil, zero value otherwise.

### GetEffectiveReadOnlySpecsOk

`func (o *CloudRegionConfig20240805) GetEffectiveReadOnlySpecsOk() (*DedicatedHardwareSpec20240805, bool)`

GetEffectiveReadOnlySpecsOk returns a tuple with the EffectiveReadOnlySpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveReadOnlySpecs

`func (o *CloudRegionConfig20240805) SetEffectiveReadOnlySpecs(v DedicatedHardwareSpec20240805)`

SetEffectiveReadOnlySpecs sets EffectiveReadOnlySpecs field to given value.

### HasEffectiveReadOnlySpecs

`func (o *CloudRegionConfig20240805) HasEffectiveReadOnlySpecs() bool`

HasEffectiveReadOnlySpecs returns a boolean if a field has been set.

### SetEffectiveReadOnlySpecsNil

`func (o *CloudRegionConfig20240805) SetEffectiveReadOnlySpecsNil()`

SetEffectiveReadOnlySpecsNil sets EffectiveReadOnlySpecs to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveReadOnlySpecs. Calling SetEffectiveReadOnlySpecs again clears the null override.

### GetReadOnlySpecs

`func (o *CloudRegionConfig20240805) GetReadOnlySpecs() DedicatedHardwareSpec20240805`

GetReadOnlySpecs returns the ReadOnlySpecs field if non-nil, zero value otherwise.

### GetReadOnlySpecsOk

`func (o *CloudRegionConfig20240805) GetReadOnlySpecsOk() (*DedicatedHardwareSpec20240805, bool)`

GetReadOnlySpecsOk returns a tuple with the ReadOnlySpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadOnlySpecs

`func (o *CloudRegionConfig20240805) SetReadOnlySpecs(v DedicatedHardwareSpec20240805)`

SetReadOnlySpecs sets ReadOnlySpecs field to given value.

### HasReadOnlySpecs

`func (o *CloudRegionConfig20240805) HasReadOnlySpecs() bool`

HasReadOnlySpecs returns a boolean if a field has been set.

### SetReadOnlySpecsNil

`func (o *CloudRegionConfig20240805) SetReadOnlySpecsNil()`

SetReadOnlySpecsNil sets ReadOnlySpecs to an explicit JSON null when marshaled, overriding any value previously set with SetReadOnlySpecs. Calling SetReadOnlySpecs again clears the null override.

### GetBackingProviderName

`func (o *CloudRegionConfig20240805) GetBackingProviderName() string`

GetBackingProviderName returns the BackingProviderName field if non-nil, zero value otherwise.

### GetBackingProviderNameOk

`func (o *CloudRegionConfig20240805) GetBackingProviderNameOk() (*string, bool)`

GetBackingProviderNameOk returns a tuple with the BackingProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackingProviderName

`func (o *CloudRegionConfig20240805) SetBackingProviderName(v string)`

SetBackingProviderName sets BackingProviderName field to given value.

### HasBackingProviderName

`func (o *CloudRegionConfig20240805) HasBackingProviderName() bool`

HasBackingProviderName returns a boolean if a field has been set.

### SetBackingProviderNameNil

`func (o *CloudRegionConfig20240805) SetBackingProviderNameNil()`

SetBackingProviderNameNil sets BackingProviderName to an explicit JSON null when marshaled, overriding any value previously set with SetBackingProviderName. Calling SetBackingProviderName again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


