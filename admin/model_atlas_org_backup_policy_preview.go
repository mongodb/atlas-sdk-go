// Code based on the AtlasAPI V2 OpenAPI file

package admin

// AtlasOrgBackupPolicyPreview struct for AtlasOrgBackupPolicyPreview
type AtlasOrgBackupPolicyPreview struct {
	// Unique identifier of the organization.
	// Read only field.
	OrgId *string `json:"orgId,omitempty"`
	// Flag that indicates whether continuous cloud backup is enabled.
	// Read only field.
	PitEnabled *bool `json:"pitEnabled,omitempty"`
	// Rules that make up the backup policy.
	// Read only field.
	Policies *[]AdvancedDiskBackupSnapshotSchedulePolicy `json:"policies,omitempty"`
	// Reference time for scheduled snapshots, in minutes after midnight UTC.
	// Read only field.
	ReferenceTimeInMins *int `json:"referenceTimeInMins,omitempty"`
	// Number of days that continuous cloud backups are retained.
	// Read only field.
	RestoreWindowDays *int `json:"restoreWindowDays,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o AtlasOrgBackupPolicyPreview) MarshalJSON() ([]byte, error) {
	type noMethod AtlasOrgBackupPolicyPreview
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewAtlasOrgBackupPolicyPreview instantiates a new AtlasOrgBackupPolicyPreview object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAtlasOrgBackupPolicyPreview() *AtlasOrgBackupPolicyPreview {
	this := AtlasOrgBackupPolicyPreview{}
	return &this
}

// NewAtlasOrgBackupPolicyPreviewWithDefaults instantiates a new AtlasOrgBackupPolicyPreview object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAtlasOrgBackupPolicyPreviewWithDefaults() *AtlasOrgBackupPolicyPreview {
	this := AtlasOrgBackupPolicyPreview{}
	return &this
}

// GetOrgId returns the OrgId field value if set, zero value otherwise
func (o *AtlasOrgBackupPolicyPreview) GetOrgId() string {
	if o == nil || IsNil(o.OrgId) {
		var ret string
		return ret
	}
	return *o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AtlasOrgBackupPolicyPreview) GetOrgIdOk() (*string, bool) {
	if o == nil || IsNil(o.OrgId) {
		return nil, false
	}

	return o.OrgId, true
}

// HasOrgId returns a boolean if a field has been set.
func (o *AtlasOrgBackupPolicyPreview) HasOrgId() bool {
	if o != nil && !IsNil(o.OrgId) {
		return true
	}

	return false
}

// SetOrgId gets a reference to the given string and assigns it to the OrgId field.
func (o *AtlasOrgBackupPolicyPreview) SetOrgId(v string) {
	o.OrgId = &v
	o.NullFields = removeNullField(o.NullFields, "OrgId")
}

// SetOrgIdNil sets OrgId to an explicit JSON null when marshaled.
func (o *AtlasOrgBackupPolicyPreview) SetOrgIdNil() {
	o.OrgId = nil
	o.NullFields = addNullField(o.NullFields, "OrgId")
}

// GetPitEnabled returns the PitEnabled field value if set, zero value otherwise
func (o *AtlasOrgBackupPolicyPreview) GetPitEnabled() bool {
	if o == nil || IsNil(o.PitEnabled) {
		var ret bool
		return ret
	}
	return *o.PitEnabled
}

// GetPitEnabledOk returns a tuple with the PitEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AtlasOrgBackupPolicyPreview) GetPitEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.PitEnabled) {
		return nil, false
	}

	return o.PitEnabled, true
}

// HasPitEnabled returns a boolean if a field has been set.
func (o *AtlasOrgBackupPolicyPreview) HasPitEnabled() bool {
	if o != nil && !IsNil(o.PitEnabled) {
		return true
	}

	return false
}

// SetPitEnabled gets a reference to the given bool and assigns it to the PitEnabled field.
func (o *AtlasOrgBackupPolicyPreview) SetPitEnabled(v bool) {
	o.PitEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "PitEnabled")
}

// SetPitEnabledNil sets PitEnabled to an explicit JSON null when marshaled.
func (o *AtlasOrgBackupPolicyPreview) SetPitEnabledNil() {
	o.PitEnabled = nil
	o.NullFields = addNullField(o.NullFields, "PitEnabled")
}

// GetPolicies returns the Policies field value if set, zero value otherwise
func (o *AtlasOrgBackupPolicyPreview) GetPolicies() []AdvancedDiskBackupSnapshotSchedulePolicy {
	if o == nil || IsNil(o.Policies) {
		var ret []AdvancedDiskBackupSnapshotSchedulePolicy
		return ret
	}
	return *o.Policies
}

// GetPoliciesOk returns a tuple with the Policies field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AtlasOrgBackupPolicyPreview) GetPoliciesOk() (*[]AdvancedDiskBackupSnapshotSchedulePolicy, bool) {
	if o == nil || IsNil(o.Policies) {
		return nil, false
	}

	return o.Policies, true
}

// HasPolicies returns a boolean if a field has been set.
func (o *AtlasOrgBackupPolicyPreview) HasPolicies() bool {
	if o != nil && !IsNil(o.Policies) {
		return true
	}

	return false
}

// SetPolicies gets a reference to the given []AdvancedDiskBackupSnapshotSchedulePolicy and assigns it to the Policies field.
func (o *AtlasOrgBackupPolicyPreview) SetPolicies(v []AdvancedDiskBackupSnapshotSchedulePolicy) {
	o.Policies = &v
	o.NullFields = removeNullField(o.NullFields, "Policies")
}

// SetPoliciesNil sets Policies to an explicit JSON null when marshaled.
func (o *AtlasOrgBackupPolicyPreview) SetPoliciesNil() {
	o.Policies = nil
	o.NullFields = addNullField(o.NullFields, "Policies")
}

// GetReferenceTimeInMins returns the ReferenceTimeInMins field value if set, zero value otherwise
func (o *AtlasOrgBackupPolicyPreview) GetReferenceTimeInMins() int {
	if o == nil || IsNil(o.ReferenceTimeInMins) {
		var ret int
		return ret
	}
	return *o.ReferenceTimeInMins
}

// GetReferenceTimeInMinsOk returns a tuple with the ReferenceTimeInMins field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AtlasOrgBackupPolicyPreview) GetReferenceTimeInMinsOk() (*int, bool) {
	if o == nil || IsNil(o.ReferenceTimeInMins) {
		return nil, false
	}

	return o.ReferenceTimeInMins, true
}

// HasReferenceTimeInMins returns a boolean if a field has been set.
func (o *AtlasOrgBackupPolicyPreview) HasReferenceTimeInMins() bool {
	if o != nil && !IsNil(o.ReferenceTimeInMins) {
		return true
	}

	return false
}

// SetReferenceTimeInMins gets a reference to the given int and assigns it to the ReferenceTimeInMins field.
func (o *AtlasOrgBackupPolicyPreview) SetReferenceTimeInMins(v int) {
	o.ReferenceTimeInMins = &v
	o.NullFields = removeNullField(o.NullFields, "ReferenceTimeInMins")
}

// SetReferenceTimeInMinsNil sets ReferenceTimeInMins to an explicit JSON null when marshaled.
func (o *AtlasOrgBackupPolicyPreview) SetReferenceTimeInMinsNil() {
	o.ReferenceTimeInMins = nil
	o.NullFields = addNullField(o.NullFields, "ReferenceTimeInMins")
}

// GetRestoreWindowDays returns the RestoreWindowDays field value if set, zero value otherwise
func (o *AtlasOrgBackupPolicyPreview) GetRestoreWindowDays() int {
	if o == nil || IsNil(o.RestoreWindowDays) {
		var ret int
		return ret
	}
	return *o.RestoreWindowDays
}

// GetRestoreWindowDaysOk returns a tuple with the RestoreWindowDays field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AtlasOrgBackupPolicyPreview) GetRestoreWindowDaysOk() (*int, bool) {
	if o == nil || IsNil(o.RestoreWindowDays) {
		return nil, false
	}

	return o.RestoreWindowDays, true
}

// HasRestoreWindowDays returns a boolean if a field has been set.
func (o *AtlasOrgBackupPolicyPreview) HasRestoreWindowDays() bool {
	if o != nil && !IsNil(o.RestoreWindowDays) {
		return true
	}

	return false
}

// SetRestoreWindowDays gets a reference to the given int and assigns it to the RestoreWindowDays field.
func (o *AtlasOrgBackupPolicyPreview) SetRestoreWindowDays(v int) {
	o.RestoreWindowDays = &v
	o.NullFields = removeNullField(o.NullFields, "RestoreWindowDays")
}

// SetRestoreWindowDaysNil sets RestoreWindowDays to an explicit JSON null when marshaled.
func (o *AtlasOrgBackupPolicyPreview) SetRestoreWindowDaysNil() {
	o.RestoreWindowDays = nil
	o.NullFields = addNullField(o.NullFields, "RestoreWindowDays")
}
