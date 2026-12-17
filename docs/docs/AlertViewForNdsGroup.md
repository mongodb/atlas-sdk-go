# AlertViewForNdsGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AcknowledgedUntil** | Pointer to **time.Time** | Date and time until which this alert has been acknowledged. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter if a MongoDB User previously acknowledged this alert.  - To acknowledge this alert forever, set the parameter value to 100 years in the future.  - To unacknowledge a previously acknowledged alert, do not set this parameter value. | [optional] 
**AcknowledgementComment** | Pointer to **string** | Comment that a MongoDB Cloud user submitted when acknowledging the alert. | [optional] 
**AcknowledgingUsername** | Pointer to **string** | MongoDB Cloud username of the person who acknowledged the alert. The response returns this parameter if a MongoDB Cloud user previously acknowledged this alert. | [optional] [readonly] 
**AlertConfigId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the alert configuration that sets this alert. | [optional] [readonly] 
**Created** | Pointer to **time.Time** | Date and time when MongoDB Cloud created this alert. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**EventTypeName** | Pointer to **string** | Incident that triggered this alert. Possible values are &#x60;CREDIT_CARD_ABOUT_TO_EXPIRE&#x60;, &#x60;PENDING_INVOICE_OVER_THRESHOLD&#x60;, &#x60;DAILY_BILL_OVER_THRESHOLD&#x60;, &#x60;DAILY_BILLING_CHANGE_OVER_THRESHOLD&#x60;, &#x60;WEEKLY_BILLING_CHANGE_OVER_THRESHOLD&#x60;, &#x60;MONTHLY_BILLING_CHANGE_OVER_THRESHOLD&#x60;, &#x60;CPS_SNAPSHOT_STARTED&#x60;, &#x60;CPS_SNAPSHOT_SUCCESSFUL&#x60;, &#x60;CPS_SNAPSHOT_FAILED&#x60;, &#x60;CPS_CONCURRENT_SNAPSHOT_FAILED_WILL_RETRY&#x60;, &#x60;CPS_SNAPSHOT_BEHIND&#x60;, &#x60;CPS_COPY_SNAPSHOT_STARTED&#x60;, &#x60;CPS_COPY_SNAPSHOT_FAILED&#x60;, &#x60;CPS_COPY_SNAPSHOT_FAILED_WILL_RETRY&#x60;, &#x60;CPS_COPY_SNAPSHOT_SUCCESSFUL&#x60;, &#x60;CPS_PREV_SNAPSHOT_OLD&#x60;, &#x60;CPS_SNAPSHOT_FALLBACK_SUCCESSFUL&#x60;, &#x60;CPS_SNAPSHOT_FALLBACK_FAILED&#x60;, &#x60;CPS_RESTORE_SUCCESSFUL&#x60;, &#x60;CPS_EXPORT_SUCCESSFUL&#x60;, &#x60;CPS_RESTORE_FAILED&#x60;, &#x60;CPS_EXPORT_FAILED&#x60;, &#x60;CPS_COLLECTION_RESTORE_SUCCESSFUL&#x60;, &#x60;CPS_COLLECTION_RESTORE_FAILED&#x60;, &#x60;CPS_COLLECTION_RESTORE_PARTIAL_SUCCESS&#x60;, &#x60;CPS_COLLECTION_RESTORE_CANCELED&#x60;, &#x60;CPS_AUTO_EXPORT_FAILED&#x60;, &#x60;CPS_SNAPSHOT_DOWNLOAD_REQUEST_FAILED&#x60;, &#x60;CPS_OPLOG_BEHIND&#x60;, &#x60;CPS_OPLOG_CAUGHT_UP&#x60;, &#x60;AWS_ENCRYPTION_KEY_NEEDS_ROTATION&#x60;, &#x60;AZURE_ENCRYPTION_KEY_NEEDS_ROTATION&#x60;, &#x60;GCP_ENCRYPTION_KEY_NEEDS_ROTATION&#x60;, &#x60;AWS_ENCRYPTION_KEY_INVALID&#x60;, &#x60;AZURE_ENCRYPTION_KEY_INVALID&#x60;, &#x60;GCP_ENCRYPTION_KEY_INVALID&#x60;, &#x60;FTS_INDEX_DELETION_FAILED&#x60;, &#x60;FTS_INDEX_BUILD_COMPLETE&#x60;, &#x60;FTS_INDEX_BUILD_FAILED&#x60;, &#x60;FTS_INDEX_CLEANED_UP&#x60;, &#x60;FTS_INDEX_STALE&#x60;, &#x60;FTS_INDEXES_RESTORE_FAILED&#x60;, &#x60;FTS_INDEXES_SYNONYM_MAPPING_INVALID&#x60;, &#x60;PROJECT_OPERATIONS_CONTACT_MODIFIED&#x60;, &#x60;SEARCH_AUTO_MIGRATION_ADVISORY&#x60;, &#x60;SEARCH_AUTO_MIGRATION_STARTED&#x60;, &#x60;SEARCH_AUTO_MIGRATION_FAILED&#x60;, &#x60;SEARCH_COMPUTE_AUTO_SCALE_INITIATED&#x60;, &#x60;SEARCH_COMPUTE_AUTO_SCALE_MAX_TIER_FAIL&#x60;, &#x60;SEARCH_COMPUTE_AUTO_SCALE_HEAP_BLOCKED&#x60;, &#x60;USERS_WITHOUT_MULTI_FACTOR_AUTH&#x60;, &#x60;ENCRYPTION_AT_REST_KMS_NETWORK_ACCESS_DENIED&#x60;, &#x60;ENCRYPTION_AT_REST_CONFIG_NO_LONGER_VALID&#x60;, &#x60;GROUP_SERVICE_ACCOUNT_SECRETS_EXPIRING&#x60;, &#x60;GROUP_SERVICE_ACCOUNT_SECRETS_EXPIRED&#x60;, &#x60;ACTIVE_LEGACY_TLS_CONNECTIONS&#x60;, &#x60;WEBHOOK_TEMPLATE_RENDER_FAILED&#x60;, &#x60;ENCRYPTION_AT_REST_CONFIG_UPDATE_STALLED&#x60;, &#x60;MONGOTUNE_ALERT&#x60;, &#x60;CLUSTER_INSTANCE_STOP_START&#x60;, &#x60;CLUSTER_INSTANCE_RESYNC_REQUESTED&#x60;, &#x60;CLUSTER_INSTANCE_UPDATE_REQUESTED&#x60;, &#x60;SAMPLE_DATASET_LOAD_REQUESTED&#x60;, &#x60;TENANT_UPGRADE_TO_SERVERLESS_SUCCESSFUL&#x60;, &#x60;TENANT_UPGRADE_TO_SERVERLESS_FAILED&#x60;, &#x60;NETWORK_PERMISSION_ENTRY_ADDED&#x60;, &#x60;NETWORK_PERMISSION_ENTRY_REMOVED&#x60;, &#x60;NETWORK_PERMISSION_ENTRY_UPDATED&#x60;, &#x60;CLUSTER_BLOCK_WRITE&#x60;, &#x60;CLUSTER_UNBLOCK_WRITE&#x60;, &#x60;LOG_STREAMING_EXPORT_FAILED_NONRETRYABLE&#x60;, &#x60;LOG_STREAMING_EXPORT_FAILED_RETRIES_EXHAUSTED&#x60;, &#x60;LOG_STREAMING_REPLAY_FAILED&#x60;, &#x60;LOG_STREAMING_EVENT_BACKFILL_SUCCEEDED&#x60;, &#x60;LOG_STREAMING_EVENT_BACKFILL_FAILED&#x60;, &#x60;MAINTENANCE_IN_ADVANCED&#x60;, &#x60;MAINTENANCE_AUTO_DEFERRED&#x60;, &#x60;MAINTENANCE_STARTED&#x60;, &#x60;MAINTENANCE_COMPLETED&#x60;, &#x60;MAINTENANCE_NO_LONGER_NEEDED&#x60;, &#x60;NDS_X509_USER_AUTHENTICATION_CUSTOMER_CA_EXPIRATION_CHECK&#x60;, &#x60;NDS_X509_USER_AUTHENTICATION_CUSTOMER_CRL_EXPIRATION_CHECK&#x60;, &#x60;NDS_X509_USER_AUTHENTICATION_MANAGED_USER_CERTS_EXPIRATION_CHECK&#x60;, &#x60;ONLINE_ARCHIVE_INSUFFICIENT_INDEXES_CHECK&#x60;, &#x60;ONLINE_ARCHIVE_MAX_CONSECUTIVE_OFFLOAD_WINDOWS_CHECK&#x60;, &#x60;OUTSIDE_SERVERLESS_METRIC_THRESHOLD&#x60;, &#x60;OUTSIDE_FLEX_METRIC_THRESHOLD&#x60;, &#x60;JOINED_GROUP&#x60;, &#x60;REMOVED_FROM_GROUP&#x60;, &#x60;USER_ROLES_CHANGED_AUDIT&#x60;, &#x60;TAGS_MODIFIED&#x60;, &#x60;CLUSTER_TAGS_MODIFIED&#x60;, &#x60;GROUP_TAGS_MODIFIED&#x60;, &#x60;STREAM_PROCESSOR_STATE_IS_FAILED&#x60;, &#x60;STREAM_PROCESSOR_AUTOSCALE_INITIATED&#x60;, &#x60;OUTSIDE_STREAM_PROCESSOR_METRIC_THRESHOLD&#x60;, &#x60;COMPUTE_AUTO_SCALE_INITIATED_BASE&#x60;, &#x60;COMPUTE_AUTO_SCALE_INITIATED_ANALYTICS&#x60;, &#x60;COMPUTE_AUTO_SCALE_SCALE_DOWN_FAIL_BASE&#x60;, &#x60;COMPUTE_AUTO_SCALE_SCALE_DOWN_FAIL_ANALYTICS&#x60;, &#x60;COMPUTE_AUTO_SCALE_MAX_INSTANCE_SIZE_FAIL_BASE&#x60;, &#x60;COMPUTE_AUTO_SCALE_MAX_INSTANCE_SIZE_FAIL_ANALYTICS&#x60;, &#x60;COMPUTE_AUTO_SCALE_OPLOG_FAIL_BASE&#x60;, &#x60;COMPUTE_AUTO_SCALE_OPLOG_FAIL_ANALYTICS&#x60;, &#x60;COMPUTE_AUTO_SCALE_CAPACITY_CONSTRAINT_FAIL_BASE&#x60;, &#x60;COMPUTE_AUTO_SCALE_CAPACITY_CONSTRAINT_FAIL_ANALYTICS&#x60;, &#x60;DISK_AUTO_SCALE_INITIATED&#x60;, &#x60;DISK_AUTO_SCALE_MAX_DISK_SIZE_FAIL&#x60;, &#x60;DISK_AUTO_SCALE_OPLOG_FAIL&#x60;, &#x60;COMPUTE_AUTO_SCALE_DOWNSCALE_SKIPPED_FALLBACK_BASE&#x60;, &#x60;COMPUTE_AUTO_SCALE_DOWNSCALE_SKIPPED_FALLBACK_ANALYTICS&#x60;, &#x60;CLUSTER_AUTO_SHARDING_INITIATED&#x60;, &#x60;CLUSTER_RESHARDING_COMPLETED&#x60;, &#x60;PREDICTIVE_COMPUTE_AUTO_SCALE_INITIATED_BASE&#x60;, &#x60;PREDICTIVE_COMPUTE_AUTO_SCALE_MAX_INSTANCE_SIZE_FAIL_BASE&#x60;, &#x60;PREDICTIVE_COMPUTE_AUTO_SCALE_OPLOG_FAIL_BASE&#x60;, &#x60;PREDICTIVE_COMPUTE_AUTO_SCALE_CAPACITY_CONSTRAINT_FAIL_BASE&#x60;, &#x60;CPS_DATA_PROTECTION_ENABLE_REQUESTED&#x60;, &#x60;CPS_DATA_PROTECTION_ENABLED&#x60;, &#x60;CPS_DATA_PROTECTION_UPDATE_REQUESTED&#x60;, &#x60;CPS_DATA_PROTECTION_UPDATED&#x60;, &#x60;CPS_DATA_PROTECTION_DISABLE_REQUESTED&#x60;, &#x60;CPS_DATA_PROTECTION_DISABLED&#x60;, &#x60;CPS_DATA_PROTECTION_APPROVED_FOR_DISABLEMENT&#x60;, &#x60;RESOURCE_POLICY_VIOLATED&#x60;, &#x60;HOST_DOWN&#x60;, &#x60;HOST_HAS_INDEX_SUGGESTIONS&#x60;, &#x60;HOST_MONGOT_CRASHING_OOM&#x60;, &#x60;HOST_MONGOT_STOP_REPLICATION&#x60;, &#x60;HOST_MONGOT_APPROACHING_STOP_REPLICATION&#x60;, &#x60;HOST_MONGOT_PAUSE_INITIAL_SYNC&#x60;, &#x60;HOST_SEARCH_NODE_INDEX_FAILED&#x60;, &#x60;HOST_SEARCH_PROCESS_THROTTLING&#x60;, &#x60;HOST_EXTERNAL_LOG_SINK_EXPORT_DOWN&#x60;, &#x60;HOST_EXTERNAL_LOG_SINK_DROPPING_RECORDS&#x60;, &#x60;HOST_EXTERNAL_LOG_SINK_STOPPED_DROPPING_RECORDS&#x60;, &#x60;HOST_NOT_ENOUGH_DISK_SPACE&#x60;, &#x60;SSH_KEY_NDS_HOST_ACCESS_REQUESTED&#x60;, &#x60;SSH_KEY_NDS_HOST_ACCESS_REFRESHED&#x60;, &#x60;PUSH_BASED_LOG_EXPORT_STOPPED&#x60;, &#x60;PUSH_BASED_LOG_EXPORT_DROPPED_LOG&#x60;, &#x60;HOST_VERSION_BEHIND&#x60;, &#x60;VERSION_BEHIND&#x60;, &#x60;HOST_EXPOSED&#x60;, &#x60;HOST_SSL_CERTIFICATE_STALE&#x60;, &#x60;HOST_SECURITY_CHECKUP_NOT_MET&#x60;, &#x60;ALERT_HOST_SSH_SESSION_STARTED&#x60;, &#x60;PROFILER_CONFIGURED_TOO_WIDELY&#x60;, &#x60;PROACTIVE_REMEDIATION_NEEDED&#x60;, &#x60;STREAMS_PRIVATE_LINK_ENDPOINT_UNUSED_FIRST_WARNING&#x60;, &#x60;STREAMS_PRIVATE_LINK_ENDPOINT_UNUSED_SECOND_WARNING&#x60;, and &#x60;STREAMS_PRIVATE_LINK_ENDPOINT_UNUSED_DELETED&#x60;. | [optional] [readonly] 
**GroupId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the project that owns this alert. | [optional] [readonly] 
**Id** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies this alert. | [optional] [readonly] 
**LastNotified** | Pointer to **time.Time** | Date and time that any notifications were last sent for this alert. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter if MongoDB Cloud has sent notifications for this alert. | [optional] [readonly] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**OrgId** | Pointer to **string** | Unique 24-hexadecimal character string that identifies the organization that owns the project to which this alert applies. | [optional] [readonly] 
**Resolved** | Pointer to **time.Time** | Date and time that this alert changed to &#x60;\&quot;status\&quot; : \&quot;CLOSED\&quot;&#x60;. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter once &#x60;\&quot;status\&quot; : \&quot;CLOSED\&quot;&#x60;. | [optional] [readonly] 
**Severity** | Pointer to **string** | Severity of the event. Possible values are &#x60;INFO&#x60;, &#x60;WARNING&#x60;, &#x60;ERROR&#x60;, and &#x60;CRITICAL&#x60;. | [optional] [readonly] 
**Status** | Pointer to **string** | State of this alert at the time you requested its details. TRACKING indicates the alert condition exists but has not persisted for the minimum notification delay. OPEN indicates the alert condition currently exists. CLOSED indicates the alert condition has been resolved. Possible values are &#x60;CANCELLED&#x60;, &#x60;CLOSED&#x60;, &#x60;OPEN&#x60;, and &#x60;TRACKING&#x60;. | [optional] [readonly] 
**Updated** | Pointer to **time.Time** | Date and time when someone last updated this alert. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**ClusterName** | Pointer to **string** | Human-readable label that identifies the cluster to which this alert applies. This resource returns this parameter for alerts of events impacting backups, replica sets, or sharded clusters. | [optional] [readonly] 
**HostnameAndPort** | Pointer to **string** | Hostname and port of the host to which this alert applies. The resource returns this parameter for alerts of events impacting hosts or replica sets. | [optional] [readonly] 
**ReplicaSetName** | Pointer to **string** | Name of the replica set to which this alert applies. The response returns this parameter for alerts of events impacting backups, hosts, or replica sets. | [optional] [readonly] 
**CurrentValue** | Pointer to [**NumberMetricValue**](NumberMetricValue.md) |  | [optional] 
**MetricName** | Pointer to **string** | Name of the metric against which Atlas checks the configured &#x60;metricThreshold.threshold&#x60;.  To learn more about the available metrics, see &lt;a href&#x3D;\&quot;https://www.mongodb.com/docs/atlas/reference/alert-host-metrics/#std-label-measurement-types\&quot; target&#x3D;\&quot;_blank\&quot;&gt;Host Metrics&lt;/a&gt;.  **NOTE**: If you set &#x60;eventTypeName&#x60; to &#x60;OUTSIDE_SERVERLESS_METRIC_THRESHOLD&#x60;, you can specify only metrics available for serverless. To learn more, see &lt;a href&#x3D;\&quot;https://dochub.mongodb.org/core/alert-config-serverless-measurements\&quot; target&#x3D;\&quot;_blank\&quot;&gt;Serverless Measurements&lt;/a&gt;. | [optional] [readonly] 
**NonRunningHostIds** | Pointer to **[]string** | List of unique 24-hexadecimal character strings that identify the replica set members that are not in PRIMARY nor SECONDARY state. | [optional] [readonly] 
**ParentClusterId** | Pointer to **string** | Unique 24-hexadecimal character string that identifies the parent cluster to which this alert applies. The parent cluster contains the sharded nodes. MongoDB Cloud returns this parameter only for alerts of events impacting sharded clusters. | [optional] [readonly] 
**InstanceName** | Pointer to **string** | The name of the Stream Processing Workspace to which this alert applies. The resource returns this parameter for alerts of events impacting Stream Processing Workspaces. | [optional] [readonly] 
**ProcessorErrorMsg** | Pointer to **string** | The error message associated with the Stream Processor to which this alert applies. | [optional] [readonly] 
**ProcessorName** | Pointer to **string** | The name of the Stream Processor to which this alert applies. The resource returns this parameter for alerts of events impacting Stream Processors. | [optional] [readonly] 
**ProcessorState** | Pointer to **string** | The state of the Stream Processor to which this alert applies. The resource returns this parameter for alerts of events impacting Stream Processors. | [optional] [readonly] 

