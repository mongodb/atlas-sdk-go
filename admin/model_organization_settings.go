// Code based on the AtlasAPI V2 OpenAPI file

package admin

// OrganizationSettings Collection of settings that configures the organization.
type OrganizationSettings struct {
	// Flag that indicates whether to require API operations to originate from an IP Address added to the API access list for the specified organization.
	ApiAccessListRequired *bool                  `json:"apiAccessListRequired,omitempty"`
	CustomSessionTimeouts *CustomSessionTimeouts `json:"customSessionTimeouts,omitempty"`
	// Flag that indicates whether this organization has access to generative AI features. This setting only applies to Atlas Commercial and is enabled by default. Once this setting is turned on, Project Owners may be able to enable or disable individual AI features at the project level.
	GenAIFeaturesEnabled *bool `json:"genAIFeaturesEnabled,omitempty"`
	// Number that represents the maximum period before expiry in hours for new Atlas Admin API Service Account secrets within the specified organization.
	MaxServiceAccountSecretValidityInHours *int `json:"maxServiceAccountSecretValidityInHours,omitempty"`
	// Flag that indicates whether to require users to set up Multi-Factor Authentication (MFA) before accessing the specified organization. To learn more, see: https://www.mongodb.com/docs/atlas/security-multi-factor-authentication/.
	MultiFactorAuthRequired *bool `json:"multiFactorAuthRequired,omitempty"`
	// String that specifies a distribution list email address for the specified organization to receive proactive notifications about its infrastructure. The operations contact is used for notifications only and is not authorized to make decisions or approvals. Passing an explicit null clears the existing operations contact (if any). An empty string is invalid and is rejected with a validation error. Addresses are trimmed and converted to lowercase before validation; each normalized address must contain at most 254 characters. Changing this field preserves the `operationsContacts` list and the saved alert preference. This field is deprecated. Both contact fields remain supported and can be used together or independently. Migrate to `operationsContacts` for future updates.
	// Deprecated
	OperationsContact *string `json:"operationsContact,omitempty"`
	// Flag that indicates whether Atlas alerts are enabled for organization operations contacts. You can set this preference independently of whether any operations contacts are configured. Atlas omits this field from the response when the organization has no operations contacts and no saved preference.
	OperationsContactAlertsEnabled *bool `json:"operationsContactAlertsEnabled,omitempty"`
	// Set of email addresses for proactive organization infrastructure notifications. Addresses that differ only in case are distinct. The combined length must not exceed 1,024 characters. Changing this list preserves `operationsContact` and the saved alert preference. An explicit null clears only this list.
	OperationsContacts *[]string `json:"operationsContacts,omitempty"`
	// Flag that indicates whether to block MongoDB Support from accessing Atlas infrastructure and cluster logs for any deployment in the specified organization without explicit permission. Once this setting is turned on, you can grant MongoDB Support a 24-hour bypass access to the Atlas deployment to resolve support issues. To learn more, see: https://www.mongodb.com/docs/atlas/security-restrict-support-access/.
	RestrictEmployeeAccess *bool `json:"restrictEmployeeAccess,omitempty"`
	// String that specifies a single email address for the specified organization to receive security-related notifications. Specifying a security contact does not grant them authorization or access to Atlas for security decisions or approvals. An empty string is valid and clears the existing security contact (if any). Addresses are trimmed and converted to lowercase before validation; each normalized address must contain at most 254 characters.
	SecurityContact *string `json:"securityContact,omitempty"`
	// Flag that indicates whether a group's Atlas Stream Processing workspaces in this organization can create connections to other group's clusters in the same organization.
	StreamsCrossGroupEnabled *bool `json:"streamsCrossGroupEnabled,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o OrganizationSettings) MarshalJSON() ([]byte, error) {
	type noMethod OrganizationSettings
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewOrganizationSettings instantiates a new OrganizationSettings object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewOrganizationSettings() *OrganizationSettings {
	this := OrganizationSettings{}
	var genAIFeaturesEnabled bool = true
	this.GenAIFeaturesEnabled = &genAIFeaturesEnabled
	var operationsContactAlertsEnabled bool = false
	this.OperationsContactAlertsEnabled = &operationsContactAlertsEnabled
	return &this
}

// NewOrganizationSettingsWithDefaults instantiates a new OrganizationSettings object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewOrganizationSettingsWithDefaults() *OrganizationSettings {
	this := OrganizationSettings{}
	var genAIFeaturesEnabled bool = true
	this.GenAIFeaturesEnabled = &genAIFeaturesEnabled
	var operationsContactAlertsEnabled bool = false
	this.OperationsContactAlertsEnabled = &operationsContactAlertsEnabled
	return &this
}

// GetApiAccessListRequired returns the ApiAccessListRequired field value if set, zero value otherwise
func (o *OrganizationSettings) GetApiAccessListRequired() bool {
	if o == nil || IsNil(o.ApiAccessListRequired) {
		var ret bool
		return ret
	}
	return *o.ApiAccessListRequired
}

// GetApiAccessListRequiredOk returns a tuple with the ApiAccessListRequired field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetApiAccessListRequiredOk() (*bool, bool) {
	if o == nil || IsNil(o.ApiAccessListRequired) {
		return nil, false
	}

	return o.ApiAccessListRequired, true
}

// HasApiAccessListRequired returns a boolean if a field has been set.
func (o *OrganizationSettings) HasApiAccessListRequired() bool {
	if o != nil && !IsNil(o.ApiAccessListRequired) {
		return true
	}

	return false
}

// SetApiAccessListRequired gets a reference to the given bool and assigns it to the ApiAccessListRequired field.
func (o *OrganizationSettings) SetApiAccessListRequired(v bool) {
	o.ApiAccessListRequired = &v
	o.NullFields = removeNullField(o.NullFields, "ApiAccessListRequired")
}

// SetApiAccessListRequiredNil sets ApiAccessListRequired to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetApiAccessListRequiredNil() {
	o.ApiAccessListRequired = nil
	o.NullFields = addNullField(o.NullFields, "ApiAccessListRequired")
}

// GetCustomSessionTimeouts returns the CustomSessionTimeouts field value if set, zero value otherwise
func (o *OrganizationSettings) GetCustomSessionTimeouts() CustomSessionTimeouts {
	if o == nil || IsNil(o.CustomSessionTimeouts) {
		var ret CustomSessionTimeouts
		return ret
	}
	return *o.CustomSessionTimeouts
}

// GetCustomSessionTimeoutsOk returns a tuple with the CustomSessionTimeouts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetCustomSessionTimeoutsOk() (*CustomSessionTimeouts, bool) {
	if o == nil || IsNil(o.CustomSessionTimeouts) {
		return nil, false
	}

	return o.CustomSessionTimeouts, true
}

// HasCustomSessionTimeouts returns a boolean if a field has been set.
func (o *OrganizationSettings) HasCustomSessionTimeouts() bool {
	if o != nil && !IsNil(o.CustomSessionTimeouts) {
		return true
	}

	return false
}

// SetCustomSessionTimeouts gets a reference to the given CustomSessionTimeouts and assigns it to the CustomSessionTimeouts field.
func (o *OrganizationSettings) SetCustomSessionTimeouts(v CustomSessionTimeouts) {
	o.CustomSessionTimeouts = &v
	o.NullFields = removeNullField(o.NullFields, "CustomSessionTimeouts")
}

// SetCustomSessionTimeoutsNil sets CustomSessionTimeouts to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetCustomSessionTimeoutsNil() {
	o.CustomSessionTimeouts = nil
	o.NullFields = addNullField(o.NullFields, "CustomSessionTimeouts")
}

// GetGenAIFeaturesEnabled returns the GenAIFeaturesEnabled field value if set, zero value otherwise
func (o *OrganizationSettings) GetGenAIFeaturesEnabled() bool {
	if o == nil || IsNil(o.GenAIFeaturesEnabled) {
		var ret bool
		return ret
	}
	return *o.GenAIFeaturesEnabled
}

// GetGenAIFeaturesEnabledOk returns a tuple with the GenAIFeaturesEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetGenAIFeaturesEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.GenAIFeaturesEnabled) {
		return nil, false
	}

	return o.GenAIFeaturesEnabled, true
}

// HasGenAIFeaturesEnabled returns a boolean if a field has been set.
func (o *OrganizationSettings) HasGenAIFeaturesEnabled() bool {
	if o != nil && !IsNil(o.GenAIFeaturesEnabled) {
		return true
	}

	return false
}

// SetGenAIFeaturesEnabled gets a reference to the given bool and assigns it to the GenAIFeaturesEnabled field.
func (o *OrganizationSettings) SetGenAIFeaturesEnabled(v bool) {
	o.GenAIFeaturesEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "GenAIFeaturesEnabled")
}

// SetGenAIFeaturesEnabledNil sets GenAIFeaturesEnabled to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetGenAIFeaturesEnabledNil() {
	o.GenAIFeaturesEnabled = nil
	o.NullFields = addNullField(o.NullFields, "GenAIFeaturesEnabled")
}

// GetMaxServiceAccountSecretValidityInHours returns the MaxServiceAccountSecretValidityInHours field value if set, zero value otherwise
func (o *OrganizationSettings) GetMaxServiceAccountSecretValidityInHours() int {
	if o == nil || IsNil(o.MaxServiceAccountSecretValidityInHours) {
		var ret int
		return ret
	}
	return *o.MaxServiceAccountSecretValidityInHours
}

// GetMaxServiceAccountSecretValidityInHoursOk returns a tuple with the MaxServiceAccountSecretValidityInHours field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetMaxServiceAccountSecretValidityInHoursOk() (*int, bool) {
	if o == nil || IsNil(o.MaxServiceAccountSecretValidityInHours) {
		return nil, false
	}

	return o.MaxServiceAccountSecretValidityInHours, true
}

// HasMaxServiceAccountSecretValidityInHours returns a boolean if a field has been set.
func (o *OrganizationSettings) HasMaxServiceAccountSecretValidityInHours() bool {
	if o != nil && !IsNil(o.MaxServiceAccountSecretValidityInHours) {
		return true
	}

	return false
}

// SetMaxServiceAccountSecretValidityInHours gets a reference to the given int and assigns it to the MaxServiceAccountSecretValidityInHours field.
func (o *OrganizationSettings) SetMaxServiceAccountSecretValidityInHours(v int) {
	o.MaxServiceAccountSecretValidityInHours = &v
	o.NullFields = removeNullField(o.NullFields, "MaxServiceAccountSecretValidityInHours")
}

// SetMaxServiceAccountSecretValidityInHoursNil sets MaxServiceAccountSecretValidityInHours to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetMaxServiceAccountSecretValidityInHoursNil() {
	o.MaxServiceAccountSecretValidityInHours = nil
	o.NullFields = addNullField(o.NullFields, "MaxServiceAccountSecretValidityInHours")
}

// GetMultiFactorAuthRequired returns the MultiFactorAuthRequired field value if set, zero value otherwise
func (o *OrganizationSettings) GetMultiFactorAuthRequired() bool {
	if o == nil || IsNil(o.MultiFactorAuthRequired) {
		var ret bool
		return ret
	}
	return *o.MultiFactorAuthRequired
}

// GetMultiFactorAuthRequiredOk returns a tuple with the MultiFactorAuthRequired field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetMultiFactorAuthRequiredOk() (*bool, bool) {
	if o == nil || IsNil(o.MultiFactorAuthRequired) {
		return nil, false
	}

	return o.MultiFactorAuthRequired, true
}

// HasMultiFactorAuthRequired returns a boolean if a field has been set.
func (o *OrganizationSettings) HasMultiFactorAuthRequired() bool {
	if o != nil && !IsNil(o.MultiFactorAuthRequired) {
		return true
	}

	return false
}

// SetMultiFactorAuthRequired gets a reference to the given bool and assigns it to the MultiFactorAuthRequired field.
func (o *OrganizationSettings) SetMultiFactorAuthRequired(v bool) {
	o.MultiFactorAuthRequired = &v
	o.NullFields = removeNullField(o.NullFields, "MultiFactorAuthRequired")
}

// SetMultiFactorAuthRequiredNil sets MultiFactorAuthRequired to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetMultiFactorAuthRequiredNil() {
	o.MultiFactorAuthRequired = nil
	o.NullFields = addNullField(o.NullFields, "MultiFactorAuthRequired")
}

// GetOperationsContact returns the OperationsContact field value if set, zero value otherwise
// Deprecated
func (o *OrganizationSettings) GetOperationsContact() string {
	if o == nil || IsNil(o.OperationsContact) {
		var ret string
		return ret
	}
	return *o.OperationsContact
}

// GetOperationsContactOk returns a tuple with the OperationsContact field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *OrganizationSettings) GetOperationsContactOk() (*string, bool) {
	if o == nil || IsNil(o.OperationsContact) {
		return nil, false
	}

	return o.OperationsContact, true
}

// HasOperationsContact returns a boolean if a field has been set.
func (o *OrganizationSettings) HasOperationsContact() bool {
	if o != nil && !IsNil(o.OperationsContact) {
		return true
	}

	return false
}

// SetOperationsContact gets a reference to the given string and assigns it to the OperationsContact field.
// Deprecated
func (o *OrganizationSettings) SetOperationsContact(v string) {
	o.OperationsContact = &v
	o.NullFields = removeNullField(o.NullFields, "OperationsContact")
}

// SetOperationsContactNil sets OperationsContact to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetOperationsContactNil() {
	o.OperationsContact = nil
	o.NullFields = addNullField(o.NullFields, "OperationsContact")
}

// GetOperationsContactAlertsEnabled returns the OperationsContactAlertsEnabled field value if set, zero value otherwise
func (o *OrganizationSettings) GetOperationsContactAlertsEnabled() bool {
	if o == nil || IsNil(o.OperationsContactAlertsEnabled) {
		var ret bool
		return ret
	}
	return *o.OperationsContactAlertsEnabled
}

// GetOperationsContactAlertsEnabledOk returns a tuple with the OperationsContactAlertsEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetOperationsContactAlertsEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.OperationsContactAlertsEnabled) {
		return nil, false
	}

	return o.OperationsContactAlertsEnabled, true
}

// HasOperationsContactAlertsEnabled returns a boolean if a field has been set.
func (o *OrganizationSettings) HasOperationsContactAlertsEnabled() bool {
	if o != nil && !IsNil(o.OperationsContactAlertsEnabled) {
		return true
	}

	return false
}

// SetOperationsContactAlertsEnabled gets a reference to the given bool and assigns it to the OperationsContactAlertsEnabled field.
func (o *OrganizationSettings) SetOperationsContactAlertsEnabled(v bool) {
	o.OperationsContactAlertsEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "OperationsContactAlertsEnabled")
}

// SetOperationsContactAlertsEnabledNil sets OperationsContactAlertsEnabled to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetOperationsContactAlertsEnabledNil() {
	o.OperationsContactAlertsEnabled = nil
	o.NullFields = addNullField(o.NullFields, "OperationsContactAlertsEnabled")
}

// GetOperationsContacts returns the OperationsContacts field value if set, zero value otherwise
func (o *OrganizationSettings) GetOperationsContacts() []string {
	if o == nil || IsNil(o.OperationsContacts) {
		var ret []string
		return ret
	}
	return *o.OperationsContacts
}

// GetOperationsContactsOk returns a tuple with the OperationsContacts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetOperationsContactsOk() (*[]string, bool) {
	if o == nil || IsNil(o.OperationsContacts) {
		return nil, false
	}

	return o.OperationsContacts, true
}

// HasOperationsContacts returns a boolean if a field has been set.
func (o *OrganizationSettings) HasOperationsContacts() bool {
	if o != nil && !IsNil(o.OperationsContacts) {
		return true
	}

	return false
}

// SetOperationsContacts gets a reference to the given []string and assigns it to the OperationsContacts field.
func (o *OrganizationSettings) SetOperationsContacts(v []string) {
	o.OperationsContacts = &v
	o.NullFields = removeNullField(o.NullFields, "OperationsContacts")
}

// SetOperationsContactsNil sets OperationsContacts to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetOperationsContactsNil() {
	o.OperationsContacts = nil
	o.NullFields = addNullField(o.NullFields, "OperationsContacts")
}

// GetRestrictEmployeeAccess returns the RestrictEmployeeAccess field value if set, zero value otherwise
func (o *OrganizationSettings) GetRestrictEmployeeAccess() bool {
	if o == nil || IsNil(o.RestrictEmployeeAccess) {
		var ret bool
		return ret
	}
	return *o.RestrictEmployeeAccess
}

// GetRestrictEmployeeAccessOk returns a tuple with the RestrictEmployeeAccess field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetRestrictEmployeeAccessOk() (*bool, bool) {
	if o == nil || IsNil(o.RestrictEmployeeAccess) {
		return nil, false
	}

	return o.RestrictEmployeeAccess, true
}

// HasRestrictEmployeeAccess returns a boolean if a field has been set.
func (o *OrganizationSettings) HasRestrictEmployeeAccess() bool {
	if o != nil && !IsNil(o.RestrictEmployeeAccess) {
		return true
	}

	return false
}

// SetRestrictEmployeeAccess gets a reference to the given bool and assigns it to the RestrictEmployeeAccess field.
func (o *OrganizationSettings) SetRestrictEmployeeAccess(v bool) {
	o.RestrictEmployeeAccess = &v
	o.NullFields = removeNullField(o.NullFields, "RestrictEmployeeAccess")
}

// SetRestrictEmployeeAccessNil sets RestrictEmployeeAccess to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetRestrictEmployeeAccessNil() {
	o.RestrictEmployeeAccess = nil
	o.NullFields = addNullField(o.NullFields, "RestrictEmployeeAccess")
}

// GetSecurityContact returns the SecurityContact field value if set, zero value otherwise
func (o *OrganizationSettings) GetSecurityContact() string {
	if o == nil || IsNil(o.SecurityContact) {
		var ret string
		return ret
	}
	return *o.SecurityContact
}

// GetSecurityContactOk returns a tuple with the SecurityContact field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetSecurityContactOk() (*string, bool) {
	if o == nil || IsNil(o.SecurityContact) {
		return nil, false
	}

	return o.SecurityContact, true
}

// HasSecurityContact returns a boolean if a field has been set.
func (o *OrganizationSettings) HasSecurityContact() bool {
	if o != nil && !IsNil(o.SecurityContact) {
		return true
	}

	return false
}

// SetSecurityContact gets a reference to the given string and assigns it to the SecurityContact field.
func (o *OrganizationSettings) SetSecurityContact(v string) {
	o.SecurityContact = &v
	o.NullFields = removeNullField(o.NullFields, "SecurityContact")
}

// SetSecurityContactNil sets SecurityContact to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetSecurityContactNil() {
	o.SecurityContact = nil
	o.NullFields = addNullField(o.NullFields, "SecurityContact")
}

// GetStreamsCrossGroupEnabled returns the StreamsCrossGroupEnabled field value if set, zero value otherwise
func (o *OrganizationSettings) GetStreamsCrossGroupEnabled() bool {
	if o == nil || IsNil(o.StreamsCrossGroupEnabled) {
		var ret bool
		return ret
	}
	return *o.StreamsCrossGroupEnabled
}

// GetStreamsCrossGroupEnabledOk returns a tuple with the StreamsCrossGroupEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OrganizationSettings) GetStreamsCrossGroupEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.StreamsCrossGroupEnabled) {
		return nil, false
	}

	return o.StreamsCrossGroupEnabled, true
}

// HasStreamsCrossGroupEnabled returns a boolean if a field has been set.
func (o *OrganizationSettings) HasStreamsCrossGroupEnabled() bool {
	if o != nil && !IsNil(o.StreamsCrossGroupEnabled) {
		return true
	}

	return false
}

// SetStreamsCrossGroupEnabled gets a reference to the given bool and assigns it to the StreamsCrossGroupEnabled field.
func (o *OrganizationSettings) SetStreamsCrossGroupEnabled(v bool) {
	o.StreamsCrossGroupEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "StreamsCrossGroupEnabled")
}

// SetStreamsCrossGroupEnabledNil sets StreamsCrossGroupEnabled to an explicit JSON null when marshaled.
func (o *OrganizationSettings) SetStreamsCrossGroupEnabledNil() {
	o.StreamsCrossGroupEnabled = nil
	o.NullFields = addNullField(o.NullFields, "StreamsCrossGroupEnabled")
}
