# MeasurementsIndexes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CollectionName** | Pointer to **string** | Human-readable label that identifies the collection. | [optional] [readonly] 
**DatabaseName** | Pointer to **string** | Human-readable label that identifies the database that the specified MongoDB process serves. | [optional] [readonly] 
**End** | Pointer to **time.Time** | Date and time that specifies when to stop retrieving measurements. If you set **end**, you must set **start**. You can&#39;t set this parameter and **period** in the same request. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**Granularity** | Pointer to **string** | Duration that specifies the interval between measurement data points. The parameter expresses its value in ISO 8601 timestamp format in UTC. If you set this parameter, you must set either **period** or **start** and **end**. Possible values are &#x60;PT1M&#x60;, &#x60;PT5M&#x60;, &#x60;PT1H&#x60;, and &#x60;P1D&#x60;. | [optional] [readonly] 
**GroupId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the project. The project contains MongoDB processes that you want to return. The MongoDB process can be either the &#x60;mongod&#x60; or &#x60;mongos&#x60;. | [optional] [readonly] 
**IndexIds** | Pointer to **[]string** | List that contains the MongoDB Search index identifiers. | [optional] [readonly] 
**IndexStatsMeasurements** | Pointer to [**[]MetricsMeasurement**](MetricsMeasurement.md) | List that contains the MongoDB Search index stats measurements. | [optional] [readonly] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**ProcessId** | Pointer to **string** | Combination of hostname and Internet Assigned Numbers Authority (IANA) port that serves the MongoDB process. The host must be the hostname, fully qualified domain name (FQDN), or Internet Protocol address (IPv4 or IPv6) of the host that runs the MongoDB process (&#x60;mongod&#x60; or &#x60;mongos&#x60;). The port must be the IANA port on which the MongoDB process listens for requests. | [optional] [readonly] 
**Start** | Pointer to **time.Time** | Date and time that specifies when to start retrieving measurements. If you set **start**, you must set **end**. You can&#39;t set this parameter and **period** in the same request. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 

## Methods

### NewMeasurementsIndexes

`func NewMeasurementsIndexes() *MeasurementsIndexes`

NewMeasurementsIndexes instantiates a new MeasurementsIndexes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMeasurementsIndexesWithDefaults

`func NewMeasurementsIndexesWithDefaults() *MeasurementsIndexes`

NewMeasurementsIndexesWithDefaults instantiates a new MeasurementsIndexes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCollectionName

`func (o *MeasurementsIndexes) GetCollectionName() string`

GetCollectionName returns the CollectionName field if non-nil, zero value otherwise.

### GetCollectionNameOk

`func (o *MeasurementsIndexes) GetCollectionNameOk() (*string, bool)`

GetCollectionNameOk returns a tuple with the CollectionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionName

`func (o *MeasurementsIndexes) SetCollectionName(v string)`

SetCollectionName sets CollectionName field to given value.

### HasCollectionName

`func (o *MeasurementsIndexes) HasCollectionName() bool`

HasCollectionName returns a boolean if a field has been set.

### SetCollectionNameNil

`func (o *MeasurementsIndexes) SetCollectionNameNil()`

SetCollectionNameNil sets CollectionName to an explicit JSON null when marshaled, overriding any value previously set with SetCollectionName. Calling SetCollectionName again clears the null override.

### GetDatabaseName

`func (o *MeasurementsIndexes) GetDatabaseName() string`

GetDatabaseName returns the DatabaseName field if non-nil, zero value otherwise.

### GetDatabaseNameOk

`func (o *MeasurementsIndexes) GetDatabaseNameOk() (*string, bool)`

GetDatabaseNameOk returns a tuple with the DatabaseName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseName

`func (o *MeasurementsIndexes) SetDatabaseName(v string)`

SetDatabaseName sets DatabaseName field to given value.

### HasDatabaseName

`func (o *MeasurementsIndexes) HasDatabaseName() bool`

HasDatabaseName returns a boolean if a field has been set.

### SetDatabaseNameNil

`func (o *MeasurementsIndexes) SetDatabaseNameNil()`

SetDatabaseNameNil sets DatabaseName to an explicit JSON null when marshaled, overriding any value previously set with SetDatabaseName. Calling SetDatabaseName again clears the null override.

### GetEnd

`func (o *MeasurementsIndexes) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *MeasurementsIndexes) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *MeasurementsIndexes) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *MeasurementsIndexes) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *MeasurementsIndexes) SetEndNil()`

SetEndNil sets End to an explicit JSON null when marshaled, overriding any value previously set with SetEnd. Calling SetEnd again clears the null override.

### GetGranularity

`func (o *MeasurementsIndexes) GetGranularity() string`

GetGranularity returns the Granularity field if non-nil, zero value otherwise.

### GetGranularityOk

`func (o *MeasurementsIndexes) GetGranularityOk() (*string, bool)`

GetGranularityOk returns a tuple with the Granularity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGranularity

`func (o *MeasurementsIndexes) SetGranularity(v string)`

SetGranularity sets Granularity field to given value.

### HasGranularity

`func (o *MeasurementsIndexes) HasGranularity() bool`

HasGranularity returns a boolean if a field has been set.

### SetGranularityNil

`func (o *MeasurementsIndexes) SetGranularityNil()`

SetGranularityNil sets Granularity to an explicit JSON null when marshaled, overriding any value previously set with SetGranularity. Calling SetGranularity again clears the null override.

### GetGroupId

`func (o *MeasurementsIndexes) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *MeasurementsIndexes) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *MeasurementsIndexes) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *MeasurementsIndexes) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### SetGroupIdNil

`func (o *MeasurementsIndexes) SetGroupIdNil()`

SetGroupIdNil sets GroupId to an explicit JSON null when marshaled, overriding any value previously set with SetGroupId. Calling SetGroupId again clears the null override.

### GetIndexIds

`func (o *MeasurementsIndexes) GetIndexIds() []string`

GetIndexIds returns the IndexIds field if non-nil, zero value otherwise.

### GetIndexIdsOk

`func (o *MeasurementsIndexes) GetIndexIdsOk() (*[]string, bool)`

GetIndexIdsOk returns a tuple with the IndexIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexIds

`func (o *MeasurementsIndexes) SetIndexIds(v []string)`

SetIndexIds sets IndexIds field to given value.

### HasIndexIds

`func (o *MeasurementsIndexes) HasIndexIds() bool`

HasIndexIds returns a boolean if a field has been set.

### SetIndexIdsNil

`func (o *MeasurementsIndexes) SetIndexIdsNil()`

SetIndexIdsNil sets IndexIds to an explicit JSON null when marshaled, overriding any value previously set with SetIndexIds. Calling SetIndexIds again clears the null override.

### GetIndexStatsMeasurements

`func (o *MeasurementsIndexes) GetIndexStatsMeasurements() []MetricsMeasurement`

GetIndexStatsMeasurements returns the IndexStatsMeasurements field if non-nil, zero value otherwise.

### GetIndexStatsMeasurementsOk

`func (o *MeasurementsIndexes) GetIndexStatsMeasurementsOk() (*[]MetricsMeasurement, bool)`

GetIndexStatsMeasurementsOk returns a tuple with the IndexStatsMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndexStatsMeasurements

`func (o *MeasurementsIndexes) SetIndexStatsMeasurements(v []MetricsMeasurement)`

SetIndexStatsMeasurements sets IndexStatsMeasurements field to given value.

### HasIndexStatsMeasurements

`func (o *MeasurementsIndexes) HasIndexStatsMeasurements() bool`

HasIndexStatsMeasurements returns a boolean if a field has been set.

### SetIndexStatsMeasurementsNil

`func (o *MeasurementsIndexes) SetIndexStatsMeasurementsNil()`

SetIndexStatsMeasurementsNil sets IndexStatsMeasurements to an explicit JSON null when marshaled, overriding any value previously set with SetIndexStatsMeasurements. Calling SetIndexStatsMeasurements again clears the null override.

### GetLinks

`func (o *MeasurementsIndexes) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *MeasurementsIndexes) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *MeasurementsIndexes) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *MeasurementsIndexes) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *MeasurementsIndexes) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetProcessId

`func (o *MeasurementsIndexes) GetProcessId() string`

GetProcessId returns the ProcessId field if non-nil, zero value otherwise.

### GetProcessIdOk

`func (o *MeasurementsIndexes) GetProcessIdOk() (*string, bool)`

GetProcessIdOk returns a tuple with the ProcessId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessId

`func (o *MeasurementsIndexes) SetProcessId(v string)`

SetProcessId sets ProcessId field to given value.

### HasProcessId

`func (o *MeasurementsIndexes) HasProcessId() bool`

HasProcessId returns a boolean if a field has been set.

### SetProcessIdNil

`func (o *MeasurementsIndexes) SetProcessIdNil()`

SetProcessIdNil sets ProcessId to an explicit JSON null when marshaled, overriding any value previously set with SetProcessId. Calling SetProcessId again clears the null override.

### GetStart

`func (o *MeasurementsIndexes) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *MeasurementsIndexes) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *MeasurementsIndexes) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *MeasurementsIndexes) HasStart() bool`

HasStart returns a boolean if a field has been set.

### SetStartNil

`func (o *MeasurementsIndexes) SetStartNil()`

SetStartNil sets Start to an explicit JSON null when marshaled, overriding any value previously set with SetStart. Calling SetStart again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