## Methods

### NewAlertViewForNdsGroup

`func NewAlertViewForNdsGroup() *AlertViewForNdsGroup`

NewAlertViewForNdsGroup instantiates a new AlertViewForNdsGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertViewForNdsGroupWithDefaults

`func NewAlertViewForNdsGroupWithDefaults() *AlertViewForNdsGroup`

NewAlertViewForNdsGroupWithDefaults instantiates a new AlertViewForNdsGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcknowledgedUntil

`func (o *AlertViewForNdsGroup) GetAcknowledgedUntil() time.Time`

GetAcknowledgedUntil returns the AcknowledgedUntil field if non-nil, zero value otherwise.

### GetAcknowledgedUntilOk

`func (o *AlertViewForNdsGroup) GetAcknowledgedUntilOk() (*time.Time, bool)`

GetAcknowledgedUntilOk returns a tuple with the AcknowledgedUntil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcknowledgedUntil

`func (o *AlertViewForNdsGroup) SetAcknowledgedUntil(v time.Time)`

SetAcknowledgedUntil sets AcknowledgedUntil field to given value.

### HasAcknowledgedUntil

`func (o *AlertViewForNdsGroup) HasAcknowledgedUntil() bool`

HasAcknowledgedUntil returns a boolean if a field has been set.

