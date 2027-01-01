// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// FreeClusterBackupRestoreJob20261209Response Details for one restore job of a free (M0) cluster.
type FreeClusterBackupRestoreJob20261209Response struct {
	// Means by which this resource returns the snapshot to the requesting MongoDB Cloud user. Possible values are `RESTORE` and `DOWNLOAD`.
	// Read only field.
	DeliveryType *string `json:"deliveryType,omitempty"`
	// Date and time when the download link no longer works. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	ExpirationDate *time.Time `json:"expirationDate,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the project from which the restore job originated.
	// Read only field.
	GroupId *string `json:"groupId,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the restore job.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]Link `json:"links,omitempty"`
	// Date and time when MongoDB Cloud completed writing this snapshot. MongoDB Cloud changes the status of the restore job to `CLOSED`. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	RestoreFinishedDate *time.Time `json:"restoreFinishedDate,omitempty"`
	// Date and time when MongoDB Cloud will restore this snapshot. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	RestoreScheduledDate *time.Time `json:"restoreScheduledDate,omitempty"`
	// Date and time when MongoDB Cloud completed writing this snapshot. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	SnapshotFinishedDate *time.Time `json:"snapshotFinishedDate,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the snapshot to restore.
	// Read only field.
	SnapshotId *string `json:"snapshotId,omitempty"`
	// Internet address from which you can download the compressed snapshot files. The resource returns this parameter when  `\"deliveryType\" : \"DOWNLOAD\"`.
	// Read only field.
	SnapshotUrl *string `json:"snapshotUrl,omitempty"`
	// Phase of the restore workflow for this job at the time this resource made this request. Possible values are `PENDING`, `QUEUED`, `RUNNING`, `FAILED`, and `COMPLETED`.
	// Read only field.
	Status *string `json:"status,omitempty"`
	// Human-readable label that identifies the instance or cluster on the target project to which you want to restore the snapshot. You can restore the snapshot to another free, flex, or dedicated cluster tier.
	// Read only field.
	TargetDeploymentItemName *string `json:"targetDeploymentItemName,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the project that contains the instance or cluster to which you want to restore the snapshot.
	// Read only field.
	TargetGroupId *string `json:"targetGroupId,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o FreeClusterBackupRestoreJob20261209Response) MarshalJSON() ([]byte, error) {
	type noMethod FreeClusterBackupRestoreJob20261209Response
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewFreeClusterBackupRestoreJob20261209Response instantiates a new FreeClusterBackupRestoreJob20261209Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewFreeClusterBackupRestoreJob20261209Response() *FreeClusterBackupRestoreJob20261209Response {
	this := FreeClusterBackupRestoreJob20261209Response{}
	return &this
}

// NewFreeClusterBackupRestoreJob20261209ResponseWithDefaults instantiates a new FreeClusterBackupRestoreJob20261209Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewFreeClusterBackupRestoreJob20261209ResponseWithDefaults() *FreeClusterBackupRestoreJob20261209Response {
	this := FreeClusterBackupRestoreJob20261209Response{}
	return &this
}

// GetDeliveryType returns the DeliveryType field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetDeliveryType() string {
	if o == nil || IsNil(o.DeliveryType) {
		var ret string
		return ret
	}
	return *o.DeliveryType
}

// GetDeliveryTypeOk returns a tuple with the DeliveryType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetDeliveryTypeOk() (*string, bool) {
	if o == nil || IsNil(o.DeliveryType) {
		return nil, false
	}

	return o.DeliveryType, true
}

// HasDeliveryType returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasDeliveryType() bool {
	if o != nil && !IsNil(o.DeliveryType) {
		return true
	}

	return false
}

// SetDeliveryType gets a reference to the given string and assigns it to the DeliveryType field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetDeliveryType(v string) {
	o.DeliveryType = &v
	o.NullFields = removeNullField(o.NullFields, "DeliveryType")
}

// SetDeliveryTypeNil sets DeliveryType to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetDeliveryTypeNil() {
	o.DeliveryType = nil
	o.NullFields = addNullField(o.NullFields, "DeliveryType")
}

// GetExpirationDate returns the ExpirationDate field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetExpirationDate() time.Time {
	if o == nil || IsNil(o.ExpirationDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpirationDate
}

// GetExpirationDateOk returns a tuple with the ExpirationDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetExpirationDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ExpirationDate) {
		return nil, false
	}

	return o.ExpirationDate, true
}

// HasExpirationDate returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasExpirationDate() bool {
	if o != nil && !IsNil(o.ExpirationDate) {
		return true
	}

	return false
}

// SetExpirationDate gets a reference to the given time.Time and assigns it to the ExpirationDate field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetExpirationDate(v time.Time) {
	o.ExpirationDate = &v
	o.NullFields = removeNullField(o.NullFields, "ExpirationDate")
}

