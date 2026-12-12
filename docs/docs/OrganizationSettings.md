# OrganizationSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiAccessListRequired** | Pointer to **bool** | Flag that indicates whether to require API operations to originate from an IP Address added to the API access list for the specified organization. | [optional] 
**CustomSessionTimeouts** | Pointer to [**CustomSessionTimeouts**](CustomSessionTimeouts.md) |  | [optional] 
**GenAIFeaturesEnabled** | Pointer to **bool** | Flag that indicates whether this organization has access to generative AI features. This setting only applies to Atlas Commercial and is enabled by default. Once this setting is turned on, Project Owners may be able to enable or disable individual AI features at the project level. | [optional] [default to true]
**MaxServiceAccountSecretValidityInHours** | Pointer to **int** | Number that represents the maximum period before expiry in hours for new Atlas Admin API Service Account secrets within the specified organization. | [optional] 
**MultiFactorAuthRequired** | Pointer to **bool** | Flag that indicates whether to require users to set up Multi-Factor Authentication (MFA) before accessing the specified organization. To learn more, see: https://www.mongodb.com/docs/atlas/security-multi-factor-authentication/. | [optional] 
**OperationsContact** | Pointer to **string** | String that specifies a distribution list email address for the specified organization to receive proactive notifications about its infrastructure. The operations contact is used for notifications only and is not authorized to make decisions or approvals. Passing an explicit null clears the existing operations contact (if any). An empty string is invalid and is rejected with a validation error. Addresses are trimmed and converted to lowercase before validation; each normalized address must contain at most 254 characters. Changing this field preserves the &#x60;operationsContacts&#x60; list and the saved alert preference. This field is deprecated. Both contact fields remain supported and can be used together or independently. Migrate to &#x60;operationsContacts&#x60; for future updates. | [optional] 
**OperationsContactAlertsEnabled** | Pointer to **bool** | Flag that indicates whether Atlas alerts are enabled for organization operations contacts. You can set this preference independently of whether any operations contacts are configured. Atlas omits this field from the response when the organization has no operations contacts and no saved preference. | [optional] [default to false]
**OperationsContacts** | Pointer to **[]string** | Set of email addresses for proactive organization infrastructure notifications. Addresses that differ only in case are distinct. The combined length must not exceed 1,024 characters. Changing this list preserves &#x60;operationsContact&#x60; and the saved alert preference. An explicit null clears only this list. | [optional] 
**RestrictEmployeeAccess** | Pointer to **bool** | Flag that indicates whether to block MongoDB Support from accessing Atlas infrastructure and cluster logs for any deployment in the specified organization without explicit permission. Once this setting is turned on, you can grant MongoDB Support a 24-hour bypass access to the Atlas deployment to resolve support issues. To learn more, see: https://www.mongodb.com/docs/atlas/security-restrict-support-access/. | [optional] 
**SecurityContact** | Pointer to **string** | String that specifies a single email address for the specified organization to receive security-related notifications. Specifying a security contact does not grant them authorization or access to Atlas for security decisions or approvals. An empty string is valid and clears the existing security contact (if any). Addresses are trimmed and converted to lowercase before validation; each normalized address must contain at most 254 characters. | [optional] 
**StreamsCrossGroupEnabled** | Pointer to **bool** | Flag that indicates whether a group&#39;s Atlas Stream Processing workspaces in this organization can create connections to other group&#39;s clusters in the same organization. | [optional] 

## Methods

### NewOrganizationSettings

`func NewOrganizationSettings() *OrganizationSettings`

NewOrganizationSettings instantiates a new OrganizationSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationSettingsWithDefaults

`func NewOrganizationSettingsWithDefaults() *OrganizationSettings`

NewOrganizationSettingsWithDefaults instantiates a new OrganizationSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiAccessListRequired

`func (o *OrganizationSettings) GetApiAccessListRequired() bool`

GetApiAccessListRequired returns the ApiAccessListRequired field if non-nil, zero value otherwise.

### GetApiAccessListRequiredOk

`func (o *OrganizationSettings) GetApiAccessListRequiredOk() (*bool, bool)`

GetApiAccessListRequiredOk returns a tuple with the ApiAccessListRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiAccessListRequired

