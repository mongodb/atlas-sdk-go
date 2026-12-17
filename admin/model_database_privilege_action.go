// Code based on the AtlasAPI V2 OpenAPI file

package admin

// DatabasePrivilegeAction Privilege action that the role grants.
type DatabasePrivilegeAction struct {
	// Human-readable label that identifies the privilege action. Possible values are `FIND`, `INSERT`, `REMOVE`, `UPDATE`, `BYPASS_DOCUMENT_VALIDATION`, `USE_UUID`, `KILL_OP`, `BYPASS_DEFAULT_MAX_TIME_MS`, `CREATE_COLLECTION`, `CREATE_INDEX`, `DROP_COLLECTION`, `ENABLE_PROFILER`, `KILL_ANY_CURSOR`, `ANALYZE`, `CHANGE_STREAM`, `COLL_MOD`, `COMPACT`, `CONVERT_TO_CAPPED`, `DROP_DATABASE`, `DROP_INDEX`, `RE_INDEX`, `RENAME_COLLECTION_SAME_DB`, `SET_USER_WRITE_BLOCK`, `BYPASS_USER_WRITE_BLOCK`, `LIST_SESSIONS`, `KILL_ANY_SESSION`, `COLL_STATS`, `CONN_POOL_STATS`, `DB_HASH`, `DB_STATS`, `GET_CMD_LINE_OPTS`, `GET_LOG`, `GET_PARAMETER`, `GET_SHARD_MAP`, `HOST_INFO`, `IN_PROG`, `LIST_DATABASES`, `LIST_COLLECTIONS`, `LIST_INDEXES`, `LIST_SHARDS`, `NET_STAT`, `REPL_SET_GET_CONFIG`, `REPL_SET_GET_STATUS`, `SERVER_STATUS`, `VALIDATE`, `SHARDING_STATE`, `TOP`, `SQL_GET_SCHEMA`, `SQL_SET_SCHEMA`, `VIEW_ALL_HISTORY`, `OUT_TO_S3`, `OUT_TO_AZURE`, `OUT_TO_GCS`, `STORAGE_GET_CONFIG`, `STORAGE_SET_CONFIG`, `FLUSH_ROUTER_CONFIG`, `ENABLE_SHARDING`, `CHECK_METADATA_CONSISTENCY`, `MOVE_CHUNK`, `SPLIT_CHUNK`, `ANALYZE_SHARD_KEY`, `REFINE_COLLECTION_SHARD_KEY`, `CLEAR_JUMBO_FLAG`, `RESHARD_COLLECTION`, `SHARDED_DATA_DISTRIBUTION`, `GET_STREAM_PROCESSOR`, `CREATE_STREAM_PROCESSOR`, `PROCESS_STREAM_PROCESSOR`, `MODIFY_STREAM_PROCESSOR`, `START_STREAM_PROCESSOR`, `STOP_STREAM_PROCESSOR`, `DROP_STREAM_PROCESSOR`, `SAMPLE_STREAM_PROCESSOR`, `LIST_STREAM_PROCESSORS`, `LIST_CONNECTIONS`, `STREAM_PROCESSOR_STATS`, `CREATE_SEARCH_INDEX`, `DROP_SEARCH_INDEX`, `LIST_SEARCH_INDEXES`, and `UPDATE_SEARCH_INDEX`.
	Action string `json:"action"`
	// List of resources on which you grant the action.
	Resources []DatabasePermittedNamespaceResource `json:"resources"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o DatabasePrivilegeAction) MarshalJSON() ([]byte, error) {
	type noMethod DatabasePrivilegeAction
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewDatabasePrivilegeAction instantiates a new DatabasePrivilegeAction object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDatabasePrivilegeAction(action string, resources []DatabasePermittedNamespaceResource) *DatabasePrivilegeAction {
	this := DatabasePrivilegeAction{}
	this.Action = action
	this.Resources = resources
	return &this
}

// NewDatabasePrivilegeActionWithDefaults instantiates a new DatabasePrivilegeAction object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDatabasePrivilegeActionWithDefaults() *DatabasePrivilegeAction {
	this := DatabasePrivilegeAction{}
	return &this
}

// GetAction returns the Action field value
func (o *DatabasePrivilegeAction) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetActionOk returns a tuple with the Action field value
// and a boolean to check if the value has been set.
func (o *DatabasePrivilegeAction) GetActionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Action, true
}

// SetAction sets field value
func (o *DatabasePrivilegeAction) SetAction(v string) {
	o.Action = v
}

// GetResources returns the Resources field value
func (o *DatabasePrivilegeAction) GetResources() []DatabasePermittedNamespaceResource {
	if o == nil {
		var ret []DatabasePermittedNamespaceResource
		return ret
	}

	return o.Resources
}

// GetResourcesOk returns a tuple with the Resources field value
// and a boolean to check if the value has been set.
func (o *DatabasePrivilegeAction) GetResourcesOk() (*[]DatabasePermittedNamespaceResource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Resources, true
}

// SetResources sets field value
func (o *DatabasePrivilegeAction) SetResources(v []DatabasePermittedNamespaceResource) {
	o.Resources = v
}
