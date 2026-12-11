// Code based on the AtlasAPI V2 OpenAPI file

package admin

// MdbAvailableVersion struct for MdbAvailableVersion
type MdbAvailableVersion struct {
	// Cloud service provider on which MongoDB Cloud provisions the hosts. Set dedicated clusters to `AWS`, `GCP`, `AZURE` or `TENANT`. Possible values are `AWS`, `AZURE`, `GCP`, and `TENANT`.
	CloudProvider *string `json:"cloudProvider,omitempty"`
	// Whether the version is the current default for the Instance Size and Cloud Provider. Possible values are `DEFAULT` and `NOT_DEFAULT`.
	DefaultStatus *string `json:"defaultStatus,omitempty"`
	// Instance size boundary to which your cluster can automatically scale. Possible values are `M10`, `M20`, `M30`, `M40`, `M50`, `M60`, `M80`, `M100`, `M140`, `M200`, `M300`, `R40`, `R50`, `R60`, `R80`, `R200`, `R300`, `R400`, `R700`, `M40_NVME`, `M50_NVME`, `M60_NVME`, `M80_NVME`, `M200_NVME`, `M400_NVME`, `M30_GEN_2`, `M40_GEN_2`, `M50_GEN_2`, `M60_GEN_2`, `M80_GEN_2`, `M140_GEN_2`, `M200_GEN_2`, `M300_GEN_2`, `M700_GEN_2`, `R40_GEN_2`, `R50_GEN_2`, `R60_GEN_2`, `R80_GEN_2`, `R200_GEN_2`, `R300_GEN_2`, `R400_GEN_2`, `R700_GEN_2`, `M40_NVME_GEN_2`, `M50_NVME_GEN_2`, `M60_NVME_GEN_2`, `M80_NVME_GEN_2`, `M200_NVME_GEN_2`, `M400_NVME_GEN_2`, `M90`, `M300_NVME`, `M600_NVME`, `M250`, `M400`, and `R600`.
	// Read only field.
	InstanceSize *string `json:"instanceSize,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]Link `json:"links,omitempty"`
	// The MongoDB Major Version in question.
	Version *string `json:"version,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o MdbAvailableVersion) MarshalJSON() ([]byte, error) {
	type noMethod MdbAvailableVersion
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewMdbAvailableVersion instantiates a new MdbAvailableVersion object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMdbAvailableVersion() *MdbAvailableVersion {
	this := MdbAvailableVersion{}
	return &this
}

// NewMdbAvailableVersionWithDefaults instantiates a new MdbAvailableVersion object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMdbAvailableVersionWithDefaults() *MdbAvailableVersion {
	this := MdbAvailableVersion{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value if set, zero value otherwise
func (o *MdbAvailableVersion) GetCloudProvider() string {
	if o == nil || IsNil(o.CloudProvider) {
		var ret string
		return ret
	}
	return *o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MdbAvailableVersion) GetCloudProviderOk() (*string, bool) {
	if o == nil || IsNil(o.CloudProvider) {
		return nil, false
	}

	return o.CloudProvider, true
}

// HasCloudProvider returns a boolean if a field has been set.
func (o *MdbAvailableVersion) HasCloudProvider() bool {
	if o != nil && !IsNil(o.CloudProvider) {
		return true
	}

	return false
}

// SetCloudProvider gets a reference to the given string and assigns it to the CloudProvider field.
func (o *MdbAvailableVersion) SetCloudProvider(v string) {
	o.CloudProvider = &v
	o.NullFields = removeNullField(o.NullFields, "CloudProvider")
}

// SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled.
func (o *MdbAvailableVersion) SetCloudProviderNil() {
	o.CloudProvider = nil
	o.NullFields = addNullField(o.NullFields, "CloudProvider")
}

// GetDefaultStatus returns the DefaultStatus field value if set, zero value otherwise
func (o *MdbAvailableVersion) GetDefaultStatus() string {
	if o == nil || IsNil(o.DefaultStatus) {
		var ret string
		return ret
	}
	return *o.DefaultStatus
}

// GetDefaultStatusOk returns a tuple with the DefaultStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MdbAvailableVersion) GetDefaultStatusOk() (*string, bool) {
	if o == nil || IsNil(o.DefaultStatus) {
		return nil, false
	}

	return o.DefaultStatus, true
}

// HasDefaultStatus returns a boolean if a field has been set.
func (o *MdbAvailableVersion) HasDefaultStatus() bool {
	if o != nil && !IsNil(o.DefaultStatus) {
		return true
	}

	return false
}

// SetDefaultStatus gets a reference to the given string and assigns it to the DefaultStatus field.
func (o *MdbAvailableVersion) SetDefaultStatus(v string) {
	o.DefaultStatus = &v
	o.NullFields = removeNullField(o.NullFields, "DefaultStatus")
}

// SetDefaultStatusNil sets DefaultStatus to an explicit JSON null when marshaled.
func (o *MdbAvailableVersion) SetDefaultStatusNil() {
	o.DefaultStatus = nil
	o.NullFields = addNullField(o.NullFields, "DefaultStatus")
}

// GetInstanceSize returns the InstanceSize field value if set, zero value otherwise
func (o *MdbAvailableVersion) GetInstanceSize() string {
	if o == nil || IsNil(o.InstanceSize) {
		var ret string
		return ret
	}
	return *o.InstanceSize
}

// GetInstanceSizeOk returns a tuple with the InstanceSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MdbAvailableVersion) GetInstanceSizeOk() (*string, bool) {
	if o == nil || IsNil(o.InstanceSize) {
		return nil, false
	}

	return o.InstanceSize, true
}

// HasInstanceSize returns a boolean if a field has been set.
func (o *MdbAvailableVersion) HasInstanceSize() bool {
	if o != nil && !IsNil(o.InstanceSize) {
		return true
	}

	return false
}

// SetInstanceSize gets a reference to the given string and assigns it to the InstanceSize field.
func (o *MdbAvailableVersion) SetInstanceSize(v string) {
	o.InstanceSize = &v
	o.NullFields = removeNullField(o.NullFields, "InstanceSize")
}

// SetInstanceSizeNil sets InstanceSize to an explicit JSON null when marshaled.
func (o *MdbAvailableVersion) SetInstanceSizeNil() {
	o.InstanceSize = nil
	o.NullFields = addNullField(o.NullFields, "InstanceSize")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *MdbAvailableVersion) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MdbAvailableVersion) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *MdbAvailableVersion) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *MdbAvailableVersion) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *MdbAvailableVersion) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetVersion returns the Version field value if set, zero value otherwise
func (o *MdbAvailableVersion) GetVersion() string {
	if o == nil || IsNil(o.Version) {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MdbAvailableVersion) GetVersionOk() (*string, bool) {
	if o == nil || IsNil(o.Version) {
		return nil, false
	}

	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *MdbAvailableVersion) HasVersion() bool {
	if o != nil && !IsNil(o.Version) {
		return true
	}

	return false
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *MdbAvailableVersion) SetVersion(v string) {
	o.Version = &v
	o.NullFields = removeNullField(o.NullFields, "Version")
}

// SetVersionNil sets Version to an explicit JSON null when marshaled.
func (o *MdbAvailableVersion) SetVersionNil() {
	o.Version = nil
	o.NullFields = addNullField(o.NullFields, "Version")
}
