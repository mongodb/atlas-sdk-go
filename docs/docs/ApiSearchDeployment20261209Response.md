# ApiSearchDeployment20261209Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoScaling** | Pointer to [**ApiSearchAutoScaling**](ApiSearchAutoScaling.md) | Autoscaling settings configured for this Search deployment. | [optional] [readonly] 
**EffectiveSpecs** | Pointer to [**[]ApiSearchDeploymentEffectiveSpec**](ApiSearchDeploymentEffectiveSpec.md) | List of settings that configure the Search Nodes for your cluster. Each entry describes one region or, when &#x60;shardId&#x60; is present, one shard in one region. | [optional] [readonly] 
**EncryptionAtRestProvider** | Pointer to **string** | Cloud service provider that manages your customer keys to provide an additional layer of Encryption At Rest for the cluster. Possible values are &#x60;NONE&#x60;, &#x60;AWS&#x60;, &#x60;AZURE&#x60;, and &#x60;GCP&#x60;. | [optional] [readonly] 
**GroupId** | Pointer to **string** | Unique 24-hexadecimal character string that identifies the project. | [optional] [readonly] 
**Id** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the search deployment. | [optional] [readonly] 
**Specs** | Pointer to [**[]ApiSearchDeploymentSpec**](ApiSearchDeploymentSpec.md) | Resolved baseline settings for the Search Nodes in each cluster region. Autoscaling changes are reflected in &#x60;effectiveSpecs&#x60;. | [optional] [readonly] 
**StateName** | Pointer to **string** | Human-readable label that indicates the current operating condition of this search deployment. Possible values are &#x60;IDLE&#x60;, &#x60;PAUSED&#x60;, and &#x60;UPDATING&#x60;. | [optional] [readonly] 

## Methods

### NewApiSearchDeployment20261209Response

`func NewApiSearchDeployment20261209Response() *ApiSearchDeployment20261209Response`

NewApiSearchDeployment20261209Response instantiates a new ApiSearchDeployment20261209Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiSearchDeployment20261209ResponseWithDefaults

`func NewApiSearchDeployment20261209ResponseWithDefaults() *ApiSearchDeployment20261209Response`

NewApiSearchDeployment20261209ResponseWithDefaults instantiates a new ApiSearchDeployment20261209Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoScaling

`func (o *ApiSearchDeployment20261209Response) GetAutoScaling() ApiSearchAutoScaling`

GetAutoScaling returns the AutoScaling field if non-nil, zero value otherwise.

### GetAutoScalingOk

`func (o *ApiSearchDeployment20261209Response) GetAutoScalingOk() (*ApiSearchAutoScaling, bool)`

GetAutoScalingOk returns a tuple with the AutoScaling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoScaling

`func (o *ApiSearchDeployment20261209Response) SetAutoScaling(v ApiSearchAutoScaling)`

SetAutoScaling sets AutoScaling field to given value.

### HasAutoScaling

`func (o *ApiSearchDeployment20261209Response) HasAutoScaling() bool`

HasAutoScaling returns a boolean if a field has been set.

### SetAutoScalingNil

`func (o *ApiSearchDeployment20261209Response) SetAutoScalingNil()`

SetAutoScalingNil sets AutoScaling to an explicit JSON null when marshaled, overriding any value previously set with SetAutoScaling. Calling SetAutoScaling again clears the null override.

### GetEffectiveSpecs

`func (o *ApiSearchDeployment20261209Response) GetEffectiveSpecs() []ApiSearchDeploymentEffectiveSpec`

GetEffectiveSpecs returns the EffectiveSpecs field if non-nil, zero value otherwise.

### GetEffectiveSpecsOk

`func (o *ApiSearchDeployment20261209Response) GetEffectiveSpecsOk() (*[]ApiSearchDeploymentEffectiveSpec, bool)`

GetEffectiveSpecsOk returns a tuple with the EffectiveSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveSpecs

`func (o *ApiSearchDeployment20261209Response) SetEffectiveSpecs(v []ApiSearchDeploymentEffectiveSpec)`

SetEffectiveSpecs sets EffectiveSpecs field to given value.

### HasEffectiveSpecs

`func (o *ApiSearchDeployment20261209Response) HasEffectiveSpecs() bool`

