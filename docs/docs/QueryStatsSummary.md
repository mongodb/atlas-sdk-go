# QueryStatsSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvgTimeToResponseMicros** | Pointer to **float64** | Average time in microseconds from the beginning of query processing to the first server response, per execution of queries with the given query shape. Calculated as &#x60;totalTimeToResponseMicros&#x60; divided by &#x60;execCount&#x60; over the requested time range. As a duration it can be longer or shorter than &#x60;avgWorkingMillis&#x60; (reported in milliseconds, so convert before comparing): longer when executions spent time blocked on locks or flow control rather than working, shorter when they kept working after the first batch to return later &#x60;getMore&#x60; batches. | [optional] 
**AvgWorkingMillis** | Pointer to **float64** | Average active execution time in milliseconds per execution of queries with the given query shape, calculated as &#x60;totalWorkingMillis&#x60; divided by &#x60;execCount&#x60; over the requested time range. Excludes intentional pauses such as time waiting on locks or flow control. | [optional] 
**BytesRead** | Pointer to **float64** | The number of bytes read by the given query shape from the disk to the cache. | [optional] 
**Command** | Pointer to **string** | The MongoDB command issued for this query shape. The insert, update, and delete commands appear only for clusters running MongoDB 9.0 or later. Possible values are &#x60;find&#x60;, &#x60;distinct&#x60;, &#x60;aggregate&#x60;, &#x60;count&#x60;, &#x60;insert&#x60;, &#x60;update&#x60;, and &#x60;delete&#x60;. | [optional] 
**CpuTime** | Pointer to **float64** | Total CPU time in nanoseconds consumed by queries with the given query shape. Available for MDB 8.2 and higher. | [optional] 
**DocsExamined** | Pointer to **float64** | Total number of documents examined by queries with the given query shape. | [optional] 
**DocsExaminedRatio** | Pointer to **float64** | Ratio of documents examined to documents returned by queries with the given query shape. | [optional] 
**DocsReturned** | Pointer to **float64** | Total number of documents returned by queries with the given query shape. | [optional] 
**ExecCount** | Pointer to **float64** | Total number of times that queries with the given query shape have been executed. | [optional] 
**KeysDeleted** | Pointer to **float64** | Total number of index keys deleted by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**KeysExamined** | Pointer to **float64** | Total number of in-bounds and out-of-bounds index keys examined by queries with the given query shape. | [optional] 
**KeysExaminedRatio** | Pointer to **float64** | Ratio of in-bounds and out-of-bounds index keys examined to indexes containing documents returned by queries with the given query shape. | [optional] 
**KeysInserted** | Pointer to **float64** | Total number of index keys inserted by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**LastExecMicros** | Pointer to **float64** | Execution runtime in microseconds for the most recent query with the given query shape. | [optional] 
**NDeleted** | Pointer to **float64** | Total number of documents deleted by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**NInserted** | Pointer to **float64** | Total number of documents inserted by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**NMatched** | Pointer to **float64** | Total number of documents matched by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**NModified** | Pointer to **float64** | Total number of documents modified by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**NUpserted** | Pointer to **float64** | Total number of documents upserted by queries with the given query shape. Available for MongoDB 9.0+ write commands. | [optional] 
**Namespace** | Pointer to **string** | Human-readable label that identifies the namespace on the specified host. The resource expresses this parameter value as &#x60;&lt;database&gt;.&lt;collection&gt;&#x60;. | [optional] 
**P50ExecMicros** | Pointer to **float64** | Deprecated: The values it reports may be inaccurate. It will be removed in a future release. The 50th percentile value of execution time in microseconds. | [optional] 
**P90ExecMicros** | Pointer to **float64** | Deprecated: The values it reports may be inaccurate. It will be removed in a future release. The 90th percentile value of execution time in microseconds. | [optional] 
**P99ExecMicros** | Pointer to **float64** | Deprecated: The values it reports may be inaccurate. It will be removed in a future release. The 99th percentile value of execution time in microseconds. | [optional] 
**QueryShape** | Pointer to **string** | A query shape is a set of specifications that group similar queries together. Specifications can include filters, sorts, projections, aggregation pipeline stages, a namespace, and others. Queries that have similar specifications have the same query shape. | [optional] 
**QueryShapeHash** | Pointer to **string** | A hexadecimal string that represents the hash of a MongoDB query shape. | [optional] 
**SystemQuery** | Pointer to **bool** | Indicates whether this query shape represents a system-initiated query. | [optional] 
**TotalTimeToResponseMicros** | Pointer to **float64** | Total time in microseconds from the beginning of query processing to the first server response, summed across executions of queries with the given query shape. Includes time spent waiting on locks or flow control. Stops at the first batch of results, so time spent serving later &#x60;getMore&#x60; batches is not counted. | [optional] 
**TotalWorkingMillis** | Pointer to **float64** | Total time in milliseconds that queries with the given query shape spent actively executing, summed across executions, including time spent processing &#x60;getMore&#x60; requests. Excludes intentional pauses such as time waiting on locks or flow control, and time spent waiting for the client. | [optional] 

