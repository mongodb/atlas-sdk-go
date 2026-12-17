# DataLakeAtlasStoreReadConcern

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Level** | Pointer to **string** | Read Concern level that specifies the consistency and availability of the data read. Possible values are &#x60;LOCAL&#x60;, &#x60;MAJORITY&#x60;, &#x60;LINEARIZABLE&#x60;, &#x60;SNAPSHOT&#x60;, and &#x60;AVAILABLE&#x60;. | [optional] 

## Methods

### NewDataLakeAtlasStoreReadConcern

`func NewDataLakeAtlasStoreReadConcern() *DataLakeAtlasStoreReadConcern`

NewDataLakeAtlasStoreReadConcern instantiates a new DataLakeAtlasStoreReadConcern object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataLakeAtlasStoreReadConcernWithDefaults

`func NewDataLakeAtlasStoreReadConcernWithDefaults() *DataLakeAtlasStoreReadConcern`

NewDataLakeAtlasStoreReadConcernWithDefaults instantiates a new DataLakeAtlasStoreReadConcern object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLevel

`func (o *DataLakeAtlasStoreReadConcern) GetLevel() string`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *DataLakeAtlasStoreReadConcern) GetLevelOk() (*string, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *DataLakeAtlasStoreReadConcern) SetLevel(v string)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *DataLakeAtlasStoreReadConcern) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### SetLevelNil

`func (o *DataLakeAtlasStoreReadConcern) SetLevelNil()`

SetLevelNil sets Level to an explicit JSON null when marshaled, overriding any value previously set with SetLevel. Calling SetLevel again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


