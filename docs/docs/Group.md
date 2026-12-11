# Group

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClusterCount** | **int64** | Quantity of MongoDB Cloud clusters deployed in this project. | [readonly] 
**Created** | **time.Time** | Date and time when MongoDB Cloud created this project. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [readonly] 
**Id** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the MongoDB Cloud project. | [optional] [readonly] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**Name** | **string** | Human-readable label that identifies the project included in the MongoDB Cloud organization. | 
**OrgId** | **string** | Unique 24-hexadecimal digit string that identifies the MongoDB Cloud organization to which the project belongs. | 
**RegionUsageRestrictions** | Pointer to **string** | Applies to Atlas for Government only.  In Commercial Atlas, this field will be rejected in requests and missing in responses.  This field sets restrictions on available regions in the project.  &#x60;COMMERCIAL_FEDRAMP_REGIONS_ONLY&#x60;: Only allows deployments in FedRAMP Moderate regions.  &#x60;GOV_REGIONS_ONLY&#x60;: Only allows deployments in GovCloud regions. Possible values are &#x60;COMMERCIAL_FEDRAMP_REGIONS_ONLY&#x60; and &#x60;GOV_REGIONS_ONLY&#x60;. | [optional] [default to "COMMERCIAL_FEDRAMP_REGIONS_ONLY"]
**Tags** | Pointer to [**[]ResourceTag**](ResourceTag.md) | List that contains key-value pairs between 1 to 255 characters in length for tagging and categorizing the project. | [optional] 
**WithDefaultAlertsSettings** | Pointer to **bool** | Flag that indicates whether to create the project with default alert settings. | [optional] [default to true]

## Methods

### NewGroup

`func NewGroup(clusterCount int64, created time.Time, name string, orgId string, ) *Group`

NewGroup instantiates a new Group object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupWithDefaults

`func NewGroupWithDefaults() *Group`

NewGroupWithDefaults instantiates a new Group object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClusterCount

`func (o *Group) GetClusterCount() int64`

GetClusterCount returns the ClusterCount field if non-nil, zero value otherwise.

### GetClusterCountOk

`func (o *Group) GetClusterCountOk() (*int64, bool)`

GetClusterCountOk returns a tuple with the ClusterCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterCount

`func (o *Group) SetClusterCount(v int64)`

SetClusterCount sets ClusterCount field to given value.

### GetCreated

`func (o *Group) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *Group) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *Group) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### GetId

`func (o *Group) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Group) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Group) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Group) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *Group) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetLinks

`func (o *Group) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Group) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Group) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Group) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *Group) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetName

`func (o *Group) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Group) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Group) SetName(v string)`

SetName sets Name field to given value.

### GetOrgId

`func (o *Group) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *Group) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *Group) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.

### GetRegionUsageRestrictions

`func (o *Group) GetRegionUsageRestrictions() string`

GetRegionUsageRestrictions returns the RegionUsageRestrictions field if non-nil, zero value otherwise.

### GetRegionUsageRestrictionsOk

`func (o *Group) GetRegionUsageRestrictionsOk() (*string, bool)`

GetRegionUsageRestrictionsOk returns a tuple with the RegionUsageRestrictions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionUsageRestrictions

`func (o *Group) SetRegionUsageRestrictions(v string)`

SetRegionUsageRestrictions sets RegionUsageRestrictions field to given value.

### HasRegionUsageRestrictions

`func (o *Group) HasRegionUsageRestrictions() bool`

HasRegionUsageRestrictions returns a boolean if a field has been set.

### SetRegionUsageRestrictionsNil

`func (o *Group) SetRegionUsageRestrictionsNil()`

SetRegionUsageRestrictionsNil sets RegionUsageRestrictions to an explicit JSON null when marshaled, overriding any value previously set with SetRegionUsageRestrictions. Calling SetRegionUsageRestrictions again clears the null override.

### GetTags

`func (o *Group) GetTags() []ResourceTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *Group) GetTagsOk() (*[]ResourceTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *Group) SetTags(v []ResourceTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *Group) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *Group) SetTagsNil()`

SetTagsNil sets Tags to an explicit JSON null when marshaled, overriding any value previously set with SetTags. Calling SetTags again clears the null override.

### GetWithDefaultAlertsSettings

`func (o *Group) GetWithDefaultAlertsSettings() bool`

GetWithDefaultAlertsSettings returns the WithDefaultAlertsSettings field if non-nil, zero value otherwise.

### GetWithDefaultAlertsSettingsOk

`func (o *Group) GetWithDefaultAlertsSettingsOk() (*bool, bool)`

GetWithDefaultAlertsSettingsOk returns a tuple with the WithDefaultAlertsSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWithDefaultAlertsSettings

`func (o *Group) SetWithDefaultAlertsSettings(v bool)`

SetWithDefaultAlertsSettings sets WithDefaultAlertsSettings field to given value.

### HasWithDefaultAlertsSettings

`func (o *Group) HasWithDefaultAlertsSettings() bool`

HasWithDefaultAlertsSettings returns a boolean if a field has been set.

### SetWithDefaultAlertsSettingsNil

`func (o *Group) SetWithDefaultAlertsSettingsNil()`

SetWithDefaultAlertsSettingsNil sets WithDefaultAlertsSettings to an explicit JSON null when marshaled, overriding any value previously set with SetWithDefaultAlertsSettings. Calling SetWithDefaultAlertsSettings again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