## Methods

### NewQueryStatsSummary

`func NewQueryStatsSummary() *QueryStatsSummary`

NewQueryStatsSummary instantiates a new QueryStatsSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryStatsSummaryWithDefaults

`func NewQueryStatsSummaryWithDefaults() *QueryStatsSummary`

NewQueryStatsSummaryWithDefaults instantiates a new QueryStatsSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvgTimeToResponseMicros

`func (o *QueryStatsSummary) GetAvgTimeToResponseMicros() float64`

GetAvgTimeToResponseMicros returns the AvgTimeToResponseMicros field if non-nil, zero value otherwise.

### GetAvgTimeToResponseMicrosOk

`func (o *QueryStatsSummary) GetAvgTimeToResponseMicrosOk() (*float64, bool)`

GetAvgTimeToResponseMicrosOk returns a tuple with the AvgTimeToResponseMicros field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgTimeToResponseMicros

`func (o *QueryStatsSummary) SetAvgTimeToResponseMicros(v float64)`

SetAvgTimeToResponseMicros sets AvgTimeToResponseMicros field to given value.

### HasAvgTimeToResponseMicros

`func (o *QueryStatsSummary) HasAvgTimeToResponseMicros() bool`

HasAvgTimeToResponseMicros returns a boolean if a field has been set.

### SetAvgTimeToResponseMicrosNil

`func (o *QueryStatsSummary) SetAvgTimeToResponseMicrosNil()`

SetAvgTimeToResponseMicrosNil sets AvgTimeToResponseMicros to an explicit JSON null when marshaled, overriding any value previously set with SetAvgTimeToResponseMicros. Calling SetAvgTimeToResponseMicros again clears the null override.

### GetAvgWorkingMillis

`func (o *QueryStatsSummary) GetAvgWorkingMillis() float64`

GetAvgWorkingMillis returns the AvgWorkingMillis field if non-nil, zero value otherwise.

### GetAvgWorkingMillisOk

`func (o *QueryStatsSummary) GetAvgWorkingMillisOk() (*float64, bool)`

GetAvgWorkingMillisOk returns a tuple with the AvgWorkingMillis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgWorkingMillis

`func (o *QueryStatsSummary) SetAvgWorkingMillis(v float64)`

SetAvgWorkingMillis sets AvgWorkingMillis field to given value.

### HasAvgWorkingMillis

`func (o *QueryStatsSummary) HasAvgWorkingMillis() bool`

HasAvgWorkingMillis returns a boolean if a field has been set.

### SetAvgWorkingMillisNil

`func (o *QueryStatsSummary) SetAvgWorkingMillisNil()`

SetAvgWorkingMillisNil sets AvgWorkingMillis to an explicit JSON null when marshaled, overriding any value previously set with SetAvgWorkingMillis. Calling SetAvgWorkingMillis again clears the null override.

### GetBytesRead

`func (o *QueryStatsSummary) GetBytesRead() float64`

GetBytesRead returns the BytesRead field if non-nil, zero value otherwise.

### GetBytesReadOk

`func (o *QueryStatsSummary) GetBytesReadOk() (*float64, bool)`

GetBytesReadOk returns a tuple with the BytesRead field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBytesRead

