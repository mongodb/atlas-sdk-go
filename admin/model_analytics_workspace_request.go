// Code based on the AtlasAPI V2 OpenAPI file

package admin

// AnalyticsWorkspaceRequest The Analytics Workspace to create.
type AnalyticsWorkspaceRequest struct {
	// Human-readable label that identifies the workspace, unique among the project's workspaces: 1 to 63 lowercase letters, digits and hyphens, starting and ending with a letter or digit.
	Name string `json:"name"`
	// Cloud service provider that hosts the Analytics Workspace. Possible values are `AWS`, `AZURE`, and `GCP`.
	ProviderName string `json:"providerName"`
	// Atlas name of the region that hosts the workspace.
	RegionName string `json:"regionName"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o AnalyticsWorkspaceRequest) MarshalJSON() ([]byte, error) {
	type noMethod AnalyticsWorkspaceRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewAnalyticsWorkspaceRequest instantiates a new AnalyticsWorkspaceRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAnalyticsWorkspaceRequest(name string, providerName string, regionName string) *AnalyticsWorkspaceRequest {
	this := AnalyticsWorkspaceRequest{}
	this.Name = name
	this.ProviderName = providerName
	this.RegionName = regionName
	return &this
}

// NewAnalyticsWorkspaceRequestWithDefaults instantiates a new AnalyticsWorkspaceRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAnalyticsWorkspaceRequestWithDefaults() *AnalyticsWorkspaceRequest {
	this := AnalyticsWorkspaceRequest{}
	return &this
}

// GetName returns the Name field value
func (o *AnalyticsWorkspaceRequest) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceRequest) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *AnalyticsWorkspaceRequest) SetName(v string) {
	o.Name = v
}

// GetProviderName returns the ProviderName field value
func (o *AnalyticsWorkspaceRequest) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceRequest) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value
func (o *AnalyticsWorkspaceRequest) SetProviderName(v string) {
	o.ProviderName = v
}

// GetRegionName returns the RegionName field value
func (o *AnalyticsWorkspaceRequest) GetRegionName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceRequest) GetRegionNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegionName, true
}

// SetRegionName sets field value
func (o *AnalyticsWorkspaceRequest) SetRegionName(v string) {
	o.RegionName = v
}
