# Criteria

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **string** | Means by which MongoDB Cloud selects data to archive. Data can be chosen using the age of the data or a MongoDB query. &#x60;DATE&#x60; selects documents to archive based on a date. &#x60;CUSTOM&#x60; selects documents to archive based on a custom JSON query. MongoDB Cloud doesn&#39;t support &#x60;CUSTOM&#x60; when &#x60;\&quot;collectionType\&quot;: \&quot;TIMESERIES\&quot;&#x60;. Possible values are &#x60;DATE&#x60; and &#x60;CUSTOM&#x60;. | [optional] 
**Query** | Pointer to **string** | MongoDB find query that selects documents to archive. The specified query follows the syntax of the &#x60;db.collection.find(query)&#x60; command. This query can&#39;t use the empty document (&#x60;{}&#x60;) to return all documents. Set this parameter when &#x60;\&quot;criteria.type\&quot; : \&quot;CUSTOM\&quot;&#x60;. | [optional] 
**DateField** | Pointer to **string** | Indexed database parameter that stores the date that determines when data moves to the online archive. MongoDB Cloud archives the data when the current date exceeds the date in this database parameter plus the number of days specified through the &#x60;expireAfterDays&#x60; parameter. Set this parameter when you set &#x60;\&quot;criteria.type\&quot; : \&quot;DATE\&quot;&#x60;. | [optional] 
**DateFormat** | Pointer to **string** | Syntax used to write the date after which data moves to the online archive. Date can be expressed as ISO 8601, Epoch timestamps, or Object ID. The Epoch timestamp can be expressed as nanoseconds, milliseconds, or seconds. Set this parameter when &#x60;criteria.type&#x60; : &#x60;DATE&#x60;. You must set &#x60;criteria.type&#x60; : &#x60;DATE&#x60; if &#x60;collectionType&#x60;: &#x60;TIMESERIES&#x60;. Possible values are &#x60;ISODATE&#x60;, &#x60;EPOCH_SECONDS&#x60;, &#x60;EPOCH_MILLIS&#x60;, &#x60;EPOCH_NANOSECONDS&#x60;, and &#x60;OBJECT_ID&#x60;. | [optional] [default to "ISODATE"]
**ExpireAfterDays** | Pointer to **int** | Number of days after the value in the &#x60;criteria.dateField&#x60; when MongoDB Cloud archives data in the specified cluster. Set this parameter when you set &#x60;\&quot;criteria.type\&quot; : \&quot;DATE\&quot;&#x60;. | [optional] 

## Methods

### NewCriteria

`func NewCriteria() *Criteria`

NewCriteria instantiates a new Criteria object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCriteriaWithDefaults

`func NewCriteriaWithDefaults() *Criteria`

NewCriteriaWithDefaults instantiates a new Criteria object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *Criteria) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Criteria) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Criteria) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Criteria) HasType() bool`

HasType returns a boolean if a field has been set.

### SetTypeNil

`func (o *Criteria) SetTypeNil()`

SetTypeNil sets Type to an explicit JSON null when marshaled, overriding any value previously set with SetType. Calling SetType again clears the null override.

### GetQuery

`func (o *Criteria) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *Criteria) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *Criteria) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *Criteria) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### SetQueryNil

`func (o *Criteria) SetQueryNil()`

SetQueryNil sets Query to an explicit JSON null when marshaled, overriding any value previously set with SetQuery. Calling SetQuery again clears the null override.

### GetDateField

`func (o *Criteria) GetDateField() string`

GetDateField returns the DateField field if non-nil, zero value otherwise.

### GetDateFieldOk

`func (o *Criteria) GetDateFieldOk() (*string, bool)`

GetDateFieldOk returns a tuple with the DateField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateField

`func (o *Criteria) SetDateField(v string)`

SetDateField sets DateField field to given value.

### HasDateField

`func (o *Criteria) HasDateField() bool`

HasDateField returns a boolean if a field has been set.

### SetDateFieldNil

`func (o *Criteria) SetDateFieldNil()`

SetDateFieldNil sets DateField to an explicit JSON null when marshaled, overriding any value previously set with SetDateField. Calling SetDateField again clears the null override.

### GetDateFormat

`func (o *Criteria) GetDateFormat() string`

GetDateFormat returns the DateFormat field if non-nil, zero value otherwise.

### GetDateFormatOk

`func (o *Criteria) GetDateFormatOk() (*string, bool)`

GetDateFormatOk returns a tuple with the DateFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateFormat

`func (o *Criteria) SetDateFormat(v string)`

SetDateFormat sets DateFormat field to given value.

### HasDateFormat

`func (o *Criteria) HasDateFormat() bool`

HasDateFormat returns a boolean if a field has been set.

### SetDateFormatNil

`func (o *Criteria) SetDateFormatNil()`

SetDateFormatNil sets DateFormat to an explicit JSON null when marshaled, overriding any value previously set with SetDateFormat. Calling SetDateFormat again clears the null override.

### GetExpireAfterDays

`func (o *Criteria) GetExpireAfterDays() int`

GetExpireAfterDays returns the ExpireAfterDays field if non-nil, zero value otherwise.

### GetExpireAfterDaysOk

`func (o *Criteria) GetExpireAfterDaysOk() (*int, bool)`

GetExpireAfterDaysOk returns a tuple with the ExpireAfterDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireAfterDays

`func (o *Criteria) SetExpireAfterDays(v int)`

SetExpireAfterDays sets ExpireAfterDays field to given value.

### HasExpireAfterDays

`func (o *Criteria) HasExpireAfterDays() bool`

HasExpireAfterDays returns a boolean if a field has been set.

### SetExpireAfterDaysNil

`func (o *Criteria) SetExpireAfterDaysNil()`

SetExpireAfterDaysNil sets ExpireAfterDays to an explicit JSON null when marshaled, overriding any value previously set with SetExpireAfterDays. Calling SetExpireAfterDays again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


