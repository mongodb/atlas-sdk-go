// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// AnalyticsLocationResponse Where an Analytics Workspace reads or writes data and how Atlas reaches it. A location's name is unique in its workspace.
type AnalyticsLocationResponse struct {
	// Human-readable label that identifies the cluster the location reads.
	// Read only field.
	ClusterName *string `json:"clusterName,omitempty"`
	// Date and time when Atlas created the location. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// Why Atlas could not create the location. Present only when FAILED.
	// Read only field.
	FailureReason *string `json:"failureReason,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the location.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// Human-readable label that identifies the location, unique in the workspace. SQL refers to the location by this name.
	// Read only field.
	Name *string `json:"name,omitempty"`
	// Lifecycle state of the location. Possible values are `CREATING`, `ACTIVE`, `FAILED`, and `DELETING`.
	// Read only field.
	State *string `json:"state,omitempty"`
	// Type of the location. Possible values are `MONGODB_CLUSTER` and `OBJECT_STORAGE`.
	// Read only field.
	Type *string `json:"type,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the workspace.
	// Read only field.
	WorkspaceId *string `json:"workspaceId,omitempty"`
	// Whether SQL can only read the location, or read and write it. Possible values are `READ` and `READ_WRITE`.
	// Read only field.
	AccessMode *string `json:"accessMode,omitempty"`
	// Name of the bucket that the location reads. On Azure, the name of the blob container.
	// Read only field.
	BucketName *string `json:"bucketName,omitempty"`
	// Why Atlas kept the location when it was last asked to delete it, such as tables that still use it. Cleared by a new delete request.
	// Read only field.
	DeleteBlockedReason *string `json:"deleteBlockedReason,omitempty"`
	// Free-text description of the location.
	// Read only field.
	Description *string `json:"description,omitempty"`
	// Folder in the bucket that the location reads. Absent when the location reads the whole bucket.
	// Read only field.
	Path *string `json:"path,omitempty"`
	// Cloud service provider that hosts the bucket. Possible values are `AWS`, `AZURE`, and `GCP`.
	// Read only field.
	ProviderName *string `json:"providerName,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the cloud provider access role that Atlas uses to reach the bucket.
	// Read only field.
	RoleId *string `json:"roleId,omitempty"`
	// Name of the Azure storage account that holds the container. Azure only.
	// Read only field.
	StorageAccountName *string `json:"storageAccountName,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o AnalyticsLocationResponse) MarshalJSON() ([]byte, error) {
	type noMethod AnalyticsLocationResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewAnalyticsLocationResponse instantiates a new AnalyticsLocationResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAnalyticsLocationResponse() *AnalyticsLocationResponse {
	this := AnalyticsLocationResponse{}
	return &this
}

// NewAnalyticsLocationResponseWithDefaults instantiates a new AnalyticsLocationResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAnalyticsLocationResponseWithDefaults() *AnalyticsLocationResponse {
	this := AnalyticsLocationResponse{}
	return &this
}

// GetClusterName returns the ClusterName field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetClusterName() string {
	if o == nil || IsNil(o.ClusterName) {
		var ret string
		return ret
	}
	return *o.ClusterName
}

// GetClusterNameOk returns a tuple with the ClusterName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetClusterNameOk() (*string, bool) {
	if o == nil || IsNil(o.ClusterName) {
		return nil, false
	}

	return o.ClusterName, true
}

// HasClusterName returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasClusterName() bool {
	if o != nil && !IsNil(o.ClusterName) {
		return true
	}

	return false
}

// SetClusterName gets a reference to the given string and assigns it to the ClusterName field.
func (o *AnalyticsLocationResponse) SetClusterName(v string) {
	o.ClusterName = &v
	o.NullFields = removeNullField(o.NullFields, "ClusterName")
}

// SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetClusterNameNil() {
	o.ClusterName = nil
	o.NullFields = addNullField(o.NullFields, "ClusterName")
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetCreatedAt() time.Time {
	if o == nil || IsNil(o.CreatedAt) {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.CreatedAt) {
		return nil, false
	}

	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasCreatedAt() bool {
	if o != nil && !IsNil(o.CreatedAt) {
		return true
	}

	return false
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *AnalyticsLocationResponse) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
	o.NullFields = removeNullField(o.NullFields, "CreatedAt")
}

// SetCreatedAtNil sets CreatedAt to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetCreatedAtNil() {
	o.CreatedAt = nil
	o.NullFields = addNullField(o.NullFields, "CreatedAt")
}

// GetFailureReason returns the FailureReason field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetFailureReason() string {
	if o == nil || IsNil(o.FailureReason) {
		var ret string
		return ret
	}
	return *o.FailureReason
}

// GetFailureReasonOk returns a tuple with the FailureReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetFailureReasonOk() (*string, bool) {
	if o == nil || IsNil(o.FailureReason) {
		return nil, false
	}

	return o.FailureReason, true
}

// HasFailureReason returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasFailureReason() bool {
	if o != nil && !IsNil(o.FailureReason) {
		return true
	}

	return false
}

// SetFailureReason gets a reference to the given string and assigns it to the FailureReason field.
func (o *AnalyticsLocationResponse) SetFailureReason(v string) {
	o.FailureReason = &v
	o.NullFields = removeNullField(o.NullFields, "FailureReason")
}

// SetFailureReasonNil sets FailureReason to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetFailureReasonNil() {
	o.FailureReason = nil
	o.NullFields = addNullField(o.NullFields, "FailureReason")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *AnalyticsLocationResponse) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetName returns the Name field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}

	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *AnalyticsLocationResponse) SetName(v string) {
	o.Name = &v
	o.NullFields = removeNullField(o.NullFields, "Name")
}

// SetNameNil sets Name to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetNameNil() {
	o.Name = nil
	o.NullFields = addNullField(o.NullFields, "Name")
}

// GetState returns the State field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetState() string {
	if o == nil || IsNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetStateOk returns a tuple with the State field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetStateOk() (*string, bool) {
	if o == nil || IsNil(o.State) {
		return nil, false
	}

	return o.State, true
}

// HasState returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasState() bool {
	if o != nil && !IsNil(o.State) {
		return true
	}

	return false
}

// SetState gets a reference to the given string and assigns it to the State field.
func (o *AnalyticsLocationResponse) SetState(v string) {
	o.State = &v
	o.NullFields = removeNullField(o.NullFields, "State")
}

// SetStateNil sets State to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetStateNil() {
	o.State = nil
	o.NullFields = addNullField(o.NullFields, "State")
}

// GetType returns the Type field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetType() string {
	if o == nil || IsNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetTypeOk() (*string, bool) {
	if o == nil || IsNil(o.Type) {
		return nil, false
	}

	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasType() bool {
	if o != nil && !IsNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *AnalyticsLocationResponse) SetType(v string) {
	o.Type = &v
	o.NullFields = removeNullField(o.NullFields, "Type")
}

// SetTypeNil sets Type to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetTypeNil() {
	o.Type = nil
	o.NullFields = addNullField(o.NullFields, "Type")
}

// GetWorkspaceId returns the WorkspaceId field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetWorkspaceId() string {
	if o == nil || IsNil(o.WorkspaceId) {
		var ret string
		return ret
	}
	return *o.WorkspaceId
}

// GetWorkspaceIdOk returns a tuple with the WorkspaceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetWorkspaceIdOk() (*string, bool) {
	if o == nil || IsNil(o.WorkspaceId) {
		return nil, false
	}

	return o.WorkspaceId, true
}

// HasWorkspaceId returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasWorkspaceId() bool {
	if o != nil && !IsNil(o.WorkspaceId) {
		return true
	}

	return false
}

// SetWorkspaceId gets a reference to the given string and assigns it to the WorkspaceId field.
func (o *AnalyticsLocationResponse) SetWorkspaceId(v string) {
	o.WorkspaceId = &v
	o.NullFields = removeNullField(o.NullFields, "WorkspaceId")
}