`func (o *QueryStatsSummary) SetBytesRead(v float64)`

SetBytesRead sets BytesRead field to given value.

### HasBytesRead

`func (o *QueryStatsSummary) HasBytesRead() bool`

HasBytesRead returns a boolean if a field has been set.

### SetBytesReadNil

`func (o *QueryStatsSummary) SetBytesReadNil()`

SetBytesReadNil sets BytesRead to an explicit JSON null when marshaled, overriding any value previously set with SetBytesRead. Calling SetBytesRead again clears the null override.

### GetCommand

`func (o *QueryStatsSummary) GetCommand() string`

GetCommand returns the Command field if non-nil, zero value otherwise.

### GetCommandOk

`func (o *QueryStatsSummary) GetCommandOk() (*string, bool)`

GetCommandOk returns a tuple with the Command field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommand

`func (o *QueryStatsSummary) SetCommand(v string)`

SetCommand sets Command field to given value.

### HasCommand

`func (o *QueryStatsSummary) HasCommand() bool`

HasCommand returns a boolean if a field has been set.

### SetCommandNil

`func (o *QueryStatsSummary) SetCommandNil()`

SetCommandNil sets Command to an explicit JSON null when marshaled, overriding any value previously set with SetCommand. Calling SetCommand again clears the null override.

### GetCpuTime

`func (o *QueryStatsSummary) GetCpuTime() float64`

GetCpuTime returns the CpuTime field if non-nil, zero value otherwise.

### GetCpuTimeOk

`func (o *QueryStatsSummary) GetCpuTimeOk() (*float64, bool)`

GetCpuTimeOk returns a tuple with the CpuTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuTime

`func (o *QueryStatsSummary) SetCpuTime(v float64)`

SetCpuTime sets CpuTime field to given value.

### HasCpuTime

`func (o *QueryStatsSummary) HasCpuTime() bool`

HasCpuTime returns a boolean if a field has been set.

### SetCpuTimeNil

`func (o *QueryStatsSummary) SetCpuTimeNil()`

SetCpuTimeNil sets CpuTime to an explicit JSON null when marshaled, overriding any value previously set with SetCpuTime. Calling SetCpuTime again clears the null override.

### GetDocsExamined

`func (o *QueryStatsSummary) GetDocsExamined() float64`

GetDocsExamined returns the DocsExamined field if non-nil, zero value otherwise.

### GetDocsExaminedOk

`func (o *QueryStatsSummary) GetDocsExaminedOk() (*float64, bool)`

GetDocsExaminedOk returns a tuple with the DocsExamined field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocsExamined

`func (o *QueryStatsSummary) SetDocsExamined(v float64)`

SetDocsExamined sets DocsExamined field to given value.

### HasDocsExamined

`func (o *QueryStatsSummary) HasDocsExamined() bool`

HasDocsExamined returns a boolean if a field has been set.

### SetDocsExaminedNil

`func (o *QueryStatsSummary) SetDocsExaminedNil()`

SetDocsExaminedNil sets DocsExamined to an explicit JSON null when marshaled, overriding any value previously set with SetDocsExamined. Calling SetDocsExamined again clears the null override.

### GetDocsExaminedRatio

`func (o *QueryStatsSummary) GetDocsExaminedRatio() float64`

GetDocsExaminedRatio returns the DocsExaminedRatio field if non-nil, zero value otherwise.

### GetDocsExaminedRatioOk

`func (o *QueryStatsSummary) GetDocsExaminedRatioOk() (*float64, bool)`

GetDocsExaminedRatioOk returns a tuple with the DocsExaminedRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocsExaminedRatio

`func (o *QueryStatsSummary) SetDocsExaminedRatio(v float64)`

SetDocsExaminedRatio sets DocsExaminedRatio field to given value.

### HasDocsExaminedRatio

`func (o *QueryStatsSummary) HasDocsExaminedRatio() bool`

HasDocsExaminedRatio returns a boolean if a field has been set.

### SetDocsExaminedRatioNil

`func (o *QueryStatsSummary) SetDocsExaminedRatioNil()`

