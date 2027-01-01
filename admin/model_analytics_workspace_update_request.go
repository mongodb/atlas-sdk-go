// Code based on the AtlasAPI V2 OpenAPI file

package admin

// AnalyticsWorkspaceUpdateRequest The changes to make to the Analytics Workspace.
type AnalyticsWorkspaceUpdateRequest struct {
	// Human-readable label that identifies the workspace, unique among the project's workspaces: 1 to 63 lowercase letters, digits and hyphens, starting and ending with a letter or digit.
	Name string `json:"name"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o AnalyticsWorkspaceUpdateRequest) MarshalJSON() ([]byte, error) {
	type noMethod AnalyticsWorkspaceUpdateRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewAnalyticsWorkspaceUpdateRequest instantiates a new AnalyticsWorkspaceUpdateRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAnalyticsWorkspaceUpdateRequest(name string) *AnalyticsWorkspaceUpdateRequest {
	this := AnalyticsWorkspaceUpdateRequest{}
	this.Name = name
	return &this
}

// NewAnalyticsWorkspaceUpdateRequestWithDefaults instantiates a new AnalyticsWorkspaceUpdateRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAnalyticsWorkspaceUpdateRequestWithDefaults() *AnalyticsWorkspaceUpdateRequest {
	this := AnalyticsWorkspaceUpdateRequest{}
	return &this
}

// GetName returns the Name field value
func (o *AnalyticsWorkspaceUpdateRequest) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceUpdateRequest) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *AnalyticsWorkspaceUpdateRequest) SetName(v string) {
	o.Name = v
}