// SetExpirationDateNil sets ExpirationDate to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetExpirationDateNil() {
	o.ExpirationDate = nil
	o.NullFields = addNullField(o.NullFields, "ExpirationDate")
}

// GetGroupId returns the GroupId field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetGroupId() string {
	if o == nil || IsNil(o.GroupId) {
		var ret string
		return ret
	}
	return *o.GroupId
}

// GetGroupIdOk returns a tuple with the GroupId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetGroupIdOk() (*string, bool) {
	if o == nil || IsNil(o.GroupId) {
		return nil, false
	}

	return o.GroupId, true
}

// HasGroupId returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasGroupId() bool {
	if o != nil && !IsNil(o.GroupId) {
		return true
	}

	return false
}

// SetGroupId gets a reference to the given string and assigns it to the GroupId field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetGroupId(v string) {
	o.GroupId = &v
	o.NullFields = removeNullField(o.NullFields, "GroupId")
}

// SetGroupIdNil sets GroupId to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetGroupIdNil() {
	o.GroupId = nil
	o.NullFields = addNullField(o.NullFields, "GroupId")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetRestoreFinishedDate returns the RestoreFinishedDate field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetRestoreFinishedDate() time.Time {
	if o == nil || IsNil(o.RestoreFinishedDate) {
		var ret time.Time
		return ret
	}
	return *o.RestoreFinishedDate
}

// GetRestoreFinishedDateOk returns a tuple with the RestoreFinishedDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetRestoreFinishedDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.RestoreFinishedDate) {
		return nil, false
	}

	return o.RestoreFinishedDate, true
}

// HasRestoreFinishedDate returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasRestoreFinishedDate() bool {
	if o != nil && !IsNil(o.RestoreFinishedDate) {
		return true
	}

	return false
}

// SetRestoreFinishedDate gets a reference to the given time.Time and assigns it to the RestoreFinishedDate field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetRestoreFinishedDate(v time.Time) {
	o.RestoreFinishedDate = &v
	o.NullFields = removeNullField(o.NullFields, "RestoreFinishedDate")
}

// SetRestoreFinishedDateNil sets RestoreFinishedDate to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetRestoreFinishedDateNil() {
	o.RestoreFinishedDate = nil
	o.NullFields = addNullField(o.NullFields, "RestoreFinishedDate")
}

// GetRestoreScheduledDate returns the RestoreScheduledDate field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetRestoreScheduledDate() time.Time {
	if o == nil || IsNil(o.RestoreScheduledDate) {
		var ret time.Time
		return ret
	}
	return *o.RestoreScheduledDate
}

// GetRestoreScheduledDateOk returns a tuple with the RestoreScheduledDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetRestoreScheduledDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.RestoreScheduledDate) {
		return nil, false
	}

	return o.RestoreScheduledDate, true
}

// HasRestoreScheduledDate returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasRestoreScheduledDate() bool {
	if o != nil && !IsNil(o.RestoreScheduledDate) {
		return true
	}

	return false
}

// SetRestoreScheduledDate gets a reference to the given time.Time and assigns it to the RestoreScheduledDate field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetRestoreScheduledDate(v time.Time) {
	o.RestoreScheduledDate = &v
	o.NullFields = removeNullField(o.NullFields, "RestoreScheduledDate")
}

// SetRestoreScheduledDateNil sets RestoreScheduledDate to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetRestoreScheduledDateNil() {
	o.RestoreScheduledDate = nil
	o.NullFields = addNullField(o.NullFields, "RestoreScheduledDate")
}

// GetSnapshotFinishedDate returns the SnapshotFinishedDate field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetSnapshotFinishedDate() time.Time {
	if o == nil || IsNil(o.SnapshotFinishedDate) {
		var ret time.Time
		return ret
	}
	return *o.SnapshotFinishedDate
}

// GetSnapshotFinishedDateOk returns a tuple with the SnapshotFinishedDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetSnapshotFinishedDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.SnapshotFinishedDate) {
		return nil, false
	}

	return o.SnapshotFinishedDate, true
}

// HasSnapshotFinishedDate returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasSnapshotFinishedDate() bool {
	if o != nil && !IsNil(o.SnapshotFinishedDate) {
		return true
	}

	return false
}

// SetSnapshotFinishedDate gets a reference to the given time.Time and assigns it to the SnapshotFinishedDate field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetSnapshotFinishedDate(v time.Time) {
	o.SnapshotFinishedDate = &v
	o.NullFields = removeNullField(o.NullFields, "SnapshotFinishedDate")
}

// SetSnapshotFinishedDateNil sets SnapshotFinishedDate to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetSnapshotFinishedDateNil() {
	o.SnapshotFinishedDate = nil
	o.NullFields = addNullField(o.NullFields, "SnapshotFinishedDate")
}

