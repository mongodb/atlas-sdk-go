// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ApiSearchDeploymentRequestSpec struct for ApiSearchDeploymentRequestSpec
type ApiSearchDeploymentRequestSpec struct {
	// Cloud service provider that hosts the Search Nodes in this region. Required when a region is specified. Possible values are `AWS`, `AZURE`, and `GCP`.
	CloudProvider *string `json:"cloudProvider,omitempty"`
	// Hardware specification for the Search Node instance sizes. Possible values are `S10_HIGHCPU`, `S20_HIGHCPU_NVME`, `S30_HIGHCPU_NVME`, `S40_HIGHCPU_NVME`, `S50_HIGHCPU_NVME`, `S60_HIGHCPU_NVME`, `S70_HIGHCPU_NVME`, `S80_HIGHCPU_NVME`, `S30_LOWCPU_NVME`, `S40_LOWCPU_NVME`, `S50_LOWCPU_NVME`, `S60_LOWCPU_NVME`, `S70_LOWCPU_NVME`, `S80_LOWCPU_NVME`, `S90_LOWCPU_NVME`, `S100_LOWCPU_NVME`, `S110_LOWCPU_NVME`, `S120_LOWCPU_NVME`, `S130_LOWCPU_NVME`, `S135_LOWCPU_NVME`, `S140_LOWCPU_NVME`, `S40_STORAGE_NVME`, `S50_STORAGE_NVME`, `S60_STORAGE_NVME`, `S70_STORAGE_NVME`, `S80_STORAGE_NVME`, and `S90_STORAGE_NVME`.
	InstanceSize string `json:"instanceSize"`
	// Number of Search Nodes in this region. Optional; falls back to the request-level default when omitted.
	NodeCount *int `json:"nodeCount,omitempty"`
	// Cloud provider region where Search Nodes are provisioned. Required when the request configures more than one region; optional for single-region requests.
	RegionName *string `json:"regionName,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ApiSearchDeploymentRequestSpec) MarshalJSON() ([]byte, error) {
	type noMethod ApiSearchDeploymentRequestSpec
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewApiSearchDeploymentRequestSpec instantiates a new ApiSearchDeploymentRequestSpec object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiSearchDeploymentRequestSpec(instanceSize string) *ApiSearchDeploymentRequestSpec {
	this := ApiSearchDeploymentRequestSpec{}
	this.InstanceSize = instanceSize
	return &this
}

// NewApiSearchDeploymentRequestSpecWithDefaults instantiates a new ApiSearchDeploymentRequestSpec object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiSearchDeploymentRequestSpecWithDefaults() *ApiSearchDeploymentRequestSpec {
	this := ApiSearchDeploymentRequestSpec{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value if set, zero value otherwise
func (o *ApiSearchDeploymentRequestSpec) GetCloudProvider() string {
	if o == nil || IsNil(o.CloudProvider) {
		var ret string
		return ret
	}
	return *o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiSearchDeploymentRequestSpec) GetCloudProviderOk() (*string, bool) {
	if o == nil || IsNil(o.CloudProvider) {
		return nil, false
	}

	return o.CloudProvider, true
}

// HasCloudProvider returns a boolean if a field has been set.
func (o *ApiSearchDeploymentRequestSpec) HasCloudProvider() bool {
	if o != nil && !IsNil(o.CloudProvider) {
		return true
	}

	return false
}

// SetCloudProvider gets a reference to the given string and assigns it to the CloudProvider field.
func (o *ApiSearchDeploymentRequestSpec) SetCloudProvider(v string) {
	o.CloudProvider = &v
	o.NullFields = removeNullField(o.NullFields, "CloudProvider")
}

// SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled.
func (o *ApiSearchDeploymentRequestSpec) SetCloudProviderNil() {
	o.CloudProvider = nil
	o.NullFields = addNullField(o.NullFields, "CloudProvider")
}

// GetInstanceSize returns the InstanceSize field value
func (o *ApiSearchDeploymentRequestSpec) GetInstanceSize() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.InstanceSize
}

// GetInstanceSizeOk returns a tuple with the InstanceSize field value
// and a boolean to check if the value has been set.
func (o *ApiSearchDeploymentRequestSpec) GetInstanceSizeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceSize, true
}

// SetInstanceSize sets field value
func (o *ApiSearchDeploymentRequestSpec) SetInstanceSize(v string) {
	o.InstanceSize = v
}

// GetNodeCount returns the NodeCount field value if set, zero value otherwise
func (o *ApiSearchDeploymentRequestSpec) GetNodeCount() int {
	if o == nil || IsNil(o.NodeCount) {
		var ret int
		return ret
	}
	return *o.NodeCount
}

// GetNodeCountOk returns a tuple with the NodeCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiSearchDeploymentRequestSpec) GetNodeCountOk() (*int, bool) {
	if o == nil || IsNil(o.NodeCount) {
		return nil, false
	}

	return o.NodeCount, true
}

// HasNodeCount returns a boolean if a field has been set.
func (o *ApiSearchDeploymentRequestSpec) HasNodeCount() bool {
	if o != nil && !IsNil(o.NodeCount) {
		return true
	}

	return false
}

// SetNodeCount gets a reference to the given int and assigns it to the NodeCount field.
func (o *ApiSearchDeploymentRequestSpec) SetNodeCount(v int) {
	o.NodeCount = &v
	o.NullFields = removeNullField(o.NullFields, "NodeCount")
}

// SetNodeCountNil sets NodeCount to an explicit JSON null when marshaled.
func (o *ApiSearchDeploymentRequestSpec) SetNodeCountNil() {
	o.NodeCount = nil
	o.NullFields = addNullField(o.NullFields, "NodeCount")
}

// GetRegionName returns the RegionName field value if set, zero value otherwise
func (o *ApiSearchDeploymentRequestSpec) GetRegionName() string {
	if o == nil || IsNil(o.RegionName) {
		var ret string
		return ret
	}
	return *o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApiSearchDeploymentRequestSpec) GetRegionNameOk() (*string, bool) {
	if o == nil || IsNil(o.RegionName) {
		return nil, false
	}

	return o.RegionName, true
}

// HasRegionName returns a boolean if a field has been set.
func (o *ApiSearchDeploymentRequestSpec) HasRegionName() bool {
	if o != nil && !IsNil(o.RegionName) {
		return true
	}

	return false
}

// SetRegionName gets a reference to the given string and assigns it to the RegionName field.
func (o *ApiSearchDeploymentRequestSpec) SetRegionName(v string) {
	o.RegionName = &v
	o.NullFields = removeNullField(o.NullFields, "RegionName")
}

// SetRegionNameNil sets RegionName to an explicit JSON null when marshaled.
func (o *ApiSearchDeploymentRequestSpec) SetRegionNameNil() {
	o.RegionName = nil
	o.NullFields = addNullField(o.NullFields, "RegionName")
}
