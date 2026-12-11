// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// ApiMeasurementsGeneralViewAtlas struct for ApiMeasurementsGeneralViewAtlas
type ApiMeasurementsGeneralViewAtlas struct {
	// Human-readable label that identifies the database that the specified MongoDB process serves.
	// Read only field.
	DatabaseName *string `json:"databaseName,omitempty"`
	// Date and time that specifies when to stop retrieving measurements. If you set **end**, you must set **start**. You can't set this parameter and **period** in the same request. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	End *time.Time `json:"end,omitempty"`
	// Duration that specifies the interval between measurement data points. The parameter expresses its value in ISO 8601 timestamp format in UTC. If you set this parameter, you must set either **period** or **start** and **end**. Possible values are `PT1M`, `PT5M`, `PT1H`, and `P1D`.
	// Read only field.
	Granularity *string `json:"granularity,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the project. The project contains MongoDB processes that you want to return. The MongoDB process can be either the `mongod` or `mongos`.
	// Read only field.
	GroupId *string `json:"groupId,omitempty"`
	// Combination of hostname and Internet Assigned Numbers Authority (IANA) port that serves the MongoDB process. The host must be the hostname, fully qualified domain name (FQDN), or Internet Protocol address (IPv4 or IPv6) of the host that runs the MongoDB process (`mongod` or `mongos`). The port must be the IANA port on which the MongoDB process listens for requests.
	// Read only field.
	HostId *string `json:"hostId,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]LinkAtlas `json:"links,omitempty"`
	// List that contains measurements and their data points.
	// Read only field.
	Measurements *[]MetricsMeasurementAtlas `json:"measurements,omitempty"`
	// Explanation of measurement availability limitations on the current tier.
	// Read only field.
	Message *string `json:"message,omitempty"`
	// Human-readable label of the disk or partition to which the measurements apply.
	// Read only field.
	PartitionName *string `json:"partitionName,omitempty"`
	// Combination of hostname and Internet Assigned Numbers Authority (IANA) port that serves the MongoDB process. The host must be the hostname, fully qualified domain name (FQDN), or Internet Protocol address (IPv4 or IPv6) of the host that runs the MongoDB process (`mongod` or `mongos`). The port must be the IANA port on which the MongoDB process listens for requests.
	// Read only field.
	ProcessId *string                   `json:"processId,omitempty"`
	Scale     *ApiClusterScaleViewAtlas `json:"scale,omitempty"`
	// Date and time that specifies when to start retrieving measurements. If you set **start**, you must set **end**. You can't set this parameter and **period** in the same request. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	Start *time.Time `json:"start,omitempty"`
	// Explanation of why the response contains no measurement data points, when applicable.
	// Read only field.
	WarningMessage *string `json:"warningMessage,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ApiMeasurementsGeneralViewAtlas) MarshalJSON() ([]byte, error) {
	type noMethod ApiMeasurementsGeneralViewAtlas
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewApiMeasurementsGeneralViewAtlas instantiates a new ApiMeasurementsGeneralViewAtlas object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiMeasurementsGeneralViewAtlas() *ApiMeasurementsGeneralViewAtlas {
	this := ApiMeasurementsGeneralViewAtlas{}
	return &this
}

// NewApiMeasurementsGeneralViewAtlasWithDefaults instantiates a new ApiMeasurementsGeneralViewAtlas object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiMeasurementsGeneralViewAtlasWithDefaults() *ApiMeasurementsGeneralViewAtlas {
	this := ApiMeasurementsGeneralViewAtlas{}
	return &this
}

// GetDatabaseName returns the DatabaseName field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetDatabaseName() string {
	if o == nil || IsNil(o.DatabaseName) {
		var ret string
		return ret
	}
	return *o.DatabaseName
}

// GetDatabaseNameOk returns a tuple with the DatabaseName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetDatabaseNameOk() (*string, bool) {
	if o == nil || IsNil(o.DatabaseName) {
		return nil, false
	}

	return o.DatabaseName, true
}

// HasDatabaseName returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasDatabaseName() bool {
	if o != nil && !IsNil(o.DatabaseName) {
		return true
	}

	return false
}

// SetDatabaseName gets a reference to the given string and assigns it to the DatabaseName field.
func (o *ApiMeasurementsGeneralViewAtlas) SetDatabaseName(v string) {
	o.DatabaseName = &v
	o.NullFields = removeNullField(o.NullFields, "DatabaseName")
}

// SetDatabaseNameNil sets DatabaseName to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetDatabaseNameNil() {
	o.DatabaseName = nil
	o.NullFields = addNullField(o.NullFields, "DatabaseName")
}

// GetEnd returns the End field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetEnd() time.Time {
	if o == nil || IsNil(o.End) {
		var ret time.Time
		return ret
	}
	return *o.End
}

// GetEndOk returns a tuple with the End field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetEndOk() (*time.Time, bool) {
	if o == nil || IsNil(o.End) {
		return nil, false
	}

	return o.End, true
}

// HasEnd returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasEnd() bool {
	if o != nil && !IsNil(o.End) {
		return true
	}

	return false
}

// SetEnd gets a reference to the given time.Time and assigns it to the End field.
func (o *ApiMeasurementsGeneralViewAtlas) SetEnd(v time.Time) {
	o.End = &v
	o.NullFields = removeNullField(o.NullFields, "End")
}

// SetEndNil sets End to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetEndNil() {
	o.End = nil
	o.NullFields = addNullField(o.NullFields, "End")
}

// GetGranularity returns the Granularity field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetGranularity() string {
	if o == nil || IsNil(o.Granularity) {
		var ret string
		return ret
	}
	return *o.Granularity
}

// GetGranularityOk returns a tuple with the Granularity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetGranularityOk() (*string, bool) {
	if o == nil || IsNil(o.Granularity) {
		return nil, false
	}

	return o.Granularity, true
}

// HasGranularity returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasGranularity() bool {
	if o != nil && !IsNil(o.Granularity) {
		return true
	}

	return false
}

// SetGranularity gets a reference to the given string and assigns it to the Granularity field.
func (o *ApiMeasurementsGeneralViewAtlas) SetGranularity(v string) {
	o.Granularity = &v
	o.NullFields = removeNullField(o.NullFields, "Granularity")
}

// SetGranularityNil sets Granularity to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetGranularityNil() {
	o.Granularity = nil
	o.NullFields = addNullField(o.NullFields, "Granularity")
}

// GetGroupId returns the GroupId field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetGroupId() string {
	if o == nil || IsNil(o.GroupId) {
		var ret string
		return ret
	}
	return *o.GroupId
}

// GetGroupIdOk returns a tuple with the GroupId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetGroupIdOk() (*string, bool) {
	if o == nil || IsNil(o.GroupId) {
		return nil, false
	}

	return o.GroupId, true
}

// HasGroupId returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasGroupId() bool {
	if o != nil && !IsNil(o.GroupId) {
		return true
	}

	return false
}

// SetGroupId gets a reference to the given string and assigns it to the GroupId field.
func (o *ApiMeasurementsGeneralViewAtlas) SetGroupId(v string) {
	o.GroupId = &v
	o.NullFields = removeNullField(o.NullFields, "GroupId")
}

// SetGroupIdNil sets GroupId to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetGroupIdNil() {
	o.GroupId = nil
	o.NullFields = addNullField(o.NullFields, "GroupId")
}

// GetHostId returns the HostId field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetHostId() string {
	if o == nil || IsNil(o.HostId) {
		var ret string
		return ret
	}
	return *o.HostId
}

// GetHostIdOk returns a tuple with the HostId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetHostIdOk() (*string, bool) {
	if o == nil || IsNil(o.HostId) {
		return nil, false
	}

	return o.HostId, true
}

// HasHostId returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasHostId() bool {
	if o != nil && !IsNil(o.HostId) {
		return true
	}

	return false
}

// SetHostId gets a reference to the given string and assigns it to the HostId field.
func (o *ApiMeasurementsGeneralViewAtlas) SetHostId(v string) {
	o.HostId = &v
	o.NullFields = removeNullField(o.NullFields, "HostId")
}

// SetHostIdNil sets HostId to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetHostIdNil() {
	o.HostId = nil
	o.NullFields = addNullField(o.NullFields, "HostId")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetLinks() []LinkAtlas {
	if o == nil || IsNil(o.Links) {
		var ret []LinkAtlas
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetLinksOk() (*[]LinkAtlas, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []LinkAtlas and assigns it to the Links field.
func (o *ApiMeasurementsGeneralViewAtlas) SetLinks(v []LinkAtlas) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetMeasurements returns the Measurements field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetMeasurements() []MetricsMeasurementAtlas {
	if o == nil || IsNil(o.Measurements) {
		var ret []MetricsMeasurementAtlas
		return ret
	}
	return *o.Measurements
}

// GetMeasurementsOk returns a tuple with the Measurements field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetMeasurementsOk() (*[]MetricsMeasurementAtlas, bool) {
	if o == nil || IsNil(o.Measurements) {
		return nil, false
	}

	return o.Measurements, true
}

// HasMeasurements returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasMeasurements() bool {
	if o != nil && !IsNil(o.Measurements) {
		return true
	}

	return false
}

// SetMeasurements gets a reference to the given []MetricsMeasurementAtlas and assigns it to the Measurements field.
func (o *ApiMeasurementsGeneralViewAtlas) SetMeasurements(v []MetricsMeasurementAtlas) {
	o.Measurements = &v
	o.NullFields = removeNullField(o.NullFields, "Measurements")
}

// SetMeasurementsNil sets Measurements to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetMeasurementsNil() {
	o.Measurements = nil
	o.NullFields = addNullField(o.NullFields, "Measurements")
}

// GetMessage returns the Message field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetMessage() string {
	if o == nil || IsNil(o.Message) {
		var ret string
		return ret
	}
	return *o.Message
}

// GetMessageOk returns a tuple with the Message field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetMessageOk() (*string, bool) {
	if o == nil || IsNil(o.Message) {
		return nil, false
	}

	return o.Message, true
}

// HasMessage returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasMessage() bool {
	if o != nil && !IsNil(o.Message) {
		return true
	}

	return false
}

// SetMessage gets a reference to the given string and assigns it to the Message field.
func (o *ApiMeasurementsGeneralViewAtlas) SetMessage(v string) {
	o.Message = &v
	o.NullFields = removeNullField(o.NullFields, "Message")
}

// SetMessageNil sets Message to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetMessageNil() {
	o.Message = nil
	o.NullFields = addNullField(o.NullFields, "Message")
}

// GetPartitionName returns the PartitionName field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetPartitionName() string {
	if o == nil || IsNil(o.PartitionName) {
		var ret string
		return ret
	}
	return *o.PartitionName
}

// GetPartitionNameOk returns a tuple with the PartitionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetPartitionNameOk() (*string, bool) {
	if o == nil || IsNil(o.PartitionName) {
		return nil, false
	}

	return o.PartitionName, true
}

// HasPartitionName returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasPartitionName() bool {
	if o != nil && !IsNil(o.PartitionName) {
		return true
	}

	return false
}

// SetPartitionName gets a reference to the given string and assigns it to the PartitionName field.
func (o *ApiMeasurementsGeneralViewAtlas) SetPartitionName(v string) {
	o.PartitionName = &v
	o.NullFields = removeNullField(o.NullFields, "PartitionName")
}

// SetPartitionNameNil sets PartitionName to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetPartitionNameNil() {
	o.PartitionName = nil
	o.NullFields = addNullField(o.NullFields, "PartitionName")
}

// GetProcessId returns the ProcessId field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetProcessId() string {
	if o == nil || IsNil(o.ProcessId) {
		var ret string
		return ret
	}
	return *o.ProcessId
}

// GetProcessIdOk returns a tuple with the ProcessId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetProcessIdOk() (*string, bool) {
	if o == nil || IsNil(o.ProcessId) {
		return nil, false
	}

	return o.ProcessId, true
}

// HasProcessId returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasProcessId() bool {
	if o != nil && !IsNil(o.ProcessId) {
		return true
	}

	return false
}

// SetProcessId gets a reference to the given string and assigns it to the ProcessId field.
func (o *ApiMeasurementsGeneralViewAtlas) SetProcessId(v string) {
	o.ProcessId = &v
	o.NullFields = removeNullField(o.NullFields, "ProcessId")
}

// SetProcessIdNil sets ProcessId to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetProcessIdNil() {
	o.ProcessId = nil
	o.NullFields = addNullField(o.NullFields, "ProcessId")
}

// GetScale returns the Scale field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetScale() ApiClusterScaleViewAtlas {
	if o == nil || IsNil(o.Scale) {
		var ret ApiClusterScaleViewAtlas
		return ret
	}
	return *o.Scale
}

// GetScaleOk returns a tuple with the Scale field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetScaleOk() (*ApiClusterScaleViewAtlas, bool) {
	if o == nil || IsNil(o.Scale) {
		return nil, false
	}

	return o.Scale, true
}

// HasScale returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasScale() bool {
	if o != nil && !IsNil(o.Scale) {
		return true
	}

	return false
}

// SetScale gets a reference to the given ApiClusterScaleViewAtlas and assigns it to the Scale field.
func (o *ApiMeasurementsGeneralViewAtlas) SetScale(v ApiClusterScaleViewAtlas) {
	o.Scale = &v
	o.NullFields = removeNullField(o.NullFields, "Scale")
}

// SetScaleNil sets Scale to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetScaleNil() {
	o.Scale = nil
	o.NullFields = addNullField(o.NullFields, "Scale")
}

// GetStart returns the Start field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetStart() time.Time {
	if o == nil || IsNil(o.Start) {
		var ret time.Time
		return ret
	}
	return *o.Start
}

// GetStartOk returns a tuple with the Start field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetStartOk() (*time.Time, bool) {
	if o == nil || IsNil(o.Start) {
		return nil, false
	}

	return o.Start, true
}

// HasStart returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasStart() bool {
	if o != nil && !IsNil(o.Start) {
		return true
	}

	return false
}

// SetStart gets a reference to the given time.Time and assigns it to the Start field.
func (o *ApiMeasurementsGeneralViewAtlas) SetStart(v time.Time) {
	o.Start = &v
	o.NullFields = removeNullField(o.NullFields, "Start")
}

// SetStartNil sets Start to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetStartNil() {
	o.Start = nil
	o.NullFields = addNullField(o.NullFields, "Start")
}

// GetWarningMessage returns the WarningMessage field value if set, zero value otherwise
func (o *ApiMeasurementsGeneralViewAtlas) GetWarningMessage() string {
	if o == nil || IsNil(o.WarningMessage) {
		var ret string
		return ret
	}
	return *o.WarningMessage
}

// GetWarningMessageOk returns a tuple with the WarningMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiMeasurementsGeneralViewAtlas) GetWarningMessageOk() (*string, bool) {
	if o == nil || IsNil(o.WarningMessage) {
		return nil, false
	}

	return o.WarningMessage, true
}

// HasWarningMessage returns a boolean if a field has been set.
func (o *ApiMeasurementsGeneralViewAtlas) HasWarningMessage() bool {
	if o != nil && !IsNil(o.WarningMessage) {
		return true
	}

	return false
}

// SetWarningMessage gets a reference to the given string and assigns it to the WarningMessage field.
func (o *ApiMeasurementsGeneralViewAtlas) SetWarningMessage(v string) {
	o.WarningMessage = &v
	o.NullFields = removeNullField(o.NullFields, "WarningMessage")
}

// SetWarningMessageNil sets WarningMessage to an explicit JSON null when marshaled.
func (o *ApiMeasurementsGeneralViewAtlas) SetWarningMessageNil() {
	o.WarningMessage = nil
	o.NullFields = addNullField(o.NullFields, "WarningMessage")
}
