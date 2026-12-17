# OrgServiceAccountUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Human readable description for the Service Account. | [optional] 
**Name** | Pointer to **string** | Human-readable name for the Service Account. The name is modifiable and does not have to be unique. | [optional] 
**Roles** | Pointer to **[]string** | A list of organization-level roles for the Service Account. Possible values are &#x60;ORG_MEMBER&#x60;, &#x60;ORG_READ_ONLY&#x60;, &#x60;ORG_BILLING_ADMIN&#x60;, &#x60;ORG_BILLING_READ_ONLY&#x60;, &#x60;ORG_STREAM_PROCESSING_ADMIN&#x60;, &#x60;ORG_GROUP_CREATOR&#x60;, and &#x60;ORG_OWNER&#x60;. | [optional] 

## Methods

### NewOrgServiceAccountUpdateRequest

`func NewOrgServiceAccountUpdateRequest() *OrgServiceAccountUpdateRequest`

NewOrgServiceAccountUpdateRequest instantiates a new OrgServiceAccountUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrgServiceAccountUpdateRequestWithDefaults

`func NewOrgServiceAccountUpdateRequestWithDefaults() *OrgServiceAccountUpdateRequest`

NewOrgServiceAccountUpdateRequestWithDefaults instantiates a new OrgServiceAccountUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *OrgServiceAccountUpdateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OrgServiceAccountUpdateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OrgServiceAccountUpdateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *OrgServiceAccountUpdateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *OrgServiceAccountUpdateRequest) SetDescriptionNil()`

SetDescriptionNil sets Description to an explicit JSON null when marshaled, overriding any value previously set with SetDescription. Calling SetDescription again clears the null override.

### GetName

`func (o *OrgServiceAccountUpdateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrgServiceAccountUpdateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrgServiceAccountUpdateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OrgServiceAccountUpdateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *OrgServiceAccountUpdateRequest) SetNameNil()`

SetNameNil sets Name to an explicit JSON null when marshaled, overriding any value previously set with SetName. Calling SetName again clears the null override.

### GetRoles

`func (o *OrgServiceAccountUpdateRequest) GetRoles() []string`

GetRoles returns the Roles field if non-nil, zero value otherwise.

### GetRolesOk

`func (o *OrgServiceAccountUpdateRequest) GetRolesOk() (*[]string, bool)`

GetRolesOk returns a tuple with the Roles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoles

`func (o *OrgServiceAccountUpdateRequest) SetRoles(v []string)`

SetRoles sets Roles field to given value.

### HasRoles

`func (o *OrgServiceAccountUpdateRequest) HasRoles() bool`

HasRoles returns a boolean if a field has been set.

### SetRolesNil

`func (o *OrgServiceAccountUpdateRequest) SetRolesNil()`

SetRolesNil sets Roles to an explicit JSON null when marshaled, overriding any value previously set with SetRoles. Calling SetRoles again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


