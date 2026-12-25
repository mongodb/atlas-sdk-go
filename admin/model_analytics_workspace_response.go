// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// AnalyticsWorkspaceResponse The regional home of a project's analytics data. A project has at most one live Analytics Workspace in each AWS or Azure region, and one on GCP.
type AnalyticsWorkspaceResponse struct {
	// Date and time when Atlas created the workspace. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	CreatedAt time.Time `json:"createdAt"`
	// Unique 24-hexadecimal digit string that identifies the project.
	// Read only field.
	GroupId string `json:"groupId"`
	// Unique 24-hexadecimal digit string that identifies the workspace.
	// Read only field.
	Id string `json:"id"`
	// Human-readable label that identifies the workspace, unique among the project's workspaces.
	Name string `json:"name"`
	// Cloud service provider that hosts the Analytics Workspace. Possible values are `AWS`, `AZURE`, and `GCP`.
	ProviderName string `json:"providerName"`
	// Atlas name of the region that hosts the workspace.
	RegionName string `json:"regionName"`
	// Lifecycle state of the workspace. Possible values are `CREATING`, `IDLE`, `UPDATING`, `REPAIRING`, and `DELETING`.
	// Read only field.
	State string `json:"state"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o AnalyticsWorkspaceResponse) MarshalJSON() ([]byte, error) {
	type noMethod AnalyticsWorkspaceResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewAnalyticsWorkspaceResponse instantiates a new AnalyticsWorkspaceResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAnalyticsWorkspaceResponse(createdAt time.Time, groupId string, id string, name string, providerName string, regionName string, state string) *AnalyticsWorkspaceResponse {
	this := AnalyticsWorkspaceResponse{}
	this.CreatedAt = createdAt
	this.GroupId = groupId
	this.Id = id
	this.Name = name
	this.ProviderName = providerName
	this.RegionName = regionName
	this.State = state
	return &this
}

// NewAnalyticsWorkspaceResponseWithDefaults instantiates a new AnalyticsWorkspaceResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAnalyticsWorkspaceResponseWithDefaults() *AnalyticsWorkspaceResponse {
	this := AnalyticsWorkspaceResponse{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value
func (o *AnalyticsWorkspaceResponse) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value
func (o *AnalyticsWorkspaceResponse) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetGroupId returns the GroupId field value
func (o *AnalyticsWorkspaceResponse) GetGroupId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.GroupId
}

// GetGroupIdOk returns a tuple with the GroupId field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetGroupIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupId, true
}

// SetGroupId sets field value
func (o *AnalyticsWorkspaceResponse) SetGroupId(v string) {
	o.GroupId = v
}

// GetId returns the Id field value
func (o *AnalyticsWorkspaceResponse) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *AnalyticsWorkspaceResponse) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value
func (o *AnalyticsWorkspaceResponse) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *AnalyticsWorkspaceResponse) SetName(v string) {
	o.Name = v
}

// GetProviderName returns the ProviderName field value
func (o *AnalyticsWorkspaceResponse) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value
func (o *AnalyticsWorkspaceResponse) SetProviderName(v string) {
	o.ProviderName = v
}

// GetRegionName returns the RegionName field value
func (o *AnalyticsWorkspaceResponse) GetRegionName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetRegionNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RegionName, true
}

// SetRegionName sets field value
func (o *AnalyticsWorkspaceResponse) SetRegionName(v string) {
	o.RegionName = v
}

// GetState returns the State field value
func (o *AnalyticsWorkspaceResponse) GetState() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.State
}

// GetStateOk returns a tuple with the State field value
// and a boolean to check if the value has been set.
func (o *AnalyticsWorkspaceResponse) GetStateOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.State, true
}

// SetState sets field value
func (o *AnalyticsWorkspaceResponse) SetState(v string) {
	o.State = v
}
