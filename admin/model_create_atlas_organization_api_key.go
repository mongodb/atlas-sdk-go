// Code based on the AtlasAPI V2 OpenAPI file

package admin

// CreateAtlasOrganizationApiKey Organization Service Account that Atlas creates for this organization. If omitted, Atlas doesn't create an organization Service Account for this organization. If specified, this object requires all body parameters. Note that API Keys cannot be specified in the same request.
type CreateAtlasOrganizationApiKey struct {
	// Purpose or explanation provided when someone created this organization API key.
	Desc string `json:"desc"`
	// List of roles to grant this API key. If you provide this list, provide a minimum of one role and ensure each role applies to this organization. Possible values are `ORG_OWNER`, `ORG_MEMBER`, `ORG_GROUP_CREATOR`, `ORG_BILLING_ADMIN`, `ORG_BILLING_READ_ONLY`, `ORG_STREAM_PROCESSING_ADMIN`, and `ORG_READ_ONLY`.
	Roles []string `json:"roles"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o CreateAtlasOrganizationApiKey) MarshalJSON() ([]byte, error) {
	type noMethod CreateAtlasOrganizationApiKey
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewCreateAtlasOrganizationApiKey instantiates a new CreateAtlasOrganizationApiKey object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateAtlasOrganizationApiKey(desc string, roles []string) *CreateAtlasOrganizationApiKey {
	this := CreateAtlasOrganizationApiKey{}
	this.Desc = desc
	this.Roles = roles
	return &this
}

// NewCreateAtlasOrganizationApiKeyWithDefaults instantiates a new CreateAtlasOrganizationApiKey object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateAtlasOrganizationApiKeyWithDefaults() *CreateAtlasOrganizationApiKey {
	this := CreateAtlasOrganizationApiKey{}
	return &this
}

// GetDesc returns the Desc field value
func (o *CreateAtlasOrganizationApiKey) GetDesc() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Desc
}

// GetDescOk returns a tuple with the Desc field value
// and a boolean to check if the value has been set.
func (o *CreateAtlasOrganizationApiKey) GetDescOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Desc, true
}

// SetDesc sets field value
func (o *CreateAtlasOrganizationApiKey) SetDesc(v string) {
	o.Desc = v
}

// GetRoles returns the Roles field value
func (o *CreateAtlasOrganizationApiKey) GetRoles() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.Roles
}

// GetRolesOk returns a tuple with the Roles field value
// and a boolean to check if the value has been set.
func (o *CreateAtlasOrganizationApiKey) GetRolesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Roles, true
}

// SetRoles sets field value
func (o *CreateAtlasOrganizationApiKey) SetRoles(v []string) {
	o.Roles = v
}