// SetWorkspaceIdNil sets WorkspaceId to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetWorkspaceIdNil() {
	o.WorkspaceId = nil
	o.NullFields = addNullField(o.NullFields, "WorkspaceId")
}

// GetAccessMode returns the AccessMode field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetAccessMode() string {
	if o == nil || IsNil(o.AccessMode) {
		var ret string
		return ret
	}
	return *o.AccessMode
}

// GetAccessModeOk returns a tuple with the AccessMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetAccessModeOk() (*string, bool) {
	if o == nil || IsNil(o.AccessMode) {
		return nil, false
	}

	return o.AccessMode, true
}

// HasAccessMode returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasAccessMode() bool {
	if o != nil && !IsNil(o.AccessMode) {
		return true
	}

	return false
}

// SetAccessMode gets a reference to the given string and assigns it to the AccessMode field.
func (o *AnalyticsLocationResponse) SetAccessMode(v string) {
	o.AccessMode = &v
	o.NullFields = removeNullField(o.NullFields, "AccessMode")
}

// SetAccessModeNil sets AccessMode to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetAccessModeNil() {
	o.AccessMode = nil
	o.NullFields = addNullField(o.NullFields, "AccessMode")
}

// GetBucketName returns the BucketName field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetBucketName() string {
	if o == nil || IsNil(o.BucketName) {
		var ret string
		return ret
	}
	return *o.BucketName
}

// GetBucketNameOk returns a tuple with the BucketName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetBucketNameOk() (*string, bool) {
	if o == nil || IsNil(o.BucketName) {
		return nil, false
	}

	return o.BucketName, true
}

// HasBucketName returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasBucketName() bool {
	if o != nil && !IsNil(o.BucketName) {
		return true
	}

	return false
}

// SetBucketName gets a reference to the given string and assigns it to the BucketName field.
func (o *AnalyticsLocationResponse) SetBucketName(v string) {
	o.BucketName = &v
	o.NullFields = removeNullField(o.NullFields, "BucketName")
}

// SetBucketNameNil sets BucketName to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetBucketNameNil() {
	o.BucketName = nil
	o.NullFields = addNullField(o.NullFields, "BucketName")
}

// GetDeleteBlockedReason returns the DeleteBlockedReason field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetDeleteBlockedReason() string {
	if o == nil || IsNil(o.DeleteBlockedReason) {
		var ret string
		return ret
	}
	return *o.DeleteBlockedReason
}

// GetDeleteBlockedReasonOk returns a tuple with the DeleteBlockedReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetDeleteBlockedReasonOk() (*string, bool) {
	if o == nil || IsNil(o.DeleteBlockedReason) {
		return nil, false
	}

	return o.DeleteBlockedReason, true
}

// HasDeleteBlockedReason returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasDeleteBlockedReason() bool {
	if o != nil && !IsNil(o.DeleteBlockedReason) {
		return true
	}

	return false
}

// SetDeleteBlockedReason gets a reference to the given string and assigns it to the DeleteBlockedReason field.
func (o *AnalyticsLocationResponse) SetDeleteBlockedReason(v string) {
	o.DeleteBlockedReason = &v
	o.NullFields = removeNullField(o.NullFields, "DeleteBlockedReason")
}

// SetDeleteBlockedReasonNil sets DeleteBlockedReason to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetDeleteBlockedReasonNil() {
	o.DeleteBlockedReason = nil
	o.NullFields = addNullField(o.NullFields, "DeleteBlockedReason")
}

// GetDescription returns the Description field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}

	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *AnalyticsLocationResponse) SetDescription(v string) {
	o.Description = &v
	o.NullFields = removeNullField(o.NullFields, "Description")
}

// SetDescriptionNil sets Description to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetDescriptionNil() {
	o.Description = nil
	o.NullFields = addNullField(o.NullFields, "Description")
}

// GetPath returns the Path field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetPath() string {
	if o == nil || IsNil(o.Path) {
		var ret string
		return ret
	}
	return *o.Path
}

