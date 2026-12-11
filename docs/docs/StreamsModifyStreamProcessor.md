# StreamsModifyStreamProcessor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FailoverEnabled** | Pointer to **bool** | Flag that enables or disables failover for the stream processor. | [optional] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**Name** | Pointer to **string** | New name for the stream processor. | [optional] 
**Options** | Pointer to [**StreamsModifyStreamProcessorOptions**](StreamsModifyStreamProcessorOptions.md) |  | [optional] 
**Pipeline** | Pointer to [**[]any**](any.md) | New pipeline for the stream processor. | [optional] 
**Tier** | Pointer to **string** | Baseline processing tier requested by the user. Possible values are &#x60;SP50&#x60;, &#x60;SP30&#x60;, &#x60;SP10&#x60;, &#x60;SP5&#x60;, and &#x60;SP2&#x60;. | [optional] 

## Methods

### NewStreamsModifyStreamProcessor

`func NewStreamsModifyStreamProcessor() *StreamsModifyStreamProcessor`

NewStreamsModifyStreamProcessor instantiates a new StreamsModifyStreamProcessor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamsModifyStreamProcessorWithDefaults

`func NewStreamsModifyStreamProcessorWithDefaults() *StreamsModifyStreamProcessor`

NewStreamsModifyStreamProcessorWithDefaults instantiates a new StreamsModifyStreamProcessor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFailoverEnabled

`func (o *StreamsModifyStreamProcessor) GetFailoverEnabled() bool`

GetFailoverEnabled returns the FailoverEnabled field if non-nil, zero value otherwise.

### GetFailoverEnabledOk

`func (o *StreamsModifyStreamProcessor) GetFailoverEnabledOk() (*bool, bool)`

GetFailoverEnabledOk returns a tuple with the FailoverEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailoverEnabled

`func (o *StreamsModifyStreamProcessor) SetFailoverEnabled(v bool)`

SetFailoverEnabled sets FailoverEnabled field to given value.

### HasFailoverEnabled

`func (o *StreamsModifyStreamProcessor) HasFailoverEnabled() bool`

HasFailoverEnabled returns a boolean if a field has been set.

### SetFailoverEnabledNil

`func (o *StreamsModifyStreamProcessor) SetFailoverEnabledNil()`

SetFailoverEnabledNil sets FailoverEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetFailoverEnabled. Calling SetFailoverEnabled again clears the null override.

### GetLinks

`func (o *StreamsModifyStreamProcessor) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *StreamsModifyStreamProcessor) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *StreamsModifyStreamProcessor) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *StreamsModifyStreamProcessor) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *StreamsModifyStreamProcessor) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetName

`func (o *StreamsModifyStreamProcessor) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *StreamsModifyStreamProcessor) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *StreamsModifyStreamProcessor) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *StreamsModifyStreamProcessor) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *StreamsModifyStreamProcessor) SetNameNil()`

SetNameNil sets Name to an explicit JSON null when marshaled, overriding any value previously set with SetName. Calling SetName again clears the null override.

### GetOptions

`func (o *StreamsModifyStreamProcessor) GetOptions() StreamsModifyStreamProcessorOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *StreamsModifyStreamProcessor) GetOptionsOk() (*StreamsModifyStreamProcessorOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *StreamsModifyStreamProcessor) SetOptions(v StreamsModifyStreamProcessorOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *StreamsModifyStreamProcessor) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### SetOptionsNil

`func (o *StreamsModifyStreamProcessor) SetOptionsNil()`

SetOptionsNil sets Options to an explicit JSON null when marshaled, overriding any value previously set with SetOptions. Calling SetOptions again clears the null override.

### GetPipeline

`func (o *StreamsModifyStreamProcessor) GetPipeline() []any`

GetPipeline returns the Pipeline field if non-nil, zero value otherwise.

### GetPipelineOk

`func (o *StreamsModifyStreamProcessor) GetPipelineOk() (*[]any, bool)`

GetPipelineOk returns a tuple with the Pipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipeline

`func (o *StreamsModifyStreamProcessor) SetPipeline(v []any)`

SetPipeline sets Pipeline field to given value.

### HasPipeline

`func (o *StreamsModifyStreamProcessor) HasPipeline() bool`

HasPipeline returns a boolean if a field has been set.

### SetPipelineNil

`func (o *StreamsModifyStreamProcessor) SetPipelineNil()`

SetPipelineNil sets Pipeline to an explicit JSON null when marshaled, overriding any value previously set with SetPipeline. Calling SetPipeline again clears the null override.

### GetTier

`func (o *StreamsModifyStreamProcessor) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *StreamsModifyStreamProcessor) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *StreamsModifyStreamProcessor) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *StreamsModifyStreamProcessor) HasTier() bool`

HasTier returns a boolean if a field has been set.

### SetTierNil

`func (o *StreamsModifyStreamProcessor) SetTierNil()`

SetTierNil sets Tier to an explicit JSON null when marshaled, overriding any value previously set with SetTier. Calling SetTier again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