### SetAcknowledgedUntilNil

`func (o *AlertViewForNdsGroup) SetAcknowledgedUntilNil()`

SetAcknowledgedUntilNil sets AcknowledgedUntil to an explicit JSON null when marshaled, overriding any value previously set with SetAcknowledgedUntil. Calling SetAcknowledgedUntil again clears the null override.

### GetAcknowledgementComment

`func (o *AlertViewForNdsGroup) GetAcknowledgementComment() string`

GetAcknowledgementComment returns the AcknowledgementComment field if non-nil, zero value otherwise.

### GetAcknowledgementCommentOk

`func (o *AlertViewForNdsGroup) GetAcknowledgementCommentOk() (*string, bool)`

GetAcknowledgementCommentOk returns a tuple with the AcknowledgementComment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcknowledgementComment

`func (o *AlertViewForNdsGroup) SetAcknowledgementComment(v string)`

SetAcknowledgementComment sets AcknowledgementComment field to given value.

### HasAcknowledgementComment

`func (o *AlertViewForNdsGroup) HasAcknowledgementComment() bool`

HasAcknowledgementComment returns a boolean if a field has been set.

### SetAcknowledgementCommentNil

`func (o *AlertViewForNdsGroup) SetAcknowledgementCommentNil()`

SetAcknowledgementCommentNil sets AcknowledgementComment to an explicit JSON null when marshaled, overriding any value previously set with SetAcknowledgementComment. Calling SetAcknowledgementComment again clears the null override.