HasEffectiveSpecs returns a boolean if a field has been set.

### SetEffectiveSpecsNil

`func (o *ApiSearchDeployment20261209Response) SetEffectiveSpecsNil()`

SetEffectiveSpecsNil sets EffectiveSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveSpecs. Calling SetEffectiveSpecs again clears the null override.

### GetEncryptionAtRestProvider

`func (o *ApiSearchDeployment20261209Response) GetEncryptionAtRestProvider() string`

GetEncryptionAtRestProvider returns the EncryptionAtRestProvider field if non-nil, zero value otherwise.

### GetEncryptionAtRestProviderOk

`func (o *ApiSearchDeployment20261209Response) GetEncryptionAtRestProviderOk() (*string, bool)`

GetEncryptionAtRestProviderOk returns a tuple with the EncryptionAtRestProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptionAtRestProvider

`func (o *ApiSearchDeployment20261209Response) SetEncryptionAtRestProvider(v string)`

SetEncryptionAtRestProvider sets EncryptionAtRestProvider field to given value.

### HasEncryptionAtRestProvider

`func (o *ApiSearchDeployment20261209Response) HasEncryptionAtRestProvider() bool`

HasEncryptionAtRestProvider returns a boolean if a field has been set.

### SetEncryptionAtRestProviderNil

`func (o *ApiSearchDeployment20261209Response) SetEncryptionAtRestProviderNil()`

SetEncryptionAtRestProviderNil sets EncryptionAtRestProvider to an explicit JSON null when marshaled, overriding any value previously set with SetEncryptionAtRestProvider. Calling SetEncryptionAtRestProvider again clears the null override.

### GetGroupId

`func (o *ApiSearchDeployment20261209Response) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *ApiSearchDeployment20261209Response) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *ApiSearchDeployment20261209Response) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *ApiSearchDeployment20261209Response) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### SetGroupIdNil

`func (o *ApiSearchDeployment20261209Response) SetGroupIdNil()`

SetGroupIdNil sets GroupId to an explicit JSON null when marshaled, overriding any value previously set with SetGroupId. Calling SetGroupId again clears the null override.

### GetId

`func (o *ApiSearchDeployment20261209Response) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiSearchDeployment20261209Response) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiSearchDeployment20261209Response) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiSearchDeployment20261209Response) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *ApiSearchDeployment20261209Response) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetSpecs

`func (o *ApiSearchDeployment20261209Response) GetSpecs() []ApiSearchDeploymentSpec`

GetSpecs returns the Specs field if non-nil, zero value otherwise.

### GetSpecsOk

`func (o *ApiSearchDeployment20261209Response) GetSpecsOk() (*[]ApiSearchDeploymentSpec, bool)`

GetSpecsOk returns a tuple with the Specs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpecs

`func (o *ApiSearchDeployment20261209Response) SetSpecs(v []ApiSearchDeploymentSpec)`

SetSpecs sets Specs field to given value.

### HasSpecs

`func (o *ApiSearchDeployment20261209Response) HasSpecs() bool`

HasSpecs returns a boolean if a field has been set.

### SetSpecsNil

`func (o *ApiSearchDeployment20261209Response) SetSpecsNil()`

SetSpecsNil sets Specs to an explicit JSON null when marshaled, overriding any value previously set with SetSpecs. Calling SetSpecs again clears the null override.

### GetStateName

`func (o *ApiSearchDeployment20261209Response) GetStateName() string`

GetStateName returns the StateName field if non-nil, zero value otherwise.

### GetStateNameOk

`func (o *ApiSearchDeployment20261209Response) GetStateNameOk() (*string, bool)`

GetStateNameOk returns a tuple with the StateName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateName

`func (o *ApiSearchDeployment20261209Response) SetStateName(v string)`

SetStateName sets StateName field to given value.

### HasStateName

`func (o *ApiSearchDeployment20261209Response) HasStateName() bool`

HasStateName returns a boolean if a field has been set.

### SetStateNameNil

`func (o *ApiSearchDeployment20261209Response) SetStateNameNil()`

SetStateNameNil sets StateName to an explicit JSON null when marshaled, overriding any value previously set with SetStateName. Calling SetStateName again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


