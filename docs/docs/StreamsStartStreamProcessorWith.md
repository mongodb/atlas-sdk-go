# StreamsStartStreamProcessorWith

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Autoscaling** | Pointer to [**StreamsAutoscaling**](StreamsAutoscaling.md) |  | [optional] 
**Failover** | Pointer to [**StreamsStartProcessorFailover**](StreamsStartProcessorFailover.md) |  | [optional] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**ResumeFromCheckpoint** | Pointer to **bool** | When true or not specified, the stream processor resumes from its last checkpoint. When false, the stream processor starts fresh. If &#x60;failover.clearCheckpoint&#x60; is also set, this field takes precedence; &#x60;true&#x60; together with &#x60;failover.clearCheckpoint: true&#x60; on a FORCED failover is rejected as a conflict. | [optional] 
**StartAtOperationTime** | Pointer to **time.Time** | The operation time after which the change stream source should begin reporting. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] 
**Tier** | Pointer to **string** | Baseline processing tier requested by the user. Possible values are &#x60;SP50&#x60;, &#x60;SP30&#x60;, &#x60;SP10&#x60;, &#x60;SP5&#x60;, and &#x60;SP2&#x60;. | [optional] 

## Methods

### NewStreamsStartStreamProcessorWith

`func NewStreamsStartStreamProcessorWith() *StreamsStartStreamProcessorWith`

NewStreamsStartStreamProcessorWith instantiates a new StreamsStartStreamProcessorWith object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamsStartStreamProcessorWithWithDefaults

`func NewStreamsStartStreamProcessorWithWithDefaults() *StreamsStartStreamProcessorWith`

NewStreamsStartStreamProcessorWithWithDefaults instantiates a new StreamsStartStreamProcessorWith object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoscaling

`func (o *StreamsStartStreamProcessorWith) GetAutoscaling() StreamsAutoscaling`

GetAutoscaling returns the Autoscaling field if non-nil, zero value otherwise.

### GetAutoscalingOk

`func (o *StreamsStartStreamProcessorWith) GetAutoscalingOk() (*StreamsAutoscaling, bool)`

GetAutoscalingOk returns a tuple with the Autoscaling field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoscaling

`func (o *StreamsStartStreamProcessorWith) SetAutoscaling(v StreamsAutoscaling)`

SetAutoscaling sets Autoscaling field to given value.

### HasAutoscaling

`func (o *StreamsStartStreamProcessorWith) HasAutoscaling() bool`

HasAutoscaling returns a boolean if a field has been set.

### SetAutoscalingNil

`func (o *StreamsStartStreamProcessorWith) SetAutoscalingNil()`

SetAutoscalingNil sets Autoscaling to an explicit JSON null when marshaled, overriding any value previously set with SetAutoscaling. Calling SetAutoscaling again clears the null override.

### GetFailover

`func (o *StreamsStartStreamProcessorWith) GetFailover() StreamsStartProcessorFailover`

GetFailover returns the Failover field if non-nil, zero value otherwise.

### GetFailoverOk

`func (o *StreamsStartStreamProcessorWith) GetFailoverOk() (*StreamsStartProcessorFailover, bool)`

GetFailoverOk returns a tuple with the Failover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailover

`func (o *StreamsStartStreamProcessorWith) SetFailover(v StreamsStartProcessorFailover)`

SetFailover sets Failover field to given value.

### HasFailover

`func (o *StreamsStartStreamProcessorWith) HasFailover() bool`

HasFailover returns a boolean if a field has been set.

### SetFailoverNil

`func (o *StreamsStartStreamProcessorWith) SetFailoverNil()`

SetFailoverNil sets Failover to an explicit JSON null when marshaled, overriding any value previously set with SetFailover. Calling SetFailover again clears the null override.

### GetLinks

`func (o *StreamsStartStreamProcessorWith) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *StreamsStartStreamProcessorWith) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *StreamsStartStreamProcessorWith) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *StreamsStartStreamProcessorWith) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *StreamsStartStreamProcessorWith) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetResumeFromCheckpoint

`func (o *StreamsStartStreamProcessorWith) GetResumeFromCheckpoint() bool`

GetResumeFromCheckpoint returns the ResumeFromCheckpoint field if non-nil, zero value otherwise.

### GetResumeFromCheckpointOk

`func (o *StreamsStartStreamProcessorWith) GetResumeFromCheckpointOk() (*bool, bool)`

GetResumeFromCheckpointOk returns a tuple with the ResumeFromCheckpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResumeFromCheckpoint

`func (o *StreamsStartStreamProcessorWith) SetResumeFromCheckpoint(v bool)`

SetResumeFromCheckpoint sets ResumeFromCheckpoint field to given value.

### HasResumeFromCheckpoint

`func (o *StreamsStartStreamProcessorWith) HasResumeFromCheckpoint() bool`

HasResumeFromCheckpoint returns a boolean if a field has been set.

### SetResumeFromCheckpointNil

`func (o *StreamsStartStreamProcessorWith) SetResumeFromCheckpointNil()`

SetResumeFromCheckpointNil sets ResumeFromCheckpoint to an explicit JSON null when marshaled, overriding any value previously set with SetResumeFromCheckpoint. Calling SetResumeFromCheckpoint again clears the null override.

### GetStartAtOperationTime

`func (o *StreamsStartStreamProcessorWith) GetStartAtOperationTime() time.Time`

GetStartAtOperationTime returns the StartAtOperationTime field if non-nil, zero value otherwise.

### GetStartAtOperationTimeOk

`func (o *StreamsStartStreamProcessorWith) GetStartAtOperationTimeOk() (*time.Time, bool)`

GetStartAtOperationTimeOk returns a tuple with the StartAtOperationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartAtOperationTime

`func (o *StreamsStartStreamProcessorWith) SetStartAtOperationTime(v time.Time)`

SetStartAtOperationTime sets StartAtOperationTime field to given value.

### HasStartAtOperationTime

`func (o *StreamsStartStreamProcessorWith) HasStartAtOperationTime() bool`

HasStartAtOperationTime returns a boolean if a field has been set.

### SetStartAtOperationTimeNil

`func (o *StreamsStartStreamProcessorWith) SetStartAtOperationTimeNil()`

SetStartAtOperationTimeNil sets StartAtOperationTime to an explicit JSON null when marshaled, overriding any value previously set with SetStartAtOperationTime. Calling SetStartAtOperationTime again clears the null override.

### GetTier

`func (o *StreamsStartStreamProcessorWith) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *StreamsStartStreamProcessorWith) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *StreamsStartStreamProcessorWith) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *StreamsStartStreamProcessorWith) HasTier() bool`

HasTier returns a boolean if a field has been set.

### SetTierNil

`func (o *StreamsStartStreamProcessorWith) SetTierNil()`

SetTierNil sets Tier to an explicit JSON null when marshaled, overriding any value previously set with SetTier. Calling SetTier again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


