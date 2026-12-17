# DatabasePrivilegeAction

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | **string** | Human-readable label that identifies the privilege action. Possible values are &#x60;FIND&#x60;, &#x60;INSERT&#x60;, &#x60;REMOVE&#x60;, &#x60;UPDATE&#x60;, &#x60;BYPASS_DOCUMENT_VALIDATION&#x60;, &#x60;USE_UUID&#x60;, &#x60;KILL_OP&#x60;, &#x60;BYPASS_DEFAULT_MAX_TIME_MS&#x60;, &#x60;CREATE_COLLECTION&#x60;, &#x60;CREATE_INDEX&#x60;, &#x60;DROP_COLLECTION&#x60;, &#x60;ENABLE_PROFILER&#x60;, &#x60;KILL_ANY_CURSOR&#x60;, &#x60;ANALYZE&#x60;, &#x60;CHANGE_STREAM&#x60;, &#x60;COLL_MOD&#x60;, &#x60;COMPACT&#x60;, &#x60;CONVERT_TO_CAPPED&#x60;, &#x60;DROP_DATABASE&#x60;, &#x60;DROP_INDEX&#x60;, &#x60;RE_INDEX&#x60;, &#x60;RENAME_COLLECTION_SAME_DB&#x60;, &#x60;SET_USER_WRITE_BLOCK&#x60;, &#x60;BYPASS_USER_WRITE_BLOCK&#x60;, &#x60;LIST_SESSIONS&#x60;, &#x60;KILL_ANY_SESSION&#x60;, &#x60;COLL_STATS&#x60;, &#x60;CONN_POOL_STATS&#x60;, &#x60;DB_HASH&#x60;, &#x60;DB_STATS&#x60;, &#x60;GET_CMD_LINE_OPTS&#x60;, &#x60;GET_LOG&#x60;, &#x60;GET_PARAMETER&#x60;, &#x60;GET_SHARD_MAP&#x60;, &#x60;HOST_INFO&#x60;, &#x60;IN_PROG&#x60;, &#x60;LIST_DATABASES&#x60;, &#x60;LIST_COLLECTIONS&#x60;, &#x60;LIST_INDEXES&#x60;, &#x60;LIST_SHARDS&#x60;, &#x60;NET_STAT&#x60;, &#x60;REPL_SET_GET_CONFIG&#x60;, &#x60;REPL_SET_GET_STATUS&#x60;, &#x60;SERVER_STATUS&#x60;, &#x60;VALIDATE&#x60;, &#x60;SHARDING_STATE&#x60;, &#x60;TOP&#x60;, &#x60;SQL_GET_SCHEMA&#x60;, &#x60;SQL_SET_SCHEMA&#x60;, &#x60;VIEW_ALL_HISTORY&#x60;, &#x60;OUT_TO_S3&#x60;, &#x60;OUT_TO_AZURE&#x60;, &#x60;OUT_TO_GCS&#x60;, &#x60;STORAGE_GET_CONFIG&#x60;, &#x60;STORAGE_SET_CONFIG&#x60;, &#x60;FLUSH_ROUTER_CONFIG&#x60;, &#x60;ENABLE_SHARDING&#x60;, &#x60;CHECK_METADATA_CONSISTENCY&#x60;, &#x60;MOVE_CHUNK&#x60;, &#x60;SPLIT_CHUNK&#x60;, &#x60;ANALYZE_SHARD_KEY&#x60;, &#x60;REFINE_COLLECTION_SHARD_KEY&#x60;, &#x60;CLEAR_JUMBO_FLAG&#x60;, &#x60;RESHARD_COLLECTION&#x60;, &#x60;SHARDED_DATA_DISTRIBUTION&#x60;, &#x60;GET_STREAM_PROCESSOR&#x60;, &#x60;CREATE_STREAM_PROCESSOR&#x60;, &#x60;PROCESS_STREAM_PROCESSOR&#x60;, &#x60;MODIFY_STREAM_PROCESSOR&#x60;, &#x60;START_STREAM_PROCESSOR&#x60;, &#x60;STOP_STREAM_PROCESSOR&#x60;, &#x60;DROP_STREAM_PROCESSOR&#x60;, &#x60;SAMPLE_STREAM_PROCESSOR&#x60;, &#x60;LIST_STREAM_PROCESSORS&#x60;, &#x60;LIST_CONNECTIONS&#x60;, &#x60;STREAM_PROCESSOR_STATS&#x60;, &#x60;CREATE_SEARCH_INDEX&#x60;, &#x60;DROP_SEARCH_INDEX&#x60;, &#x60;LIST_SEARCH_INDEXES&#x60;, and &#x60;UPDATE_SEARCH_INDEX&#x60;. | 
**Resources** | [**[]DatabasePermittedNamespaceResource**](DatabasePermittedNamespaceResource.md) | List of resources on which you grant the action. | 

## Methods

### NewDatabasePrivilegeAction

`func NewDatabasePrivilegeAction(action string, resources []DatabasePermittedNamespaceResource, ) *DatabasePrivilegeAction`

NewDatabasePrivilegeAction instantiates a new DatabasePrivilegeAction object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDatabasePrivilegeActionWithDefaults

`func NewDatabasePrivilegeActionWithDefaults() *DatabasePrivilegeAction`

NewDatabasePrivilegeActionWithDefaults instantiates a new DatabasePrivilegeAction object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *DatabasePrivilegeAction) GetAction() string`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *DatabasePrivilegeAction) GetActionOk() (*string, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *DatabasePrivilegeAction) SetAction(v string)`

SetAction sets Action field to given value.

### GetResources

`func (o *DatabasePrivilegeAction) GetResources() []DatabasePermittedNamespaceResource`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *DatabasePrivilegeAction) GetResourcesOk() (*[]DatabasePermittedNamespaceResource, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *DatabasePrivilegeAction) SetResources(v []DatabasePermittedNamespaceResource)`

SetResources sets Resources field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