SetDocsExaminedRatioNil sets DocsExaminedRatio to an explicit JSON null when marshaled, overriding any value previously set with SetDocsExaminedRatio. Calling SetDocsExaminedRatio again clears the null override.

### GetDocsReturned

`func (o *QueryStatsSummary) GetDocsReturned() float64`

GetDocsReturned returns the DocsReturned field if non-nil, zero value otherwise.

### GetDocsReturnedOk

`func (o *QueryStatsSummary) GetDocsReturnedOk() (*float64, bool)`

GetDocsReturnedOk returns a tuple with the DocsReturned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocsReturned

`func (o *QueryStatsSummary) SetDocsReturned(v float64)`

SetDocsReturned sets DocsReturned field to given value.

### HasDocsReturned

`func (o *QueryStatsSummary) HasDocsReturned() bool`

HasDocsReturned returns a boolean if a field has been set.

### SetDocsReturnedNil

`func (o *QueryStatsSummary) SetDocsReturnedNil()`

SetDocsReturnedNil sets DocsReturned to an explicit JSON null when marshaled, overriding any value previously set with SetDocsReturned. Calling SetDocsReturned again clears the null override.

### GetExecCount

`func (o *QueryStatsSummary) GetExecCount() float64`

GetExecCount returns the ExecCount field if non-nil, zero value otherwise.

### GetExecCountOk

`func (o *QueryStatsSummary) GetExecCountOk() (*float64, bool)`

GetExecCountOk returns a tuple with the ExecCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExecCount

`func (o *QueryStatsSummary) SetExecCount(v float64)`

SetExecCount sets ExecCount field to given value.

### HasExecCount

`func (o *QueryStatsSummary) HasExecCount() bool`

HasExecCount returns a boolean if a field has been set.

### SetExecCountNil

`func (o *QueryStatsSummary) SetExecCountNil()`

SetExecCountNil sets ExecCount to an explicit JSON null when marshaled, overriding any value previously set with SetExecCount. Calling SetExecCount again clears the null override.

### GetKeysDeleted

`func (o *QueryStatsSummary) GetKeysDeleted() float64`

GetKeysDeleted returns the KeysDeleted field if non-nil, zero value otherwise.

### GetKeysDeletedOk

`func (o *QueryStatsSummary) GetKeysDeletedOk() (*float64, bool)`

GetKeysDeletedOk returns a tuple with the KeysDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeysDeleted

`func (o *QueryStatsSummary) SetKeysDeleted(v float64)`

SetKeysDeleted sets KeysDeleted field to given value.

### HasKeysDeleted

`func (o *QueryStatsSummary) HasKeysDeleted() bool`

HasKeysDeleted returns a boolean if a field has been set.

### SetKeysDeletedNil

`func (o *QueryStatsSummary) SetKeysDeletedNil()`

SetKeysDeletedNil sets KeysDeleted to an explicit JSON null when marshaled, overriding any value previously set with SetKeysDeleted. Calling SetKeysDeleted again clears the null override.

### GetKeysExamined

`func (o *QueryStatsSummary) GetKeysExamined() float64`

GetKeysExamined returns the KeysExamined field if non-nil, zero value otherwise.

### GetKeysExaminedOk

`func (o *QueryStatsSummary) GetKeysExaminedOk() (*float64, bool)`

GetKeysExaminedOk returns a tuple with the KeysExamined field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeysExamined

`func (o *QueryStatsSummary) SetKeysExamined(v float64)`

SetKeysExamined sets KeysExamined field to given value.

### HasKeysExamined

`func (o *QueryStatsSummary) HasKeysExamined() bool`

HasKeysExamined returns a boolean if a field has been set.

### SetKeysExaminedNil

`func (o *QueryStatsSummary) SetKeysExaminedNil()`

SetKeysExaminedNil sets KeysExamined to an explicit JSON null when marshaled, overriding any value previously set with SetKeysExamined. Calling SetKeysExamined again clears the null override.

### GetKeysExaminedRatio

`func (o *QueryStatsSummary) GetKeysExaminedRatio() float64`

GetKeysExaminedRatio returns the KeysExaminedRatio field if non-nil, zero value otherwise.

