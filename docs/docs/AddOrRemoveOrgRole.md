# AddOrRemoveOrgRole

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrgRole** | **string** | Organization-level role. Possible values are &#x60;ORG_OWNER&#x60;, &#x60;ORG_GROUP_CREATOR&#x60;, &#x60;ORG_BILLING_ADMIN&#x60;, &#x60;ORG_BILLING_READ_ONLY&#x60;, &#x60;ORG_STREAM_PROCESSING_ADMIN&#x60;, &#x60;ORG_READ_ONLY&#x60;, and &#x60;ORG_MEMBER&#x60;. | 

## Methods

### NewAddOrRemoveOrgRole

`func NewAddOrRemoveOrgRole(orgRole string, ) *AddOrRemoveOrgRole`

NewAddOrRemoveOrgRole instantiates a new AddOrRemoveOrgRole object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddOrRemoveOrgRoleWithDefaults

`func NewAddOrRemoveOrgRoleWithDefaults() *AddOrRemoveOrgRole`

NewAddOrRemoveOrgRoleWithDefaults instantiates a new AddOrRemoveOrgRole object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrgRole

`func (o *AddOrRemoveOrgRole) GetOrgRole() string`

GetOrgRole returns the OrgRole field if non-nil, zero value otherwise.

### GetOrgRoleOk

`func (o *AddOrRemoveOrgRole) GetOrgRoleOk() (*string, bool)`

GetOrgRoleOk returns a tuple with the OrgRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgRole

`func (o *AddOrRemoveOrgRole) SetOrgRole(v string)`

SetOrgRole sets OrgRole field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


