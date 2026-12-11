// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// ScalingScheduleResponse Scaling schedule for one cluster.
type ScalingScheduleResponse struct {
	// Date and time when Atlas created the scaling schedule. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	CreatedAt time.Time `json:"createdAt"`
	// Unique 24-hexadecimal digit string that identifies the scaling schedule.
	// Read only field.
	Id string `json:"id"`
	// Date and time when the scaling schedule next fires. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	NextScheduledTime time.Time                     `json:"nextScheduledTime"`
	Schedule          ScalingScheduleTimingResponse `json:"schedule"`
	// Current state of the scaling schedule. `ACTIVE` schedules fire at `nextScheduledTime`. `INVALID` schedules fail validation because of changes to the cluster. `EXPIRED` schedules are one-time schedules that already fired or weekly schedules that are past their `endDate`.
	// Read only field.
	Status       string                               `json:"status"`
	StatusReason *ScalingScheduleStatusReasonResponse `json:"statusReason,omitempty"`
	// List of configurations that the cluster scales to when the scaling schedule fires.
	Targets []ScalingTargetResponse `json:"targets"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingScheduleResponse) MarshalJSON() ([]byte, error) {
	type noMethod ScalingScheduleResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingScheduleResponse instantiates a new ScalingScheduleResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingScheduleResponse(createdAt time.Time, id string, nextScheduledTime time.Time, schedule ScalingScheduleTimingResponse, status string, targets []ScalingTargetResponse) *ScalingScheduleResponse {
	this := ScalingScheduleResponse{}
	this.CreatedAt = createdAt
	this.Id = id
	this.NextScheduledTime = nextScheduledTime
	this.Schedule = schedule
	this.Status = status
	this.Targets = targets
	return &this
}

// NewScalingScheduleResponseWithDefaults instantiates a new ScalingScheduleResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingScheduleResponseWithDefaults() *ScalingScheduleResponse {
	this := ScalingScheduleResponse{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value
func (o *ScalingScheduleResponse) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value
func (o *ScalingScheduleResponse) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetId returns the Id field value
func (o *ScalingScheduleResponse) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *ScalingScheduleResponse) SetId(v string) {
	o.Id = v
}

// GetNextScheduledTime returns the NextScheduledTime field value
func (o *ScalingScheduleResponse) GetNextScheduledTime() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.NextScheduledTime
}

// GetNextScheduledTimeOk returns a tuple with the NextScheduledTime field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetNextScheduledTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NextScheduledTime, true
}

// SetNextScheduledTime sets field value
func (o *ScalingScheduleResponse) SetNextScheduledTime(v time.Time) {
	o.NextScheduledTime = v
}

// GetSchedule returns the Schedule field value
func (o *ScalingScheduleResponse) GetSchedule() ScalingScheduleTimingResponse {
	if o == nil {
		var ret ScalingScheduleTimingResponse
		return ret
	}

	return o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetScheduleOk() (*ScalingScheduleTimingResponse, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Schedule, true
}

// SetSchedule sets field value
func (o *ScalingScheduleResponse) SetSchedule(v ScalingScheduleTimingResponse) {
	o.Schedule = v
}

// GetStatus returns the Status field value
func (o *ScalingScheduleResponse) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value
func (o *ScalingScheduleResponse) SetStatus(v string) {
	o.Status = v
}

// GetStatusReason returns the StatusReason field value if set, zero value otherwise
func (o *ScalingScheduleResponse) GetStatusReason() ScalingScheduleStatusReasonResponse {
	if o == nil || IsNil(o.StatusReason) {
		var ret ScalingScheduleStatusReasonResponse
		return ret
	}
	return *o.StatusReason
}

// GetStatusReasonOk returns a tuple with the StatusReason field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetStatusReasonOk() (*ScalingScheduleStatusReasonResponse, bool) {
	if o == nil || IsNil(o.StatusReason) {
		return nil, false
	}

	return o.StatusReason, true
}

// HasStatusReason returns a boolean if a field has been set.
func (o *ScalingScheduleResponse) HasStatusReason() bool {
	if o != nil && !IsNil(o.StatusReason) {
		return true
	}

	return false
}

// SetStatusReason gets a reference to the given ScalingScheduleStatusReasonResponse and assigns it to the StatusReason field.
func (o *ScalingScheduleResponse) SetStatusReason(v ScalingScheduleStatusReasonResponse) {
	o.StatusReason = &v
	o.NullFields = removeNullField(o.NullFields, "StatusReason")
}

// SetStatusReasonNil sets StatusReason to an explicit JSON null when marshaled.
func (o *ScalingScheduleResponse) SetStatusReasonNil() {
	o.StatusReason = nil
	o.NullFields = addNullField(o.NullFields, "StatusReason")
}

// GetTargets returns the Targets field value
func (o *ScalingScheduleResponse) GetTargets() []ScalingTargetResponse {
	if o == nil {
		var ret []ScalingTargetResponse
		return ret
	}

	return o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleResponse) GetTargetsOk() (*[]ScalingTargetResponse, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Targets, true
}

// SetTargets sets field value
func (o *ScalingScheduleResponse) SetTargets(v []ScalingTargetResponse) {
	o.Targets = v
}