### GetKeysExaminedRatioOk

`func (o *QueryStatsSummary) GetKeysExaminedRatioOk() (*float64, bool)`

GetKeysExaminedRatioOk returns a tuple with the KeysExaminedRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeysExaminedRatio

`func (o *QueryStatsSummary) SetKeysExaminedRatio(v float64)`

SetKeysExaminedRatio sets KeysExaminedRatio field to given value.

### HasKeysExaminedRatio

`func (o *QueryStatsSummary) HasKeysExaminedRatio() bool`

HasKeysExaminedRatio returns a boolean if a field has been set.

### SetKeysExaminedRatioNil

`func (o *QueryStatsSummary) SetKeysExaminedRatioNil()`

SetKeysExaminedRatioNil sets KeysExaminedRatio to an explicit JSON null when marshaled, overriding any value previously set with SetKeysExaminedRatio. Calling SetKeysExaminedRatio again clears the null override.

### GetKeysInserted

`func (o *QueryStatsSummary) GetKeysInserted() float64`

GetKeysInserted returns the KeysInserted field if non-nil, zero value otherwise.

### GetKeysInsertedOk

`func (o *QueryStatsSummary) GetKeysInsertedOk() (*float64, bool)`

GetKeysInsertedOk returns a tuple with the KeysInserted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeysInserted

`func (o *QueryStatsSummary) SetKeysInserted(v float64)`

SetKeysInserted sets KeysInserted field to given value.

### HasKeysInserted

`func (o *QueryStatsSummary) HasKeysInserted() bool`

HasKeysInserted returns a boolean if a field has been set.

### SetKeysInsertedNil

`func (o *QueryStatsSummary) SetKeysInsertedNil()`

SetKeysInsertedNil sets KeysInserted to an explicit JSON null when marshaled, overriding any value previously set with SetKeysInserted. Calling SetKeysInserted again clears the null override.

### GetLastExecMicros

`func (o *QueryStatsSummary) GetLastExecMicros() float64`

GetLastExecMicros returns the LastExecMicros field if non-nil, zero value otherwise.

### GetLastExecMicrosOk

`func (o *QueryStatsSummary) GetLastExecMicrosOk() (*float64, bool)`

GetLastExecMicrosOk returns a tuple with the LastExecMicros field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastExecMicros

`func (o *QueryStatsSummary) SetLastExecMicros(v float64)`

SetLastExecMicros sets LastExecMicros field to given value.

### HasLastExecMicros

`func (o *QueryStatsSummary) HasLastExecMicros() bool`

HasLastExecMicros returns a boolean if a field has been set.

### SetLastExecMicrosNil

`func (o *QueryStatsSummary) SetLastExecMicrosNil()`

SetLastExecMicrosNil sets LastExecMicros to an explicit JSON null when marshaled, overriding any value previously set with SetLastExecMicros. Calling SetLastExecMicros again clears the null override.

### GetNDeleted

`func (o *QueryStatsSummary) GetNDeleted() float64`

GetNDeleted returns the NDeleted field if non-nil, zero value otherwise.

### GetNDeletedOk

`func (o *QueryStatsSummary) GetNDeletedOk() (*float64, bool)`

GetNDeletedOk returns a tuple with the NDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNDeleted

`func (o *QueryStatsSummary) SetNDeleted(v float64)`

SetNDeleted sets NDeleted field to given value.

### HasNDeleted

`func (o *QueryStatsSummary) HasNDeleted() bool`

HasNDeleted returns a boolean if a field has been set.

### SetNDeletedNil

`func (o *QueryStatsSummary) SetNDeletedNil()`

SetNDeletedNil sets NDeleted to an explicit JSON null when marshaled, overriding any value previously set with SetNDeleted. Calling SetNDeleted again clears the null override.

### GetNInserted

`func (o *QueryStatsSummary) GetNInserted() float64`

GetNInserted returns the NInserted field if non-nil, zero value otherwise.

### GetNInsertedOk

`func (o *QueryStatsSummary) GetNInsertedOk() (*float64, bool)`

GetNInsertedOk returns a tuple with the NInserted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNInserted

