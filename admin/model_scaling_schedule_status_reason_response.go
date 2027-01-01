// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ScalingScheduleStatusReasonResponse Reason that a scaling schedule is invalid.
type ScalingScheduleStatusReasonResponse struct {
	// Human-readable explanation of the error code.
	// Read only field.
	Detail string `json:"detail"`
	// Validation error code that explains why the scaling schedule is invalid.
	// Read only field.
	ErrorCode string `json:"errorCode"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ScalingScheduleStatusReasonResponse) MarshalJSON() ([]byte, error) {
	type noMethod ScalingScheduleStatusReasonResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewScalingScheduleStatusReasonResponse instantiates a new ScalingScheduleStatusReasonResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewScalingScheduleStatusReasonResponse(detail string, errorCode string) *ScalingScheduleStatusReasonResponse {
	this := ScalingScheduleStatusReasonResponse{}
	this.Detail = detail
	this.ErrorCode = errorCode
	return &this
}

// NewScalingScheduleStatusReasonResponseWithDefaults instantiates a new ScalingScheduleStatusReasonResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewScalingScheduleStatusReasonResponseWithDefaults() *ScalingScheduleStatusReasonResponse {
	this := ScalingScheduleStatusReasonResponse{}
	return &this
}

// GetDetail returns the Detail field value
func (o *ScalingScheduleStatusReasonResponse) GetDetail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Detail
}

// GetDetailOk returns a tuple with the Detail field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleStatusReasonResponse) GetDetailOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Detail, true
}

// SetDetail sets field value
func (o *ScalingScheduleStatusReasonResponse) SetDetail(v string) {
	o.Detail = v
}

// GetErrorCode returns the ErrorCode field value
func (o *ScalingScheduleStatusReasonResponse) GetErrorCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ErrorCode
}

// GetErrorCodeOk returns a tuple with the ErrorCode field value
// and a boolean to check if the value has been set.
func (o *ScalingScheduleStatusReasonResponse) GetErrorCodeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ErrorCode, true
}

// SetErrorCode sets field value
func (o *ScalingScheduleStatusReasonResponse) SetErrorCode(v string) {
	o.ErrorCode = v
}