`func (o *OrganizationSettings) SetApiAccessListRequired(v bool)`

SetApiAccessListRequired sets ApiAccessListRequired field to given value.

### HasApiAccessListRequired

`func (o *OrganizationSettings) HasApiAccessListRequired() bool`

HasApiAccessListRequired returns a boolean if a field has been set.

### SetApiAccessListRequiredNil

`func (o *OrganizationSettings) SetApiAccessListRequiredNil()`

SetApiAccessListRequiredNil sets ApiAccessListRequired to an explicit JSON null when marshaled, overriding any value previously set with SetApiAccessListRequired. Calling SetApiAccessListRequired again clears the null override.

### GetCustomSessionTimeouts

`func (o *OrganizationSettings) GetCustomSessionTimeouts() CustomSessionTimeouts`

GetCustomSessionTimeouts returns the CustomSessionTimeouts field if non-nil, zero value otherwise.

### GetCustomSessionTimeoutsOk

`func (o *OrganizationSettings) GetCustomSessionTimeoutsOk() (*CustomSessionTimeouts, bool)`

GetCustomSessionTimeoutsOk returns a tuple with the CustomSessionTimeouts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomSessionTimeouts

`func (o *OrganizationSettings) SetCustomSessionTimeouts(v CustomSessionTimeouts)`

SetCustomSessionTimeouts sets CustomSessionTimeouts field to given value.

### HasCustomSessionTimeouts

`func (o *OrganizationSettings) HasCustomSessionTimeouts() bool`

HasCustomSessionTimeouts returns a boolean if a field has been set.

### SetCustomSessionTimeoutsNil

`func (o *OrganizationSettings) SetCustomSessionTimeoutsNil()`

SetCustomSessionTimeoutsNil sets CustomSessionTimeouts to an explicit JSON null when marshaled, overriding any value previously set with SetCustomSessionTimeouts. Calling SetCustomSessionTimeouts again clears the null override.

### GetGenAIFeaturesEnabled

`func (o *OrganizationSettings) GetGenAIFeaturesEnabled() bool`

GetGenAIFeaturesEnabled returns the GenAIFeaturesEnabled field if non-nil, zero value otherwise.

### GetGenAIFeaturesEnabledOk

`func (o *OrganizationSettings) GetGenAIFeaturesEnabledOk() (*bool, bool)`

GetGenAIFeaturesEnabledOk returns a tuple with the GenAIFeaturesEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenAIFeaturesEnabled

`func (o *OrganizationSettings) SetGenAIFeaturesEnabled(v bool)`

SetGenAIFeaturesEnabled sets GenAIFeaturesEnabled field to given value.

### HasGenAIFeaturesEnabled

`func (o *OrganizationSettings) HasGenAIFeaturesEnabled() bool`

HasGenAIFeaturesEnabled returns a boolean if a field has been set.

### SetGenAIFeaturesEnabledNil

`func (o *OrganizationSettings) SetGenAIFeaturesEnabledNil()`

SetGenAIFeaturesEnabledNil sets GenAIFeaturesEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetGenAIFeaturesEnabled. Calling SetGenAIFeaturesEnabled again clears the null override.

### GetMaxServiceAccountSecretValidityInHours

`func (o *OrganizationSettings) GetMaxServiceAccountSecretValidityInHours() int`

GetMaxServiceAccountSecretValidityInHours returns the MaxServiceAccountSecretValidityInHours field if non-nil, zero value otherwise.

### GetMaxServiceAccountSecretValidityInHoursOk

`func (o *OrganizationSettings) GetMaxServiceAccountSecretValidityInHoursOk() (*int, bool)`

GetMaxServiceAccountSecretValidityInHoursOk returns a tuple with the MaxServiceAccountSecretValidityInHours field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxServiceAccountSecretValidityInHours

`func (o *OrganizationSettings) SetMaxServiceAccountSecretValidityInHours(v int)`

SetMaxServiceAccountSecretValidityInHours sets MaxServiceAccountSecretValidityInHours field to given value.

### HasMaxServiceAccountSecretValidityInHours

`func (o *OrganizationSettings) HasMaxServiceAccountSecretValidityInHours() bool`