`func (o *QueryStatsSummary) SetNInserted(v float64)`

SetNInserted sets NInserted field to given value.

### HasNInserted

`func (o *QueryStatsSummary) HasNInserted() bool`

HasNInserted returns a boolean if a field has been set.

### SetNInsertedNil

`func (o *QueryStatsSummary) SetNInsertedNil()`

SetNInsertedNil sets NInserted to an explicit JSON null when marshaled, overriding any value previously set with SetNInserted. Calling SetNInserted again clears the null override.

### GetNMatched

`func (o *QueryStatsSummary) GetNMatched() float64`

GetNMatched returns the NMatched field if non-nil, zero value otherwise.

### GetNMatchedOk

`func (o *QueryStatsSummary) GetNMatchedOk() (*float64, bool)`

GetNMatchedOk returns a tuple with the NMatched field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNMatched

`func (o *QueryStatsSummary) SetNMatched(v float64)`

SetNMatched sets NMatched field to given value.

### HasNMatched

`func (o *QueryStatsSummary) HasNMatched() bool`

HasNMatched returns a boolean if a field has been set.

### SetNMatchedNil

`func (o *QueryStatsSummary) SetNMatchedNil()`

SetNMatchedNil sets NMatched to an explicit JSON null when marshaled, overriding any value previously set with SetNMatched. Calling SetNMatched again clears the null override.

### GetNModified

`func (o *QueryStatsSummary) GetNModified() float64`

GetNModified returns the NModified field if non-nil, zero value otherwise.

### GetNModifiedOk

`func (o *QueryStatsSummary) GetNModifiedOk() (*float64, bool)`

GetNModifiedOk returns a tuple with the NModified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNModified

`func (o *QueryStatsSummary) SetNModified(v float64)`

SetNModified sets NModified field to given value.

### HasNModified

`func (o *QueryStatsSummary) HasNModified() bool`

HasNModified returns a boolean if a field has been set.

### SetNModifiedNil

`func (o *QueryStatsSummary) SetNModifiedNil()`

SetNModifiedNil sets NModified to an explicit JSON null when marshaled, overriding any value previously set with SetNModified. Calling SetNModified again clears the null override.

### GetNUpserted

`func (o *QueryStatsSummary) GetNUpserted() float64`

GetNUpserted returns the NUpserted field if non-nil, zero value otherwise.

### GetNUpsertedOk

`func (o *QueryStatsSummary) GetNUpsertedOk() (*float64, bool)`

GetNUpsertedOk returns a tuple with the NUpserted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNUpserted

`func (o *QueryStatsSummary) SetNUpserted(v float64)`

SetNUpserted sets NUpserted field to given value.

### HasNUpserted

`func (o *QueryStatsSummary) HasNUpserted() bool`

HasNUpserted returns a boolean if a field has been set.

### SetNUpsertedNil

`func (o *QueryStatsSummary) SetNUpsertedNil()`

SetNUpsertedNil sets NUpserted to an explicit JSON null when marshaled, overriding any value previously set with SetNUpserted. Calling SetNUpserted again clears the null override.

### GetNamespace

`func (o *QueryStatsSummary) GetNamespace() string`

GetNamespace returns the Namespace field if non-nil, zero value otherwise.

### GetNamespaceOk

`func (o *QueryStatsSummary) GetNamespaceOk() (*string, bool)`

GetNamespaceOk returns a tuple with the Namespace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespace

`func (o *QueryStatsSummary) SetNamespace(v string)`

SetNamespace sets Namespace field to given value.

### HasNamespace

`func (o *QueryStatsSummary) HasNamespace() bool`

HasNamespace returns a boolean if a field has been set.

### SetNamespaceNil

`func (o *QueryStatsSummary) SetNamespaceNil()`

SetNamespaceNil sets Namespace to an explicit JSON null when marshaled, overriding any value previously set with SetNamespace. Calling SetNamespace again clears the null override.

### GetP50ExecMicros

`func (o *QueryStatsSummary) GetP50ExecMicros() float64`

GetP50ExecMicros returns the P50ExecMicros field if non-nil, zero value otherwise.

### GetP50ExecMicrosOk

