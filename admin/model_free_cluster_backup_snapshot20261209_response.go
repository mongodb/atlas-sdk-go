// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// FreeClusterBackupSnapshot20261209Response Details for one snapshot of a free (M0) cluster.
type FreeClusterBackupSnapshot20261209Response struct {
	// Date and time when the download link no longer works. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	Expiration *time.Time `json:"expiration,omitempty"`
	// Date and time when MongoDB Cloud completed writing this snapshot. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	FinishTime *time.Time `json:"finishTime,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the snapshot.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]Link `json:"links,omitempty"`
	// MongoDB host version that the snapshot runs.
	// Read only field.
	MongoDbVersion *string `json:"mongoDbVersion,omitempty"`
	// Date and time when MongoDB Cloud will take the snapshot. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	ScheduledTime *time.Time `json:"scheduledTime,omitempty"`
	// Date and time when MongoDB Cloud began taking the snapshot. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	StartTime *time.Time `json:"startTime,omitempty"`
	// Phase of the workflow for this snapshot at the time this resource made this request. Possible values are `PENDING`, `QUEUED`, `RUNNING`, `FAILED`, and `COMPLETED`.
	// Read only field.
	Status *string `json:"status,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o FreeClusterBackupSnapshot20261209Response) MarshalJSON() ([]byte, error) {
	type noMethod FreeClusterBackupSnapshot20261209Response
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewFreeClusterBackupSnapshot20261209Response instantiates a new FreeClusterBackupSnapshot20261209Response object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewFreeClusterBackupSnapshot20261209Response() *FreeClusterBackupSnapshot20261209Response {
	this := FreeClusterBackupSnapshot20261209Response{}
	return &this
}

// NewFreeClusterBackupSnapshot20261209ResponseWithDefaults instantiates a new FreeClusterBackupSnapshot20261209Response object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewFreeClusterBackupSnapshot20261209ResponseWithDefaults() *FreeClusterBackupSnapshot20261209Response {
	this := FreeClusterBackupSnapshot20261209Response{}
	return &this
}

// GetExpiration returns the Expiration field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetExpiration() time.Time {
	if o == nil || IsNil(o.Expiration) {
		var ret time.Time
		return ret
	}
	return *o.Expiration
}

// GetExpirationOk returns a tuple with the Expiration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetExpirationOk() (*time.Time, bool) {
	if o == nil || IsNil(o.Expiration) {
		return nil, false
	}

	return o.Expiration, true
}

// HasExpiration returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasExpiration() bool {
	if o != nil && !IsNil(o.Expiration) {
		return true
	}

	return false
}

// SetExpiration gets a reference to the given time.Time and assigns it to the Expiration field.
func (o *FreeClusterBackupSnapshot20261209Response) SetExpiration(v time.Time) {
	o.Expiration = &v
	o.NullFields = removeNullField(o.NullFields, "Expiration")
}

// SetExpirationNil sets Expiration to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetExpirationNil() {
	o.Expiration = nil
	o.NullFields = addNullField(o.NullFields, "Expiration")
}

// GetFinishTime returns the FinishTime field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetFinishTime() time.Time {
	if o == nil || IsNil(o.FinishTime) {
		var ret time.Time
		return ret
	}
	return *o.FinishTime
}

// GetFinishTimeOk returns a tuple with the FinishTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetFinishTimeOk() (*time.Time, bool) {
	if o == nil || IsNil(o.FinishTime) {
		return nil, false
	}

	return o.FinishTime, true
}

// HasFinishTime returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasFinishTime() bool {
	if o != nil && !IsNil(o.FinishTime) {
		return true
	}

	return false
}

// SetFinishTime gets a reference to the given time.Time and assigns it to the FinishTime field.
func (o *FreeClusterBackupSnapshot20261209Response) SetFinishTime(v time.Time) {
	o.FinishTime = &v
	o.NullFields = removeNullField(o.NullFields, "FinishTime")
}

// SetFinishTimeNil sets FinishTime to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetFinishTimeNil() {
	o.FinishTime = nil
	o.NullFields = addNullField(o.NullFields, "FinishTime")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *FreeClusterBackupSnapshot20261209Response) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *FreeClusterBackupSnapshot20261209Response) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetMongoDbVersion returns the MongoDbVersion field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetMongoDbVersion() string {
	if o == nil || IsNil(o.MongoDbVersion) {
		var ret string
		return ret
	}
	return *o.MongoDbVersion
}

// GetMongoDbVersionOk returns a tuple with the MongoDbVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetMongoDbVersionOk() (*string, bool) {
	if o == nil || IsNil(o.MongoDbVersion) {
		return nil, false
	}

	return o.MongoDbVersion, true
}

// HasMongoDbVersion returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasMongoDbVersion() bool {
	if o != nil && !IsNil(o.MongoDbVersion) {
		return true
	}

	return false
}

// SetMongoDbVersion gets a reference to the given string and assigns it to the MongoDbVersion field.
func (o *FreeClusterBackupSnapshot20261209Response) SetMongoDbVersion(v string) {
	o.MongoDbVersion = &v
	o.NullFields = removeNullField(o.NullFields, "MongoDbVersion")
}

// SetMongoDbVersionNil sets MongoDbVersion to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetMongoDbVersionNil() {
	o.MongoDbVersion = nil
	o.NullFields = addNullField(o.NullFields, "MongoDbVersion")
}

// GetScheduledTime returns the ScheduledTime field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetScheduledTime() time.Time {
	if o == nil || IsNil(o.ScheduledTime) {
		var ret time.Time
		return ret
	}
	return *o.ScheduledTime
}

// GetScheduledTimeOk returns a tuple with the ScheduledTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetScheduledTimeOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ScheduledTime) {
		return nil, false
	}

	return o.ScheduledTime, true
}

// HasScheduledTime returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasScheduledTime() bool {
	if o != nil && !IsNil(o.ScheduledTime) {
		return true
	}

	return false
}

// SetScheduledTime gets a reference to the given time.Time and assigns it to the ScheduledTime field.
func (o *FreeClusterBackupSnapshot20261209Response) SetScheduledTime(v time.Time) {
	o.ScheduledTime = &v
	o.NullFields = removeNullField(o.NullFields, "ScheduledTime")
}

// SetScheduledTimeNil sets ScheduledTime to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetScheduledTimeNil() {
	o.ScheduledTime = nil
	o.NullFields = addNullField(o.NullFields, "ScheduledTime")
}

// GetStartTime returns the StartTime field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetStartTime() time.Time {
	if o == nil || IsNil(o.StartTime) {
		var ret time.Time
		return ret
	}
	return *o.StartTime
}

// GetStartTimeOk returns a tuple with the StartTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetStartTimeOk() (*time.Time, bool) {
	if o == nil || IsNil(o.StartTime) {
		return nil, false
	}

	return o.StartTime, true
}

// HasStartTime returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasStartTime() bool {
	if o != nil && !IsNil(o.StartTime) {
		return true
	}

	return false
}

// SetStartTime gets a reference to the given time.Time and assigns it to the StartTime field.
func (o *FreeClusterBackupSnapshot20261209Response) SetStartTime(v time.Time) {
	o.StartTime = &v
	o.NullFields = removeNullField(o.NullFields, "StartTime")
}

// SetStartTimeNil sets StartTime to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetStartTimeNil() {
	o.StartTime = nil
	o.NullFields = addNullField(o.NullFields, "StartTime")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *FreeClusterBackupSnapshot20261209Response) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FreeClusterBackupSnapshot20261209Response) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *FreeClusterBackupSnapshot20261209Response) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *FreeClusterBackupSnapshot20261209Response) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *FreeClusterBackupSnapshot20261209Response) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}