### GetAcknowledgingUsername

`func (o *AlertViewForNdsGroup) GetAcknowledgingUsername() string`

GetAcknowledgingUsername returns the AcknowledgingUsername field if non-nil, zero value otherwise.

### GetAcknowledgingUsernameOk

`func (o *AlertViewForNdsGroup) GetAcknowledgingUsernameOk() (*string, bool)`

GetAcknowledgingUsernameOk returns a tuple with the AcknowledgingUsername field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcknowledgingUsername

`func (o *AlertViewForNdsGroup) SetAcknowledgingUsername(v string)`

SetAcknowledgingUsername sets AcknowledgingUsername field to given value.

### HasAcknowledgingUsername

`func (o *AlertViewForNdsGroup) HasAcknowledgingUsername() bool`

HasAcknowledgingUsername returns a boolean if a field has been set.

### SetAcknowledgingUsernameNil

`func (o *AlertViewForNdsGroup) SetAcknowledgingUsernameNil()`

SetAcknowledgingUsernameNil sets AcknowledgingUsername to an explicit JSON null when marshaled, overriding any value previously set with SetAcknowledgingUsername. Calling SetAcknowledgingUsername again clears the null override.

### GetAlertConfigId

`func (o *AlertViewForNdsGroup) GetAlertConfigId() string`

