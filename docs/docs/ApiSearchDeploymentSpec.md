# ApiSearchDeploymentSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InstanceSize** | **string** | Hardware specification for the Search Node instance sizes. Possible values are &#x60;S10_HIGHCPU&#x60;, &#x60;S20_HIGHCPU_NVME&#x60;, &#x60;S30_HIGHCPU_NVME&#x60;, &#x60;S40_HIGHCPU_NVME&#x60;, &#x60;S50_HIGHCPU_NVME&#x60;, &#x60;S60_HIGHCPU_NVME&#x60;, &#x60;S70_HIGHCPU_NVME&#x60;, &#x60;S80_HIGHCPU_NVME&#x60;, &#x60;S30_LOWCPU_NVME&#x60;, &#x60;S40_LOWCPU_NVME&#x60;, &#x60;S50_LOWCPU_NVME&#x60;, &#x60;S60_LOWCPU_NVME&#x60;, &#x60;S70_LOWCPU_NVME&#x60;, &#x60;S80_LOWCPU_NVME&#x60;, &#x60;S90_LOWCPU_NVME&#x60;, &#x60;S100_LOWCPU_NVME&#x60;, &#x60;S110_LOWCPU_NVME&#x60;, &#x60;S120_LOWCPU_NVME&#x60;, &#x60;S130_LOWCPU_NVME&#x60;, &#x60;S135_LOWCPU_NVME&#x60;, &#x60;S140_LOWCPU_NVME&#x60;, &#x60;S40_STORAGE_NVME&#x60;, &#x60;S50_STORAGE_NVME&#x60;, &#x60;S60_STORAGE_NVME&#x60;, &#x60;S70_STORAGE_NVME&#x60;, &#x60;S80_STORAGE_NVME&#x60;, and &#x60;S90_STORAGE_NVME&#x60;. | 
**NodeCount** | **int** | Number of Search Nodes in the cluster. | 

## Methods

### NewApiSearchDeploymentSpec

`func NewApiSearchDeploymentSpec(instanceSize string, nodeCount int, ) *ApiSearchDeploymentSpec`

NewApiSearchDeploymentSpec instantiates a new ApiSearchDeploymentSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiSearchDeploymentSpecWithDefaults

`func NewApiSearchDeploymentSpecWithDefaults() *ApiSearchDeploymentSpec`

NewApiSearchDeploymentSpecWithDefaults instantiates a new ApiSearchDeploymentSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInstanceSize

`func (o *ApiSearchDeploymentSpec) GetInstanceSize() string`

GetInstanceSize returns the InstanceSize field if non-nil, zero value otherwise.

### GetInstanceSizeOk

`func (o *ApiSearchDeploymentSpec) GetInstanceSizeOk() (*string, bool)`

GetInstanceSizeOk returns a tuple with the InstanceSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceSize

`func (o *ApiSearchDeploymentSpec) SetInstanceSize(v string)`

SetInstanceSize sets InstanceSize field to given value.

### GetNodeCount

`func (o *ApiSearchDeploymentSpec) GetNodeCount() int`

GetNodeCount returns the NodeCount field if non-nil, zero value otherwise.

### GetNodeCountOk

`func (o *ApiSearchDeploymentSpec) GetNodeCountOk() (*int, bool)`

GetNodeCountOk returns a tuple with the NodeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNodeCount

`func (o *ApiSearchDeploymentSpec) SetNodeCount(v int)`

SetNodeCount sets NodeCount field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


