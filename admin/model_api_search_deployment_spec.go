// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ApiSearchDeploymentSpec Hardware specification for the Search Nodes that back a search deployment.
type ApiSearchDeploymentSpec struct {
	// Hardware specification for the Search Node instance sizes. Possible values are `S10_HIGHCPU`, `S20_HIGHCPU_NVME`, `S30_HIGHCPU_NVME`, `S40_HIGHCPU_NVME`, `S50_HIGHCPU_NVME`, `S60_HIGHCPU_NVME`, `S70_HIGHCPU_NVME`, `S80_HIGHCPU_NVME`, `S30_LOWCPU_NVME`, `S40_LOWCPU_NVME`, `S50_LOWCPU_NVME`, `S60_LOWCPU_NVME`, `S70_LOWCPU_NVME`, `S80_LOWCPU_NVME`, `S90_LOWCPU_NVME`, `S100_LOWCPU_NVME`, `S110_LOWCPU_NVME`, `S120_LOWCPU_NVME`, `S130_LOWCPU_NVME`, `S135_LOWCPU_NVME`, `S140_LOWCPU_NVME`, `S40_STORAGE_NVME`, `S50_STORAGE_NVME`, `S60_STORAGE_NVME`, `S70_STORAGE_NVME`, `S80_STORAGE_NVME`, and `S90_STORAGE_NVME`.
	InstanceSize string `json:"instanceSize"`
	// Number of Search Nodes in the cluster.
	NodeCount int `json:"nodeCount"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ApiSearchDeploymentSpec) MarshalJSON() ([]byte, error) {
	type noMethod ApiSearchDeploymentSpec
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewApiSearchDeploymentSpec instantiates a new ApiSearchDeploymentSpec object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApiSearchDeploymentSpec(instanceSize string, nodeCount int) *ApiSearchDeploymentSpec {
	this := ApiSearchDeploymentSpec{}
	this.InstanceSize = instanceSize
	this.NodeCount = nodeCount
	return &this
}

// NewApiSearchDeploymentSpecWithDefaults instantiates a new ApiSearchDeploymentSpec object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApiSearchDeploymentSpecWithDefaults() *ApiSearchDeploymentSpec {
	this := ApiSearchDeploymentSpec{}
	return &this
}

// GetInstanceSize returns the InstanceSize field value
func (o *ApiSearchDeploymentSpec) GetInstanceSize() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.InstanceSize
}

// GetInstanceSizeOk returns a tuple with the InstanceSize field value
// and a boolean to check if the value has been set.
func (o *ApiSearchDeploymentSpec) GetInstanceSizeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InstanceSize, true
}

// SetInstanceSize sets field value
func (o *ApiSearchDeploymentSpec) SetInstanceSize(v string) {
	o.InstanceSize = v
}

// GetNodeCount returns the NodeCount field value
func (o *ApiSearchDeploymentSpec) GetNodeCount() int {
	if o == nil {
		var ret int
		return ret
	}

	return o.NodeCount
}

// GetNodeCountOk returns a tuple with the NodeCount field value
// and a boolean to check if the value has been set.
func (o *ApiSearchDeploymentSpec) GetNodeCountOk() (*int, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NodeCount, true
}

// SetNodeCount sets field value
func (o *ApiSearchDeploymentSpec) SetNodeCount(v int) {
	o.NodeCount = v
}