GetAlertConfigId returns the AlertConfigId field if non-nil, zero value otherwise.

### GetAlertConfigIdOk

`func (o *AlertViewForNdsGroup) GetAlertConfigIdOk() (*string, bool)`

GetAlertConfigIdOk returns a tuple with the AlertConfigId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertConfigId

`func (o *AlertViewForNdsGroup) SetAlertConfigId(v string)`

SetAlertConfigId sets AlertConfigId field to given value.

### HasAlertConfigId

`func (o *AlertViewForNdsGroup) HasAlertConfigId() bool`

HasAlertConfigId returns a boolean if a field has been set.

### SetAlertConfigIdNil

`func (o *AlertViewForNdsGroup) SetAlertConfigIdNil()`

SetAlertConfigIdNil sets AlertConfigId to an explicit JSON null when marshaled, overriding any value previously set with SetAlertConfigId. Calling SetAlertConfigId again clears the null override.

### GetCreated

`func (o *AlertViewForNdsGroup) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *AlertViewForNdsGroup) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *AlertViewForNdsGroup) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *AlertViewForNdsGroup) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### SetCreatedNil

`func (o *AlertViewForNdsGroup) SetCreatedNil()`

SetCreatedNil sets Created to an explicit JSON null when marshaled, overriding any value previously set with SetCreated. Calling SetCreated again clears the null override.

### GetEventTypeName

`func (o *AlertViewForNdsGroup) GetEventTypeName() string`

GetEventTypeName returns the EventTypeName field if non-nil, zero value otherwise.

### GetEventTypeNameOk

`func (o *AlertViewForNdsGroup) GetEventTypeNameOk() (*string, bool)`

GetEventTypeNameOk returns a tuple with the EventTypeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventTypeName

`func (o *AlertViewForNdsGroup) SetEventTypeName(v string)`

SetEventTypeName sets EventTypeName field to given value.

### HasEventTypeName

`func (o *AlertViewForNdsGroup) HasEventTypeName() bool`

HasEventTypeName returns a boolean if a field has been set.

### SetEventTypeNameNil

`func (o *AlertViewForNdsGroup) SetEventTypeNameNil()`

SetEventTypeNameNil sets EventTypeName to an explicit JSON null when marshaled, overriding any value previously set with SetEventTypeName. Calling SetEventTypeName again clears the null override.

### GetGroupId

`func (o *AlertViewForNdsGroup) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *AlertViewForNdsGroup) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *AlertViewForNdsGroup) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *AlertViewForNdsGroup) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### SetGroupIdNil

