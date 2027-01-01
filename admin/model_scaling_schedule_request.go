// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingScheduleRequest Scaling schedule to create for one cluster.
type ScalingScheduleRequest struct {
	Schedule ScalingScheduleTimingRequest `json:"schedule"`
	// List of configurations that the cluster scales to when the scaling schedule fires.
	Targets []ScalingTargetRequest `json:"targets"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingScheduleRequest) MarshalJSON() ([]byte, error) {
	type noMethod ScalingScheduleRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingScheduleRequest instantiates a new ScalingScheduleRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingScheduleRequest(schedule ScalingScheduleTimingRequest, targets []ScalingTargetRequest) *ScalingScheduleRequest {
	this := ScalingScheduleRequest{}
	this.Schedule = schedule
	this.Targets = targets
	return &this
}

// NewScalingScheduleRequestWithDefaults instantiates a new ScalingScheduleRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingScheduleRequestWithDefaults() *ScalingScheduleRequest {
	this := ScalingScheduleRequest{}
	return &this
}

// GetSchedule returns the Schedule field value
func (o *ScalingScheduleRequest) GetSchedule() ScalingScheduleTimingRequest {
	if o == nil {
		var ret ScalingScheduleTimingRequest
		return ret
	}

	return o.Schedule
}

// GetScheduleOk returns a tuple with the Schedule field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleRequest) GetScheduleOk() (*ScalingScheduleTimingRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Schedule, true
}

// SetSchedule sets field value
func (o *ScalingScheduleRequest) SetSchedule(v ScalingScheduleTimingRequest) {
	o.Schedule = v
}

// GetTargets returns the Targets field value
func (o *ScalingScheduleRequest) GetTargets() []ScalingTargetRequest {
	if o == nil {
		var ret []ScalingTargetRequest
		return ret
	}

	return o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleRequest) GetTargetsOk() (*[]ScalingTargetRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Targets, true
}

// SetTargets sets field value
func (o *ScalingScheduleRequest) SetTargets(v []ScalingTargetRequest) {
	o.Targets = v
}