`func (o *QueryStatsSummary) GetP50ExecMicrosOk() (*float64, bool)`

GetP50ExecMicrosOk returns a tuple with the P50ExecMicros field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP50ExecMicros

`func (o *QueryStatsSummary) SetP50ExecMicros(v float64)`

SetP50ExecMicros sets P50ExecMicros field to given value.

### HasP50ExecMicros

`func (o *QueryStatsSummary) HasP50ExecMicros() bool`

HasP50ExecMicros returns a boolean if a field has been set.

### SetP50ExecMicrosNil

`func (o *QueryStatsSummary) SetP50ExecMicrosNil()`

SetP50ExecMicrosNil sets P50ExecMicros to an explicit JSON null when marshaled, overriding any value previously set with SetP50ExecMicros. Calling SetP50ExecMicros again clears the null override.

### GetP90ExecMicros

`func (o *QueryStatsSummary) GetP90ExecMicros() float64`

GetP90ExecMicros returns the P90ExecMicros field if non-nil, zero value otherwise.

### GetP90ExecMicrosOk

`func (o *QueryStatsSummary) GetP90ExecMicrosOk() (*float64, bool)`

GetP90ExecMicrosOk returns a tuple with the P90ExecMicros field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP90ExecMicros

`func (o *QueryStatsSummary) SetP90ExecMicros(v float64)`

SetP90ExecMicros sets P90ExecMicros field to given value.

### HasP90ExecMicros

`func (o *QueryStatsSummary) HasP90ExecMicros() bool`

HasP90ExecMicros returns a boolean if a field has been set.

### SetP90ExecMicrosNil

`func (o *QueryStatsSummary) SetP90ExecMicrosNil()`

SetP90ExecMicrosNil sets P90ExecMicros to an explicit JSON null when marshaled, overriding any value previously set with SetP90ExecMicros. Calling SetP90ExecMicros again clears the null override.

### GetP99ExecMicros

`func (o *QueryStatsSummary) GetP99ExecMicros() float64`

GetP99ExecMicros returns the P99ExecMicros field if non-nil, zero value otherwise.

### GetP99ExecMicrosOk

`func (o *QueryStatsSummary) GetP99ExecMicrosOk() (*float64, bool)`

GetP99ExecMicrosOk returns a tuple with the P99ExecMicros field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP99ExecMicros

`func (o *QueryStatsSummary) SetP99ExecMicros(v float64)`

SetP99ExecMicros sets P99ExecMicros field to given value.

### HasP99ExecMicros

`func (o *QueryStatsSummary) HasP99ExecMicros() bool`

HasP99ExecMicros returns a boolean if a field has been set.

### SetP99ExecMicrosNil

`func (o *QueryStatsSummary) SetP99ExecMicrosNil()`

SetP99ExecMicrosNil sets P99ExecMicros to an explicit JSON null when marshaled, overriding any value previously set with SetP99ExecMicros. Calling SetP99ExecMicros again clears the null override.

### GetQueryShape

`func (o *QueryStatsSummary) GetQueryShape() string`

GetQueryShape returns the QueryShape field if non-nil, zero value otherwise.

### GetQueryShapeOk

`func (o *QueryStatsSummary) GetQueryShapeOk() (*string, bool)`

GetQueryShapeOk returns a tuple with the QueryShape field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueryShape

`func (o *QueryStatsSummary) SetQueryShape(v string)`

SetQueryShape sets QueryShape field to given value.

### HasQueryShape

`func (o *QueryStatsSummary) HasQueryShape() bool`

HasQueryShape returns a boolean if a field has been set.

### SetQueryShapeNil

`func (o *QueryStatsSummary) SetQueryShapeNil()`

SetQueryShapeNil sets QueryShape to an explicit JSON null when marshaled, overriding any value previously set with SetQueryShape. Calling SetQueryShape again clears the null override.

### GetQueryShapeHash

`func (o *QueryStatsSummary) GetQueryShapeHash() string`

GetQueryShapeHash returns the QueryShapeHash field if non-nil, zero value otherwise.

### GetQueryShapeHashOk

`func (o *QueryStatsSummary) GetQueryShapeHashOk() (*string, bool)`

