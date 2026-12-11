# AtlasTenantClusterUpgradeRequest20240805

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AcceptDataRisksAndForceReplicaSetReconfig** | Pointer to **time.Time** | If reconfiguration is necessary to regain a primary due to a regional outage, submit this field alongside your topology reconfiguration to request a new regional outage resistant topology. Forced reconfigurations during an outage of the majority of electable nodes carry a risk of data loss if replicated writes (even majority committed writes) have not been replicated to the new primary node. MongoDB Atlas docs contain more information. To proceed with an operation which carries that risk, set &#x60;acceptDataRisksAndForceReplicaSetReconfig&#x60; to the current date. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] 
**AdaptiveCapacity** | Pointer to **string** | Governs adaptive capacity behavior of nodes in clusters on providers that support fallback hardware, including those providers&#39; nodes in multi-cloud clusters. Adaptive capacity enables fallback hardware selection when the primary instance family is unavailable. &#x60;&#x60;ENABLED&#x60;&#x60; means the cluster explicitly opts in to adaptive capacity. &#x60;&#x60;DISABLED&#x60;&#x60; means the cluster explicitly opts out; the cluster receives capacity errors instead of being placed on fallback hardware. &#x60;&#x60;null&#x60;&#x60; means the field is unset; clusters use adaptive capacity by default on a provider that supports it. Possible values are &#x60;ENABLED&#x60; and &#x60;DISABLED&#x60;. | [optional] 
**AdvancedConfiguration** | Pointer to [**ApiAtlasClusterAdvancedConfiguration**](ApiAtlasClusterAdvancedConfiguration.md) |  | [optional] 
**BackupEnabled** | Pointer to **bool** | Flag that indicates whether Atlas backs up the cluster.  On Atlas Core clusters, dedicated clusters use [Cloud Backups](https://www.mongodb.com/docs/atlas/backup/cloud-backup/overview/) and Flex clusters use [Flex Cluster Backups](https://www.mongodb.com/docs/atlas/backup/cloud-backup/flex-cluster-backup/). Default value is &#x60;false&#x60;. For clusters that use local [NVMe SSDs](https://www.mongodb.com/docs/atlas/manage-clusters/#nvme-storage) for storage, you can&#39;t disable backup, so you must set &#x60;backupEnabled&#x60; to &#x60;true&#x60;.  On Atlas Infinite clusters, the &#x60;backupEnabled&#x60; flag controls Additional Backup Retention, not whether backups run. To retain snapshots beyond the 24-hour window, set &#x60;backupEnabled&#x60; to &#x60;true&#x60;. For Atlas Infinite clusters, continuous cloud backups are enabled by default, always run, and include a 24-hour window in which you can restore to any point in time. Atlas then applies your snapshot retention policies. To keep only the included window under an Atlas-managed retention policy that you can&#39;t edit, set &#x60;backupEnabled&#x60; to &#x60;false&#x60;. A cluster covered by a Data Protection policy has this flag set to &#x60;true&#x60; regardless of the requested value. Default value is &#x60;true&#x60;. | [optional] 
**BiConnector** | Pointer to [**BiConnector**](BiConnector.md) |  | [optional] 
**ClusterType** | Pointer to **string** | Configuration of nodes that comprise the cluster. Possible values are &#x60;REPLICASET&#x60;, &#x60;SHARDED&#x60;, and &#x60;GEOSHARDED&#x60;. | [optional] 
**ConfigServerManagementMode** | Pointer to **string** | Config Server Management Mode for creating or updating a sharded cluster. When configured as &#x60;ATLAS_MANAGED&#x60;, Atlas may automatically switch the cluster&#39;s config server type for optimal performance and savings. When configured as &#x60;FIXED_TO_DEDICATED&#x60;, the cluster will always use a dedicated config server. Possible values are &#x60;ATLAS_MANAGED&#x60; and &#x60;FIXED_TO_DEDICATED&#x60;. | [optional] [default to "ATLAS_MANAGED"]
**ConfigServerType** | Pointer to **string** | Describes a sharded cluster&#39;s config server type. Possible values are &#x60;DEDICATED&#x60; and &#x60;EMBEDDED&#x60;. | [optional] [readonly] 
**ConnectionStrings** | Pointer to [**ClusterConnectionStrings**](ClusterConnectionStrings.md) |  | [optional] 
**CreateDate** | Pointer to **time.Time** | Date and time when MongoDB Cloud created this cluster. This parameter expresses its value in ISO 8601 format in UTC. | [optional] [readonly] 
**DatabaseEdition** | Pointer to **string** | Available in Public Preview: Optional field that indicates whether your cluster will be Atlas INFINITE or CORE. You can set it only when you create the cluster, or when you upgrade a Free or Flex cluster to a dedicated cluster. This value is immutable once the dedicated cluster exists; attempting to change it on an update request returns an error. Possible values are &#x60;CORE&#x60; and &#x60;INFINITE&#x60;. | [optional] 
**DiskWarmingMode** | Pointer to **string** | Disk warming mode selection. Possible values are &#x60;FULLY_WARMED&#x60; and &#x60;VISIBLE_EARLIER&#x60;. | [optional] [default to "FULLY_WARMED"]
**EffectiveDatabaseEdition** | Pointer to **string** | Available in Public Preview: Field that represents whether your cluster is Atlas INFINITE or CORE. This is read-only and always returned in the response. It reflects the actual cluster state. This value matches &#x60;databaseEdition&#x60; if it was set, otherwise it reflects the default database edition assigned to the cluster. Possible values are &#x60;CORE&#x60; and &#x60;INFINITE&#x60;. | [optional] [readonly] 
**EffectiveReplicationSpecs** | Pointer to [**[]ReplicationSpec20240805**](ReplicationSpec20240805.md) | List of settings that represent the actual cluster state. This is read-only and always returned in the response. It reflects the current cluster configuration, which may differ from &#x60;replicationSpecs&#x60; due to system-managed changes. | [optional] [readonly] 
**EncryptionAtRestProvider** | Pointer to **string** | Cloud service provider that manages your customer keys to provide an additional layer of encryption at rest for the cluster. To enable customer key management for encryption at rest, the cluster &#x60;replicationSpecs[n].regionConfigs[m].{type}Specs.instanceSize&#x60; setting must be &#x60;M10&#x60; or higher and &#x60;\&quot;backupEnabled\&quot; : false&#x60; or omitted entirely. Possible values are &#x60;NONE&#x60;, &#x60;AWS&#x60;, &#x60;AZURE&#x60;, and &#x60;GCP&#x60;. | [optional] 
**FeatureCompatibilityVersion** | Pointer to **string** | Feature compatibility version of the cluster. This will always appear regardless of whether FCV is pinned. | [optional] [readonly] 
**FeatureCompatibilityVersionExpirationDate** | Pointer to **time.Time** | Feature compatibility version expiration date. Will only appear if FCV is pinned. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**GlobalClusterSelfManagedSharding** | Pointer to **bool** | Set this field to configure the Sharding Management Mode when creating a new Global Cluster.  When set to false, the management mode is set to Atlas-Managed Sharding. This mode fully manages the sharding of your Global Cluster and is built to provide a seamless deployment experience.  When set to true, the management mode is set to Self-Managed Sharding. This mode leaves the management of shards in your hands and is built to provide an advanced and flexible deployment experience.  This setting cannot be changed once the cluster is deployed. | [optional] 
**GroupId** | Pointer to **string** | Unique 24-hexadecimal character string that identifies the project. | [optional] [readonly] 
**Id** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the cluster. | [optional] [readonly] 
**InternalClusterRole** | Pointer to **string** | Internal classification of the cluster&#39;s role. Possible values: &#x60;NONE&#x60; (regular user cluster), &#x60;SYSTEM_CLUSTER&#x60; (system cluster for backup), &#x60;INTERNAL_SHADOW_CLUSTER&#x60; (internal use shadow cluster for testing). | [optional] [readonly] 
**Labels** | Pointer to [**[]ComponentLabel**](ComponentLabel.md) | Deprecated: Cluster labels will be removed in a future release. We strongly recommend that you use Resource Tags instead.  Collection of key-value pairs between 1 to 255 characters in length that tag and categorize the cluster. The MongoDB Cloud console doesn&#39;t display your labels. | [optional] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**MongoDBEmployeeAccessGrant** | Pointer to [**EmployeeAccessGrant**](EmployeeAccessGrant.md) |  | [optional] 
**MongoDBMajorVersion** | Pointer to **string** | MongoDB major version of the cluster. Set to the binary major version.   On creation: Choose from the available versions of MongoDB, or leave unspecified for the current recommended default in the MongoDB Cloud platform. The recommended version is a recent Long Term Support version. The default is not guaranteed to be the most recently released version throughout the entire release cycle. For versions available in a specific project, see the linked documentation or use the API endpoint for [project LTS versions endpoint](#tag/Projects/operation/getProjectLtsVersions).   On update: Increase version only by 1 major version at a time. If the cluster is pinned to a MongoDB feature compatibility version exactly one major version below the current MongoDB version, the MongoDB version can be downgraded to the previous major version. | [optional] 
**MongoDBVersion** | Pointer to **string** | Version of MongoDB that the cluster runs. | [optional] [readonly] 
**Name** | **string** | Human-readable label that identifies the cluster. | 
**Paused** | Pointer to **bool** | Flag that indicates whether the cluster is paused. | [optional] 
**PitEnabled** | Pointer to **bool** | Flag that indicates whether the cluster uses continuous cloud backups.  For Atlas Infinite clusters, continuous cloud backups always run. Omit this field or set it to &#x60;true&#x60;. Setting it to &#x60;false&#x60; returns an invalid attribute error. | [optional] 
**RedactClientLogData** | Pointer to **bool** | Enable or disable log redaction.  This setting configures the &#x60;&#x60;mongod&#x60;&#x60; or &#x60;&#x60;mongos&#x60;&#x60; to redact any document field contents from a message accompanying a given log event before logging. This prevents the program from writing potentially sensitive data stored on the database to the diagnostic log. Metadata such as error or operation codes, line numbers, and source file names are still visible in the logs.  Use &#x60;&#x60;redactClientLogData&#x60;&#x60; in conjunction with Encryption at Rest and TLS/SSL (Transport Encryption) to assist compliance with regulatory requirements.  *Note*: changing this setting on a cluster will trigger a rolling restart as soon as the cluster is updated. | [optional] 
**ReplicaSetScalingStrategy** | Pointer to **string** | Set this field to configure the replica set scaling mode for your cluster.  By default, Atlas scales under &#x60;WORKLOAD_TYPE&#x60;. This mode allows Atlas to scale your analytics nodes in parallel to your operational nodes.  When configured as &#x60;SEQUENTIAL&#x60;, Atlas scales all nodes sequentially. This mode is intended for steady-state workloads and applications performing latency-sensitive secondary reads.  When configured as &#x60;NODE_TYPE&#x60;, Atlas scales your electable nodes in parallel with your read-only and analytics nodes. This mode is intended for large, dynamic workloads requiring frequent and timely cluster tier scaling. This is the fastest scaling strategy, but it might impact latency of workloads when performing extensive secondary reads. Possible values are &#x60;SEQUENTIAL&#x60;, &#x60;WORKLOAD_TYPE&#x60;, and &#x60;NODE_TYPE&#x60;. | [optional] [default to "WORKLOAD_TYPE"]
**ReplicationSpecs** | Pointer to [**[]ReplicationSpec20240805**](ReplicationSpec20240805.md) | List of settings that configure your cluster regions. This array has one object per shard representing node configurations in each shard. For replica sets there is only one object representing node configurations. | [optional] 
**RetainBackups** | Pointer to **bool** | Flag that indicates whether the cluster retains backups. | [optional] [default to false]
**RootCertType** | Pointer to **string** | Root Certificate Authority that MongoDB Atlas cluster uses. MongoDB Cloud supports Internet Security Research Group. Possible values are &#x60;ISRGROOTX1&#x60;. | [optional] [default to "ISRGROOTX1"]
**SearchAutoMigration** | Pointer to [**SearchAutoMigration**](SearchAutoMigration.md) |  | [optional] 
**StateName** | Pointer to **string** | Human-readable label that indicates any current activity being taken on this cluster by the Atlas control plane. With the exception of CREATING and DELETING states, clusters should always be available and have a Primary node even when in states indicating ongoing activity.   - &#x60;IDLE&#x60;: Atlas is making no changes to this cluster and all changes requested via the UI or API can be assumed to have been applied.  - &#x60;CREATING&#x60;: A cluster being provisioned for the very first time returns state CREATING until it is ready for connections. Ensure IP Access List and DB Users are configured before attempting to connect.  - &#x60;UPDATING&#x60;: A change requested via the UI, API, AutoScaling, or other scheduled activity is taking place.  - &#x60;DELETING&#x60;: The cluster is in the process of deletion and will soon be deleted.  - &#x60;REPAIRING&#x60;: One or more nodes in the cluster are being returned to service by the Atlas control plane. Other nodes should continue to provide service as normal. Possible values are &#x60;IDLE&#x60;, &#x60;CREATING&#x60;, &#x60;UPDATING&#x60;, &#x60;DELETING&#x60;, and &#x60;REPAIRING&#x60;. | [optional] [readonly] 
**Tags** | Pointer to [**[]ResourceTag**](ResourceTag.md) | List that contains key-value pairs between 1 to 255 characters in length for tagging and categorizing the cluster. | [optional] 
**TerminationProtectionEnabled** | Pointer to **bool** | Flag that indicates whether termination protection is enabled on the cluster. If set to &#x60;true&#x60;, MongoDB Cloud won&#39;t delete the cluster. If set to &#x60;false&#x60;, MongoDB Cloud will delete the cluster. | [optional] [default to false]
**UseAwsTimeBasedSnapshotCopyForFastInitialSync** | Pointer to **bool** | Flag that indicates whether AWS time-based snapshot copies will be used instead of slower standard snapshot copies during fast Atlas cross-region initial syncs. This flag is only relevant for clusters containing AWS nodes. | [optional] [default to false]
**VersionReleaseSystem** | Pointer to **string** | Method by which the cluster maintains the MongoDB versions. If value is &#x60;CONTINUOUS&#x60;, you must not specify &#x60;mongoDBMajorVersion&#x60;. Possible values are &#x60;LTS&#x60; and &#x60;CONTINUOUS&#x60;. | [optional] [default to "LTS"]

## Methods

### NewAtlasTenantClusterUpgradeRequest20240805

`func NewAtlasTenantClusterUpgradeRequest20240805(name string, ) *AtlasTenantClusterUpgradeRequest20240805`

NewAtlasTenantClusterUpgradeRequest20240805 instantiates a new AtlasTenantClusterUpgradeRequest20240805 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAtlasTenantClusterUpgradeRequest20240805WithDefaults

`func NewAtlasTenantClusterUpgradeRequest20240805WithDefaults() *AtlasTenantClusterUpgradeRequest20240805`

NewAtlasTenantClusterUpgradeRequest20240805WithDefaults instantiates a new AtlasTenantClusterUpgradeRequest20240805 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcceptDataRisksAndForceReplicaSetReconfig

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetAcceptDataRisksAndForceReplicaSetReconfig() time.Time`

GetAcceptDataRisksAndForceReplicaSetReconfig returns the AcceptDataRisksAndForceReplicaSetReconfig field if non-nil, zero value otherwise.

### GetAcceptDataRisksAndForceReplicaSetReconfigOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetAcceptDataRisksAndForceReplicaSetReconfigOk() (*time.Time, bool)`

GetAcceptDataRisksAndForceReplicaSetReconfigOk returns a tuple with the AcceptDataRisksAndForceReplicaSetReconfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptDataRisksAndForceReplicaSetReconfig

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetAcceptDataRisksAndForceReplicaSetReconfig(v time.Time)`

SetAcceptDataRisksAndForceReplicaSetReconfig sets AcceptDataRisksAndForceReplicaSetReconfig field to given value.

### HasAcceptDataRisksAndForceReplicaSetReconfig

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasAcceptDataRisksAndForceReplicaSetReconfig() bool`

HasAcceptDataRisksAndForceReplicaSetReconfig returns a boolean if a field has been set.

### SetAcceptDataRisksAndForceReplicaSetReconfigNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetAcceptDataRisksAndForceReplicaSetReconfigNil()`

SetAcceptDataRisksAndForceReplicaSetReconfigNil sets AcceptDataRisksAndForceReplicaSetReconfig to an explicit JSON null when marshaled, overriding any value previously set with SetAcceptDataRisksAndForceReplicaSetReconfig. Calling SetAcceptDataRisksAndForceReplicaSetReconfig again clears the null override.

### GetAdaptiveCapacity

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetAdaptiveCapacity() string`

GetAdaptiveCapacity returns the AdaptiveCapacity field if non-nil, zero value otherwise.

### GetAdaptiveCapacityOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetAdaptiveCapacityOk() (*string, bool)`

GetAdaptiveCapacityOk returns a tuple with the AdaptiveCapacity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdaptiveCapacity

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetAdaptiveCapacity(v string)`

SetAdaptiveCapacity sets AdaptiveCapacity field to given value.

### HasAdaptiveCapacity

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasAdaptiveCapacity() bool`

HasAdaptiveCapacity returns a boolean if a field has been set.

### SetAdaptiveCapacityNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetAdaptiveCapacityNil()`

SetAdaptiveCapacityNil sets AdaptiveCapacity to an explicit JSON null when marshaled, overriding any value previously set with SetAdaptiveCapacity. Calling SetAdaptiveCapacity again clears the null override.

### GetAdvancedConfiguration

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetAdvancedConfiguration() ApiAtlasClusterAdvancedConfiguration`

GetAdvancedConfiguration returns the AdvancedConfiguration field if non-nil, zero value otherwise.

### GetAdvancedConfigurationOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetAdvancedConfigurationOk() (*ApiAtlasClusterAdvancedConfiguration, bool)`

GetAdvancedConfigurationOk returns a tuple with the AdvancedConfiguration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvancedConfiguration

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetAdvancedConfiguration(v ApiAtlasClusterAdvancedConfiguration)`

SetAdvancedConfiguration sets AdvancedConfiguration field to given value.

### HasAdvancedConfiguration

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasAdvancedConfiguration() bool`

HasAdvancedConfiguration returns a boolean if a field has been set.

### SetAdvancedConfigurationNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetAdvancedConfigurationNil()`

SetAdvancedConfigurationNil sets AdvancedConfiguration to an explicit JSON null when marshaled, overriding any value previously set with SetAdvancedConfiguration. Calling SetAdvancedConfiguration again clears the null override.

### GetBackupEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetBackupEnabled() bool`

GetBackupEnabled returns the BackupEnabled field if non-nil, zero value otherwise.

### GetBackupEnabledOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetBackupEnabledOk() (*bool, bool)`

GetBackupEnabledOk returns a tuple with the BackupEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetBackupEnabled(v bool)`

SetBackupEnabled sets BackupEnabled field to given value.

### HasBackupEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasBackupEnabled() bool`

HasBackupEnabled returns a boolean if a field has been set.

### SetBackupEnabledNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetBackupEnabledNil()`

SetBackupEnabledNil sets BackupEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetBackupEnabled. Calling SetBackupEnabled again clears the null override.

### GetBiConnector

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetBiConnector() BiConnector`

GetBiConnector returns the BiConnector field if non-nil, zero value otherwise.

### GetBiConnectorOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetBiConnectorOk() (*BiConnector, bool)`

GetBiConnectorOk returns a tuple with the BiConnector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBiConnector

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetBiConnector(v BiConnector)`

SetBiConnector sets BiConnector field to given value.

### HasBiConnector

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasBiConnector() bool`

HasBiConnector returns a boolean if a field has been set.

### SetBiConnectorNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetBiConnectorNil()`

SetBiConnectorNil sets BiConnector to an explicit JSON null when marshaled, overriding any value previously set with SetBiConnector. Calling SetBiConnector again clears the null override.

### GetClusterType

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetClusterType() string`

GetClusterType returns the ClusterType field if non-nil, zero value otherwise.

### GetClusterTypeOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetClusterTypeOk() (*string, bool)`

GetClusterTypeOk returns a tuple with the ClusterType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterType

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetClusterType(v string)`

SetClusterType sets ClusterType field to given value.

### HasClusterType

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasClusterType() bool`

HasClusterType returns a boolean if a field has been set.

### SetClusterTypeNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetClusterTypeNil()`

SetClusterTypeNil sets ClusterType to an explicit JSON null when marshaled, overriding any value previously set with SetClusterType. Calling SetClusterType again clears the null override.

### GetConfigServerManagementMode

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetConfigServerManagementMode() string`

GetConfigServerManagementMode returns the ConfigServerManagementMode field if non-nil, zero value otherwise.

### GetConfigServerManagementModeOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetConfigServerManagementModeOk() (*string, bool)`

GetConfigServerManagementModeOk returns a tuple with the ConfigServerManagementMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigServerManagementMode

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetConfigServerManagementMode(v string)`

SetConfigServerManagementMode sets ConfigServerManagementMode field to given value.

### HasConfigServerManagementMode

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasConfigServerManagementMode() bool`

HasConfigServerManagementMode returns a boolean if a field has been set.

### SetConfigServerManagementModeNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetConfigServerManagementModeNil()`

SetConfigServerManagementModeNil sets ConfigServerManagementMode to an explicit JSON null when marshaled, overriding any value previously set with SetConfigServerManagementMode. Calling SetConfigServerManagementMode again clears the null override.

### GetConfigServerType

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetConfigServerType() string`

GetConfigServerType returns the ConfigServerType field if non-nil, zero value otherwise.

### GetConfigServerTypeOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetConfigServerTypeOk() (*string, bool)`

GetConfigServerTypeOk returns a tuple with the ConfigServerType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigServerType

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetConfigServerType(v string)`

SetConfigServerType sets ConfigServerType field to given value.

### HasConfigServerType

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasConfigServerType() bool`

HasConfigServerType returns a boolean if a field has been set.

### SetConfigServerTypeNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetConfigServerTypeNil()`

SetConfigServerTypeNil sets ConfigServerType to an explicit JSON null when marshaled, overriding any value previously set with SetConfigServerType. Calling SetConfigServerType again clears the null override.

### GetConnectionStrings

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetConnectionStrings() ClusterConnectionStrings`

GetConnectionStrings returns the ConnectionStrings field if non-nil, zero value otherwise.

### GetConnectionStringsOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetConnectionStringsOk() (*ClusterConnectionStrings, bool)`

GetConnectionStringsOk returns a tuple with the ConnectionStrings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionStrings

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetConnectionStrings(v ClusterConnectionStrings)`

SetConnectionStrings sets ConnectionStrings field to given value.

### HasConnectionStrings

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasConnectionStrings() bool`

HasConnectionStrings returns a boolean if a field has been set.

### SetConnectionStringsNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetConnectionStringsNil()`

SetConnectionStringsNil sets ConnectionStrings to an explicit JSON null when marshaled, overriding any value previously set with SetConnectionStrings. Calling SetConnectionStrings again clears the null override.

### GetCreateDate

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetCreateDate() time.Time`

GetCreateDate returns the CreateDate field if non-nil, zero value otherwise.

### GetCreateDateOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetCreateDateOk() (*time.Time, bool)`

GetCreateDateOk returns a tuple with the CreateDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateDate

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetCreateDate(v time.Time)`

SetCreateDate sets CreateDate field to given value.

### HasCreateDate

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasCreateDate() bool`

HasCreateDate returns a boolean if a field has been set.

### SetCreateDateNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetCreateDateNil()`

SetCreateDateNil sets CreateDate to an explicit JSON null when marshaled, overriding any value previously set with SetCreateDate. Calling SetCreateDate again clears the null override.

### GetDatabaseEdition

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetDatabaseEdition() string`

GetDatabaseEdition returns the DatabaseEdition field if non-nil, zero value otherwise.

### GetDatabaseEditionOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetDatabaseEditionOk() (*string, bool)`

GetDatabaseEditionOk returns a tuple with the DatabaseEdition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseEdition

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetDatabaseEdition(v string)`

SetDatabaseEdition sets DatabaseEdition field to given value.

### HasDatabaseEdition

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasDatabaseEdition() bool`

HasDatabaseEdition returns a boolean if a field has been set.

### SetDatabaseEditionNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetDatabaseEditionNil()`

SetDatabaseEditionNil sets DatabaseEdition to an explicit JSON null when marshaled, overriding any value previously set with SetDatabaseEdition. Calling SetDatabaseEdition again clears the null override.

### GetDiskWarmingMode

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetDiskWarmingMode() string`

GetDiskWarmingMode returns the DiskWarmingMode field if non-nil, zero value otherwise.

### GetDiskWarmingModeOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetDiskWarmingModeOk() (*string, bool)`

GetDiskWarmingModeOk returns a tuple with the DiskWarmingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiskWarmingMode

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetDiskWarmingMode(v string)`

SetDiskWarmingMode sets DiskWarmingMode field to given value.

### HasDiskWarmingMode

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasDiskWarmingMode() bool`

HasDiskWarmingMode returns a boolean if a field has been set.

### SetDiskWarmingModeNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetDiskWarmingModeNil()`

SetDiskWarmingModeNil sets DiskWarmingMode to an explicit JSON null when marshaled, overriding any value previously set with SetDiskWarmingMode. Calling SetDiskWarmingMode again clears the null override.

### GetEffectiveDatabaseEdition

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetEffectiveDatabaseEdition() string`

GetEffectiveDatabaseEdition returns the EffectiveDatabaseEdition field if non-nil, zero value otherwise.

### GetEffectiveDatabaseEditionOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetEffectiveDatabaseEditionOk() (*string, bool)`

GetEffectiveDatabaseEditionOk returns a tuple with the EffectiveDatabaseEdition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveDatabaseEdition

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetEffectiveDatabaseEdition(v string)`

SetEffectiveDatabaseEdition sets EffectiveDatabaseEdition field to given value.

### HasEffectiveDatabaseEdition

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasEffectiveDatabaseEdition() bool`

HasEffectiveDatabaseEdition returns a boolean if a field has been set.

### SetEffectiveDatabaseEditionNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetEffectiveDatabaseEditionNil()`

SetEffectiveDatabaseEditionNil sets EffectiveDatabaseEdition to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveDatabaseEdition. Calling SetEffectiveDatabaseEdition again clears the null override.

### GetEffectiveReplicationSpecs

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetEffectiveReplicationSpecs() []ReplicationSpec20240805`

GetEffectiveReplicationSpecs returns the EffectiveReplicationSpecs field if non-nil, zero value otherwise.

### GetEffectiveReplicationSpecsOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetEffectiveReplicationSpecsOk() (*[]ReplicationSpec20240805, bool)`

GetEffectiveReplicationSpecsOk returns a tuple with the EffectiveReplicationSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveReplicationSpecs

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetEffectiveReplicationSpecs(v []ReplicationSpec20240805)`

SetEffectiveReplicationSpecs sets EffectiveReplicationSpecs field to given value.

### HasEffectiveReplicationSpecs

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasEffectiveReplicationSpecs() bool`

HasEffectiveReplicationSpecs returns a boolean if a field has been set.

### SetEffectiveReplicationSpecsNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetEffectiveReplicationSpecsNil()`

SetEffectiveReplicationSpecsNil sets EffectiveReplicationSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetEffectiveReplicationSpecs. Calling SetEffectiveReplicationSpecs again clears the null override.

### GetEncryptionAtRestProvider

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetEncryptionAtRestProvider() string`

GetEncryptionAtRestProvider returns the EncryptionAtRestProvider field if non-nil, zero value otherwise.

### GetEncryptionAtRestProviderOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetEncryptionAtRestProviderOk() (*string, bool)`

GetEncryptionAtRestProviderOk returns a tuple with the EncryptionAtRestProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptionAtRestProvider

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetEncryptionAtRestProvider(v string)`

SetEncryptionAtRestProvider sets EncryptionAtRestProvider field to given value.

### HasEncryptionAtRestProvider

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasEncryptionAtRestProvider() bool`

HasEncryptionAtRestProvider returns a boolean if a field has been set.

### SetEncryptionAtRestProviderNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetEncryptionAtRestProviderNil()`

SetEncryptionAtRestProviderNil sets EncryptionAtRestProvider to an explicit JSON null when marshaled, overriding any value previously set with SetEncryptionAtRestProvider. Calling SetEncryptionAtRestProvider again clears the null override.

### GetFeatureCompatibilityVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetFeatureCompatibilityVersion() string`

GetFeatureCompatibilityVersion returns the FeatureCompatibilityVersion field if non-nil, zero value otherwise.

### GetFeatureCompatibilityVersionOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetFeatureCompatibilityVersionOk() (*string, bool)`

GetFeatureCompatibilityVersionOk returns a tuple with the FeatureCompatibilityVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatureCompatibilityVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetFeatureCompatibilityVersion(v string)`

SetFeatureCompatibilityVersion sets FeatureCompatibilityVersion field to given value.

### HasFeatureCompatibilityVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasFeatureCompatibilityVersion() bool`

HasFeatureCompatibilityVersion returns a boolean if a field has been set.

### SetFeatureCompatibilityVersionNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetFeatureCompatibilityVersionNil()`

SetFeatureCompatibilityVersionNil sets FeatureCompatibilityVersion to an explicit JSON null when marshaled, overriding any value previously set with SetFeatureCompatibilityVersion. Calling SetFeatureCompatibilityVersion again clears the null override.

### GetFeatureCompatibilityVersionExpirationDate

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetFeatureCompatibilityVersionExpirationDate() time.Time`

GetFeatureCompatibilityVersionExpirationDate returns the FeatureCompatibilityVersionExpirationDate field if non-nil, zero value otherwise.

### GetFeatureCompatibilityVersionExpirationDateOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetFeatureCompatibilityVersionExpirationDateOk() (*time.Time, bool)`

GetFeatureCompatibilityVersionExpirationDateOk returns a tuple with the FeatureCompatibilityVersionExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFeatureCompatibilityVersionExpirationDate

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetFeatureCompatibilityVersionExpirationDate(v time.Time)`

SetFeatureCompatibilityVersionExpirationDate sets FeatureCompatibilityVersionExpirationDate field to given value.

### HasFeatureCompatibilityVersionExpirationDate

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasFeatureCompatibilityVersionExpirationDate() bool`

HasFeatureCompatibilityVersionExpirationDate returns a boolean if a field has been set.

### SetFeatureCompatibilityVersionExpirationDateNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetFeatureCompatibilityVersionExpirationDateNil()`

SetFeatureCompatibilityVersionExpirationDateNil sets FeatureCompatibilityVersionExpirationDate to an explicit JSON null when marshaled, overriding any value previously set with SetFeatureCompatibilityVersionExpirationDate. Calling SetFeatureCompatibilityVersionExpirationDate again clears the null override.

### GetGlobalClusterSelfManagedSharding

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetGlobalClusterSelfManagedSharding() bool`

GetGlobalClusterSelfManagedSharding returns the GlobalClusterSelfManagedSharding field if non-nil, zero value otherwise.

### GetGlobalClusterSelfManagedShardingOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetGlobalClusterSelfManagedShardingOk() (*bool, bool)`

GetGlobalClusterSelfManagedShardingOk returns a tuple with the GlobalClusterSelfManagedSharding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalClusterSelfManagedSharding

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetGlobalClusterSelfManagedSharding(v bool)`

SetGlobalClusterSelfManagedSharding sets GlobalClusterSelfManagedSharding field to given value.

### HasGlobalClusterSelfManagedSharding

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasGlobalClusterSelfManagedSharding() bool`

HasGlobalClusterSelfManagedSharding returns a boolean if a field has been set.

### SetGlobalClusterSelfManagedShardingNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetGlobalClusterSelfManagedShardingNil()`

SetGlobalClusterSelfManagedShardingNil sets GlobalClusterSelfManagedSharding to an explicit JSON null when marshaled, overriding any value previously set with SetGlobalClusterSelfManagedSharding. Calling SetGlobalClusterSelfManagedSharding again clears the null override.

### GetGroupId

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### SetGroupIdNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetGroupIdNil()`

SetGroupIdNil sets GroupId to an explicit JSON null when marshaled, overriding any value previously set with SetGroupId. Calling SetGroupId again clears the null override.

### GetId

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetInternalClusterRole

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetInternalClusterRole() string`

GetInternalClusterRole returns the InternalClusterRole field if non-nil, zero value otherwise.

### GetInternalClusterRoleOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetInternalClusterRoleOk() (*string, bool)`

GetInternalClusterRoleOk returns a tuple with the InternalClusterRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternalClusterRole

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetInternalClusterRole(v string)`

SetInternalClusterRole sets InternalClusterRole field to given value.

### HasInternalClusterRole

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasInternalClusterRole() bool`

HasInternalClusterRole returns a boolean if a field has been set.

### SetInternalClusterRoleNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetInternalClusterRoleNil()`

SetInternalClusterRoleNil sets InternalClusterRole to an explicit JSON null when marshaled, overriding any value previously set with SetInternalClusterRole. Calling SetInternalClusterRole again clears the null override.

### GetLabels

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetLabels() []ComponentLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetLabelsOk() (*[]ComponentLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetLabels(v []ComponentLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasLabels() bool`

HasLabels returns a boolean if a field has been set.

### SetLabelsNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetLabelsNil()`

SetLabelsNil sets Labels to an explicit JSON null when marshaled, overriding any value previously set with SetLabels. Calling SetLabels again clears the null override.

### GetLinks

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetMongoDBEmployeeAccessGrant

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetMongoDBEmployeeAccessGrant() EmployeeAccessGrant`

GetMongoDBEmployeeAccessGrant returns the MongoDBEmployeeAccessGrant field if non-nil, zero value otherwise.

### GetMongoDBEmployeeAccessGrantOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetMongoDBEmployeeAccessGrantOk() (*EmployeeAccessGrant, bool)`

GetMongoDBEmployeeAccessGrantOk returns a tuple with the MongoDBEmployeeAccessGrant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMongoDBEmployeeAccessGrant

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetMongoDBEmployeeAccessGrant(v EmployeeAccessGrant)`

SetMongoDBEmployeeAccessGrant sets MongoDBEmployeeAccessGrant field to given value.

### HasMongoDBEmployeeAccessGrant

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasMongoDBEmployeeAccessGrant() bool`

HasMongoDBEmployeeAccessGrant returns a boolean if a field has been set.

### SetMongoDBEmployeeAccessGrantNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetMongoDBEmployeeAccessGrantNil()`

SetMongoDBEmployeeAccessGrantNil sets MongoDBEmployeeAccessGrant to an explicit JSON null when marshaled, overriding any value previously set with SetMongoDBEmployeeAccessGrant. Calling SetMongoDBEmployeeAccessGrant again clears the null override.

### GetMongoDBMajorVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetMongoDBMajorVersion() string`

GetMongoDBMajorVersion returns the MongoDBMajorVersion field if non-nil, zero value otherwise.

### GetMongoDBMajorVersionOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetMongoDBMajorVersionOk() (*string, bool)`

GetMongoDBMajorVersionOk returns a tuple with the MongoDBMajorVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMongoDBMajorVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetMongoDBMajorVersion(v string)`

SetMongoDBMajorVersion sets MongoDBMajorVersion field to given value.

### HasMongoDBMajorVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasMongoDBMajorVersion() bool`

HasMongoDBMajorVersion returns a boolean if a field has been set.

### SetMongoDBMajorVersionNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetMongoDBMajorVersionNil()`

SetMongoDBMajorVersionNil sets MongoDBMajorVersion to an explicit JSON null when marshaled, overriding any value previously set with SetMongoDBMajorVersion. Calling SetMongoDBMajorVersion again clears the null override.

### GetMongoDBVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetMongoDBVersion() string`

GetMongoDBVersion returns the MongoDBVersion field if non-nil, zero value otherwise.

### GetMongoDBVersionOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetMongoDBVersionOk() (*string, bool)`

GetMongoDBVersionOk returns a tuple with the MongoDBVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMongoDBVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetMongoDBVersion(v string)`

SetMongoDBVersion sets MongoDBVersion field to given value.

### HasMongoDBVersion

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasMongoDBVersion() bool`

HasMongoDBVersion returns a boolean if a field has been set.

### SetMongoDBVersionNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetMongoDBVersionNil()`

SetMongoDBVersionNil sets MongoDBVersion to an explicit JSON null when marshaled, overriding any value previously set with SetMongoDBVersion. Calling SetMongoDBVersion again clears the null override.

### GetName

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetName(v string)`

SetName sets Name field to given value.

### GetPaused

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetPaused() bool`

GetPaused returns the Paused field if non-nil, zero value otherwise.

### GetPausedOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetPausedOk() (*bool, bool)`

GetPausedOk returns a tuple with the Paused field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaused

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetPaused(v bool)`

SetPaused sets Paused field to given value.

### HasPaused

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasPaused() bool`

HasPaused returns a boolean if a field has been set.

### SetPausedNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetPausedNil()`

SetPausedNil sets Paused to an explicit JSON null when marshaled, overriding any value previously set with SetPaused. Calling SetPaused again clears the null override.

### GetPitEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetPitEnabled() bool`

GetPitEnabled returns the PitEnabled field if non-nil, zero value otherwise.

### GetPitEnabledOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetPitEnabledOk() (*bool, bool)`

GetPitEnabledOk returns a tuple with the PitEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPitEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetPitEnabled(v bool)`

SetPitEnabled sets PitEnabled field to given value.

### HasPitEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasPitEnabled() bool`

HasPitEnabled returns a boolean if a field has been set.

### SetPitEnabledNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetPitEnabledNil()`

SetPitEnabledNil sets PitEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetPitEnabled. Calling SetPitEnabled again clears the null override.

### GetRedactClientLogData

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetRedactClientLogData() bool`

GetRedactClientLogData returns the RedactClientLogData field if non-nil, zero value otherwise.

### GetRedactClientLogDataOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetRedactClientLogDataOk() (*bool, bool)`

GetRedactClientLogDataOk returns a tuple with the RedactClientLogData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedactClientLogData

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetRedactClientLogData(v bool)`

SetRedactClientLogData sets RedactClientLogData field to given value.

### HasRedactClientLogData

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasRedactClientLogData() bool`

HasRedactClientLogData returns a boolean if a field has been set.

### SetRedactClientLogDataNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetRedactClientLogDataNil()`

SetRedactClientLogDataNil sets RedactClientLogData to an explicit JSON null when marshaled, overriding any value previously set with SetRedactClientLogData. Calling SetRedactClientLogData again clears the null override.

### GetReplicaSetScalingStrategy

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetReplicaSetScalingStrategy() string`

GetReplicaSetScalingStrategy returns the ReplicaSetScalingStrategy field if non-nil, zero value otherwise.

### GetReplicaSetScalingStrategyOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetReplicaSetScalingStrategyOk() (*string, bool)`

GetReplicaSetScalingStrategyOk returns a tuple with the ReplicaSetScalingStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplicaSetScalingStrategy

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetReplicaSetScalingStrategy(v string)`

SetReplicaSetScalingStrategy sets ReplicaSetScalingStrategy field to given value.

### HasReplicaSetScalingStrategy

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasReplicaSetScalingStrategy() bool`

HasReplicaSetScalingStrategy returns a boolean if a field has been set.

### SetReplicaSetScalingStrategyNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetReplicaSetScalingStrategyNil()`

SetReplicaSetScalingStrategyNil sets ReplicaSetScalingStrategy to an explicit JSON null when marshaled, overriding any value previously set with SetReplicaSetScalingStrategy. Calling SetReplicaSetScalingStrategy again clears the null override.

### GetReplicationSpecs

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetReplicationSpecs() []ReplicationSpec20240805`

GetReplicationSpecs returns the ReplicationSpecs field if non-nil, zero value otherwise.

### GetReplicationSpecsOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetReplicationSpecsOk() (*[]ReplicationSpec20240805, bool)`

GetReplicationSpecsOk returns a tuple with the ReplicationSpecs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplicationSpecs

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetReplicationSpecs(v []ReplicationSpec20240805)`

SetReplicationSpecs sets ReplicationSpecs field to given value.

### HasReplicationSpecs

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasReplicationSpecs() bool`

HasReplicationSpecs returns a boolean if a field has been set.

### SetReplicationSpecsNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetReplicationSpecsNil()`

SetReplicationSpecsNil sets ReplicationSpecs to an explicit JSON null when marshaled, overriding any value previously set with SetReplicationSpecs. Calling SetReplicationSpecs again clears the null override.

### GetRetainBackups

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetRetainBackups() bool`

GetRetainBackups returns the RetainBackups field if non-nil, zero value otherwise.

### GetRetainBackupsOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetRetainBackupsOk() (*bool, bool)`

GetRetainBackupsOk returns a tuple with the RetainBackups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetainBackups

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetRetainBackups(v bool)`

SetRetainBackups sets RetainBackups field to given value.

### HasRetainBackups

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasRetainBackups() bool`

HasRetainBackups returns a boolean if a field has been set.

### SetRetainBackupsNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetRetainBackupsNil()`

SetRetainBackupsNil sets RetainBackups to an explicit JSON null when marshaled, overriding any value previously set with SetRetainBackups. Calling SetRetainBackups again clears the null override.

### GetRootCertType

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetRootCertType() string`

GetRootCertType returns the RootCertType field if non-nil, zero value otherwise.

### GetRootCertTypeOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetRootCertTypeOk() (*string, bool)`

GetRootCertTypeOk returns a tuple with the RootCertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRootCertType

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetRootCertType(v string)`

SetRootCertType sets RootCertType field to given value.

### HasRootCertType

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasRootCertType() bool`

HasRootCertType returns a boolean if a field has been set.

### SetRootCertTypeNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetRootCertTypeNil()`

SetRootCertTypeNil sets RootCertType to an explicit JSON null when marshaled, overriding any value previously set with SetRootCertType. Calling SetRootCertType again clears the null override.

### GetSearchAutoMigration

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetSearchAutoMigration() SearchAutoMigration`

GetSearchAutoMigration returns the SearchAutoMigration field if non-nil, zero value otherwise.

### GetSearchAutoMigrationOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetSearchAutoMigrationOk() (*SearchAutoMigration, bool)`

GetSearchAutoMigrationOk returns a tuple with the SearchAutoMigration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchAutoMigration

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetSearchAutoMigration(v SearchAutoMigration)`

SetSearchAutoMigration sets SearchAutoMigration field to given value.

### HasSearchAutoMigration

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasSearchAutoMigration() bool`

HasSearchAutoMigration returns a boolean if a field has been set.

### SetSearchAutoMigrationNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetSearchAutoMigrationNil()`

SetSearchAutoMigrationNil sets SearchAutoMigration to an explicit JSON null when marshaled, overriding any value previously set with SetSearchAutoMigration. Calling SetSearchAutoMigration again clears the null override.

### GetStateName

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetStateName() string`

GetStateName returns the StateName field if non-nil, zero value otherwise.

### GetStateNameOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetStateNameOk() (*string, bool)`

GetStateNameOk returns a tuple with the StateName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateName

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetStateName(v string)`

SetStateName sets StateName field to given value.

### HasStateName

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasStateName() bool`

HasStateName returns a boolean if a field has been set.

### SetStateNameNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetStateNameNil()`

SetStateNameNil sets StateName to an explicit JSON null when marshaled, overriding any value previously set with SetStateName. Calling SetStateName again clears the null override.

### GetTags

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetTags() []ResourceTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetTagsOk() (*[]ResourceTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetTags(v []ResourceTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetTagsNil()`

SetTagsNil sets Tags to an explicit JSON null when marshaled, overriding any value previously set with SetTags. Calling SetTags again clears the null override.

### GetTerminationProtectionEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetTerminationProtectionEnabled() bool`

GetTerminationProtectionEnabled returns the TerminationProtectionEnabled field if non-nil, zero value otherwise.

### GetTerminationProtectionEnabledOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetTerminationProtectionEnabledOk() (*bool, bool)`

GetTerminationProtectionEnabledOk returns a tuple with the TerminationProtectionEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerminationProtectionEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetTerminationProtectionEnabled(v bool)`

SetTerminationProtectionEnabled sets TerminationProtectionEnabled field to given value.

### HasTerminationProtectionEnabled

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasTerminationProtectionEnabled() bool`

HasTerminationProtectionEnabled returns a boolean if a field has been set.

### SetTerminationProtectionEnabledNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetTerminationProtectionEnabledNil()`

SetTerminationProtectionEnabledNil sets TerminationProtectionEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetTerminationProtectionEnabled. Calling SetTerminationProtectionEnabled again clears the null override.

### GetUseAwsTimeBasedSnapshotCopyForFastInitialSync

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetUseAwsTimeBasedSnapshotCopyForFastInitialSync() bool`

GetUseAwsTimeBasedSnapshotCopyForFastInitialSync returns the UseAwsTimeBasedSnapshotCopyForFastInitialSync field if non-nil, zero value otherwise.

### GetUseAwsTimeBasedSnapshotCopyForFastInitialSyncOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetUseAwsTimeBasedSnapshotCopyForFastInitialSyncOk() (*bool, bool)`

GetUseAwsTimeBasedSnapshotCopyForFastInitialSyncOk returns a tuple with the UseAwsTimeBasedSnapshotCopyForFastInitialSync field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseAwsTimeBasedSnapshotCopyForFastInitialSync

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetUseAwsTimeBasedSnapshotCopyForFastInitialSync(v bool)`

SetUseAwsTimeBasedSnapshotCopyForFastInitialSync sets UseAwsTimeBasedSnapshotCopyForFastInitialSync field to given value.

### HasUseAwsTimeBasedSnapshotCopyForFastInitialSync

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasUseAwsTimeBasedSnapshotCopyForFastInitialSync() bool`

HasUseAwsTimeBasedSnapshotCopyForFastInitialSync returns a boolean if a field has been set.

### SetUseAwsTimeBasedSnapshotCopyForFastInitialSyncNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetUseAwsTimeBasedSnapshotCopyForFastInitialSyncNil()`

SetUseAwsTimeBasedSnapshotCopyForFastInitialSyncNil sets UseAwsTimeBasedSnapshotCopyForFastInitialSync to an explicit JSON null when marshaled, overriding any value previously set with SetUseAwsTimeBasedSnapshotCopyForFastInitialSync. Calling SetUseAwsTimeBasedSnapshotCopyForFastInitialSync again clears the null override.

### GetVersionReleaseSystem

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetVersionReleaseSystem() string`

GetVersionReleaseSystem returns the VersionReleaseSystem field if non-nil, zero value otherwise.

### GetVersionReleaseSystemOk

`func (o *AtlasTenantClusterUpgradeRequest20240805) GetVersionReleaseSystemOk() (*string, bool)`

GetVersionReleaseSystemOk returns a tuple with the VersionReleaseSystem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersionReleaseSystem

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetVersionReleaseSystem(v string)`

SetVersionReleaseSystem sets VersionReleaseSystem field to given value.

### HasVersionReleaseSystem

`func (o *AtlasTenantClusterUpgradeRequest20240805) HasVersionReleaseSystem() bool`

HasVersionReleaseSystem returns a boolean if a field has been set.

### SetVersionReleaseSystemNil

`func (o *AtlasTenantClusterUpgradeRequest20240805) SetVersionReleaseSystemNil()`

SetVersionReleaseSystemNil sets VersionReleaseSystem to an explicit JSON null when marshaled, overriding any value previously set with SetVersionReleaseSystem. Calling SetVersionReleaseSystem again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


