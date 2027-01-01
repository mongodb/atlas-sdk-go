// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// AlertViewForNdsGroup struct for AlertViewForNdsGroup
type AlertViewForNdsGroup struct {
	// Date and time until which this alert has been acknowledged. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter if a MongoDB User previously acknowledged this alert.  - To acknowledge this alert forever, set the parameter value to 100 years in the future.  - To unacknowledge a previously acknowledged alert, do not set this parameter value.
	AcknowledgedUntil *time.Time `json:"acknowledgedUntil,omitempty"`
	// Comment that a MongoDB Cloud user submitted when acknowledging the alert.
	AcknowledgementComment *string `json:"acknowledgementComment,omitempty"`
	// MongoDB Cloud username of the person who acknowledged the alert. The response returns this parameter if a MongoDB Cloud user previously acknowledged this alert.
	// Read only field.
	AcknowledgingUsername *string `json:"acknowledgingUsername,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the alert configuration that sets this alert.
	// Read only field.
	AlertConfigId *string `json:"alertConfigId,omitempty"`
	// Date and time when MongoDB Cloud created this alert. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	Created *time.Time `json:"created,omitempty"`
	// Incident that triggered this alert. Possible values are `CREDIT_CARD_ABOUT_TO_EXPIRE`, `PENDING_INVOICE_OVER_THRESHOLD`, `DAILY_BILL_OVER_THRESHOLD`, `DAILY_BILLING_CHANGE_OVER_THRESHOLD`, `WEEKLY_BILLING_CHANGE_OVER_THRESHOLD`, `MONTHLY_BILLING_CHANGE_OVER_THRESHOLD`, `CPS_SNAPSHOT_STARTED`, `CPS_SNAPSHOT_SUCCESSFUL`, `CPS_SNAPSHOT_FAILED`, `CPS_CONCURRENT_SNAPSHOT_FAILED_WILL_RETRY`, `CPS_SNAPSHOT_BEHIND`, `CPS_COPY_SNAPSHOT_STARTED`, `CPS_COPY_SNAPSHOT_FAILED`, `CPS_COPY_SNAPSHOT_FAILED_WILL_RETRY`, `CPS_COPY_SNAPSHOT_SUCCESSFUL`, `CPS_PREV_SNAPSHOT_OLD`, `CPS_SNAPSHOT_FALLBACK_SUCCESSFUL`, `CPS_SNAPSHOT_FALLBACK_FAILED`, `CPS_RESTORE_SUCCESSFUL`, `CPS_EXPORT_SUCCESSFUL`, `CPS_RESTORE_FAILED`, `CPS_EXPORT_FAILED`, `CPS_COLLECTION_RESTORE_SUCCESSFUL`, `CPS_COLLECTION_RESTORE_FAILED`, `CPS_COLLECTION_RESTORE_PARTIAL_SUCCESS`, `CPS_COLLECTION_RESTORE_CANCELED`, `CPS_AUTO_EXPORT_FAILED`, `CPS_SNAPSHOT_DOWNLOAD_REQUEST_FAILED`, `CPS_OPLOG_BEHIND`, `CPS_OPLOG_CAUGHT_UP`, `AWS_ENCRYPTION_KEY_NEEDS_ROTATION`, `AZURE_ENCRYPTION_KEY_NEEDS_ROTATION`, `GCP_ENCRYPTION_KEY_NEEDS_ROTATION`, `AWS_ENCRYPTION_KEY_INVALID`, `AZURE_ENCRYPTION_KEY_INVALID`, `GCP_ENCRYPTION_KEY_INVALID`, `FTS_INDEX_DELETION_FAILED`, `FTS_INDEX_BUILD_COMPLETE`, `FTS_INDEX_BUILD_FAILED`, `FTS_INDEX_CLEANED_UP`, `FTS_INDEX_STALE`, `FTS_INDEXES_RESTORE_FAILED`, `FTS_INDEXES_SYNONYM_MAPPING_INVALID`, `PROJECT_OPERATIONS_CONTACT_MODIFIED`, `SEARCH_AUTO_MIGRATION_ADVISORY`, `SEARCH_AUTO_MIGRATION_STARTED`, `SEARCH_AUTO_MIGRATION_FAILED`, `SEARCH_COMPUTE_AUTO_SCALE_INITIATED`, `SEARCH_COMPUTE_AUTO_SCALE_MAX_TIER_FAIL`, `SEARCH_COMPUTE_AUTO_SCALE_HEAP_BLOCKED`, `USERS_WITHOUT_MULTI_FACTOR_AUTH`, `ENCRYPTION_AT_REST_KMS_NETWORK_ACCESS_DENIED`, `ENCRYPTION_AT_REST_CONFIG_NO_LONGER_VALID`, `GROUP_SERVICE_ACCOUNT_SECRETS_EXPIRING`, `GROUP_SERVICE_ACCOUNT_SECRETS_EXPIRED`, `ACTIVE_LEGACY_TLS_CONNECTIONS`, `WEBHOOK_TEMPLATE_RENDER_FAILED`, `ENCRYPTION_AT_REST_CONFIG_UPDATE_STALLED`, `MONGOTUNE_ALERT`, `CLUSTER_INSTANCE_STOP_START`, `CLUSTER_INSTANCE_RESYNC_REQUESTED`, `CLUSTER_INSTANCE_UPDATE_REQUESTED`, `SAMPLE_DATASET_LOAD_REQUESTED`, `TENANT_UPGRADE_TO_SERVERLESS_SUCCESSFUL`, `TENANT_UPGRADE_TO_SERVERLESS_FAILED`, `NETWORK_PERMISSION_ENTRY_ADDED`, `NETWORK_PERMISSION_ENTRY_REMOVED`, `NETWORK_PERMISSION_ENTRY_UPDATED`, `CLUSTER_BLOCK_WRITE`, `CLUSTER_UNBLOCK_WRITE`, `LOG_STREAMING_EXPORT_FAILED_NONRETRYABLE`, `LOG_STREAMING_EXPORT_FAILED_RETRIES_EXHAUSTED`, `LOG_STREAMING_REPLAY_FAILED`, `LOG_STREAMING_EVENT_BACKFILL_SUCCEEDED`, `LOG_STREAMING_EVENT_BACKFILL_FAILED`, `MAINTENANCE_IN_ADVANCED`, `MAINTENANCE_AUTO_DEFERRED`, `MAINTENANCE_STARTED`, `MAINTENANCE_COMPLETED`, `MAINTENANCE_NO_LONGER_NEEDED`, `NDS_X509_USER_AUTHENTICATION_CUSTOMER_CA_EXPIRATION_CHECK`, `NDS_X509_USER_AUTHENTICATION_CUSTOMER_CRL_EXPIRATION_CHECK`, `NDS_X509_USER_AUTHENTICATION_MANAGED_USER_CERTS_EXPIRATION_CHECK`, `ONLINE_ARCHIVE_INSUFFICIENT_INDEXES_CHECK`, `ONLINE_ARCHIVE_MAX_CONSECUTIVE_OFFLOAD_WINDOWS_CHECK`, `OUTSIDE_SERVERLESS_METRIC_THRESHOLD`, `OUTSIDE_FLEX_METRIC_THRESHOLD`, `JOINED_GROUP`, `REMOVED_FROM_GROUP`, `USER_ROLES_CHANGED_AUDIT`, `TAGS_MODIFIED`, `CLUSTER_TAGS_MODIFIED`, `GROUP_TAGS_MODIFIED`, `STREAM_PROCESSOR_STATE_IS_FAILED`, `STREAM_PROCESSOR_AUTOSCALE_INITIATED`, `OUTSIDE_STREAM_PROCESSOR_METRIC_THRESHOLD`, `COMPUTE_AUTO_SCALE_INITIATED_BASE`, `COMPUTE_AUTO_SCALE_INITIATED_ANALYTICS`, `COMPUTE_AUTO_SCALE_SCALE_DOWN_FAIL_BASE`, `COMPUTE_AUTO_SCALE_SCALE_DOWN_FAIL_ANALYTICS`, `COMPUTE_AUTO_SCALE_MAX_INSTANCE_SIZE_FAIL_BASE`, `COMPUTE_AUTO_SCALE_MAX_INSTANCE_SIZE_FAIL_ANALYTICS`, `COMPUTE_AUTO_SCALE_OPLOG_FAIL_BASE`, `COMPUTE_AUTO_SCALE_OPLOG_FAIL_ANALYTICS`, `COMPUTE_AUTO_SCALE_CAPACITY_CONSTRAINT_FAIL_BASE`, `COMPUTE_AUTO_SCALE_CAPACITY_CONSTRAINT_FAIL_ANALYTICS`, `DISK_AUTO_SCALE_INITIATED`, `DISK_AUTO_SCALE_MAX_DISK_SIZE_FAIL`, `DISK_AUTO_SCALE_OPLOG_FAIL`, `COMPUTE_AUTO_SCALE_DOWNSCALE_SKIPPED_FALLBACK_BASE`, `COMPUTE_AUTO_SCALE_DOWNSCALE_SKIPPED_FALLBACK_ANALYTICS`, `CLUSTER_AUTO_SHARDING_INITIATED`, `CLUSTER_RESHARDING_COMPLETED`, `PREDICTIVE_COMPUTE_AUTO_SCALE_INITIATED_BASE`, `PREDICTIVE_COMPUTE_AUTO_SCALE_MAX_INSTANCE_SIZE_FAIL_BASE`, `PREDICTIVE_COMPUTE_AUTO_SCALE_OPLOG_FAIL_BASE`, `PREDICTIVE_COMPUTE_AUTO_SCALE_CAPACITY_CONSTRAINT_FAIL_BASE`, `CPS_DATA_PROTECTION_ENABLE_REQUESTED`, `CPS_DATA_PROTECTION_ENABLED`, `CPS_DATA_PROTECTION_UPDATE_REQUESTED`, `CPS_DATA_PROTECTION_UPDATED`, `CPS_DATA_PROTECTION_DISABLE_REQUESTED`, `CPS_DATA_PROTECTION_DISABLED`, `CPS_DATA_PROTECTION_APPROVED_FOR_DISABLEMENT`, `RESOURCE_POLICY_VIOLATED`, `HOST_DOWN`, `HOST_HAS_INDEX_SUGGESTIONS`, `HOST_MONGOT_CRASHING_OOM`, `HOST_MONGOT_STOP_REPLICATION`, `HOST_MONGOT_APPROACHING_STOP_REPLICATION`, `HOST_MONGOT_PAUSE_INITIAL_SYNC`, `HOST_SEARCH_NODE_INDEX_FAILED`, `HOST_SEARCH_PROCESS_THROTTLING`, `HOST_SEARCH_PAGE_FAULTING`, `HOST_EXTERNAL_LOG_SINK_EXPORT_DOWN`, `HOST_EXTERNAL_LOG_SINK_DROPPING_RECORDS`, `HOST_EXTERNAL_LOG_SINK_STOPPED_DROPPING_RECORDS`, `HOST_NOT_ENOUGH_DISK_SPACE`, `SSH_KEY_NDS_HOST_ACCESS_REQUESTED`, `SSH_KEY_NDS_HOST_ACCESS_REFRESHED`, `PUSH_BASED_LOG_EXPORT_STOPPED`, `PUSH_BASED_LOG_EXPORT_DROPPED_LOG`, `HOST_VERSION_BEHIND`, `VERSION_BEHIND`, `HOST_EXPOSED`, `HOST_SSL_CERTIFICATE_STALE`, `HOST_SECURITY_CHECKUP_NOT_MET`, `ALERT_HOST_SSH_SESSION_STARTED`, `PROFILER_CONFIGURED_TOO_WIDELY`, `PROACTIVE_REMEDIATION_NEEDED`, `SCHEDULED_SCALE_TRIGGERED`, `SCHEDULED_SCALE_SKIPPED`, `SCHEDULED_SCALE_INVALID`, `STREAMS_PRIVATE_LINK_ENDPOINT_UNUSED_FIRST_WARNING`, `STREAMS_PRIVATE_LINK_ENDPOINT_UNUSED_SECOND_WARNING`, and `STREAMS_PRIVATE_LINK_ENDPOINT_UNUSED_DELETED`.
	// Read only field.
	EventTypeName *string `json:"eventTypeName,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the project that owns this alert.
	// Read only field.
	GroupId *string `json:"groupId,omitempty"`
	// Unique 24-hexadecimal digit string that identifies this alert.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// Date and time that any notifications were last sent for this alert. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter if MongoDB Cloud has sent notifications for this alert.
	// Read only field.
	LastNotified *time.Time `json:"lastNotified,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]Link `json:"links,omitempty"`
	// Unique 24-hexadecimal character string that identifies the organization that owns the project to which this alert applies.
	// Read only field.
	OrgId *string `json:"orgId,omitempty"`
	// Date and time that this alert changed to `\"status\" : \"CLOSED\"`. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter once `\"status\" : \"CLOSED\"`.
	// Read only field.
	Resolved *time.Time `json:"resolved,omitempty"`
	// Severity of the event. Possible values are `INFO`, `WARNING`, `ERROR`, and `CRITICAL`.
	// Read only field.
	Severity *string `json:"severity,omitempty"`
	// State of this alert at the time you requested its details. TRACKING indicates the alert condition exists but has not persisted for the minimum notification delay. OPEN indicates the alert condition currently exists. CLOSED indicates the alert condition has been resolved. Possible values are `CANCELLED`, `CLOSED`, `OPEN`, and `TRACKING`.
	// Read only field.
	Status *string `json:"status,omitempty"`
	// Date and time when someone last updated this alert. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	Updated *time.Time `json:"updated,omitempty"`
	// Human-readable label that identifies the cluster to which this alert applies. This resource returns this parameter for alerts of events impacting backups, replica sets, or sharded clusters.
	// Read only field.
	ClusterName *string `json:"clusterName,omitempty"`
	// Hostname and port of the host to which this alert applies. The resource returns this parameter for alerts of events impacting hosts or replica sets.
	// Read only field.
	HostnameAndPort *string `json:"hostnameAndPort,omitempty"`
	// Name of the replica set to which this alert applies. The response returns this parameter for alerts of events impacting backups, hosts, or replica sets.
	// Read only field.
	ReplicaSetName *string            `json:"replicaSetName,omitempty"`
	CurrentValue   *NumberMetricValue `json:"currentValue,omitempty"`
	// Name of the metric against which Atlas checks the configured `metricThreshold.threshold`.  To learn more about the available metrics, see <a href=\"https://www.mongodb.com/docs/atlas/reference/alert-host-metrics/#std-label-measurement-types\" target=\"_blank\">Host Metrics</a>.  **NOTE**: If you set `eventTypeName` to `OUTSIDE_SERVERLESS_METRIC_THRESHOLD`, you can specify only metrics available for serverless. To learn more, see <a href=\"https://dochub.mongodb.org/core/alert-config-serverless-measurements\" target=\"_blank\">Serverless Measurements</a>.
	// Read only field.
	MetricName *string `json:"metricName,omitempty"`
	// List of unique 24-hexadecimal character strings that identify the replica set members that are not in PRIMARY nor SECONDARY state.
	// Read only field.
	NonRunningHostIds *[]string `json:"nonRunningHostIds,omitempty"`
	// Unique 24-hexadecimal character string that identifies the parent cluster to which this alert applies. The parent cluster contains the sharded nodes. MongoDB Cloud returns this parameter only for alerts of events impacting sharded clusters.
	// Read only field.
	ParentClusterId *string `json:"parentClusterId,omitempty"`
	// The name of the Stream Processing Workspace to which this alert applies. The resource returns this parameter for alerts of events impacting Stream Processing Workspaces.
	// Read only field.
	InstanceName *string `json:"instanceName,omitempty"`
	// The error message associated with the Stream Processor to which this alert applies.
	// Read only field.
	ProcessorErrorMsg *string `json:"processorErrorMsg,omitempty"`
	// The name of the Stream Processor to which this alert applies. The resource returns this parameter for alerts of events impacting Stream Processors.
	// Read only field.
	ProcessorName *string `json:"processorName,omitempty"`
	// The state of the Stream Processor to which this alert applies. The resource returns this parameter for alerts of events impacting Stream Processors.
	// Read only field.
	ProcessorState *string `json:"processorState,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o AlertViewForNdsGroup) MarshalJSON() ([]byte, error) {
	type noMethod AlertViewForNdsGroup
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewAlertViewForNdsGroup instantiates a new AlertViewForNdsGroup object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewAlertViewForNdsGroup() *AlertViewForNdsGroup {
	this := AlertViewForNdsGroup{}
	return &this
}

// NewAlertViewForNdsGroupWithDefaults instantiates a new AlertViewForNdsGroup object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewAlertViewForNdsGroupWithDefaults() *AlertViewForNdsGroup {
	this := AlertViewForNdsGroup{}
	return &this
}

// GetAcknowledgedUntil returns the AcknowledgedUntil field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetAcknowledgedUntil() time.Time {
	if o == nil || IsNil(o.AcknowledgedUntil) {
		var ret time.Time
		return ret
	}
	return *o.AcknowledgedUntil
}

// GetAcknowledgedUntilOk returns a tuple with the AcknowledgedUntil field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetAcknowledgedUntilOk() (*time.Time, bool) {
	if o == nil || IsNil(o.AcknowledgedUntil) {
		return nil, false
	}

	return o.AcknowledgedUntil, true
}

// HasAcknowledgedUntil returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasAcknowledgedUntil() bool {
	if o != nil && !IsNil(o.AcknowledgedUntil) {
		return true
	}

	return false
}

// SetAcknowledgedUntil gets a reference to the given time.Time and assigns it to the AcknowledgedUntil field.
func (o *AlertViewForNdsGroup) SetAcknowledgedUntil(v time.Time) {
	o.AcknowledgedUntil = &v
	o.NullFields = removeNullField(o.NullFields, "AcknowledgedUntil")
}

// SetAcknowledgedUntilNil sets AcknowledgedUntil to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetAcknowledgedUntilNil() {
	o.AcknowledgedUntil = nil
	o.NullFields = addNullField(o.NullFields, "AcknowledgedUntil")
}

// GetAcknowledgementComment returns the AcknowledgementComment field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetAcknowledgementComment() string {
	if o == nil || IsNil(o.AcknowledgementComment) {
		var ret string
		return ret
	}
	return *o.AcknowledgementComment
}

// GetAcknowledgementCommentOk returns a tuple with the AcknowledgementComment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetAcknowledgementCommentOk() (*string, bool) {
	if o == nil || IsNil(o.AcknowledgementComment) {
		return nil, false
	}

	return o.AcknowledgementComment, true
}

// HasAcknowledgementComment returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasAcknowledgementComment() bool {
	if o != nil && !IsNil(o.AcknowledgementComment) {
		return true
	}

	return false
}

// SetAcknowledgementComment gets a reference to the given string and assigns it to the AcknowledgementComment field.
func (o *AlertViewForNdsGroup) SetAcknowledgementComment(v string) {
	o.AcknowledgementComment = &v
	o.NullFields = removeNullField(o.NullFields, "AcknowledgementComment")
}

// SetAcknowledgementCommentNil sets AcknowledgementComment to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetAcknowledgementCommentNil() {
	o.AcknowledgementComment = nil
	o.NullFields = addNullField(o.NullFields, "AcknowledgementComment")
}

// GetAcknowledgingUsername returns the AcknowledgingUsername field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetAcknowledgingUsername() string {
	if o == nil || IsNil(o.AcknowledgingUsername) {
		var ret string
		return ret
	}
	return *o.AcknowledgingUsername
}

// GetAcknowledgingUsernameOk returns a tuple with the AcknowledgingUsername field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetAcknowledgingUsernameOk() (*string, bool) {
	if o == nil || IsNil(o.AcknowledgingUsername) {
		return nil, false
	}

	return o.AcknowledgingUsername, true
}

// HasAcknowledgingUsername returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasAcknowledgingUsername() bool {
	if o != nil && !IsNil(o.AcknowledgingUsername) {
		return true
	}

	return false
}

// SetAcknowledgingUsername gets a reference to the given string and assigns it to the AcknowledgingUsername field.
func (o *AlertViewForNdsGroup) SetAcknowledgingUsername(v string) {
	o.AcknowledgingUsername = &v
	o.NullFields = removeNullField(o.NullFields, "AcknowledgingUsername")
}

// SetAcknowledgingUsernameNil sets AcknowledgingUsername to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetAcknowledgingUsernameNil() {
	o.AcknowledgingUsername = nil
	o.NullFields = addNullField(o.NullFields, "AcknowledgingUsername")
}

// GetAlertConfigId returns the AlertConfigId field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetAlertConfigId() string {
	if o == nil || IsNil(o.AlertConfigId) {
		var ret string
		return ret
	}
	return *o.AlertConfigId
}

// GetAlertConfigIdOk returns a tuple with the AlertConfigId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetAlertConfigIdOk() (*string, bool) {
	if o == nil || IsNil(o.AlertConfigId) {
		return nil, false
	}

	return o.AlertConfigId, true
}

// HasAlertConfigId returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasAlertConfigId() bool {
	if o != nil && !IsNil(o.AlertConfigId) {
		return true
	}

	return false
}

// SetAlertConfigId gets a reference to the given string and assigns it to the AlertConfigId field.
func (o *AlertViewForNdsGroup) SetAlertConfigId(v string) {
	o.AlertConfigId = &v
	o.NullFields = removeNullField(o.NullFields, "AlertConfigId")
}

// SetAlertConfigIdNil sets AlertConfigId to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetAlertConfigIdNil() {
	o.AlertConfigId = nil
	o.NullFields = addNullField(o.NullFields, "AlertConfigId")
}

// GetCreated returns the Created field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetCreated() time.Time {
	if o == nil || IsNil(o.Created) {
		var ret time.Time
		return ret
	}
	return *o.Created
}

// GetCreatedOk returns a tuple with the Created field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetCreatedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.Created) {
		return nil, false
	}

	return o.Created, true
}

// HasCreated returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasCreated() bool {
	if o != nil && !IsNil(o.Created) {
		return true
	}

	return false
}

// SetCreated gets a reference to the given time.Time and assigns it to the Created field.
func (o *AlertViewForNdsGroup) SetCreated(v time.Time) {
	o.Created = &v
	o.NullFields = removeNullField(o.NullFields, "Created")
}

// SetCreatedNil sets Created to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetCreatedNil() {
	o.Created = nil
	o.NullFields = addNullField(o.NullFields, "Created")
}

// GetEventTypeName returns the EventTypeName field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetEventTypeName() string {
	if o == nil || IsNil(o.EventTypeName) {
		var ret string
		return ret
	}
	return *o.EventTypeName
}

// GetEventTypeNameOk returns a tuple with the EventTypeName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetEventTypeNameOk() (*string, bool) {
	if o == nil || IsNil(o.EventTypeName) {
		return nil, false
	}

	return o.EventTypeName, true
}

// HasEventTypeName returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasEventTypeName() bool {
	if o != nil && !IsNil(o.EventTypeName) {
		return true
	}

	return false
}

// SetEventTypeName gets a reference to the given string and assigns it to the EventTypeName field.
func (o *AlertViewForNdsGroup) SetEventTypeName(v string) {
	o.EventTypeName = &v
	o.NullFields = removeNullField(o.NullFields, "EventTypeName")
}

// SetEventTypeNameNil sets EventTypeName to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetEventTypeNameNil() {
	o.EventTypeName = nil
	o.NullFields = addNullField(o.NullFields, "EventTypeName")
}

// GetGroupId returns the GroupId field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetGroupId() string {
	if o == nil || IsNil(o.GroupId) {
		var ret string
		return ret
	}
	return *o.GroupId
}

// GetGroupIdOk returns a tuple with the GroupId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetGroupIdOk() (*string, bool) {
	if o == nil || IsNil(o.GroupId) {
		return nil, false
	}

	return o.GroupId, true
}

// HasGroupId returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasGroupId() bool {
	if o != nil && !IsNil(o.GroupId) {
		return true
	}

	return false
}

// SetGroupId gets a reference to the given string and assigns it to the GroupId field.
func (o *AlertViewForNdsGroup) SetGroupId(v string) {
	o.GroupId = &v
	o.NullFields = removeNullField(o.NullFields, "GroupId")
}

// SetGroupIdNil sets GroupId to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetGroupIdNil() {
	o.GroupId = nil
	o.NullFields = addNullField(o.NullFields, "GroupId")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *AlertViewForNdsGroup) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetLastNotified returns the LastNotified field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetLastNotified() time.Time {
	if o == nil || IsNil(o.LastNotified) {
		var ret time.Time
		return ret
	}
	return *o.LastNotified
}

// GetLastNotifiedOk returns a tuple with the LastNotified field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetLastNotifiedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.LastNotified) {
		return nil, false
	}

	return o.LastNotified, true
}

// HasLastNotified returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasLastNotified() bool {
	if o != nil && !IsNil(o.LastNotified) {
		return true
	}

	return false
}

// SetLastNotified gets a reference to the given time.Time and assigns it to the LastNotified field.
func (o *AlertViewForNdsGroup) SetLastNotified(v time.Time) {
	o.LastNotified = &v
	o.NullFields = removeNullField(o.NullFields, "LastNotified")
}

// SetLastNotifiedNil sets LastNotified to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetLastNotifiedNil() {
	o.LastNotified = nil
	o.NullFields = addNullField(o.NullFields, "LastNotified")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *AlertViewForNdsGroup) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetOrgId returns the OrgId field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetOrgId() string {
	if o == nil || IsNil(o.OrgId) {
		var ret string
		return ret
	}
	return *o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetOrgIdOk() (*string, bool) {
	if o == nil || IsNil(o.OrgId) {
		return nil, false
	}

	return o.OrgId, true
}

// HasOrgId returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasOrgId() bool {
	if o != nil && !IsNil(o.OrgId) {
		return true
	}

	return false
}

// SetOrgId gets a reference to the given string and assigns it to the OrgId field.
func (o *AlertViewForNdsGroup) SetOrgId(v string) {
	o.OrgId = &v
	o.NullFields = removeNullField(o.NullFields, "OrgId")
}

// SetOrgIdNil sets OrgId to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetOrgIdNil() {
	o.OrgId = nil
	o.NullFields = addNullField(o.NullFields, "OrgId")
}

// GetResolved returns the Resolved field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetResolved() time.Time {
	if o == nil || IsNil(o.Resolved) {
		var ret time.Time
		return ret
	}
	return *o.Resolved
}

// GetResolvedOk returns a tuple with the Resolved field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetResolvedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.Resolved) {
		return nil, false
	}

	return o.Resolved, true
}

// HasResolved returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasResolved() bool {
	if o != nil && !IsNil(o.Resolved) {
		return true
	}

	return false
}

// SetResolved gets a reference to the given time.Time and assigns it to the Resolved field.
func (o *AlertViewForNdsGroup) SetResolved(v time.Time) {
	o.Resolved = &v
	o.NullFields = removeNullField(o.NullFields, "Resolved")
}

// SetResolvedNil sets Resolved to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetResolvedNil() {
	o.Resolved = nil
	o.NullFields = addNullField(o.NullFields, "Resolved")
}

// GetSeverity returns the Severity field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetSeverity() string {
	if o == nil || IsNil(o.Severity) {
		var ret string
		return ret
	}
	return *o.Severity
}

// GetSeverityOk returns a tuple with the Severity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetSeverityOk() (*string, bool) {
	if o == nil || IsNil(o.Severity) {
		return nil, false
	}

	return o.Severity, true
}

// HasSeverity returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasSeverity() bool {
	if o != nil && !IsNil(o.Severity) {
		return true
	}

	return false
}

// SetSeverity gets a reference to the given string and assigns it to the Severity field.
func (o *AlertViewForNdsGroup) SetSeverity(v string) {
	o.Severity = &v
	o.NullFields = removeNullField(o.NullFields, "Severity")
}

// SetSeverityNil sets Severity to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetSeverityNil() {
	o.Severity = nil
	o.NullFields = addNullField(o.NullFields, "Severity")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *AlertViewForNdsGroup) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}

// GetUpdated returns the Updated field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetUpdated() time.Time {
	if o == nil || IsNil(o.Updated) {
		var ret time.Time
		return ret
	}
	return *o.Updated
}

// GetUpdatedOk returns a tuple with the Updated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetUpdatedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.Updated) {
		return nil, false
	}

	return o.Updated, true
}

// HasUpdated returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasUpdated() bool {
	if o != nil && !IsNil(o.Updated) {
		return true
	}

	return false
}

// SetUpdated gets a reference to the given time.Time and assigns it to the Updated field.
func (o *AlertViewForNdsGroup) SetUpdated(v time.Time) {
	o.Updated = &v
	o.NullFields = removeNullField(o.NullFields, "Updated")
}

// SetUpdatedNil sets Updated to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetUpdatedNil() {
	o.Updated = nil
	o.NullFields = addNullField(o.NullFields, "Updated")
}

// GetClusterName returns the ClusterName field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetClusterName() string {
	if o == nil || IsNil(o.ClusterName) {
		var ret string
		return ret
	}
	return *o.ClusterName
}

// GetClusterNameOk returns a tuple with the ClusterName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetClusterNameOk() (*string, bool) {
	if o == nil || IsNil(o.ClusterName) {
		return nil, false
	}

	return o.ClusterName, true
}

// HasClusterName returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasClusterName() bool {
	if o != nil && !IsNil(o.ClusterName) {
		return true
	}

	return false
}

// SetClusterName gets a reference to the given string and assigns it to the ClusterName field.
func (o *AlertViewForNdsGroup) SetClusterName(v string) {
	o.ClusterName = &v
	o.NullFields = removeNullField(o.NullFields, "ClusterName")
}

// SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetClusterNameNil() {
	o.ClusterName = nil
	o.NullFields = addNullField(o.NullFields, "ClusterName")
}

// GetHostnameAndPort returns the HostnameAndPort field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetHostnameAndPort() string {
	if o == nil || IsNil(o.HostnameAndPort) {
		var ret string
		return ret
	}
	return *o.HostnameAndPort
}

// GetHostnameAndPortOk returns a tuple with the HostnameAndPort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetHostnameAndPortOk() (*string, bool) {
	if o == nil || IsNil(o.HostnameAndPort) {
		return nil, false
	}

	return o.HostnameAndPort, true
}

// HasHostnameAndPort returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasHostnameAndPort() bool {
	if o != nil && !IsNil(o.HostnameAndPort) {
		return true
	}

	return false
}

// SetHostnameAndPort gets a reference to the given string and assigns it to the HostnameAndPort field.
func (o *AlertViewForNdsGroup) SetHostnameAndPort(v string) {
	o.HostnameAndPort = &v
	o.NullFields = removeNullField(o.NullFields, "HostnameAndPort")
}

// SetHostnameAndPortNil sets HostnameAndPort to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetHostnameAndPortNil() {
	o.HostnameAndPort = nil
	o.NullFields = addNullField(o.NullFields, "HostnameAndPort")
}

// GetReplicaSetName returns the ReplicaSetName field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetReplicaSetName() string {
	if o == nil || IsNil(o.ReplicaSetName) {
		var ret string
		return ret
	}
	return *o.ReplicaSetName
}

// GetReplicaSetNameOk returns a tuple with the ReplicaSetName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetReplicaSetNameOk() (*string, bool) {
	if o == nil || IsNil(o.ReplicaSetName) {
		return nil, false
	}

	return o.ReplicaSetName, true
}

// HasReplicaSetName returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasReplicaSetName() bool {
	if o != nil && !IsNil(o.ReplicaSetName) {
		return true
	}

	return false
}

// SetReplicaSetName gets a reference to the given string and assigns it to the ReplicaSetName field.
func (o *AlertViewForNdsGroup) SetReplicaSetName(v string) {
	o.ReplicaSetName = &v
	o.NullFields = removeNullField(o.NullFields, "ReplicaSetName")
}

// SetReplicaSetNameNil sets ReplicaSetName to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetReplicaSetNameNil() {
	o.ReplicaSetName = nil
	o.NullFields = addNullField(o.NullFields, "ReplicaSetName")
}

// GetCurrentValue returns the CurrentValue field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetCurrentValue() NumberMetricValue {
	if o == nil || IsNil(o.CurrentValue) {
		var ret NumberMetricValue
		return ret
	}
	return *o.CurrentValue
}

// GetCurrentValueOk returns a tuple with the CurrentValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetCurrentValueOk() (*NumberMetricValue, bool) {
	if o == nil || IsNil(o.CurrentValue) {
		return nil, false
	}

	return o.CurrentValue, true
}

// HasCurrentValue returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasCurrentValue() bool {
	if o != nil && !IsNil(o.CurrentValue) {
		return true
	}

	return false
}

// SetCurrentValue gets a reference to the given NumberMetricValue and assigns it to the CurrentValue field.
func (o *AlertViewForNdsGroup) SetCurrentValue(v NumberMetricValue) {
	o.CurrentValue = &v
	o.NullFields = removeNullField(o.NullFields, "CurrentValue")
}

// SetCurrentValueNil sets CurrentValue to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetCurrentValueNil() {
	o.CurrentValue = nil
	o.NullFields = addNullField(o.NullFields, "CurrentValue")
}

// GetMetricName returns the MetricName field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetMetricName() string {
	if o == nil || IsNil(o.MetricName) {
		var ret string
		return ret
	}
	return *o.MetricName
}

// GetMetricNameOk returns a tuple with the MetricName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetMetricNameOk() (*string, bool) {
	if o == nil || IsNil(o.MetricName) {
		return nil, false
	}

	return o.MetricName, true
}

// HasMetricName returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasMetricName() bool {
	if o != nil && !IsNil(o.MetricName) {
		return true
	}

	return false
}

// SetMetricName gets a reference to the given string and assigns it to the MetricName field.
func (o *AlertViewForNdsGroup) SetMetricName(v string) {
	o.MetricName = &v
	o.NullFields = removeNullField(o.NullFields, "MetricName")
}

// SetMetricNameNil sets MetricName to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetMetricNameNil() {
	o.MetricName = nil
	o.NullFields = addNullField(o.NullFields, "MetricName")
}

// GetNonRunningHostIds returns the NonRunningHostIds field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetNonRunningHostIds() []string {
	if o == nil || IsNil(o.NonRunningHostIds) {
		var ret []string
		return ret
	}
	return *o.NonRunningHostIds
}

// GetNonRunningHostIdsOk returns a tuple with the NonRunningHostIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetNonRunningHostIdsOk() (*[]string, bool) {
	if o == nil || IsNil(o.NonRunningHostIds) {
		return nil, false
	}

	return o.NonRunningHostIds, true
}

// HasNonRunningHostIds returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasNonRunningHostIds() bool {
	if o != nil && !IsNil(o.NonRunningHostIds) {
		return true
	}

	return false
}

// SetNonRunningHostIds gets a reference to the given []string and assigns it to the NonRunningHostIds field.
func (o *AlertViewForNdsGroup) SetNonRunningHostIds(v []string) {
	o.NonRunningHostIds = &v
	o.NullFields = removeNullField(o.NullFields, "NonRunningHostIds")
}

// SetNonRunningHostIdsNil sets NonRunningHostIds to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetNonRunningHostIdsNil() {
	o.NonRunningHostIds = nil
	o.NullFields = addNullField(o.NullFields, "NonRunningHostIds")
}

// GetParentClusterId returns the ParentClusterId field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetParentClusterId() string {
	if o == nil || IsNil(o.ParentClusterId) {
		var ret string
		return ret
	}
	return *o.ParentClusterId
}

// GetParentClusterIdOk returns a tuple with the ParentClusterId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetParentClusterIdOk() (*string, bool) {
	if o == nil || IsNil(o.ParentClusterId) {
		return nil, false
	}

	return o.ParentClusterId, true
}

// HasParentClusterId returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasParentClusterId() bool {
	if o != nil && !IsNil(o.ParentClusterId) {
		return true
	}

	return false
}

// SetParentClusterId gets a reference to the given string and assigns it to the ParentClusterId field.
func (o *AlertViewForNdsGroup) SetParentClusterId(v string) {
	o.ParentClusterId = &v
	o.NullFields = removeNullField(o.NullFields, "ParentClusterId")
}

// SetParentClusterIdNil sets ParentClusterId to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetParentClusterIdNil() {
	o.ParentClusterId = nil
	o.NullFields = addNullField(o.NullFields, "ParentClusterId")
}

// GetInstanceName returns the InstanceName field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetInstanceName() string {
	if o == nil || IsNil(o.InstanceName) {
		var ret string
		return ret
	}
	return *o.InstanceName
}

// GetInstanceNameOk returns a tuple with the InstanceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetInstanceNameOk() (*string, bool) {
	if o == nil || IsNil(o.InstanceName) {
		return nil, false
	}

	return o.InstanceName, true
}

// HasInstanceName returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasInstanceName() bool {
	if o != nil && !IsNil(o.InstanceName) {
		return true
	}

	return false
}

// SetInstanceName gets a reference to the given string and assigns it to the InstanceName field.
func (o *AlertViewForNdsGroup) SetInstanceName(v string) {
	o.InstanceName = &v
	o.NullFields = removeNullField(o.NullFields, "InstanceName")
}

// SetInstanceNameNil sets InstanceName to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetInstanceNameNil() {
	o.InstanceName = nil
	o.NullFields = addNullField(o.NullFields, "InstanceName")
}

// GetProcessorErrorMsg returns the ProcessorErrorMsg field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetProcessorErrorMsg() string {
	if o == nil || IsNil(o.ProcessorErrorMsg) {
		var ret string
		return ret
	}
	return *o.ProcessorErrorMsg
}

// GetProcessorErrorMsgOk returns a tuple with the ProcessorErrorMsg field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetProcessorErrorMsgOk() (*string, bool) {
	if o == nil || IsNil(o.ProcessorErrorMsg) {
		return nil, false
	}

	return o.ProcessorErrorMsg, true
}

// HasProcessorErrorMsg returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasProcessorErrorMsg() bool {
	if o != nil && !IsNil(o.ProcessorErrorMsg) {
		return true
	}

	return false
}

// SetProcessorErrorMsg gets a reference to the given string and assigns it to the ProcessorErrorMsg field.
func (o *AlertViewForNdsGroup) SetProcessorErrorMsg(v string) {
	o.ProcessorErrorMsg = &v
	o.NullFields = removeNullField(o.NullFields, "ProcessorErrorMsg")
}

// SetProcessorErrorMsgNil sets ProcessorErrorMsg to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetProcessorErrorMsgNil() {
	o.ProcessorErrorMsg = nil
	o.NullFields = addNullField(o.NullFields, "ProcessorErrorMsg")
}

// GetProcessorName returns the ProcessorName field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetProcessorName() string {
	if o == nil || IsNil(o.ProcessorName) {
		var ret string
		return ret
	}
	return *o.ProcessorName
}

// GetProcessorNameOk returns a tuple with the ProcessorName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetProcessorNameOk() (*string, bool) {
	if o == nil || IsNil(o.ProcessorName) {
		return nil, false
	}

	return o.ProcessorName, true
}

// HasProcessorName returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasProcessorName() bool {
	if o != nil && !IsNil(o.ProcessorName) {
		return true
	}

	return false
}

// SetProcessorName gets a reference to the given string and assigns it to the ProcessorName field.
func (o *AlertViewForNdsGroup) SetProcessorName(v string) {
	o.ProcessorName = &v
	o.NullFields = removeNullField(o.NullFields, "ProcessorName")
}

// SetProcessorNameNil sets ProcessorName to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetProcessorNameNil() {
	o.ProcessorName = nil
	o.NullFields = addNullField(o.NullFields, "ProcessorName")
}

// GetProcessorState returns the ProcessorState field value if set, zero value otherwise
func (o *AlertViewForNdsGroup) GetProcessorState() string {
	if o == nil || IsNil(o.ProcessorState) {
		var ret string
		return ret
	}
	return *o.ProcessorState
}

// GetProcessorStateOk returns a tuple with the ProcessorState field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AlertViewForNdsGroup) GetProcessorStateOk() (*string, bool) {
	if o == nil || IsNil(o.ProcessorState) {
		return nil, false
	}

	return o.ProcessorState, true
}

// HasProcessorState returns a boolean if a field has been set.
func (o *AlertViewForNdsGroup) HasProcessorState() bool {
	if o != nil && !IsNil(o.ProcessorState) {
		return true
	}

	return false
}

// SetProcessorState gets a reference to the given string and assigns it to the ProcessorState field.
func (o *AlertViewForNdsGroup) SetProcessorState(v string) {
	o.ProcessorState = &v
	o.NullFields = removeNullField(o.NullFields, "ProcessorState")
}

// SetProcessorStateNil sets ProcessorState to an explicit JSON null when marshaled.
func (o *AlertViewForNdsGroup) SetProcessorStateNil() {
	o.ProcessorState = nil
	o.NullFields = addNullField(o.NullFields, "ProcessorState")
}
