// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// ScalingScheduleTimingRequest Timing that determines when a scaling schedule fires.
type ScalingScheduleTimingRequest struct {
	// Type of scaling schedule. Possible values are `ONE_TIME` and `WEEKLY`.
	Type string `json:"type"`
	// Date and time when the scaling schedule fires. The value must be in the future and no more than six months from now. This parameter expresses its value in the ISO 8601 timestamp format in UTC, to the second, with a `Z` suffix.
	ScheduledTime *time.Time `json:"scheduledTime,omitempty"`
	// Days of the week when the scaling schedule fires. Each day can appear only once. Possible values are `MONDAY`, `TUESDAY`, `WEDNESDAY`, `THURSDAY`, `FRIDAY`, `SATURDAY`, and `SUNDAY`.
	DaysOfWeek *[]string `json:"daysOfWeek,omitempty"`
	// Last date, in `YYYY-MM-DD` format, on which the scaling schedule can fire. Atlas interprets this date in the time zone that `timeZoneId` specifies. If omitted, the scaling schedule fires indefinitely.
	EndDate *string `json:"endDate,omitempty"`
	// Time of day, in 24-hour `HH:mm` format, when the scaling schedule fires. Atlas interprets this value in the time zone that `timeZoneId` specifies.
	LocalTime *string `json:"localTime,omitempty"`
	// First date, in `YYYY-MM-DD` format, on which the scaling schedule can fire. Atlas interprets this date in the time zone that `timeZoneId` specifies. This date can't be in the past or more than six months from now. If this date is today and `localTime` has already passed, the scaling schedule first fires on the next matching day. If omitted, the scaling schedule can fire as soon as you create it.
	StartDate *string `json:"startDate,omitempty"`
	// IANA time zone identifier that Atlas uses to interpret `localTime`.
	TimeZoneId *string `json:"timeZoneId,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingScheduleTimingRequest) MarshalJSON() ([]byte, error) {
	type noMethod ScalingScheduleTimingRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingScheduleTimingRequest instantiates a new ScalingScheduleTimingRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingScheduleTimingRequest(type_ string) *ScalingScheduleTimingRequest {
	this := ScalingScheduleTimingRequest{}
	this.Type = type_
	return &this
}

// NewScalingScheduleTimingRequestWithDefaults instantiates a new ScalingScheduleTimingRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingScheduleTimingRequestWithDefaults() *ScalingScheduleTimingRequest {
	this := ScalingScheduleTimingRequest{}
	return &this
}

// GetType returns the Type field value
func (o *ScalingScheduleTimingRequest) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *ScalingScheduleTimingRequest) SetType(v string) {
	o.Type = v
}

// GetScheduledTime returns the ScheduledTime field value if set, zero value otherwise
func (o *ScalingScheduleTimingRequest) GetScheduledTime() time.Time {
	if o == nil || IsNil(o.ScheduledTime) {
		var ret time.Time
		return ret
	}
	return *o.ScheduledTime
}

// GetScheduledTimeOk returns a tuple with the ScheduledTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetScheduledTimeOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ScheduledTime) {
		return nil, false
	}

	return o.ScheduledTime, true
}

// HasScheduledTime returns a boolean if a field has been set.
func (o *ScalingScheduleTimingRequest) HasScheduledTime() bool {
	if o != nil && !IsNil(o.ScheduledTime) {
		return true
	}

	return false
}

// SetScheduledTime gets a reference to the given time.Time and assigns it to the ScheduledTime field.
func (o *ScalingScheduleTimingRequest) SetScheduledTime(v time.Time) {
	o.ScheduledTime = &v
	o.NullFields = removeNullField(o.NullFields, "ScheduledTime")
}

// SetScheduledTimeNil sets ScheduledTime to an explicit JSON null when marshaled.
func (o *ScalingScheduleTimingRequest) SetScheduledTimeNil() {
	o.ScheduledTime = nil
	o.NullFields = addNullField(o.NullFields, "ScheduledTime")
}

// GetDaysOfWeek returns the DaysOfWeek field value if set, zero value otherwise
func (o *ScalingScheduleTimingRequest) GetDaysOfWeek() []string {
	if o == nil || IsNil(o.DaysOfWeek) {
		var ret []string
		return ret
	}
	return *o.DaysOfWeek
}

// GetDaysOfWeekOk returns a tuple with the DaysOfWeek field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetDaysOfWeekOk() (*[]string, bool) {
	if o == nil || IsNil(o.DaysOfWeek) {
		return nil, false
	}

	return o.DaysOfWeek, true
}

// HasDaysOfWeek returns a boolean if a field has been set.
func (o *ScalingScheduleTimingRequest) HasDaysOfWeek() bool {
	if o != nil && !IsNil(o.DaysOfWeek) {
		return true
	}

	return false
}

// SetDaysOfWeek gets a reference to the given []string and assigns it to the DaysOfWeek field.
func (o *ScalingScheduleTimingRequest) SetDaysOfWeek(v []string) {
	o.DaysOfWeek = &v
	o.NullFields = removeNullField(o.NullFields, "DaysOfWeek")
}

// SetDaysOfWeekNil sets DaysOfWeek to an explicit JSON null when marshaled.
func (o *ScalingScheduleTimingRequest) SetDaysOfWeekNil() {
	o.DaysOfWeek = nil
	o.NullFields = addNullField(o.NullFields, "DaysOfWeek")
}

// GetEndDate returns the EndDate field value if set, zero value otherwise
func (o *ScalingScheduleTimingRequest) GetEndDate() string {
	if o == nil || IsNil(o.EndDate) {
		var ret string
		return ret
	}
	return *o.EndDate
}

// GetEndDateOk returns a tuple with the EndDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetEndDateOk() (*string, bool) {
	if o == nil || IsNil(o.EndDate) {
		return nil, false
	}

	return o.EndDate, true
}

// HasEndDate returns a boolean if a field has been set.
func (o *ScalingScheduleTimingRequest) HasEndDate() bool {
	if o != nil && !IsNil(o.EndDate) {
		return true
	}

	return false
}

// SetEndDate gets a reference to the given string and assigns it to the EndDate field.
func (o *ScalingScheduleTimingRequest) SetEndDate(v string) {
	o.EndDate = &v
	o.NullFields = removeNullField(o.NullFields, "EndDate")
}

// SetEndDateNil sets EndDate to an explicit JSON null when marshaled.
func (o *ScalingScheduleTimingRequest) SetEndDateNil() {
	o.EndDate = nil
	o.NullFields = addNullField(o.NullFields, "EndDate")
}

// GetLocalTime returns the LocalTime field value if set, zero value otherwise
func (o *ScalingScheduleTimingRequest) GetLocalTime() string {
	if o == nil || IsNil(o.LocalTime) {
		var ret string
		return ret
	}
	return *o.LocalTime
}

// GetLocalTimeOk returns a tuple with the LocalTime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetLocalTimeOk() (*string, bool) {
	if o == nil || IsNil(o.LocalTime) {
		return nil, false
	}

	return o.LocalTime, true
}

// HasLocalTime returns a boolean if a field has been set.
func (o *ScalingScheduleTimingRequest) HasLocalTime() bool {
	if o != nil && !IsNil(o.LocalTime) {
		return true
	}

	return false
}

// SetLocalTime gets a reference to the given string and assigns it to the LocalTime field.
func (o *ScalingScheduleTimingRequest) SetLocalTime(v string) {
	o.LocalTime = &v
	o.NullFields = removeNullField(o.NullFields, "LocalTime")
}

// SetLocalTimeNil sets LocalTime to an explicit JSON null when marshaled.
func (o *ScalingScheduleTimingRequest) SetLocalTimeNil() {
	o.LocalTime = nil
	o.NullFields = addNullField(o.NullFields, "LocalTime")
}

// GetStartDate returns the StartDate field value if set, zero value otherwise
func (o *ScalingScheduleTimingRequest) GetStartDate() string {
	if o == nil || IsNil(o.StartDate) {
		var ret string
		return ret
	}
	return *o.StartDate
}

// GetStartDateOk returns a tuple with the StartDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetStartDateOk() (*string, bool) {
	if o == nil || IsNil(o.StartDate) {
		return nil, false
	}

	return o.StartDate, true
}

// HasStartDate returns a boolean if a field has been set.
func (o *ScalingScheduleTimingRequest) HasStartDate() bool {
	if o != nil && !IsNil(o.StartDate) {
		return true
	}

	return false
}

// SetStartDate gets a reference to the given string and assigns it to the StartDate field.
func (o *ScalingScheduleTimingRequest) SetStartDate(v string) {
	o.StartDate = &v
	o.NullFields = removeNullField(o.NullFields, "StartDate")
}

// SetStartDateNil sets StartDate to an explicit JSON null when marshaled.
func (o *ScalingScheduleTimingRequest) SetStartDateNil() {
	o.StartDate = nil
	o.NullFields = addNullField(o.NullFields, "StartDate")
}

// GetTimeZoneId returns the TimeZoneId field value if set, zero value otherwise
func (o *ScalingScheduleTimingRequest) GetTimeZoneId() string {
	if o == nil || IsNil(o.TimeZoneId) {
		var ret string
		return ret
	}
	return *o.TimeZoneId
}

// GetTimeZoneIdOk returns a tuple with the TimeZoneId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScalingScheduleTimingRequest) GetTimeZoneIdOk() (*string, bool) {
	if o == nil || IsNil(o.TimeZoneId) {
		return nil, false
	}

	return o.TimeZoneId, true
}

// HasTimeZoneId returns a boolean if a field has been set.
func (o *ScalingScheduleTimingRequest) HasTimeZoneId() bool {
	if o != nil && !IsNil(o.TimeZoneId) {
		return true
	}

	return false
}

// SetTimeZoneId gets a reference to the given string and assigns it to the TimeZoneId field.
func (o *ScalingScheduleTimingRequest) SetTimeZoneId(v string) {
	o.TimeZoneId = &v
	o.NullFields = removeNullField(o.NullFields, "TimeZoneId")
}

// SetTimeZoneIdNil sets TimeZoneId to an explicit JSON null when marshaled.
func (o *ScalingScheduleTimingRequest) SetTimeZoneIdNil() {
	o.TimeZoneId = nil
	o.NullFields = addNullField(o.NullFields, "TimeZoneId")
}