HasMaxServiceAccountSecretValidityInHours returns a boolean if a field has been set.

### SetMaxServiceAccountSecretValidityInHoursNil

`func (o *OrganizationSettings) SetMaxServiceAccountSecretValidityInHoursNil()`

SetMaxServiceAccountSecretValidityInHoursNil sets MaxServiceAccountSecretValidityInHours to an explicit JSON null when marshaled, overriding any value previously set with SetMaxServiceAccountSecretValidityInHours. Calling SetMaxServiceAccountSecretValidityInHours again clears the null override.

### GetMultiFactorAuthRequired

`func (o *OrganizationSettings) GetMultiFactorAuthRequired() bool`

GetMultiFactorAuthRequired returns the MultiFactorAuthRequired field if non-nil, zero value otherwise.

### GetMultiFactorAuthRequiredOk

`func (o *OrganizationSettings) GetMultiFactorAuthRequiredOk() (*bool, bool)`

GetMultiFactorAuthRequiredOk returns a tuple with the MultiFactorAuthRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiFactorAuthRequired

`func (o *OrganizationSettings) SetMultiFactorAuthRequired(v bool)`

SetMultiFactorAuthRequired sets MultiFactorAuthRequired field to given value.

### HasMultiFactorAuthRequired

`func (o *OrganizationSettings) HasMultiFactorAuthRequired() bool`

HasMultiFactorAuthRequired returns a boolean if a field has been set.

### SetMultiFactorAuthRequiredNil

`func (o *OrganizationSettings) SetMultiFactorAuthRequiredNil()`

SetMultiFactorAuthRequiredNil sets MultiFactorAuthRequired to an explicit JSON null when marshaled, overriding any value previously set with SetMultiFactorAuthRequired. Calling SetMultiFactorAuthRequired again clears the null override.

### GetOperationsContact

`func (o *OrganizationSettings) GetOperationsContact() string`

GetOperationsContact returns the OperationsContact field if non-nil, zero value otherwise.

### GetOperationsContactOk

`func (o *OrganizationSettings) GetOperationsContactOk() (*string, bool)`

GetOperationsContactOk returns a tuple with the OperationsContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationsContact

`func (o *OrganizationSettings) SetOperationsContact(v string)`

SetOperationsContact sets OperationsContact field to given value.

### HasOperationsContact

`func (o *OrganizationSettings) HasOperationsContact() bool`

HasOperationsContact returns a boolean if a field has been set.

### SetOperationsContactNil

`func (o *OrganizationSettings) SetOperationsContactNil()`

SetOperationsContactNil sets OperationsContact to an explicit JSON null when marshaled, overriding any value previously set with SetOperationsContact. Calling SetOperationsContact again clears the null override.

### GetOperationsContactAlertsEnabled

`func (o *OrganizationSettings) GetOperationsContactAlertsEnabled() bool`

GetOperationsContactAlertsEnabled returns the OperationsContactAlertsEnabled field if non-nil, zero value otherwise.

### GetOperationsContactAlertsEnabledOk

`func (o *OrganizationSettings) GetOperationsContactAlertsEnabledOk() (*bool, bool)`

GetOperationsContactAlertsEnabledOk returns a tuple with the OperationsContactAlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationsContactAlertsEnabled

`func (o *OrganizationSettings) SetOperationsContactAlertsEnabled(v bool)`

SetOperationsContactAlertsEnabled sets OperationsContactAlertsEnabled field to given value.

### HasOperationsContactAlertsEnabled

`func (o *OrganizationSettings) HasOperationsContactAlertsEnabled() bool`

HasOperationsContactAlertsEnabled returns a boolean if a field has been set.

### SetOperationsContactAlertsEnabledNil

`func (o *OrganizationSettings) SetOperationsContactAlertsEnabledNil()`

SetOperationsContactAlertsEnabledNil sets OperationsContactAlertsEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetOperationsContactAlertsEnabled. Calling SetOperationsContactAlertsEnabled again clears the null override.

### GetOperationsContacts

`func (o *OrganizationSettings) GetOperationsContacts() []string`

GetOperationsContacts returns the OperationsContacts field if non-nil, zero value otherwise.

### GetOperationsContactsOk

