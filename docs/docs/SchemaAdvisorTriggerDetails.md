# SchemaAdvisorTriggerDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description of the trigger type. | [optional] [readonly] 
**TriggerType** | Pointer to **string** | Type of trigger. Possible values are &#x60;PERCENT_QUERIES_USE_LOOKUP&#x60;, &#x60;NUMBER_OF_QUERIES_USE_LOOKUP&#x60;, &#x60;DOCS_CONTAIN_UNBOUNDED_ARRAY&#x60;, &#x60;NUMBER_OF_NAMESPACES&#x60;, &#x60;DOC_SIZE_TOO_LARGE&#x60;, &#x60;NUM_INDEXES&#x60;, and &#x60;QUERIES_CONTAIN_CASE_INSENSITIVE_REGEX&#x60;. | [optional] [readonly] 

## Methods

### NewSchemaAdvisorTriggerDetails

`func NewSchemaAdvisorTriggerDetails() *SchemaAdvisorTriggerDetails`

NewSchemaAdvisorTriggerDetails instantiates a new SchemaAdvisorTriggerDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSchemaAdvisorTriggerDetailsWithDefaults

`func NewSchemaAdvisorTriggerDetailsWithDefaults() *SchemaAdvisorTriggerDetails`

NewSchemaAdvisorTriggerDetailsWithDefaults instantiates a new SchemaAdvisorTriggerDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *SchemaAdvisorTriggerDetails) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SchemaAdvisorTriggerDetails) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SchemaAdvisorTriggerDetails) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SchemaAdvisorTriggerDetails) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### SetDescriptionNil

`func (o *SchemaAdvisorTriggerDetails) SetDescriptionNil()`

SetDescriptionNil sets Description to an explicit JSON null when marshaled, overriding any value previously set with SetDescription. Calling SetDescription again clears the null override.

### GetTriggerType

`func (o *SchemaAdvisorTriggerDetails) GetTriggerType() string`

GetTriggerType returns the TriggerType field if non-nil, zero value otherwise.

### GetTriggerTypeOk

`func (o *SchemaAdvisorTriggerDetails) GetTriggerTypeOk() (*string, bool)`

GetTriggerTypeOk returns a tuple with the TriggerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTriggerType

`func (o *SchemaAdvisorTriggerDetails) SetTriggerType(v string)`

SetTriggerType sets TriggerType field to given value.

### HasTriggerType

`func (o *SchemaAdvisorTriggerDetails) HasTriggerType() bool`

HasTriggerType returns a boolean if a field has been set.

### SetTriggerTypeNil

`func (o *SchemaAdvisorTriggerDetails) SetTriggerTypeNil()`

SetTriggerTypeNil sets TriggerType to an explicit JSON null when marshaled, overriding any value previously set with SetTriggerType. Calling SetTriggerType again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


