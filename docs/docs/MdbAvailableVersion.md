# MdbAvailableVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Cloud service provider on which MongoDB Cloud provisions the hosts. Set dedicated clusters to &#x60;AWS&#x60;, &#x60;GCP&#x60;, &#x60;AZURE&#x60; or &#x60;TENANT&#x60;. Possible values are &#x60;AWS&#x60;, &#x60;AZURE&#x60;, &#x60;GCP&#x60;, and &#x60;TENANT&#x60;. | [optional] 
**DefaultStatus** | Pointer to **string** | Whether the version is the current default for the Instance Size and Cloud Provider. Possible values are &#x60;DEFAULT&#x60; and &#x60;NOT_DEFAULT&#x60;. | [optional] 
**InstanceSize** | Pointer to **string** | Instance size boundary to which your cluster can automatically scale. Possible values are &#x60;M10&#x60;, &#x60;M20&#x60;, &#x60;M30&#x60;, &#x60;M40&#x60;, &#x60;M50&#x60;, &#x60;M60&#x60;, &#x60;M80&#x60;, &#x60;M100&#x60;, &#x60;M140&#x60;, &#x60;M200&#x60;, &#x60;M300&#x60;, &#x60;R40&#x60;, &#x60;R50&#x60;, &#x60;R60&#x60;, &#x60;R80&#x60;, &#x60;R200&#x60;, &#x60;R300&#x60;, &#x60;R400&#x60;, &#x60;R700&#x60;, &#x60;M40_NVME&#x60;, &#x60;M50_NVME&#x60;, &#x60;M60_NVME&#x60;, &#x60;M80_NVME&#x60;, &#x60;M200_NVME&#x60;, &#x60;M400_NVME&#x60;, &#x60;M30_GEN_2&#x60;, &#x60;M40_GEN_2&#x60;, &#x60;M50_GEN_2&#x60;, &#x60;M60_GEN_2&#x60;, &#x60;M80_GEN_2&#x60;, &#x60;M140_GEN_2&#x60;, &#x60;M200_GEN_2&#x60;, &#x60;M300_GEN_2&#x60;, &#x60;M700_GEN_2&#x60;, &#x60;R40_GEN_2&#x60;, &#x60;R50_GEN_2&#x60;, &#x60;R60_GEN_2&#x60;, &#x60;R80_GEN_2&#x60;, &#x60;R200_GEN_2&#x60;, &#x60;R300_GEN_2&#x60;, &#x60;R400_GEN_2&#x60;, &#x60;R700_GEN_2&#x60;, &#x60;M40_NVME_GEN_2&#x60;, &#x60;M50_NVME_GEN_2&#x60;, &#x60;M60_NVME_GEN_2&#x60;, &#x60;M80_NVME_GEN_2&#x60;, &#x60;M200_NVME_GEN_2&#x60;, &#x60;M400_NVME_GEN_2&#x60;, &#x60;M90&#x60;, &#x60;M300_NVME&#x60;, &#x60;M600_NVME&#x60;, &#x60;M250&#x60;, &#x60;M400&#x60;, and &#x60;R600&#x60;. | [optional] [readonly] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**Version** | Pointer to **string** | The MongoDB Major Version in question. | [optional] 

## Methods

### NewMdbAvailableVersion

`func NewMdbAvailableVersion() *MdbAvailableVersion`

NewMdbAvailableVersion instantiates a new MdbAvailableVersion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMdbAvailableVersionWithDefaults

`func NewMdbAvailableVersionWithDefaults() *MdbAvailableVersion`

NewMdbAvailableVersionWithDefaults instantiates a new MdbAvailableVersion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *MdbAvailableVersion) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *MdbAvailableVersion) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *MdbAvailableVersion) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### HasCloudProvider

`func (o *MdbAvailableVersion) HasCloudProvider() bool`

HasCloudProvider returns a boolean if a field has been set.

### SetCloudProviderNil

`func (o *MdbAvailableVersion) SetCloudProviderNil()`

SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCloudProvider. Calling SetCloudProvider again clears the null override.

### GetDefaultStatus

`func (o *MdbAvailableVersion) GetDefaultStatus() string`

GetDefaultStatus returns the DefaultStatus field if non-nil, zero value otherwise.

### GetDefaultStatusOk

`func (o *MdbAvailableVersion) GetDefaultStatusOk() (*string, bool)`

GetDefaultStatusOk returns a tuple with the DefaultStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultStatus

`func (o *MdbAvailableVersion) SetDefaultStatus(v string)`

SetDefaultStatus sets DefaultStatus field to given value.

### HasDefaultStatus

`func (o *MdbAvailableVersion) HasDefaultStatus() bool`

HasDefaultStatus returns a boolean if a field has been set.

### SetDefaultStatusNil

`func (o *MdbAvailableVersion) SetDefaultStatusNil()`

SetDefaultStatusNil sets DefaultStatus to an explicit JSON null when marshaled, overriding any value previously set with SetDefaultStatus. Calling SetDefaultStatus again clears the null override.

### GetInstanceSize

`func (o *MdbAvailableVersion) GetInstanceSize() string`

GetInstanceSize returns the InstanceSize field if non-nil, zero value otherwise.

### GetInstanceSizeOk

`func (o *MdbAvailableVersion) GetInstanceSizeOk() (*string, bool)`

GetInstanceSizeOk returns a tuple with the InstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceSize

`func (o *MdbAvailableVersion) SetInstanceSize(v string)`

SetInstanceSize sets InstanceSize field to given value.

### HasInstanceSize

`func (o *MdbAvailableVersion) HasInstanceSize() bool`

HasInstanceSize returns a boolean if a field has been set.

### SetInstanceSizeNil

`func (o *MdbAvailableVersion) SetInstanceSizeNil()`

SetInstanceSizeNil sets InstanceSize to an explicit JSON null when marshaled, overriding any value previously set with SetInstanceSize. Calling SetInstanceSize again clears the null override.

### GetLinks

`func (o *MdbAvailableVersion) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *MdbAvailableVersion) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *MdbAvailableVersion) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *MdbAvailableVersion) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *MdbAvailableVersion) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetVersion

`func (o *MdbAvailableVersion) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *MdbAvailableVersion) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *MdbAvailableVersion) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *MdbAvailableVersion) HasVersion() bool`

HasVersion returns a boolean if a field has been set.

### SetVersionNil

`func (o *MdbAvailableVersion) SetVersionNil()`

SetVersionNil sets Version to an explicit JSON null when marshaled, overriding any value previously set with SetVersion. Calling SetVersion again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