// GetPathOk returns a tuple with the Path field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetPathOk() (*string, bool) {
	if o == nil || IsNil(o.Path) {
		return nil, false
	}

	return o.Path, true
}

// HasPath returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasPath() bool {
	if o != nil && !IsNil(o.Path) {
		return true
	}

	return false
}

// SetPath gets a reference to the given string and assigns it to the Path field.
func (o *AnalyticsLocationResponse) SetPath(v string) {
	o.Path = &v
	o.NullFields = removeNullField(o.NullFields, "Path")
}

// SetPathNil sets Path to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetPathNil() {
	o.Path = nil
	o.NullFields = addNullField(o.NullFields, "Path")
}

// GetProviderName returns the ProviderName field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetProviderName() string {
	if o == nil || IsNil(o.ProviderName) {
		var ret string
		return ret
	}
	return *o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetProviderNameOk() (*string, bool) {
	if o == nil || IsNil(o.ProviderName) {
		return nil, false
	}

	return o.ProviderName, true
}

// HasProviderName returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasProviderName() bool {
	if o != nil && !IsNil(o.ProviderName) {
		return true
	}

	return false
}

// SetProviderName gets a reference to the given string and assigns it to the ProviderName field.
func (o *AnalyticsLocationResponse) SetProviderName(v string) {
	o.ProviderName = &v
	o.NullFields = removeNullField(o.NullFields, "ProviderName")
}

// SetProviderNameNil sets ProviderName to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetProviderNameNil() {
	o.ProviderName = nil
	o.NullFields = addNullField(o.NullFields, "ProviderName")
}

// GetRoleId returns the RoleId field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetRoleId() string {
	if o == nil || IsNil(o.RoleId) {
		var ret string
		return ret
	}
	return *o.RoleId
}

// GetRoleIdOk returns a tuple with the RoleId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetRoleIdOk() (*string, bool) {
	if o == nil || IsNil(o.RoleId) {
		return nil, false
	}

	return o.RoleId, true
}

// HasRoleId returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasRoleId() bool {
	if o != nil && !IsNil(o.RoleId) {
		return true
	}

	return false
}

// SetRoleId gets a reference to the given string and assigns it to the RoleId field.
func (o *AnalyticsLocationResponse) SetRoleId(v string) {
	o.RoleId = &v
	o.NullFields = removeNullField(o.NullFields, "RoleId")
}

// SetRoleIdNil sets RoleId to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetRoleIdNil() {
	o.RoleId = nil
	o.NullFields = addNullField(o.NullFields, "RoleId")
}

// GetStorageAccountName returns the StorageAccountName field value if set, zero value otherwise
func (o *AnalyticsLocationResponse) GetStorageAccountName() string {
	if o == nil || IsNil(o.StorageAccountName) {
		var ret string
		return ret
	}
	return *o.StorageAccountName
}

// GetStorageAccountNameOk returns a tuple with the StorageAccountName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AnalyticsLocationResponse) GetStorageAccountNameOk() (*string, bool) {
	if o == nil || IsNil(o.StorageAccountName) {
		return nil, false
	}

	return o.StorageAccountName, true
}

// HasStorageAccountName returns a boolean if a field has been set.
func (o *AnalyticsLocationResponse) HasStorageAccountName() bool {
	if o != nil && !IsNil(o.StorageAccountName) {
		return true
	}

	return false
}

// SetStorageAccountName gets a reference to the given string and assigns it to the StorageAccountName field.
func (o *AnalyticsLocationResponse) SetStorageAccountName(v string) {
	o.StorageAccountName = &v
	o.NullFields = removeNullField(o.NullFields, "StorageAccountName")
}

// SetStorageAccountNameNil sets StorageAccountName to an explicit JSON null when marshaled.
func (o *AnalyticsLocationResponse) SetStorageAccountNameNil() {
	o.StorageAccountName = nil
	o.NullFields = addNullField(o.NullFields, "StorageAccountName")
}