`func (o *AlertViewForNdsGroup) SetGroupIdNil()`

SetGroupIdNil sets GroupId to an explicit JSON null when marshaled, overriding any value previously set with SetGroupId. Calling SetGroupId again clears the null override.

### GetId

`func (o *AlertViewForNdsGroup) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AlertViewForNdsGroup) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AlertViewForNdsGroup) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AlertViewForNdsGroup) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *AlertViewForNdsGroup) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetLastNotified

`func (o *AlertViewForNdsGroup) GetLastNotified() time.Time`

GetLastNotified returns the LastNotified field if non-nil, zero value otherwise.

### GetLastNotifiedOk

`func (o *AlertViewForNdsGroup) GetLastNotifiedOk() (*time.Time, bool)`

GetLastNotifiedOk returns a tuple with the LastNotified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastNotified

`func (o *AlertViewForNdsGroup) SetLastNotified(v time.Time)`

SetLastNotified sets LastNotified field to given value.

### HasLastNotified

`func (o *AlertViewForNdsGroup) HasLastNotified() bool`

HasLastNotified returns a boolean if a field has been set.

### SetLastNotifiedNil

`func (o *AlertViewForNdsGroup) SetLastNotifiedNil()`

SetLastNotifiedNil sets LastNotified to an explicit JSON null when marshaled, overriding any value previously set with SetLastNotified. Calling SetLastNotified again clears the null override.

### GetLinks

`func (o *AlertViewForNdsGroup) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AlertViewForNdsGroup) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AlertViewForNdsGroup) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AlertViewForNdsGroup) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *AlertViewForNdsGroup) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetOrgId

`func (o *AlertViewForNdsGroup) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *AlertViewForNdsGroup) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *AlertViewForNdsGroup) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *AlertViewForNdsGroup) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### SetOrgIdNil

`func (o *AlertViewForNdsGroup) SetOrgIdNil()`

SetOrgIdNil sets OrgId to an explicit JSON null when marshaled, overriding any value previously set with SetOrgId. Calling SetOrgId again clears the null override.

### GetResolved

`func (o *AlertViewForNdsGroup) GetResolved() time.Time`

GetResolved returns the Resolved field if non-nil, zero value otherwise.

### GetResolvedOk

`func (o *AlertViewForNdsGroup) GetResolvedOk() (*time.Time, bool)`

GetResolvedOk returns a tuple with the Resolved field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolved

`func (o *AlertViewForNdsGroup) SetResolved(v time.Time)`

SetResolved sets Resolved field to given value.

### HasResolved

`func (o *AlertViewForNdsGroup) HasResolved() bool`

HasResolved returns a boolean if a field has been set.

### SetResolvedNil

`func (o *AlertViewForNdsGroup) SetResolvedNil()`

SetResolvedNil sets Resolved to an explicit JSON null when marshaled, overriding any value previously set with SetResolved. Calling SetResolved again clears the null override.

### GetSeverity

`func (o *AlertViewForNdsGroup) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *AlertViewForNdsGroup) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *AlertViewForNdsGroup) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *AlertViewForNdsGroup) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### SetSeverityNil

`func (o *AlertViewForNdsGroup) SetSeverityNil()`

SetSeverityNil sets Severity to an explicit JSON null when marshaled, overriding any value previously set with SetSeverity. Calling SetSeverity again clears the null override.

### GetStatus

