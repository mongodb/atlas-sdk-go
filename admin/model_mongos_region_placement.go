// Code based on the AtlasAPI V2 OpenAPI file

package admin

// MongosRegionPlacement Dedicated mongos placement in one region.
type MongosRegionPlacement struct {
	HorizontalScalingPolicy *MongosHorizontalScalingPolicy `json:"horizontalScalingPolicy,omitempty"`
	// Number of dedicated mongos to run in this region.
	NodeCount *int `json:"nodeCount,omitempty"`
	// Cloud provider on which the dedicated mongos run. Possible values are `AWS`.
	ProviderName *string `json:"providerName,omitempty"`
	// Region in which the dedicated mongos run.
	RegionName *string `json:"regionName,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o MongosRegionPlacement) MarshalJSON() ([]byte, error) {
	type noMethod MongosRegionPlacement
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewMongosRegionPlacement instantiates a new MongosRegionPlacement object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewMongosRegionPlacement() *MongosRegionPlacement {
	this := MongosRegionPlacement{}
	return &this
}

// NewMongosRegionPlacementWithDefaults instantiates a new MongosRegionPlacement object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewMongosRegionPlacementWithDefaults() *MongosRegionPlacement {
	this := MongosRegionPlacement{}
	return &this
}

// GetHorizontalScalingPolicy returns the HorizontalScalingPolicy field value if set, zero value otherwise
func (o *MongosRegionPlacement) GetHorizontalScalingPolicy() MongosHorizontalScalingPolicy {
	if o == nil || IsNil(o.HorizontalScalingPolicy) {
		var ret MongosHorizontalScalingPolicy
		return ret
	}
	return *o.HorizontalScalingPolicy
}

// GetHorizontalScalingPolicyOk returns a tuple with the HorizontalScalingPolicy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosRegionPlacement) GetHorizontalScalingPolicyOk() (*MongosHorizontalScalingPolicy, bool) {
	if o == nil || IsNil(o.HorizontalScalingPolicy) {
		return nil, false
	}

	return o.HorizontalScalingPolicy, true
}

// HasHorizontalScalingPolicy returns a boolean if a field has been set.
func (o *MongosRegionPlacement) HasHorizontalScalingPolicy() bool {
	if o != nil && !IsNil(o.HorizontalScalingPolicy) {
		return true
	}

	return false
}

// SetHorizontalScalingPolicy gets a reference to the given MongosHorizontalScalingPolicy and assigns it to the HorizontalScalingPolicy field.
func (o *MongosRegionPlacement) SetHorizontalScalingPolicy(v MongosHorizontalScalingPolicy) {
	o.HorizontalScalingPolicy = &v
	o.NullFields = removeNullField(o.NullFields, "HorizontalScalingPolicy")
}

// SetHorizontalScalingPolicyNil sets HorizontalScalingPolicy to an explicit JSON null when marshaled.
func (o *MongosRegionPlacement) SetHorizontalScalingPolicyNil() {
	o.HorizontalScalingPolicy = nil
	o.NullFields = addNullField(o.NullFields, "HorizontalScalingPolicy")
}

// GetNodeCount returns the NodeCount field value if set, zero value otherwise
func (o *MongosRegionPlacement) GetNodeCount() int {
	if o == nil || IsNil(o.NodeCount) {
		var ret int
		return ret
	}
	return *o.NodeCount
}

// GetNodeCountOk returns a tuple with the NodeCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosRegionPlacement) GetNodeCountOk() (*int, bool) {
	if o == nil || IsNil(o.NodeCount) {
		return nil, false
	}

	return o.NodeCount, true
}

// HasNodeCount returns a boolean if a field has been set.
func (o *MongosRegionPlacement) HasNodeCount() bool {
	if o != nil && !IsNil(o.NodeCount) {
		return true
	}

	return false
}

// SetNodeCount gets a reference to the given int and assigns it to the NodeCount field.
func (o *MongosRegionPlacement) SetNodeCount(v int) {
	o.NodeCount = &v
	o.NullFields = removeNullField(o.NullFields, "NodeCount")
}

// SetNodeCountNil sets NodeCount to an explicit JSON null when marshaled.
func (o *MongosRegionPlacement) SetNodeCountNil() {
	o.NodeCount = nil
	o.NullFields = addNullField(o.NullFields, "NodeCount")
}

// GetProviderName returns the ProviderName field value if set, zero value otherwise
func (o *MongosRegionPlacement) GetProviderName() string {
	if o == nil || IsNil(o.ProviderName) {
		var ret string
		return ret
	}
	return *o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosRegionPlacement) GetProviderNameOk() (*string, bool) {
	if o == nil || IsNil(o.ProviderName) {
		return nil, false
	}

	return o.ProviderName, true
}

// HasProviderName returns a boolean if a field has been set.
func (o *MongosRegionPlacement) HasProviderName() bool {
	if o != nil && !IsNil(o.ProviderName) {
		return true
	}

	return false
}

// SetProviderName gets a reference to the given string and assigns it to the ProviderName field.
func (o *MongosRegionPlacement) SetProviderName(v string) {
	o.ProviderName = &v
	o.NullFields = removeNullField(o.NullFields, "ProviderName")
}

// SetProviderNameNil sets ProviderName to an explicit JSON null when marshaled.
func (o *MongosRegionPlacement) SetProviderNameNil() {
	o.ProviderName = nil
	o.NullFields = addNullField(o.NullFields, "ProviderName")
}

// GetRegionName returns the RegionName field value if set, zero value otherwise
func (o *MongosRegionPlacement) GetRegionName() string {
	if o == nil || IsNil(o.RegionName) {
		var ret string
		return ret
	}
	return *o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MongosRegionPlacement) GetRegionNameOk() (*string, bool) {
	if o == nil || IsNil(o.RegionName) {
		return nil, false
	}

	return o.RegionName, true
}

// HasRegionName returns a boolean if a field has been set.
func (o *MongosRegionPlacement) HasRegionName() bool {
	if o != nil && !IsNil(o.RegionName) {
		return true
	}

	return false
}

// SetRegionName gets a reference to the given string and assigns it to the RegionName field.
func (o *MongosRegionPlacement) SetRegionName(v string) {
	o.RegionName = &v
	o.NullFields = removeNullField(o.NullFields, "RegionName")
}

// SetRegionNameNil sets RegionName to an explicit JSON null when marshaled.
func (o *MongosRegionPlacement) SetRegionNameNil() {
	o.RegionName = nil
	o.NullFields = addNullField(o.NullFields, "RegionName")
}