// GetSnapshotId returns the SnapshotId field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetSnapshotId() string {
	if o == nil || IsNil(o.SnapshotId) {
		var ret string
		return ret
	}
	return *o.SnapshotId
}

// GetSnapshotIdOk returns a tuple with the SnapshotId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetSnapshotIdOk() (*string, bool) {
	if o == nil || IsNil(o.SnapshotId) {
		return nil, false
	}

	return o.SnapshotId, true
}

// HasSnapshotId returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasSnapshotId() bool {
	if o != nil && !IsNil(o.SnapshotId) {
		return true
	}

	return false
}

// SetSnapshotId gets a reference to the given string and assigns it to the SnapshotId field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetSnapshotId(v string) {
	o.SnapshotId = &v
	o.NullFields = removeNullField(o.NullFields, "SnapshotId")
}

// SetSnapshotIdNil sets SnapshotId to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetSnapshotIdNil() {
	o.SnapshotId = nil
	o.NullFields = addNullField(o.NullFields, "SnapshotId")
}

// GetSnapshotUrl returns the SnapshotUrl field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetSnapshotUrl() string {
	if o == nil || IsNil(o.SnapshotUrl) {
		var ret string
		return ret
	}
	return *o.SnapshotUrl
}

// GetSnapshotUrlOk returns a tuple with the SnapshotUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetSnapshotUrlOk() (*string, bool) {
	if o == nil || IsNil(o.SnapshotUrl) {
		return nil, false
	}

	return o.SnapshotUrl, true
}

// HasSnapshotUrl returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasSnapshotUrl() bool {
	if o != nil && !IsNil(o.SnapshotUrl) {
		return true
	}

	return false
}

// SetSnapshotUrl gets a reference to the given string and assigns it to the SnapshotUrl field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetSnapshotUrl(v string) {
	o.SnapshotUrl = &v
	o.NullFields = removeNullField(o.NullFields, "SnapshotUrl")
}

// SetSnapshotUrlNil sets SnapshotUrl to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetSnapshotUrlNil() {
	o.SnapshotUrl = nil
	o.NullFields = addNullField(o.NullFields, "SnapshotUrl")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}

// GetTargetDeploymentItemName returns the TargetDeploymentItemName field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetTargetDeploymentItemName() string {
	if o == nil || IsNil(o.TargetDeploymentItemName) {
		var ret string
		return ret
	}
	return *o.TargetDeploymentItemName
}

// GetTargetDeploymentItemNameOk returns a tuple with the TargetDeploymentItemName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetTargetDeploymentItemNameOk() (*string, bool) {
	if o == nil || IsNil(o.TargetDeploymentItemName) {
		return nil, false
	}

	return o.TargetDeploymentItemName, true
}

// HasTargetDeploymentItemName returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasTargetDeploymentItemName() bool {
	if o != nil && !IsNil(o.TargetDeploymentItemName) {
		return true
	}

	return false
}

// SetTargetDeploymentItemName gets a reference to the given string and assigns it to the TargetDeploymentItemName field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetTargetDeploymentItemName(v string) {
	o.TargetDeploymentItemName = &v
	o.NullFields = removeNullField(o.NullFields, "TargetDeploymentItemName")
}

// SetTargetDeploymentItemNameNil sets TargetDeploymentItemName to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetTargetDeploymentItemNameNil() {
	o.TargetDeploymentItemName = nil
	o.NullFields = addNullField(o.NullFields, "TargetDeploymentItemName")
}

// GetTargetGroupId returns the TargetGroupId field value if set, zero value otherwise
func (o *FreeClusterBackupRestoreJob20261209Response) GetTargetGroupId() string {
	if o == nil || IsNil(o.TargetGroupId) {
		var ret string
		return ret
	}
	return *o.TargetGroupId
}

// GetTargetGroupIdOk returns a tuple with the TargetGroupId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) GetTargetGroupIdOk() (*string, bool) {
	if o == nil || IsNil(o.TargetGroupId) {
		return nil, false
	}

	return o.TargetGroupId, true
}

// HasTargetGroupId returns a boolean if a field has been set.
func (o *FreeClusterBackupRestoreJob20261209Response) HasTargetGroupId() bool {
	if o != nil && !IsNil(o.TargetGroupId) {
		return true
	}

	return false
}

// SetTargetGroupId gets a reference to the given string and assigns it to the TargetGroupId field.
func (o *FreeClusterBackupRestoreJob20261209Response) SetTargetGroupId(v string) {
	o.TargetGroupId = &v
	o.NullFields = removeNullField(o.NullFields, "TargetGroupId")
}

// SetTargetGroupIdNil sets TargetGroupId to an explicit JSON null when marshaled.
func (o *FreeClusterBackupRestoreJob20261209Response) SetTargetGroupIdNil() {
	o.TargetGroupId = nil
	o.NullFields = addNullField(o.NullFields, "TargetGroupId")
}