`func (o *AlertViewForNdsGroup) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AlertViewForNdsGroup) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AlertViewForNdsGroup) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AlertViewForNdsGroup) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### SetStatusNil

`func (o *AlertViewForNdsGroup) SetStatusNil()`

SetStatusNil sets Status to an explicit JSON null when marshaled, overriding any value previously set with SetStatus. Calling SetStatus again clears the null override.

### GetUpdated

`func (o *AlertViewForNdsGroup) GetUpdated() time.Time`

GetUpdated returns the Updated field if non-nil, zero value otherwise.

### GetUpdatedOk

`func (o *AlertViewForNdsGroup) GetUpdatedOk() (*time.Time, bool)`

GetUpdatedOk returns a tuple with the Updated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdated

`func (o *AlertViewForNdsGroup) SetUpdated(v time.Time)`

SetUpdated sets Updated field to given value.

### HasUpdated

`func (o *AlertViewForNdsGroup) HasUpdated() bool`

HasUpdated returns a boolean if a field has been set.

### SetUpdatedNil

`func (o *AlertViewForNdsGroup) SetUpdatedNil()`

SetUpdatedNil sets Updated to an explicit JSON null when marshaled, overriding any value previously set with SetUpdated. Calling SetUpdated again clears the null override.

### GetClusterName

`func (o *AlertViewForNdsGroup) GetClusterName() string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *AlertViewForNdsGroup) GetClusterNameOk() (*string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *AlertViewForNdsGroup) SetClusterName(v string)`

SetClusterName sets ClusterName field to given value.

### HasClusterName

`func (o *AlertViewForNdsGroup) HasClusterName() bool`

HasClusterName returns a boolean if a field has been set.

### SetClusterNameNil

`func (o *AlertViewForNdsGroup) SetClusterNameNil()`

SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled, overriding any value previously set with SetClusterName. Calling SetClusterName again clears the null override.

### GetHostnameAndPort

`func (o *AlertViewForNdsGroup) GetHostnameAndPort() string`

GetHostnameAndPort returns the HostnameAndPort field if non-nil, zero value otherwise.

### GetHostnameAndPortOk

`func (o *AlertViewForNdsGroup) GetHostnameAndPortOk() (*string, bool)`

GetHostnameAndPortOk returns a tuple with the HostnameAndPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostnameAndPort

`func (o *AlertViewForNdsGroup) SetHostnameAndPort(v string)`

SetHostnameAndPort sets HostnameAndPort field to given value.

### HasHostnameAndPort

`func (o *AlertViewForNdsGroup) HasHostnameAndPort() bool`

HasHostnameAndPort returns a boolean if a field has been set.

### SetHostnameAndPortNil

`func (o *AlertViewForNdsGroup) SetHostnameAndPortNil()`

SetHostnameAndPortNil sets HostnameAndPort to an explicit JSON null when marshaled, overriding any value previously set with SetHostnameAndPort. Calling SetHostnameAndPort again clears the null override.

### GetReplicaSetName

`func (o *AlertViewForNdsGroup) GetReplicaSetName() string`

GetReplicaSetName returns the ReplicaSetName field if non-nil, zero value otherwise.

### GetReplicaSetNameOk

`func (o *AlertViewForNdsGroup) GetReplicaSetNameOk() (*string, bool)`

GetReplicaSetNameOk returns a tuple with the ReplicaSetName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplicaSetName

`func (o *AlertViewForNdsGroup) SetReplicaSetName(v string)`

SetReplicaSetName sets ReplicaSetName field to given value.

### HasReplicaSetName

`func (o *AlertViewForNdsGroup) HasReplicaSetName() bool`

HasReplicaSetName returns a boolean if a field has been set.

### SetReplicaSetNameNil

`func (o *AlertViewForNdsGroup) SetReplicaSetNameNil()`

SetReplicaSetNameNil sets ReplicaSetName to an explicit JSON null when marshaled, overriding any value previously set with SetReplicaSetName. Calling SetReplicaSetName again clears the null override.

### GetCurrentValue

`func (o *AlertViewForNdsGroup) GetCurrentValue() NumberMetricValue`

GetCurrentValue returns the CurrentValue field if non-nil, zero value otherwise.

### GetCurrentValueOk

`func (o *AlertViewForNdsGroup) GetCurrentValueOk() (*NumberMetricValue, bool)`

GetCurrentValueOk returns a tuple with the CurrentValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentValue

`func (o *AlertViewForNdsGroup) SetCurrentValue(v NumberMetricValue)`

SetCurrentValue sets CurrentValue field to given value.

### HasCurrentValue

`func (o *AlertViewForNdsGroup) HasCurrentValue() bool`

HasCurrentValue returns a boolean if a field has been set.

### SetCurrentValueNil

`func (o *AlertViewForNdsGroup) SetCurrentValueNil()`

SetCurrentValueNil sets CurrentValue to an explicit JSON null when marshaled, overriding any value previously set with SetCurrentValue. Calling SetCurrentValue again clears the null override.

### GetMetricName

`func (o *AlertViewForNdsGroup) GetMetricName() string`

GetMetricName returns the MetricName field if non-nil, zero value otherwise.

### GetMetricNameOk

`func (o *AlertViewForNdsGroup) GetMetricNameOk() (*string, bool)`

GetMetricNameOk returns a tuple with the MetricName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricName

`func (o *AlertViewForNdsGroup) SetMetricName(v string)`

SetMetricName sets MetricName field to given value.

### HasMetricName

`func (o *AlertViewForNdsGroup) HasMetricName() bool`

HasMetricName returns a boolean if a field has been set.

### SetMetricNameNil

`func (o *AlertViewForNdsGroup) SetMetricNameNil()`

SetMetricNameNil sets MetricName to an explicit JSON null when marshaled, overriding any value previously set with SetMetricName. Calling SetMetricName again clears the null override.

### GetNonRunningHostIds

`func (o *AlertViewForNdsGroup) GetNonRunningHostIds() []string`

GetNonRunningHostIds returns the NonRunningHostIds field if non-nil, zero value otherwise.

### GetNonRunningHostIdsOk

`func (o *AlertViewForNdsGroup) GetNonRunningHostIdsOk() (*[]string, bool)`

GetNonRunningHostIdsOk returns a tuple with the NonRunningHostIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonRunningHostIds

`func (o *AlertViewForNdsGroup) SetNonRunningHostIds(v []string)`

SetNonRunningHostIds sets NonRunningHostIds field to given value.

### HasNonRunningHostIds

`func (o *AlertViewForNdsGroup) HasNonRunningHostIds() bool`

HasNonRunningHostIds returns a boolean if a field has been set.

### SetNonRunningHostIdsNil

`func (o *AlertViewForNdsGroup) SetNonRunningHostIdsNil()`

SetNonRunningHostIdsNil sets NonRunningHostIds to an explicit JSON null when marshaled, overriding any value previously set with SetNonRunningHostIds. Calling SetNonRunningHostIds again clears the null override.

### GetParentClusterId

`func (o *AlertViewForNdsGroup) GetParentClusterId() string`

GetParentClusterId returns the ParentClusterId field if non-nil, zero value otherwise.

### GetParentClusterIdOk

`func (o *AlertViewForNdsGroup) GetParentClusterIdOk() (*string, bool)`

GetParentClusterIdOk returns a tuple with the ParentClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentClusterId

`func (o *AlertViewForNdsGroup) SetParentClusterId(v string)`

SetParentClusterId sets ParentClusterId field to given value.

### HasParentClusterId

`func (o *AlertViewForNdsGroup) HasParentClusterId() bool`

HasParentClusterId returns a boolean if a field has been set.

### SetParentClusterIdNil

`func (o *AlertViewForNdsGroup) SetParentClusterIdNil()`

SetParentClusterIdNil sets ParentClusterId to an explicit JSON null when marshaled, overriding any value previously set with SetParentClusterId. Calling SetParentClusterId again clears the null override.

### GetInstanceName

`func (o *AlertViewForNdsGroup) GetInstanceName() string`

GetInstanceName returns the InstanceName field if non-nil, zero value otherwise.

### GetInstanceNameOk

`func (o *AlertViewForNdsGroup) GetInstanceNameOk() (*string, bool)`

GetInstanceNameOk returns a tuple with the InstanceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceName

`func (o *AlertViewForNdsGroup) SetInstanceName(v string)`

SetInstanceName sets InstanceName field to given value.

### HasInstanceName

`func (o *AlertViewForNdsGroup) HasInstanceName() bool`

HasInstanceName returns a boolean if a field has been set.

### SetInstanceNameNil

`func (o *AlertViewForNdsGroup) SetInstanceNameNil()`

SetInstanceNameNil sets InstanceName to an explicit JSON null when marshaled, overriding any value previously set with SetInstanceName. Calling SetInstanceName again clears the null override.

### GetProcessorErrorMsg

`func (o *AlertViewForNdsGroup) GetProcessorErrorMsg() string`

GetProcessorErrorMsg returns the ProcessorErrorMsg field if non-nil, zero value otherwise.

### GetProcessorErrorMsgOk

`func (o *AlertViewForNdsGroup) GetProcessorErrorMsgOk() (*string, bool)`

GetProcessorErrorMsgOk returns a tuple with the ProcessorErrorMsg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorErrorMsg

`func (o *AlertViewForNdsGroup) SetProcessorErrorMsg(v string)`

SetProcessorErrorMsg sets ProcessorErrorMsg field to given value.

### HasProcessorErrorMsg

`func (o *AlertViewForNdsGroup) HasProcessorErrorMsg() bool`

HasProcessorErrorMsg returns a boolean if a field has been set.

### SetProcessorErrorMsgNil

`func (o *AlertViewForNdsGroup) SetProcessorErrorMsgNil()`

SetProcessorErrorMsgNil sets ProcessorErrorMsg to an explicit JSON null when marshaled, overriding any value previously set with SetProcessorErrorMsg. Calling SetProcessorErrorMsg again clears the null override.

### GetProcessorName

`func (o *AlertViewForNdsGroup) GetProcessorName() string`

GetProcessorName returns the ProcessorName field if non-nil, zero value otherwise.

### GetProcessorNameOk

`func (o *AlertViewForNdsGroup) GetProcessorNameOk() (*string, bool)`

GetProcessorNameOk returns a tuple with the ProcessorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorName

`func (o *AlertViewForNdsGroup) SetProcessorName(v string)`

SetProcessorName sets ProcessorName field to given value.

### HasProcessorName

`func (o *AlertViewForNdsGroup) HasProcessorName() bool`

HasProcessorName returns a boolean if a field has been set.

### SetProcessorNameNil

`func (o *AlertViewForNdsGroup) SetProcessorNameNil()`

SetProcessorNameNil sets ProcessorName to an explicit JSON null when marshaled, overriding any value previously set with SetProcessorName. Calling SetProcessorName again clears the null override.

### GetProcessorState

`func (o *AlertViewForNdsGroup) GetProcessorState() string`

GetProcessorState returns the ProcessorState field if non-nil, zero value otherwise.

### GetProcessorStateOk

`func (o *AlertViewForNdsGroup) GetProcessorStateOk() (*string, bool)`

GetProcessorStateOk returns a tuple with the ProcessorState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorState

`func (o *AlertViewForNdsGroup) SetProcessorState(v string)`

SetProcessorState sets ProcessorState field to given value.

### HasProcessorState

`func (o *AlertViewForNdsGroup) HasProcessorState() bool`

HasProcessorState returns a boolean if a field has been set.

### SetProcessorStateNil

`func (o *AlertViewForNdsGroup) SetProcessorStateNil()`

SetProcessorStateNil sets ProcessorState to an explicit JSON null when marshaled, overriding any value previously set with SetProcessorState. Calling SetProcessorState again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


