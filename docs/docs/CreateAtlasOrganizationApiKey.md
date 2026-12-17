# CreateAtlasOrganizationApiKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Desc** | **string** | Purpose or explanation provided when someone created this organization API key. | 
**Roles** | **[]string** | List of roles to grant this API key. If you provide this list, provide a minimum of one role and ensure each role applies to this organization. Possible values are &#x60;ORG_OWNER&#x60;, &#x60;ORG_MEMBER&#x60;, &#x60;ORG_GROUP_CREATOR&#x60;, &#x60;ORG_BILLING_ADMIN&#x60;, &#x60;ORG_BILLING_READ_ONLY&#x60;, &#x60;ORG_STREAM_PROCESSING_ADMIN&#x60;, and &#x60;ORG_READ_ONLY&#x60;. | 

## Methods

### NewCreateAtlasOrganizationApiKey

`func NewCreateAtlasOrganizationApiKey(desc string, roles []string, ) *CreateAtlasOrganizationApiKey`

NewCreateAtlasOrganizationApiKey instantiates a new CreateAtlasOrganizationApiKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateAtlasOrganizationApiKeyWithDefaults

`func NewCreateAtlasOrganizationApiKeyWithDefaults() *CreateAtlasOrganizationApiKey`

NewCreateAtlasOrganizationApiKeyWithDefaults instantiates a new CreateAtlasOrganizationApiKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDesc

`func (o *CreateAtlasOrganizationApiKey) GetDesc() string`

GetDesc returns the Desc field if non-nil, zero value otherwise.

### GetDescOk

`func (o *CreateAtlasOrganizationApiKey) GetDescOk() (*string, bool)`

GetDescOk returns a tuple with the Desc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDesc

`func (o *CreateAtlasOrganizationApiKey) SetDesc(v string)`

SetDesc sets Desc field to given value.

### GetRoles

`func (o *CreateAtlasOrganizationApiKey) GetRoles() []string`

GetRoles returns the Roles field if non-nil, zero value otherwise.

### GetRolesOk

`func (o *CreateAtlasOrganizationApiKey) GetRolesOk() (*[]string, bool)`

GetRolesOk returns a tuple with the Roles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoles

`func (o *CreateAtlasOrganizationApiKey) SetRoles(v []string)`

SetRoles sets Roles field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


