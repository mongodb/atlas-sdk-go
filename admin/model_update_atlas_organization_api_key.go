// Code based on the AtlasAPI V2 OpenAPI file

package admin

// UpdateAtlasOrganizationApiKey struct for UpdateAtlasOrganizationApiKey
type UpdateAtlasOrganizationApiKey struct {
	// Purpose or explanation provided when someone creates this organization API key.
	Desc *string `json:"desc,omitempty"`
	// List of roles to grant this API key. If you provide this list, provide a minimum of one role and ensure each role applies to this organization. Possible values are `ORG_OWNER`, `ORG_MEMBER`, `ORG_GROUP_CREATOR`, `ORG_BILLING_ADMIN`, `ORG_BILLING_READ_ONLY`, `ORG_STREAM_PROCESSING_ADMIN`, and `ORG_READ_ONLY`.
	Roles *[]string `json:"roles,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o UpdateAtlasOrganizationApiKey) MarshalJSON() ([]byte, error) {
	type noMethod UpdateAtlasOrganizationApiKey
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewUpdateAtlasOrganizationApiKey instantiates a new UpdateAtlasOrganizationApiKey object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewUpdateAtlasOrganizationApiKey() *UpdateAtlasOrganizationApiKey {
	this := UpdateAtlasOrganizationApiKey{}
	return &this
}

// NewUpdateAtlasOrganizationApiKeyWithDefaults instantiates a new UpdateAtlasOrganizationApiKey object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewUpdateAtlasOrganizationApiKeyWithDefaults() *UpdateAtlasOrganizationApiKey {
	this := UpdateAtlasOrganizationApiKey{}
	return &this
}

// GetDesc returns the Desc field value if set, zero value otherwise
func (o *UpdateAtlasOrganizationApiKey) GetDesc() string {
	if o == nil || IsNil(o.Desc) {
		var ret string
		return ret
	}
	return *o.Desc
}

// GetDescOk returns a tuple with the Desc field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateAtlasOrganizationApiKey) GetDescOk() (*string, bool) {
	if o == nil || IsNil(o.Desc) {
		return nil, false
	}

	return o.Desc, true
}

// HasDesc returns a boolean if a field has been set.
func (o *UpdateAtlasOrganizationApiKey) HasDesc() bool {
	if o != nil && !IsNil(o.Desc) {
		return true
	}

	return false
}

// SetDesc gets a reference to the given string and assigns it to the Desc field.
func (o *UpdateAtlasOrganizationApiKey) SetDesc(v string) {
	o.Desc = &v
	o.NullFields = removeNullField(o.NullFields, "Desc")
}

// SetDescNil sets Desc to an explicit JSON null when marshaled.
func (o *UpdateAtlasOrganizationApiKey) SetDescNil() {
	o.Desc = nil
	o.NullFields = addNullField(o.NullFields, "Desc")
}

// GetRoles returns the Roles field value if set, zero value otherwise
func (o *UpdateAtlasOrganizationApiKey) GetRoles() []string {
	if o == nil || IsNil(o.Roles) {
		var ret []string
		return ret
	}
	return *o.Roles
}

// GetRolesOk returns a tuple with the Roles field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateAtlasOrganizationApiKey) GetRolesOk() (*[]string, bool) {
	if o == nil || IsNil(o.Roles) {
		return nil, false
	}

	return o.Roles, true
}

// HasRoles returns a boolean if a field has been set.
func (o *UpdateAtlasOrganizationApiKey) HasRoles() bool {
	if o != nil && !IsNil(o.Roles) {
		return true
	}

	return false
}

// SetRoles gets a reference to the given []string and assigns it to the Roles field.
func (o *UpdateAtlasOrganizationApiKey) SetRoles(v []string) {
	o.Roles = &v
	o.NullFields = removeNullField(o.NullFields, "Roles")
}

// SetRolesNil sets Roles to an explicit JSON null when marshaled.
func (o *UpdateAtlasOrganizationApiKey) SetRolesNil() {
	o.Roles = nil
	o.NullFields = addNullField(o.NullFields, "Roles")
}