GetQueryShapeHashOk returns a tuple with the QueryShapeHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueryShapeHash

`func (o *QueryStatsSummary) SetQueryShapeHash(v string)`

SetQueryShapeHash sets QueryShapeHash field to given value.

### HasQueryShapeHash

`func (o *QueryStatsSummary) HasQueryShapeHash() bool`

HasQueryShapeHash returns a boolean if a field has been set.

### SetQueryShapeHashNil

`func (o *QueryStatsSummary) SetQueryShapeHashNil()`

SetQueryShapeHashNil sets QueryShapeHash to an explicit JSON null when marshaled, overriding any value previously set with SetQueryShapeHash. Calling SetQueryShapeHash again clears the null override.

### GetSystemQuery

`func (o *QueryStatsSummary) GetSystemQuery() bool`

GetSystemQuery returns the SystemQuery field if non-nil, zero value otherwise.

### GetSystemQueryOk

`func (o *QueryStatsSummary) GetSystemQueryOk() (*bool, bool)`

GetSystemQueryOk returns a tuple with the SystemQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemQuery

`func (o *QueryStatsSummary) SetSystemQuery(v bool)`

SetSystemQuery sets SystemQuery field to given value.

### HasSystemQuery

`func (o *QueryStatsSummary) HasSystemQuery() bool`

HasSystemQuery returns a boolean if a field has been set.

### SetSystemQueryNil

`func (o *QueryStatsSummary) SetSystemQueryNil()`

SetSystemQueryNil sets SystemQuery to an explicit JSON null when marshaled, overriding any value previously set with SetSystemQuery. Calling SetSystemQuery again clears the null override.

### GetTotalTimeToResponseMicros

`func (o *QueryStatsSummary) GetTotalTimeToResponseMicros() float64`

GetTotalTimeToResponseMicros returns the TotalTimeToResponseMicros field if non-nil, zero value otherwise.

### GetTotalTimeToResponseMicrosOk

`func (o *QueryStatsSummary) GetTotalTimeToResponseMicrosOk() (*float64, bool)`

GetTotalTimeToResponseMicrosOk returns a tuple with the TotalTimeToResponseMicros field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalTimeToResponseMicros

`func (o *QueryStatsSummary) SetTotalTimeToResponseMicros(v float64)`

SetTotalTimeToResponseMicros sets TotalTimeToResponseMicros field to given value.

### HasTotalTimeToResponseMicros

`func (o *QueryStatsSummary) HasTotalTimeToResponseMicros() bool`

HasTotalTimeToResponseMicros returns a boolean if a field has been set.

### SetTotalTimeToResponseMicrosNil

`func (o *QueryStatsSummary) SetTotalTimeToResponseMicrosNil()`

SetTotalTimeToResponseMicrosNil sets TotalTimeToResponseMicros to an explicit JSON null when marshaled, overriding any value previously set with SetTotalTimeToResponseMicros. Calling SetTotalTimeToResponseMicros again clears the null override.

### GetTotalWorkingMillis

`func (o *QueryStatsSummary) GetTotalWorkingMillis() float64`

GetTotalWorkingMillis returns the TotalWorkingMillis field if non-nil, zero value otherwise.

### GetTotalWorkingMillisOk

`func (o *QueryStatsSummary) GetTotalWorkingMillisOk() (*float64, bool)`

GetTotalWorkingMillisOk returns a tuple with the TotalWorkingMillis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalWorkingMillis

`func (o *QueryStatsSummary) SetTotalWorkingMillis(v float64)`

SetTotalWorkingMillis sets TotalWorkingMillis field to given value.

### HasTotalWorkingMillis

`func (o *QueryStatsSummary) HasTotalWorkingMillis() bool`

HasTotalWorkingMillis returns a boolean if a field has been set.

### SetTotalWorkingMillisNil

`func (o *QueryStatsSummary) SetTotalWorkingMillisNil()`

SetTotalWorkingMillisNil sets TotalWorkingMillis to an explicit JSON null when marshaled, overriding any value previously set with SetTotalWorkingMillis. Calling SetTotalWorkingMillis again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


