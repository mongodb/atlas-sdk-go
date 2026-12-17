# EventBackfillRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EarliestCreatedDate** | Pointer to **time.Time** | Earliest event created date to include in the backfill, in ISO 8601 UTC format. When omitted, the entire available history is backfilled. | [optional] 

## Methods

### NewEventBackfillRequest

`func NewEventBackfillRequest() *EventBackfillRequest`

NewEventBackfillRequest instantiates a new EventBackfillRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventBackfillRequestWithDefaults

`func NewEventBackfillRequestWithDefaults() *EventBackfillRequest`

NewEventBackfillRequestWithDefaults instantiates a new EventBackfillRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEarliestCreatedDate

`func (o *EventBackfillRequest) GetEarliestCreatedDate() time.Time`

GetEarliestCreatedDate returns the EarliestCreatedDate field if non-nil, zero value otherwise.

### GetEarliestCreatedDateOk

`func (o *EventBackfillRequest) GetEarliestCreatedDateOk() (*time.Time, bool)`

GetEarliestCreatedDateOk returns a tuple with the EarliestCreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarliestCreatedDate

`func (o *EventBackfillRequest) SetEarliestCreatedDate(v time.Time)`

SetEarliestCreatedDate sets EarliestCreatedDate field to given value.

### HasEarliestCreatedDate

`func (o *EventBackfillRequest) HasEarliestCreatedDate() bool`

HasEarliestCreatedDate returns a boolean if a field has been set.

### SetEarliestCreatedDateNil

`func (o *EventBackfillRequest) SetEarliestCreatedDateNil()`

SetEarliestCreatedDateNil sets EarliestCreatedDate to an explicit JSON null when marshaled, overriding any value previously set with SetEarliestCreatedDate. Calling SetEarliestCreatedDate again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