`func (o *OrganizationSettings) GetOperationsContactsOk() (*[]string, bool)`

GetOperationsContactsOk returns a tuple with the OperationsContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationsContacts

`func (o *OrganizationSettings) SetOperationsContacts(v []string)`

SetOperationsContacts sets OperationsContacts field to given value.

### HasOperationsContacts

`func (o *OrganizationSettings) HasOperationsContacts() bool`

HasOperationsContacts returns a boolean if a field has been set.

### SetOperationsContactsNil

`func (o *OrganizationSettings) SetOperationsContactsNil()`

SetOperationsContactsNil sets OperationsContacts to an explicit JSON null when marshaled, overriding any value previously set with SetOperationsContacts. Calling SetOperationsContacts again clears the null override.

### GetRestrictEmployeeAccess

`func (o *OrganizationSettings) GetRestrictEmployeeAccess() bool`

GetRestrictEmployeeAccess returns the RestrictEmployeeAccess field if non-nil, zero value otherwise.

### GetRestrictEmployeeAccessOk

`func (o *OrganizationSettings) GetRestrictEmployeeAccessOk() (*bool, bool)`

GetRestrictEmployeeAccessOk returns a tuple with the RestrictEmployeeAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestrictEmployeeAccess

`func (o *OrganizationSettings) SetRestrictEmployeeAccess(v bool)`

SetRestrictEmployeeAccess sets RestrictEmployeeAccess field to given value.

### HasRestrictEmployeeAccess

`func (o *OrganizationSettings) HasRestrictEmployeeAccess() bool`

HasRestrictEmployeeAccess returns a boolean if a field has been set.

### SetRestrictEmployeeAccessNil

`func (o *OrganizationSettings) SetRestrictEmployeeAccessNil()`

SetRestrictEmployeeAccessNil sets RestrictEmployeeAccess to an explicit JSON null when marshaled, overriding any value previously set with SetRestrictEmployeeAccess. Calling SetRestrictEmployeeAccess again clears the null override.

### GetSecurityContact

`func (o *OrganizationSettings) GetSecurityContact() string`

GetSecurityContact returns the SecurityContact field if non-nil, zero value otherwise.

### GetSecurityContactOk

`func (o *OrganizationSettings) GetSecurityContactOk() (*string, bool)`

GetSecurityContactOk returns a tuple with the SecurityContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurityContact

`func (o *OrganizationSettings) SetSecurityContact(v string)`

SetSecurityContact sets SecurityContact field to given value.

### HasSecurityContact

`func (o *OrganizationSettings) HasSecurityContact() bool`

HasSecurityContact returns a boolean if a field has been set.

### SetSecurityContactNil

`func (o *OrganizationSettings) SetSecurityContactNil()`

SetSecurityContactNil sets SecurityContact to an explicit JSON null when marshaled, overriding any value previously set with SetSecurityContact. Calling SetSecurityContact again clears the null override.

### GetStreamsCrossGroupEnabled

`func (o *OrganizationSettings) GetStreamsCrossGroupEnabled() bool`

GetStreamsCrossGroupEnabled returns the StreamsCrossGroupEnabled field if non-nil, zero value otherwise.

### GetStreamsCrossGroupEnabledOk

`func (o *OrganizationSettings) GetStreamsCrossGroupEnabledOk() (*bool, bool)`

GetStreamsCrossGroupEnabledOk returns a tuple with the StreamsCrossGroupEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStreamsCrossGroupEnabled

`func (o *OrganizationSettings) SetStreamsCrossGroupEnabled(v bool)`

SetStreamsCrossGroupEnabled sets StreamsCrossGroupEnabled field to given value.

### HasStreamsCrossGroupEnabled

`func (o *OrganizationSettings) HasStreamsCrossGroupEnabled() bool`

HasStreamsCrossGroupEnabled returns a boolean if a field has been set.

### SetStreamsCrossGroupEnabledNil

`func (o *OrganizationSettings) SetStreamsCrossGroupEnabledNil()`

SetStreamsCrossGroupEnabledNil sets StreamsCrossGroupEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetStreamsCrossGroupEnabled. Calling SetStreamsCrossGroupEnabled again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


