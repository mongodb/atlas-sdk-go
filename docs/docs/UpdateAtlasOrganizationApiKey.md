# UpdateAtlasOrganizationApiKey

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Desc** | Pointer to **string** | Purpose or explanation provided when someone creates this organization API key. | [optional] 
**Roles** | Pointer to **[]string** | List of roles to grant this API key. If you provide this list, provide a minimum of one role and ensure each role applies to this organization. Possible values are &#x60;ORG_OWNER&#x60;, &#x60;ORG_MEMBER&#x60;, &#x60;ORG_GROUP_CREATOR&#x60;, &#x60;ORG_BILLING_ADMIN&#x60;, &#x60;ORG_BILLING_READ_ONLY&#x60;, &#x60;ORG_STREAM_PROCESSING_ADMIN&#x60;, and &#x60;ORG_READ_ONLY&#x60;. | [optional] 

## Methods

### NewUpdateAtlasOrganizationApiKey

`func NewUpdateAtlasOrganizationApiKey() *UpdateAtlasOrganizationApiKey`

NewUpdateAtlasOrganizationApiKey instantiates a new UpdateAtlasOrganizationApiKey object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateAtlasOrganizationApiKeyWithDefaults

`func NewUpdateAtlasOrganizationApiKeyWithDefaults() *UpdateAtlasOrganizationApiKey`

NewUpdateAtlasOrganizationApiKeyWithDefaults instantiates a new UpdateAtlasOrganizationApiKey object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDesc

`func (o *UpdateAtlasOrganizationApiKey) GetDesc() string`

GetDesc returns the Desc field if non-nil, zero value otherwise.

### GetDescOk

`func (o *UpdateAtlasOrganizationApiKey) GetDescOk() (*string, bool)`

GetDescOk returns a tuple with the Desc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDesc

`func (o *UpdateAtlasOrganizationApiKey) SetDesc(v string)`

SetDesc sets Desc field to given value.

### HasDesc

`func (o *UpdateAtlasOrganizationApiKey) HasDesc() bool`

HasDesc returns a boolean if a field has been set.

### SetDescNil

`func (o *UpdateAtlasOrganizationApiKey) SetDescNil()`

SetDescNil sets Desc to an explicit JSON null when marshaled, overriding any value previously set with SetDesc. Calling SetDesc again clears the null override.

### GetRoles

`func (o *UpdateAtlasOrganizationApiKey) GetRoles() []string`

GetRoles returns the Roles field if non-nil, zero value otherwise.

### GetRolesOk

`func (o *UpdateAtlasOrganizationApiKey) GetRolesOk() (*[]string, bool)`

GetRolesOk returns a tuple with the Roles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoles

`func (o *UpdateAtlasOrganizationApiKey) SetRoles(v []string)`

SetRoles sets Roles field to given value.

### HasRoles

`func (o *UpdateAtlasOrganizationApiKey) HasRoles() bool`

HasRoles returns a boolean if a field has been set.

### SetRolesNil

`func (o *UpdateAtlasOrganizationApiKey) SetRolesNil()`

SetRolesNil sets Roles to an explicit JSON null when marshaled, overriding any value previously set with SetRoles. Calling SetRoles again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


