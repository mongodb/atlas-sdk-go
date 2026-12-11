// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// LegacyAtlasTenantClusterUpgradeRequest Request containing target state of tenant cluster to be upgraded.
type LegacyAtlasTenantClusterUpgradeRequest struct {
	// If reconfiguration is necessary to regain a primary due to a regional outage, submit this field alongside your topology reconfiguration to request a new regional outage resistant topology. Forced reconfigurations during an outage of the majority of electable nodes carry a risk of data loss if replicated writes (even majority committed writes) have not been replicated to the new primary node. MongoDB Atlas docs contain more information. To proceed with an operation which carries that risk, set `acceptDataRisksAndForceReplicaSetReconfig` to the current date. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	AcceptDataRisksAndForceReplicaSetReconfig *time.Time                            `json:"acceptDataRisksAndForceReplicaSetReconfig,omitempty"`
	AdvancedConfiguration                     *ApiAtlasClusterAdvancedConfiguration `json:"advancedConfiguration,omitempty"`
	AutoScaling                               *ClusterAutoScalingSettings           `json:"autoScaling,omitempty"`
	// Flag that indicates whether the cluster can perform backups. If set to `true`, the cluster can perform backups. You must set this value to `true` for NVMe clusters. Backup uses Cloud Backups for dedicated clusters and Shared Cluster Backups for tenant clusters. If set to `false`, the cluster doesn't use MongoDB Cloud backups.
	BackupEnabled *bool        `json:"backupEnabled,omitempty"`
	BiConnector   *BiConnector `json:"biConnector,omitempty"`
	// Configuration of nodes that comprise the cluster. Possible values are `REPLICASET`, `SHARDED`, and `GEOSHARDED`.
	ClusterType *string `json:"clusterType,omitempty"`
	// Config Server Management Mode for creating or updating a sharded cluster. When configured as `ATLAS_MANAGED`, Atlas may automatically switch the cluster's config server type for optimal performance and savings. When configured as `FIXED_TO_DEDICATED`, the cluster will always use a dedicated config server. Possible values are `ATLAS_MANAGED` and `FIXED_TO_DEDICATED`.
	ConfigServerManagementMode *string `json:"configServerManagementMode,omitempty"`
	// Describes a sharded cluster's config server type. Possible values are `DEDICATED` and `EMBEDDED`.
	// Read only field.
	ConfigServerType  *string                   `json:"configServerType,omitempty"`
	ConnectionStrings *ClusterConnectionStrings `json:"connectionStrings,omitempty"`
	// Date and time when MongoDB Cloud created this serverless instance. MongoDB Cloud represents this timestamp in ISO 8601 format in UTC.
	// Read only field.
	CreateDate *time.Time `json:"createDate,omitempty"`
	// Available in Public Preview: Optional field that indicates whether your cluster will be Atlas INFINITE or CORE. This field applies only to flex and shared clusters. You can set it only when you create the cluster, or when you upgrade a flex cluster to a dedicated cluster. This value is immutable once the dedicated cluster exists; attempting to change it on an update request returns an error. Possible values are `CORE` and `INFINITE`.
	DatabaseEdition *string `json:"databaseEdition,omitempty"`
	// Number of hours after cluster creation that this cluster will be automatically deleted.  This field is used to derive `deleteAfterDate` relative to `createDate`.  When set to null or zero on cluster creation, the cluster will not be automatically deleted.  When set to a positive value on cluster creation, the cluster will be automatically deleted after the specified number of hours.  When updating this field on an existing (non-deleted) cluster, and this is set to null, then existing values are preserved for this & `deleteAfterDate`.  When updating this field on an existing (non-deleted) cluster, and this is set to zero, then `deleteAfterDate` is reset to null (disable auto deletion) regardless of previous configurations.  When updating this field on an existing (non-deleted) cluster, and this is set to a positive value, then `createDate` + `deleteAfterCreationHours` must be later than now else the field update is ignored and existing values are preserved for this & `deleteAfterDate`.
	DeleteAfterCreationHours *int `json:"deleteAfterCreationHours,omitempty"`
	// The date at which this cluster will be automatically deleted.  This parameter expresses its value in the ISO 8601 timestamp format in UTC and is derived based on the `createDate` + `deleteAfterCreationHours`.
	// Read only field.
	DeleteAfterDate *time.Time `json:"deleteAfterDate,omitempty"`
	// Storage capacity of instance data volumes expressed in gigabytes. Increase this number to add capacity.   This value is not configurable on M0/M2/M5 clusters.   MongoDB Cloud requires this parameter if you set `replicationSpecs`.   If you specify a disk size below the minimum (10 GB), this parameter defaults to the minimum disk size value.    Storage charge calculations depend on whether you choose the default value or a custom value.   The maximum value for disk storage cannot exceed 50 times the maximum RAM for the selected cluster. If you require more storage space, consider upgrading your cluster to a higher tier.
	DiskSizeGB *float64 `json:"diskSizeGB,omitempty"`
	// Disk warming mode selection. Possible values are `FULLY_WARMED` and `VISIBLE_EARLIER`.
	DiskWarmingMode *string `json:"diskWarmingMode,omitempty"`
	// Available in Public Preview: Field that represents whether your cluster is Atlas INFINITE or CORE. This field applies only to flex and shared clusters. This is read-only and always returned in the response. It reflects the actual cluster state. This value matches `databaseEdition` if it was set, otherwise it reflects the default database edition assigned to the cluster. Possible values are `CORE` and `INFINITE`.
	// Read only field.
	EffectiveDatabaseEdition *string `json:"effectiveDatabaseEdition,omitempty"`
	// Cloud service provider that manages your customer keys to provide an additional layer of encryption at rest for the cluster. To enable customer key management for encryption at rest, the cluster `replicationSpecs[n].regionConfigs[m].{type}Specs.instanceSize` setting must be `M10` or higher and `\"backupEnabled\" : false` or omitted entirely. Possible values are `NONE`, `AWS`, `AZURE`, and `GCP`.
	EncryptionAtRestProvider *string `json:"encryptionAtRestProvider,omitempty"`
	// Feature compatibility version of the cluster.
	// Read only field.
	FeatureCompatibilityVersion *string `json:"featureCompatibilityVersion,omitempty"`
	// Feature compatibility version expiration date. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	FeatureCompatibilityVersionExpirationDate *time.Time `json:"featureCompatibilityVersionExpirationDate,omitempty"`
	// Set this field to configure the Sharding Management Mode when creating a new Global Cluster.  When set to false, the management mode is set to Atlas-Managed Sharding. This mode fully manages the sharding of your Global Cluster and is built to provide a seamless deployment experience.  When set to true, the management mode is set to Self-Managed Sharding. This mode leaves the management of shards in your hands and is built to provide an advanced and flexible deployment experience.  This setting cannot be changed once the cluster is deployed.
	GlobalClusterSelfManagedSharding *bool `json:"globalClusterSelfManagedSharding,omitempty"`
	// Unique 24-hexadecimal character string that identifies the project.
	// Read only field.
	GroupId *string `json:"groupId,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the cluster.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// Deprecated: Cluster labels will be removed in a future release. We strongly recommend that you use Resource Tags instead.  Collection of key-value pairs between 1 to 255 characters in length that tag and categorize the cluster. The MongoDB Cloud console doesn't display your labels.
	// Deprecated
	Labels *[]ComponentLabel `json:"labels,omitempty"`
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links                      *[]Link              `json:"links,omitempty"`
	MongoDBEmployeeAccessGrant *EmployeeAccessGrant `json:"mongoDBEmployeeAccessGrant,omitempty"`
	// MongoDB major version of the cluster.  On creation: Choose from the available versions of MongoDB, or leave unspecified for the current recommended default in the MongoDB Cloud platform. The recommended version is a recent Long Term Support version. The default is not guaranteed to be the most recently released version throughout the entire release cycle. For versions available in a specific project, see the linked documentation or use the API endpoint for [project LTS versions endpoint](#tag/Projects/operation/getProjectLTSVersions).   On update: Increase version only by 1 major version at a time. If the cluster is pinned to a MongoDB feature compatibility version exactly one major version below the current MongoDB version, the MongoDB version can be downgraded to the previous major version.
	MongoDBMajorVersion *string `json:"mongoDBMajorVersion,omitempty"`
	// Version of MongoDB that the cluster runs.
	MongoDBVersion *string `json:"mongoDBVersion,omitempty"`
	// Base connection string that you can use to connect to the cluster. MongoDB Cloud displays the string only after the cluster starts, not while it builds the cluster.
	// Read only field.
	MongoURI *string `json:"mongoURI,omitempty"`
	// Date and time when someone last updated the connection string. MongoDB Cloud represents this timestamp in ISO 8601 format in UTC.
	// Read only field.
	MongoURIUpdated *time.Time `json:"mongoURIUpdated,omitempty"`
	// Connection string that you can use to connect to the cluster including the `replicaSet`, `ssl`, and `authSource` query parameters with values appropriate for the cluster. You may need to add MongoDB database users. The response returns this parameter once the cluster can receive requests, not while it builds the cluster.
	// Read only field.
	MongoURIWithOptions *string `json:"mongoURIWithOptions,omitempty"`
	// Human-readable label that identifies the cluster.
	Name string `json:"name"`
	// Number of shards up to 50 to deploy for a sharded cluster. The resource returns `1` to indicate a replica set and values of `2` and higher to indicate a sharded cluster. The returned value equals the number of shards in the cluster.
	NumShards *int `json:"numShards,omitempty"`
	// Flag that indicates whether the cluster is paused.
	Paused *bool `json:"paused,omitempty"`
	// Flag that indicates whether the cluster uses continuous cloud backups.
	PitEnabled *bool `json:"pitEnabled,omitempty"`
	// Flag that indicates whether the M10 or higher cluster can perform Cloud Backups. If set to `true`, the cluster can perform backups. If this and `backupEnabled` are set to `false`, the cluster doesn't use MongoDB Cloud backups.
	ProviderBackupEnabled *bool                    `json:"providerBackupEnabled,omitempty"`
	ProviderSettings      *ClusterProviderSettings `json:"providerSettings,omitempty"`
	// Set this field to configure the replica set scaling mode for your cluster.  By default, Atlas scales under `WORKLOAD_TYPE`. This mode allows Atlas to scale your analytics nodes in parallel to your operational nodes.  When configured as `SEQUENTIAL`, Atlas scales all nodes sequentially. This mode is intended for steady-state workloads and applications performing latency-sensitive secondary reads.  When configured as `NODE_TYPE`, Atlas scales your electable nodes in parallel with your read-only and analytics nodes. This mode is intended for large, dynamic workloads requiring frequent and timely cluster tier scaling. This is the fastest scaling strategy, but it might impact latency of workloads when performing extensive secondary reads. Possible values are `SEQUENTIAL`, `WORKLOAD_TYPE`, and `NODE_TYPE`.
	ReplicaSetScalingStrategy *string `json:"replicaSetScalingStrategy,omitempty"`
	// Deprecated: Use `replicationSpecs` instead. Number of members that belong to the replica set. Each member retains a copy of your databases, providing high availability and data redundancy. Possible values are `3`, `5`, and `7`.
	// Deprecated
	ReplicationFactor *int `json:"replicationFactor,omitempty"`
	// Physical location where MongoDB Cloud provisions cluster nodes.
	ReplicationSpec *map[string]RegionSpec `json:"replicationSpec,omitempty"`
	// List of settings that configure your cluster regions.  - For Global Clusters, each object in the array represents one zone where MongoDB Cloud deploys your clusters nodes. - For non-Global sharded clusters and replica sets, the single object represents where MongoDB Cloud deploys your clusters nodes.
	ReplicationSpecs *[]LegacyReplicationSpec `json:"replicationSpecs,omitempty"`
	// Root Certificate Authority that MongoDB Atlas cluster uses. MongoDB Cloud supports Internet Security Research Group. Possible values are `ISRGROOTX1`.
	RootCertType *string `json:"rootCertType,omitempty"`
	// Connection string that you can use to connect to the cluster. The `+srv` modifier forces the connection to use Transport Layer Security (TLS). The `mongoURI` parameter lists additional options.
	// Read only field.
	SrvAddress *string `json:"srvAddress,omitempty"`
	// Human-readable label that indicates any current activity being taken on this cluster by the Atlas control plane. With the exception of CREATING and DELETING states, clusters should always be available and have a Primary node even when in states indicating ongoing activity.   - `IDLE`: Atlas is making no changes to this cluster and all changes requested via the UI or API can be assumed to have been applied.  - `CREATING`: A cluster being provisioned for the very first time returns state CREATING until it is ready for connections. Ensure IP Access List and DB Users are configured before attempting to connect.  - `UPDATING`: A change requested via the UI, API, AutoScaling, or other scheduled activity is taking place.  - `DELETING`: The cluster is in the process of deletion and will soon be deleted.  - `REPAIRING`: One or more nodes in the cluster are being returned to service by the Atlas control plane. Other nodes should continue to provide service as normal. Possible values are `IDLE`, `CREATING`, `UPDATING`, `DELETING`, and `REPAIRING`.
	// Read only field.
	StateName *string `json:"stateName,omitempty"`
	// List that contains key-value pairs between 1 to 255 characters in length for tagging and categorizing the cluster.
	Tags *[]ResourceTag `json:"tags,omitempty"`
	// Flag that indicates whether termination protection is enabled on the cluster. If set to `true`, MongoDB Cloud won't delete the cluster. If set to `false`, MongoDB Cloud will delete the cluster.
	TerminationProtectionEnabled *bool `json:"terminationProtectionEnabled,omitempty"`
	// Method by which the cluster maintains the MongoDB versions. If value is `CONTINUOUS`, you must not specify `mongoDBMajorVersion`. Possible values are `LTS` and `CONTINUOUS`.
	VersionReleaseSystem *string `json:"versionReleaseSystem,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o LegacyAtlasTenantClusterUpgradeRequest) MarshalJSON() ([]byte, error) {
	type noMethod LegacyAtlasTenantClusterUpgradeRequest
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewLegacyAtlasTenantClusterUpgradeRequest instantiates a new LegacyAtlasTenantClusterUpgradeRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewLegacyAtlasTenantClusterUpgradeRequest(name string) *LegacyAtlasTenantClusterUpgradeRequest {
	this := LegacyAtlasTenantClusterUpgradeRequest{}
	var configServerManagementMode string = "ATLAS_MANAGED"
	this.ConfigServerManagementMode = &configServerManagementMode
	var diskWarmingMode string = "FULLY_WARMED"
	this.DiskWarmingMode = &diskWarmingMode
	this.Name = name
	var numShards int = 1
	this.NumShards = &numShards
	var replicaSetScalingStrategy string = "WORKLOAD_TYPE"
	this.ReplicaSetScalingStrategy = &replicaSetScalingStrategy
	var replicationFactor int = 3
	this.ReplicationFactor = &replicationFactor
	var rootCertType string = "ISRGROOTX1"
	this.RootCertType = &rootCertType
	var terminationProtectionEnabled bool = false
	this.TerminationProtectionEnabled = &terminationProtectionEnabled
	var versionReleaseSystem string = "LTS"
	this.VersionReleaseSystem = &versionReleaseSystem
	return &this
}

// NewLegacyAtlasTenantClusterUpgradeRequestWithDefaults instantiates a new LegacyAtlasTenantClusterUpgradeRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewLegacyAtlasTenantClusterUpgradeRequestWithDefaults() *LegacyAtlasTenantClusterUpgradeRequest {
	this := LegacyAtlasTenantClusterUpgradeRequest{}
	var configServerManagementMode string = "ATLAS_MANAGED"
	this.ConfigServerManagementMode = &configServerManagementMode
	var diskWarmingMode string = "FULLY_WARMED"
	this.DiskWarmingMode = &diskWarmingMode
	var numShards int = 1
	this.NumShards = &numShards
	var replicaSetScalingStrategy string = "WORKLOAD_TYPE"
	this.ReplicaSetScalingStrategy = &replicaSetScalingStrategy
	var replicationFactor int = 3
	this.ReplicationFactor = &replicationFactor
	var rootCertType string = "ISRGROOTX1"
	this.RootCertType = &rootCertType
	var terminationProtectionEnabled bool = false
	this.TerminationProtectionEnabled = &terminationProtectionEnabled
	var versionReleaseSystem string = "LTS"
	this.VersionReleaseSystem = &versionReleaseSystem
	return &this
}

// GetAcceptDataRisksAndForceReplicaSetReconfig returns the AcceptDataRisksAndForceReplicaSetReconfig field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetAcceptDataRisksAndForceReplicaSetReconfig() time.Time {
	if o == nil || IsNil(o.AcceptDataRisksAndForceReplicaSetReconfig) {
		var ret time.Time
		return ret
	}
	return *o.AcceptDataRisksAndForceReplicaSetReconfig
}

// GetAcceptDataRisksAndForceReplicaSetReconfigOk returns a tuple with the AcceptDataRisksAndForceReplicaSetReconfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetAcceptDataRisksAndForceReplicaSetReconfigOk() (*time.Time, bool) {
	if o == nil || IsNil(o.AcceptDataRisksAndForceReplicaSetReconfig) {
		return nil, false
	}

	return o.AcceptDataRisksAndForceReplicaSetReconfig, true
}

// HasAcceptDataRisksAndForceReplicaSetReconfig returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasAcceptDataRisksAndForceReplicaSetReconfig() bool {
	if o != nil && !IsNil(o.AcceptDataRisksAndForceReplicaSetReconfig) {
		return true
	}

	return false
}

// SetAcceptDataRisksAndForceReplicaSetReconfig gets a reference to the given time.Time and assigns it to the AcceptDataRisksAndForceReplicaSetReconfig field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetAcceptDataRisksAndForceReplicaSetReconfig(v time.Time) {
	o.AcceptDataRisksAndForceReplicaSetReconfig = &v
	o.NullFields = removeNullField(o.NullFields, "AcceptDataRisksAndForceReplicaSetReconfig")
}

// SetAcceptDataRisksAndForceReplicaSetReconfigNil sets AcceptDataRisksAndForceReplicaSetReconfig to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetAcceptDataRisksAndForceReplicaSetReconfigNil() {
	o.AcceptDataRisksAndForceReplicaSetReconfig = nil
	o.NullFields = addNullField(o.NullFields, "AcceptDataRisksAndForceReplicaSetReconfig")
}

// GetAdvancedConfiguration returns the AdvancedConfiguration field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetAdvancedConfiguration() ApiAtlasClusterAdvancedConfiguration {
	if o == nil || IsNil(o.AdvancedConfiguration) {
		var ret ApiAtlasClusterAdvancedConfiguration
		return ret
	}
	return *o.AdvancedConfiguration
}

// GetAdvancedConfigurationOk returns a tuple with the AdvancedConfiguration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetAdvancedConfigurationOk() (*ApiAtlasClusterAdvancedConfiguration, bool) {
	if o == nil || IsNil(o.AdvancedConfiguration) {
		return nil, false
	}

	return o.AdvancedConfiguration, true
}

// HasAdvancedConfiguration returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasAdvancedConfiguration() bool {
	if o != nil && !IsNil(o.AdvancedConfiguration) {
		return true
	}

	return false
}

// SetAdvancedConfiguration gets a reference to the given ApiAtlasClusterAdvancedConfiguration and assigns it to the AdvancedConfiguration field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetAdvancedConfiguration(v ApiAtlasClusterAdvancedConfiguration) {
	o.AdvancedConfiguration = &v
	o.NullFields = removeNullField(o.NullFields, "AdvancedConfiguration")
}

// SetAdvancedConfigurationNil sets AdvancedConfiguration to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetAdvancedConfigurationNil() {
	o.AdvancedConfiguration = nil
	o.NullFields = addNullField(o.NullFields, "AdvancedConfiguration")
}

// GetAutoScaling returns the AutoScaling field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetAutoScaling() ClusterAutoScalingSettings {
	if o == nil || IsNil(o.AutoScaling) {
		var ret ClusterAutoScalingSettings
		return ret
	}
	return *o.AutoScaling
}

// GetAutoScalingOk returns a tuple with the AutoScaling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetAutoScalingOk() (*ClusterAutoScalingSettings, bool) {
	if o == nil || IsNil(o.AutoScaling) {
		return nil, false
	}

	return o.AutoScaling, true
}

// HasAutoScaling returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasAutoScaling() bool {
	if o != nil && !IsNil(o.AutoScaling) {
		return true
	}

	return false
}

// SetAutoScaling gets a reference to the given ClusterAutoScalingSettings and assigns it to the AutoScaling field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetAutoScaling(v ClusterAutoScalingSettings) {
	o.AutoScaling = &v
	o.NullFields = removeNullField(o.NullFields, "AutoScaling")
}

// SetAutoScalingNil sets AutoScaling to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetAutoScalingNil() {
	o.AutoScaling = nil
	o.NullFields = addNullField(o.NullFields, "AutoScaling")
}

// GetBackupEnabled returns the BackupEnabled field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetBackupEnabled() bool {
	if o == nil || IsNil(o.BackupEnabled) {
		var ret bool
		return ret
	}
	return *o.BackupEnabled
}

// GetBackupEnabledOk returns a tuple with the BackupEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetBackupEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.BackupEnabled) {
		return nil, false
	}

	return o.BackupEnabled, true
}

// HasBackupEnabled returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasBackupEnabled() bool {
	if o != nil && !IsNil(o.BackupEnabled) {
		return true
	}

	return false
}

// SetBackupEnabled gets a reference to the given bool and assigns it to the BackupEnabled field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetBackupEnabled(v bool) {
	o.BackupEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "BackupEnabled")
}

// SetBackupEnabledNil sets BackupEnabled to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetBackupEnabledNil() {
	o.BackupEnabled = nil
	o.NullFields = addNullField(o.NullFields, "BackupEnabled")
}

// GetBiConnector returns the BiConnector field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetBiConnector() BiConnector {
	if o == nil || IsNil(o.BiConnector) {
		var ret BiConnector
		return ret
	}
	return *o.BiConnector
}

// GetBiConnectorOk returns a tuple with the BiConnector field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetBiConnectorOk() (*BiConnector, bool) {
	if o == nil || IsNil(o.BiConnector) {
		return nil, false
	}

	return o.BiConnector, true
}

// HasBiConnector returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasBiConnector() bool {
	if o != nil && !IsNil(o.BiConnector) {
		return true
	}

	return false
}

// SetBiConnector gets a reference to the given BiConnector and assigns it to the BiConnector field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetBiConnector(v BiConnector) {
	o.BiConnector = &v
	o.NullFields = removeNullField(o.NullFields, "BiConnector")
}

// SetBiConnectorNil sets BiConnector to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetBiConnectorNil() {
	o.BiConnector = nil
	o.NullFields = addNullField(o.NullFields, "BiConnector")
}

// GetClusterType returns the ClusterType field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetClusterType() string {
	if o == nil || IsNil(o.ClusterType) {
		var ret string
		return ret
	}
	return *o.ClusterType
}

// GetClusterTypeOk returns a tuple with the ClusterType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetClusterTypeOk() (*string, bool) {
	if o == nil || IsNil(o.ClusterType) {
		return nil, false
	}

	return o.ClusterType, true
}

// HasClusterType returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasClusterType() bool {
	if o != nil && !IsNil(o.ClusterType) {
		return true
	}

	return false
}

// SetClusterType gets a reference to the given string and assigns it to the ClusterType field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetClusterType(v string) {
	o.ClusterType = &v
	o.NullFields = removeNullField(o.NullFields, "ClusterType")
}

// SetClusterTypeNil sets ClusterType to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetClusterTypeNil() {
	o.ClusterType = nil
	o.NullFields = addNullField(o.NullFields, "ClusterType")
}

// GetConfigServerManagementMode returns the ConfigServerManagementMode field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetConfigServerManagementMode() string {
	if o == nil || IsNil(o.ConfigServerManagementMode) {
		var ret string
		return ret
	}
	return *o.ConfigServerManagementMode
}

// GetConfigServerManagementModeOk returns a tuple with the ConfigServerManagementMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetConfigServerManagementModeOk() (*string, bool) {
	if o == nil || IsNil(o.ConfigServerManagementMode) {
		return nil, false
	}

	return o.ConfigServerManagementMode, true
}

// HasConfigServerManagementMode returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasConfigServerManagementMode() bool {
	if o != nil && !IsNil(o.ConfigServerManagementMode) {
		return true
	}

	return false
}

// SetConfigServerManagementMode gets a reference to the given string and assigns it to the ConfigServerManagementMode field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetConfigServerManagementMode(v string) {
	o.ConfigServerManagementMode = &v
	o.NullFields = removeNullField(o.NullFields, "ConfigServerManagementMode")
}

// SetConfigServerManagementModeNil sets ConfigServerManagementMode to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetConfigServerManagementModeNil() {
	o.ConfigServerManagementMode = nil
	o.NullFields = addNullField(o.NullFields, "ConfigServerManagementMode")
}

// GetConfigServerType returns the ConfigServerType field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetConfigServerType() string {
	if o == nil || IsNil(o.ConfigServerType) {
		var ret string
		return ret
	}
	return *o.ConfigServerType
}

// GetConfigServerTypeOk returns a tuple with the ConfigServerType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetConfigServerTypeOk() (*string, bool) {
	if o == nil || IsNil(o.ConfigServerType) {
		return nil, false
	}

	return o.ConfigServerType, true
}

// HasConfigServerType returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasConfigServerType() bool {
	if o != nil && !IsNil(o.ConfigServerType) {
		return true
	}

	return false
}

// SetConfigServerType gets a reference to the given string and assigns it to the ConfigServerType field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetConfigServerType(v string) {
	o.ConfigServerType = &v
	o.NullFields = removeNullField(o.NullFields, "ConfigServerType")
}

// SetConfigServerTypeNil sets ConfigServerType to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetConfigServerTypeNil() {
	o.ConfigServerType = nil
	o.NullFields = addNullField(o.NullFields, "ConfigServerType")
}

// GetConnectionStrings returns the ConnectionStrings field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetConnectionStrings() ClusterConnectionStrings {
	if o == nil || IsNil(o.ConnectionStrings) {
		var ret ClusterConnectionStrings
		return ret
	}
	return *o.ConnectionStrings
}

// GetConnectionStringsOk returns a tuple with the ConnectionStrings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetConnectionStringsOk() (*ClusterConnectionStrings, bool) {
	if o == nil || IsNil(o.ConnectionStrings) {
		return nil, false
	}

	return o.ConnectionStrings, true
}

// HasConnectionStrings returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasConnectionStrings() bool {
	if o != nil && !IsNil(o.ConnectionStrings) {
		return true
	}

	return false
}

// SetConnectionStrings gets a reference to the given ClusterConnectionStrings and assigns it to the ConnectionStrings field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetConnectionStrings(v ClusterConnectionStrings) {
	o.ConnectionStrings = &v
	o.NullFields = removeNullField(o.NullFields, "ConnectionStrings")
}

// SetConnectionStringsNil sets ConnectionStrings to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetConnectionStringsNil() {
	o.ConnectionStrings = nil
	o.NullFields = addNullField(o.NullFields, "ConnectionStrings")
}

// GetCreateDate returns the CreateDate field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetCreateDate() time.Time {
	if o == nil || IsNil(o.CreateDate) {
		var ret time.Time
		return ret
	}
	return *o.CreateDate
}

// GetCreateDateOk returns a tuple with the CreateDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetCreateDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.CreateDate) {
		return nil, false
	}

	return o.CreateDate, true
}

// HasCreateDate returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasCreateDate() bool {
	if o != nil && !IsNil(o.CreateDate) {
		return true
	}

	return false
}

// SetCreateDate gets a reference to the given time.Time and assigns it to the CreateDate field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetCreateDate(v time.Time) {
	o.CreateDate = &v
	o.NullFields = removeNullField(o.NullFields, "CreateDate")
}

// SetCreateDateNil sets CreateDate to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetCreateDateNil() {
	o.CreateDate = nil
	o.NullFields = addNullField(o.NullFields, "CreateDate")
}

// GetDatabaseEdition returns the DatabaseEdition field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDatabaseEdition() string {
	if o == nil || IsNil(o.DatabaseEdition) {
		var ret string
		return ret
	}
	return *o.DatabaseEdition
}

// GetDatabaseEditionOk returns a tuple with the DatabaseEdition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDatabaseEditionOk() (*string, bool) {
	if o == nil || IsNil(o.DatabaseEdition) {
		return nil, false
	}

	return o.DatabaseEdition, true
}

// HasDatabaseEdition returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasDatabaseEdition() bool {
	if o != nil && !IsNil(o.DatabaseEdition) {
		return true
	}

	return false
}

// SetDatabaseEdition gets a reference to the given string and assigns it to the DatabaseEdition field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDatabaseEdition(v string) {
	o.DatabaseEdition = &v
	o.NullFields = removeNullField(o.NullFields, "DatabaseEdition")
}

// SetDatabaseEditionNil sets DatabaseEdition to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDatabaseEditionNil() {
	o.DatabaseEdition = nil
	o.NullFields = addNullField(o.NullFields, "DatabaseEdition")
}

// GetDeleteAfterCreationHours returns the DeleteAfterCreationHours field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDeleteAfterCreationHours() int {
	if o == nil || IsNil(o.DeleteAfterCreationHours) {
		var ret int
		return ret
	}
	return *o.DeleteAfterCreationHours
}

// GetDeleteAfterCreationHoursOk returns a tuple with the DeleteAfterCreationHours field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDeleteAfterCreationHoursOk() (*int, bool) {
	if o == nil || IsNil(o.DeleteAfterCreationHours) {
		return nil, false
	}

	return o.DeleteAfterCreationHours, true
}

// HasDeleteAfterCreationHours returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasDeleteAfterCreationHours() bool {
	if o != nil && !IsNil(o.DeleteAfterCreationHours) {
		return true
	}

	return false
}

// SetDeleteAfterCreationHours gets a reference to the given int and assigns it to the DeleteAfterCreationHours field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDeleteAfterCreationHours(v int) {
	o.DeleteAfterCreationHours = &v
	o.NullFields = removeNullField(o.NullFields, "DeleteAfterCreationHours")
}

// SetDeleteAfterCreationHoursNil sets DeleteAfterCreationHours to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDeleteAfterCreationHoursNil() {
	o.DeleteAfterCreationHours = nil
	o.NullFields = addNullField(o.NullFields, "DeleteAfterCreationHours")
}

// GetDeleteAfterDate returns the DeleteAfterDate field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDeleteAfterDate() time.Time {
	if o == nil || IsNil(o.DeleteAfterDate) {
		var ret time.Time
		return ret
	}
	return *o.DeleteAfterDate
}

// GetDeleteAfterDateOk returns a tuple with the DeleteAfterDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDeleteAfterDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.DeleteAfterDate) {
		return nil, false
	}

	return o.DeleteAfterDate, true
}

// HasDeleteAfterDate returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasDeleteAfterDate() bool {
	if o != nil && !IsNil(o.DeleteAfterDate) {
		return true
	}

	return false
}

// SetDeleteAfterDate gets a reference to the given time.Time and assigns it to the DeleteAfterDate field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDeleteAfterDate(v time.Time) {
	o.DeleteAfterDate = &v
	o.NullFields = removeNullField(o.NullFields, "DeleteAfterDate")
}

// SetDeleteAfterDateNil sets DeleteAfterDate to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDeleteAfterDateNil() {
	o.DeleteAfterDate = nil
	o.NullFields = addNullField(o.NullFields, "DeleteAfterDate")
}

// GetDiskSizeGB returns the DiskSizeGB field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDiskSizeGB() float64 {
	if o == nil || IsNil(o.DiskSizeGB) {
		var ret float64
		return ret
	}
	return *o.DiskSizeGB
}

// GetDiskSizeGBOk returns a tuple with the DiskSizeGB field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDiskSizeGBOk() (*float64, bool) {
	if o == nil || IsNil(o.DiskSizeGB) {
		return nil, false
	}

	return o.DiskSizeGB, true
}

// HasDiskSizeGB returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasDiskSizeGB() bool {
	if o != nil && !IsNil(o.DiskSizeGB) {
		return true
	}

	return false
}

// SetDiskSizeGB gets a reference to the given float64 and assigns it to the DiskSizeGB field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDiskSizeGB(v float64) {
	o.DiskSizeGB = &v
	o.NullFields = removeNullField(o.NullFields, "DiskSizeGB")
}

// SetDiskSizeGBNil sets DiskSizeGB to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDiskSizeGBNil() {
	o.DiskSizeGB = nil
	o.NullFields = addNullField(o.NullFields, "DiskSizeGB")
}

// GetDiskWarmingMode returns the DiskWarmingMode field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDiskWarmingMode() string {
	if o == nil || IsNil(o.DiskWarmingMode) {
		var ret string
		return ret
	}
	return *o.DiskWarmingMode
}

// GetDiskWarmingModeOk returns a tuple with the DiskWarmingMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetDiskWarmingModeOk() (*string, bool) {
	if o == nil || IsNil(o.DiskWarmingMode) {
		return nil, false
	}

	return o.DiskWarmingMode, true
}

// HasDiskWarmingMode returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasDiskWarmingMode() bool {
	if o != nil && !IsNil(o.DiskWarmingMode) {
		return true
	}

	return false
}

// SetDiskWarmingMode gets a reference to the given string and assigns it to the DiskWarmingMode field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDiskWarmingMode(v string) {
	o.DiskWarmingMode = &v
	o.NullFields = removeNullField(o.NullFields, "DiskWarmingMode")
}

// SetDiskWarmingModeNil sets DiskWarmingMode to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetDiskWarmingModeNil() {
	o.DiskWarmingMode = nil
	o.NullFields = addNullField(o.NullFields, "DiskWarmingMode")
}

// GetEffectiveDatabaseEdition returns the EffectiveDatabaseEdition field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetEffectiveDatabaseEdition() string {
	if o == nil || IsNil(o.EffectiveDatabaseEdition) {
		var ret string
		return ret
	}
	return *o.EffectiveDatabaseEdition
}

// GetEffectiveDatabaseEditionOk returns a tuple with the EffectiveDatabaseEdition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetEffectiveDatabaseEditionOk() (*string, bool) {
	if o == nil || IsNil(o.EffectiveDatabaseEdition) {
		return nil, false
	}

	return o.EffectiveDatabaseEdition, true
}

// HasEffectiveDatabaseEdition returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasEffectiveDatabaseEdition() bool {
	if o != nil && !IsNil(o.EffectiveDatabaseEdition) {
		return true
	}

	return false
}

// SetEffectiveDatabaseEdition gets a reference to the given string and assigns it to the EffectiveDatabaseEdition field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetEffectiveDatabaseEdition(v string) {
	o.EffectiveDatabaseEdition = &v
	o.NullFields = removeNullField(o.NullFields, "EffectiveDatabaseEdition")
}

// SetEffectiveDatabaseEditionNil sets EffectiveDatabaseEdition to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetEffectiveDatabaseEditionNil() {
	o.EffectiveDatabaseEdition = nil
	o.NullFields = addNullField(o.NullFields, "EffectiveDatabaseEdition")
}

// GetEncryptionAtRestProvider returns the EncryptionAtRestProvider field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetEncryptionAtRestProvider() string {
	if o == nil || IsNil(o.EncryptionAtRestProvider) {
		var ret string
		return ret
	}
	return *o.EncryptionAtRestProvider
}

// GetEncryptionAtRestProviderOk returns a tuple with the EncryptionAtRestProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetEncryptionAtRestProviderOk() (*string, bool) {
	if o == nil || IsNil(o.EncryptionAtRestProvider) {
		return nil, false
	}

	return o.EncryptionAtRestProvider, true
}

// HasEncryptionAtRestProvider returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasEncryptionAtRestProvider() bool {
	if o != nil && !IsNil(o.EncryptionAtRestProvider) {
		return true
	}

	return false
}

// SetEncryptionAtRestProvider gets a reference to the given string and assigns it to the EncryptionAtRestProvider field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetEncryptionAtRestProvider(v string) {
	o.EncryptionAtRestProvider = &v
	o.NullFields = removeNullField(o.NullFields, "EncryptionAtRestProvider")
}

// SetEncryptionAtRestProviderNil sets EncryptionAtRestProvider to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetEncryptionAtRestProviderNil() {
	o.EncryptionAtRestProvider = nil
	o.NullFields = addNullField(o.NullFields, "EncryptionAtRestProvider")
}

// GetFeatureCompatibilityVersion returns the FeatureCompatibilityVersion field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetFeatureCompatibilityVersion() string {
	if o == nil || IsNil(o.FeatureCompatibilityVersion) {
		var ret string
		return ret
	}
	return *o.FeatureCompatibilityVersion
}

// GetFeatureCompatibilityVersionOk returns a tuple with the FeatureCompatibilityVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetFeatureCompatibilityVersionOk() (*string, bool) {
	if o == nil || IsNil(o.FeatureCompatibilityVersion) {
		return nil, false
	}

	return o.FeatureCompatibilityVersion, true
}

// HasFeatureCompatibilityVersion returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasFeatureCompatibilityVersion() bool {
	if o != nil && !IsNil(o.FeatureCompatibilityVersion) {
		return true
	}

	return false
}

// SetFeatureCompatibilityVersion gets a reference to the given string and assigns it to the FeatureCompatibilityVersion field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetFeatureCompatibilityVersion(v string) {
	o.FeatureCompatibilityVersion = &v
	o.NullFields = removeNullField(o.NullFields, "FeatureCompatibilityVersion")
}

// SetFeatureCompatibilityVersionNil sets FeatureCompatibilityVersion to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetFeatureCompatibilityVersionNil() {
	o.FeatureCompatibilityVersion = nil
	o.NullFields = addNullField(o.NullFields, "FeatureCompatibilityVersion")
}

// GetFeatureCompatibilityVersionExpirationDate returns the FeatureCompatibilityVersionExpirationDate field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetFeatureCompatibilityVersionExpirationDate() time.Time {
	if o == nil || IsNil(o.FeatureCompatibilityVersionExpirationDate) {
		var ret time.Time
		return ret
	}
	return *o.FeatureCompatibilityVersionExpirationDate
}

// GetFeatureCompatibilityVersionExpirationDateOk returns a tuple with the FeatureCompatibilityVersionExpirationDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetFeatureCompatibilityVersionExpirationDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.FeatureCompatibilityVersionExpirationDate) {
		return nil, false
	}

	return o.FeatureCompatibilityVersionExpirationDate, true
}

// HasFeatureCompatibilityVersionExpirationDate returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasFeatureCompatibilityVersionExpirationDate() bool {
	if o != nil && !IsNil(o.FeatureCompatibilityVersionExpirationDate) {
		return true
	}

	return false
}

// SetFeatureCompatibilityVersionExpirationDate gets a reference to the given time.Time and assigns it to the FeatureCompatibilityVersionExpirationDate field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetFeatureCompatibilityVersionExpirationDate(v time.Time) {
	o.FeatureCompatibilityVersionExpirationDate = &v
	o.NullFields = removeNullField(o.NullFields, "FeatureCompatibilityVersionExpirationDate")
}

// SetFeatureCompatibilityVersionExpirationDateNil sets FeatureCompatibilityVersionExpirationDate to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetFeatureCompatibilityVersionExpirationDateNil() {
	o.FeatureCompatibilityVersionExpirationDate = nil
	o.NullFields = addNullField(o.NullFields, "FeatureCompatibilityVersionExpirationDate")
}

// GetGlobalClusterSelfManagedSharding returns the GlobalClusterSelfManagedSharding field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetGlobalClusterSelfManagedSharding() bool {
	if o == nil || IsNil(o.GlobalClusterSelfManagedSharding) {
		var ret bool
		return ret
	}
	return *o.GlobalClusterSelfManagedSharding
}

// GetGlobalClusterSelfManagedShardingOk returns a tuple with the GlobalClusterSelfManagedSharding field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetGlobalClusterSelfManagedShardingOk() (*bool, bool) {
	if o == nil || IsNil(o.GlobalClusterSelfManagedSharding) {
		return nil, false
	}

	return o.GlobalClusterSelfManagedSharding, true
}

// HasGlobalClusterSelfManagedSharding returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasGlobalClusterSelfManagedSharding() bool {
	if o != nil && !IsNil(o.GlobalClusterSelfManagedSharding) {
		return true
	}

	return false
}

// SetGlobalClusterSelfManagedSharding gets a reference to the given bool and assigns it to the GlobalClusterSelfManagedSharding field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetGlobalClusterSelfManagedSharding(v bool) {
	o.GlobalClusterSelfManagedSharding = &v
	o.NullFields = removeNullField(o.NullFields, "GlobalClusterSelfManagedSharding")
}

// SetGlobalClusterSelfManagedShardingNil sets GlobalClusterSelfManagedSharding to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetGlobalClusterSelfManagedShardingNil() {
	o.GlobalClusterSelfManagedSharding = nil
	o.NullFields = addNullField(o.NullFields, "GlobalClusterSelfManagedSharding")
}

// GetGroupId returns the GroupId field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetGroupId() string {
	if o == nil || IsNil(o.GroupId) {
		var ret string
		return ret
	}
	return *o.GroupId
}

// GetGroupIdOk returns a tuple with the GroupId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetGroupIdOk() (*string, bool) {
	if o == nil || IsNil(o.GroupId) {
		return nil, false
	}

	return o.GroupId, true
}

// HasGroupId returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasGroupId() bool {
	if o != nil && !IsNil(o.GroupId) {
		return true
	}

	return false
}

// SetGroupId gets a reference to the given string and assigns it to the GroupId field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetGroupId(v string) {
	o.GroupId = &v
	o.NullFields = removeNullField(o.NullFields, "GroupId")
}

// SetGroupIdNil sets GroupId to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetGroupIdNil() {
	o.GroupId = nil
	o.NullFields = addNullField(o.NullFields, "GroupId")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetLabels returns the Labels field value if set, zero value otherwise
// Deprecated
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetLabels() []ComponentLabel {
	if o == nil || IsNil(o.Labels) {
		var ret []ComponentLabel
		return ret
	}
	return *o.Labels
}

// GetLabelsOk returns a tuple with the Labels field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetLabelsOk() (*[]ComponentLabel, bool) {
	if o == nil || IsNil(o.Labels) {
		return nil, false
	}

	return o.Labels, true
}

// HasLabels returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasLabels() bool {
	if o != nil && !IsNil(o.Labels) {
		return true
	}

	return false
}

// SetLabels gets a reference to the given []ComponentLabel and assigns it to the Labels field.
// Deprecated
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetLabels(v []ComponentLabel) {
	o.Labels = &v
	o.NullFields = removeNullField(o.NullFields, "Labels")
}

// SetLabelsNil sets Labels to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetLabelsNil() {
	o.Labels = nil
	o.NullFields = addNullField(o.NullFields, "Labels")
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetMongoDBEmployeeAccessGrant returns the MongoDBEmployeeAccessGrant field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoDBEmployeeAccessGrant() EmployeeAccessGrant {
	if o == nil || IsNil(o.MongoDBEmployeeAccessGrant) {
		var ret EmployeeAccessGrant
		return ret
	}
	return *o.MongoDBEmployeeAccessGrant
}

// GetMongoDBEmployeeAccessGrantOk returns a tuple with the MongoDBEmployeeAccessGrant field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoDBEmployeeAccessGrantOk() (*EmployeeAccessGrant, bool) {
	if o == nil || IsNil(o.MongoDBEmployeeAccessGrant) {
		return nil, false
	}

	return o.MongoDBEmployeeAccessGrant, true
}

// HasMongoDBEmployeeAccessGrant returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasMongoDBEmployeeAccessGrant() bool {
	if o != nil && !IsNil(o.MongoDBEmployeeAccessGrant) {
		return true
	}

	return false
}

// SetMongoDBEmployeeAccessGrant gets a reference to the given EmployeeAccessGrant and assigns it to the MongoDBEmployeeAccessGrant field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoDBEmployeeAccessGrant(v EmployeeAccessGrant) {
	o.MongoDBEmployeeAccessGrant = &v
	o.NullFields = removeNullField(o.NullFields, "MongoDBEmployeeAccessGrant")
}

// SetMongoDBEmployeeAccessGrantNil sets MongoDBEmployeeAccessGrant to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoDBEmployeeAccessGrantNil() {
	o.MongoDBEmployeeAccessGrant = nil
	o.NullFields = addNullField(o.NullFields, "MongoDBEmployeeAccessGrant")
}

// GetMongoDBMajorVersion returns the MongoDBMajorVersion field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoDBMajorVersion() string {
	if o == nil || IsNil(o.MongoDBMajorVersion) {
		var ret string
		return ret
	}
	return *o.MongoDBMajorVersion
}

// GetMongoDBMajorVersionOk returns a tuple with the MongoDBMajorVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoDBMajorVersionOk() (*string, bool) {
	if o == nil || IsNil(o.MongoDBMajorVersion) {
		return nil, false
	}

	return o.MongoDBMajorVersion, true
}

// HasMongoDBMajorVersion returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasMongoDBMajorVersion() bool {
	if o != nil && !IsNil(o.MongoDBMajorVersion) {
		return true
	}

	return false
}

// SetMongoDBMajorVersion gets a reference to the given string and assigns it to the MongoDBMajorVersion field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoDBMajorVersion(v string) {
	o.MongoDBMajorVersion = &v
	o.NullFields = removeNullField(o.NullFields, "MongoDBMajorVersion")
}

// SetMongoDBMajorVersionNil sets MongoDBMajorVersion to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoDBMajorVersionNil() {
	o.MongoDBMajorVersion = nil
	o.NullFields = addNullField(o.NullFields, "MongoDBMajorVersion")
}

// GetMongoDBVersion returns the MongoDBVersion field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoDBVersion() string {
	if o == nil || IsNil(o.MongoDBVersion) {
		var ret string
		return ret
	}
	return *o.MongoDBVersion
}

// GetMongoDBVersionOk returns a tuple with the MongoDBVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoDBVersionOk() (*string, bool) {
	if o == nil || IsNil(o.MongoDBVersion) {
		return nil, false
	}

	return o.MongoDBVersion, true
}

// HasMongoDBVersion returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasMongoDBVersion() bool {
	if o != nil && !IsNil(o.MongoDBVersion) {
		return true
	}

	return false
}

// SetMongoDBVersion gets a reference to the given string and assigns it to the MongoDBVersion field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoDBVersion(v string) {
	o.MongoDBVersion = &v
	o.NullFields = removeNullField(o.NullFields, "MongoDBVersion")
}

// SetMongoDBVersionNil sets MongoDBVersion to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoDBVersionNil() {
	o.MongoDBVersion = nil
	o.NullFields = addNullField(o.NullFields, "MongoDBVersion")
}

// GetMongoURI returns the MongoURI field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoURI() string {
	if o == nil || IsNil(o.MongoURI) {
		var ret string
		return ret
	}
	return *o.MongoURI
}

// GetMongoURIOk returns a tuple with the MongoURI field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoURIOk() (*string, bool) {
	if o == nil || IsNil(o.MongoURI) {
		return nil, false
	}

	return o.MongoURI, true
}

// HasMongoURI returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasMongoURI() bool {
	if o != nil && !IsNil(o.MongoURI) {
		return true
	}

	return false
}

// SetMongoURI gets a reference to the given string and assigns it to the MongoURI field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoURI(v string) {
	o.MongoURI = &v
	o.NullFields = removeNullField(o.NullFields, "MongoURI")
}

// SetMongoURINil sets MongoURI to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoURINil() {
	o.MongoURI = nil
	o.NullFields = addNullField(o.NullFields, "MongoURI")
}

// GetMongoURIUpdated returns the MongoURIUpdated field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoURIUpdated() time.Time {
	if o == nil || IsNil(o.MongoURIUpdated) {
		var ret time.Time
		return ret
	}
	return *o.MongoURIUpdated
}

// GetMongoURIUpdatedOk returns a tuple with the MongoURIUpdated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoURIUpdatedOk() (*time.Time, bool) {
	if o == nil || IsNil(o.MongoURIUpdated) {
		return nil, false
	}

	return o.MongoURIUpdated, true
}

// HasMongoURIUpdated returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasMongoURIUpdated() bool {
	if o != nil && !IsNil(o.MongoURIUpdated) {
		return true
	}

	return false
}

// SetMongoURIUpdated gets a reference to the given time.Time and assigns it to the MongoURIUpdated field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoURIUpdated(v time.Time) {
	o.MongoURIUpdated = &v
	o.NullFields = removeNullField(o.NullFields, "MongoURIUpdated")
}

// SetMongoURIUpdatedNil sets MongoURIUpdated to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoURIUpdatedNil() {
	o.MongoURIUpdated = nil
	o.NullFields = addNullField(o.NullFields, "MongoURIUpdated")
}

// GetMongoURIWithOptions returns the MongoURIWithOptions field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoURIWithOptions() string {
	if o == nil || IsNil(o.MongoURIWithOptions) {
		var ret string
		return ret
	}
	return *o.MongoURIWithOptions
}

// GetMongoURIWithOptionsOk returns a tuple with the MongoURIWithOptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetMongoURIWithOptionsOk() (*string, bool) {
	if o == nil || IsNil(o.MongoURIWithOptions) {
		return nil, false
	}

	return o.MongoURIWithOptions, true
}

// HasMongoURIWithOptions returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasMongoURIWithOptions() bool {
	if o != nil && !IsNil(o.MongoURIWithOptions) {
		return true
	}

	return false
}

// SetMongoURIWithOptions gets a reference to the given string and assigns it to the MongoURIWithOptions field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoURIWithOptions(v string) {
	o.MongoURIWithOptions = &v
	o.NullFields = removeNullField(o.NullFields, "MongoURIWithOptions")
}

// SetMongoURIWithOptionsNil sets MongoURIWithOptions to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetMongoURIWithOptionsNil() {
	o.MongoURIWithOptions = nil
	o.NullFields = addNullField(o.NullFields, "MongoURIWithOptions")
}

// GetName returns the Name field value
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetName(v string) {
	o.Name = v
}

// GetNumShards returns the NumShards field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetNumShards() int {
	if o == nil || IsNil(o.NumShards) {
		var ret int
		return ret
	}
	return *o.NumShards
}

// GetNumShardsOk returns a tuple with the NumShards field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetNumShardsOk() (*int, bool) {
	if o == nil || IsNil(o.NumShards) {
		return nil, false
	}

	return o.NumShards, true
}

// HasNumShards returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasNumShards() bool {
	if o != nil && !IsNil(o.NumShards) {
		return true
	}

	return false
}

// SetNumShards gets a reference to the given int and assigns it to the NumShards field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetNumShards(v int) {
	o.NumShards = &v
	o.NullFields = removeNullField(o.NullFields, "NumShards")
}

// SetNumShardsNil sets NumShards to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetNumShardsNil() {
	o.NumShards = nil
	o.NullFields = addNullField(o.NullFields, "NumShards")
}

// GetPaused returns the Paused field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetPaused() bool {
	if o == nil || IsNil(o.Paused) {
		var ret bool
		return ret
	}
	return *o.Paused
}

// GetPausedOk returns a tuple with the Paused field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetPausedOk() (*bool, bool) {
	if o == nil || IsNil(o.Paused) {
		return nil, false
	}

	return o.Paused, true
}

// HasPaused returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasPaused() bool {
	if o != nil && !IsNil(o.Paused) {
		return true
	}

	return false
}

// SetPaused gets a reference to the given bool and assigns it to the Paused field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetPaused(v bool) {
	o.Paused = &v
	o.NullFields = removeNullField(o.NullFields, "Paused")
}

// SetPausedNil sets Paused to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetPausedNil() {
	o.Paused = nil
	o.NullFields = addNullField(o.NullFields, "Paused")
}

// GetPitEnabled returns the PitEnabled field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetPitEnabled() bool {
	if o == nil || IsNil(o.PitEnabled) {
		var ret bool
		return ret
	}
	return *o.PitEnabled
}

// GetPitEnabledOk returns a tuple with the PitEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetPitEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.PitEnabled) {
		return nil, false
	}

	return o.PitEnabled, true
}

// HasPitEnabled returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasPitEnabled() bool {
	if o != nil && !IsNil(o.PitEnabled) {
		return true
	}

	return false
}

// SetPitEnabled gets a reference to the given bool and assigns it to the PitEnabled field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetPitEnabled(v bool) {
	o.PitEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "PitEnabled")
}

// SetPitEnabledNil sets PitEnabled to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetPitEnabledNil() {
	o.PitEnabled = nil
	o.NullFields = addNullField(o.NullFields, "PitEnabled")
}

// GetProviderBackupEnabled returns the ProviderBackupEnabled field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetProviderBackupEnabled() bool {
	if o == nil || IsNil(o.ProviderBackupEnabled) {
		var ret bool
		return ret
	}
	return *o.ProviderBackupEnabled
}

// GetProviderBackupEnabledOk returns a tuple with the ProviderBackupEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetProviderBackupEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.ProviderBackupEnabled) {
		return nil, false
	}

	return o.ProviderBackupEnabled, true
}

// HasProviderBackupEnabled returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasProviderBackupEnabled() bool {
	if o != nil && !IsNil(o.ProviderBackupEnabled) {
		return true
	}

	return false
}

// SetProviderBackupEnabled gets a reference to the given bool and assigns it to the ProviderBackupEnabled field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetProviderBackupEnabled(v bool) {
	o.ProviderBackupEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "ProviderBackupEnabled")
}

// SetProviderBackupEnabledNil sets ProviderBackupEnabled to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetProviderBackupEnabledNil() {
	o.ProviderBackupEnabled = nil
	o.NullFields = addNullField(o.NullFields, "ProviderBackupEnabled")
}

// GetProviderSettings returns the ProviderSettings field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetProviderSettings() ClusterProviderSettings {
	if o == nil || IsNil(o.ProviderSettings) {
		var ret ClusterProviderSettings
		return ret
	}
	return *o.ProviderSettings
}

// GetProviderSettingsOk returns a tuple with the ProviderSettings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetProviderSettingsOk() (*ClusterProviderSettings, bool) {
	if o == nil || IsNil(o.ProviderSettings) {
		return nil, false
	}

	return o.ProviderSettings, true
}

// HasProviderSettings returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasProviderSettings() bool {
	if o != nil && !IsNil(o.ProviderSettings) {
		return true
	}

	return false
}

// SetProviderSettings gets a reference to the given ClusterProviderSettings and assigns it to the ProviderSettings field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetProviderSettings(v ClusterProviderSettings) {
	o.ProviderSettings = &v
	o.NullFields = removeNullField(o.NullFields, "ProviderSettings")
}

// SetProviderSettingsNil sets ProviderSettings to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetProviderSettingsNil() {
	o.ProviderSettings = nil
	o.NullFields = addNullField(o.NullFields, "ProviderSettings")
}

// GetReplicaSetScalingStrategy returns the ReplicaSetScalingStrategy field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicaSetScalingStrategy() string {
	if o == nil || IsNil(o.ReplicaSetScalingStrategy) {
		var ret string
		return ret
	}
	return *o.ReplicaSetScalingStrategy
}

// GetReplicaSetScalingStrategyOk returns a tuple with the ReplicaSetScalingStrategy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicaSetScalingStrategyOk() (*string, bool) {
	if o == nil || IsNil(o.ReplicaSetScalingStrategy) {
		return nil, false
	}

	return o.ReplicaSetScalingStrategy, true
}

// HasReplicaSetScalingStrategy returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasReplicaSetScalingStrategy() bool {
	if o != nil && !IsNil(o.ReplicaSetScalingStrategy) {
		return true
	}

	return false
}

// SetReplicaSetScalingStrategy gets a reference to the given string and assigns it to the ReplicaSetScalingStrategy field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicaSetScalingStrategy(v string) {
	o.ReplicaSetScalingStrategy = &v
	o.NullFields = removeNullField(o.NullFields, "ReplicaSetScalingStrategy")
}

// SetReplicaSetScalingStrategyNil sets ReplicaSetScalingStrategy to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicaSetScalingStrategyNil() {
	o.ReplicaSetScalingStrategy = nil
	o.NullFields = addNullField(o.NullFields, "ReplicaSetScalingStrategy")
}

// GetReplicationFactor returns the ReplicationFactor field value if set, zero value otherwise
// Deprecated
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicationFactor() int {
	if o == nil || IsNil(o.ReplicationFactor) {
		var ret int
		return ret
	}
	return *o.ReplicationFactor
}

// GetReplicationFactorOk returns a tuple with the ReplicationFactor field value if set, nil otherwise
// and a boolean to check if the value has been set.
// Deprecated
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicationFactorOk() (*int, bool) {
	if o == nil || IsNil(o.ReplicationFactor) {
		return nil, false
	}

	return o.ReplicationFactor, true
}

// HasReplicationFactor returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasReplicationFactor() bool {
	if o != nil && !IsNil(o.ReplicationFactor) {
		return true
	}

	return false
}

// SetReplicationFactor gets a reference to the given int and assigns it to the ReplicationFactor field.
// Deprecated
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicationFactor(v int) {
	o.ReplicationFactor = &v
	o.NullFields = removeNullField(o.NullFields, "ReplicationFactor")
}

// SetReplicationFactorNil sets ReplicationFactor to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicationFactorNil() {
	o.ReplicationFactor = nil
	o.NullFields = addNullField(o.NullFields, "ReplicationFactor")
}

// GetReplicationSpec returns the ReplicationSpec field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicationSpec() map[string]RegionSpec {
	if o == nil || IsNil(o.ReplicationSpec) {
		var ret map[string]RegionSpec
		return ret
	}
	return *o.ReplicationSpec
}

// GetReplicationSpecOk returns a tuple with the ReplicationSpec field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicationSpecOk() (*map[string]RegionSpec, bool) {
	if o == nil || IsNil(o.ReplicationSpec) {
		return nil, false
	}

	return o.ReplicationSpec, true
}

// HasReplicationSpec returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasReplicationSpec() bool {
	if o != nil && !IsNil(o.ReplicationSpec) {
		return true
	}

	return false
}

// SetReplicationSpec gets a reference to the given map[string]RegionSpec and assigns it to the ReplicationSpec field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicationSpec(v map[string]RegionSpec) {
	o.ReplicationSpec = &v
	o.NullFields = removeNullField(o.NullFields, "ReplicationSpec")
}

// SetReplicationSpecNil sets ReplicationSpec to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicationSpecNil() {
	o.ReplicationSpec = nil
	o.NullFields = addNullField(o.NullFields, "ReplicationSpec")
}

// GetReplicationSpecs returns the ReplicationSpecs field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicationSpecs() []LegacyReplicationSpec {
	if o == nil || IsNil(o.ReplicationSpecs) {
		var ret []LegacyReplicationSpec
		return ret
	}
	return *o.ReplicationSpecs
}

// GetReplicationSpecsOk returns a tuple with the ReplicationSpecs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetReplicationSpecsOk() (*[]LegacyReplicationSpec, bool) {
	if o == nil || IsNil(o.ReplicationSpecs) {
		return nil, false
	}

	return o.ReplicationSpecs, true
}

// HasReplicationSpecs returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasReplicationSpecs() bool {
	if o != nil && !IsNil(o.ReplicationSpecs) {
		return true
	}

	return false
}

// SetReplicationSpecs gets a reference to the given []LegacyReplicationSpec and assigns it to the ReplicationSpecs field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicationSpecs(v []LegacyReplicationSpec) {
	o.ReplicationSpecs = &v
	o.NullFields = removeNullField(o.NullFields, "ReplicationSpecs")
}

// SetReplicationSpecsNil sets ReplicationSpecs to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetReplicationSpecsNil() {
	o.ReplicationSpecs = nil
	o.NullFields = addNullField(o.NullFields, "ReplicationSpecs")
}

// GetRootCertType returns the RootCertType field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetRootCertType() string {
	if o == nil || IsNil(o.RootCertType) {
		var ret string
		return ret
	}
	return *o.RootCertType
}

// GetRootCertTypeOk returns a tuple with the RootCertType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetRootCertTypeOk() (*string, bool) {
	if o == nil || IsNil(o.RootCertType) {
		return nil, false
	}

	return o.RootCertType, true
}

// HasRootCertType returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasRootCertType() bool {
	if o != nil && !IsNil(o.RootCertType) {
		return true
	}

	return false
}

// SetRootCertType gets a reference to the given string and assigns it to the RootCertType field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetRootCertType(v string) {
	o.RootCertType = &v
	o.NullFields = removeNullField(o.NullFields, "RootCertType")
}

// SetRootCertTypeNil sets RootCertType to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetRootCertTypeNil() {
	o.RootCertType = nil
	o.NullFields = addNullField(o.NullFields, "RootCertType")
}

// GetSrvAddress returns the SrvAddress field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetSrvAddress() string {
	if o == nil || IsNil(o.SrvAddress) {
		var ret string
		return ret
	}
	return *o.SrvAddress
}

// GetSrvAddressOk returns a tuple with the SrvAddress field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetSrvAddressOk() (*string, bool) {
	if o == nil || IsNil(o.SrvAddress) {
		return nil, false
	}

	return o.SrvAddress, true
}

// HasSrvAddress returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasSrvAddress() bool {
	if o != nil && !IsNil(o.SrvAddress) {
		return true
	}

	return false
}

// SetSrvAddress gets a reference to the given string and assigns it to the SrvAddress field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetSrvAddress(v string) {
	o.SrvAddress = &v
	o.NullFields = removeNullField(o.NullFields, "SrvAddress")
}

// SetSrvAddressNil sets SrvAddress to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetSrvAddressNil() {
	o.SrvAddress = nil
	o.NullFields = addNullField(o.NullFields, "SrvAddress")
}

// GetStateName returns the StateName field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetStateName() string {
	if o == nil || IsNil(o.StateName) {
		var ret string
		return ret
	}
	return *o.StateName
}

// GetStateNameOk returns a tuple with the StateName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetStateNameOk() (*string, bool) {
	if o == nil || IsNil(o.StateName) {
		return nil, false
	}

	return o.StateName, true
}

// HasStateName returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasStateName() bool {
	if o != nil && !IsNil(o.StateName) {
		return true
	}

	return false
}

// SetStateName gets a reference to the given string and assigns it to the StateName field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetStateName(v string) {
	o.StateName = &v
	o.NullFields = removeNullField(o.NullFields, "StateName")
}

// SetStateNameNil sets StateName to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetStateNameNil() {
	o.StateName = nil
	o.NullFields = addNullField(o.NullFields, "StateName")
}

// GetTags returns the Tags field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetTags() []ResourceTag {
	if o == nil || IsNil(o.Tags) {
		var ret []ResourceTag
		return ret
	}
	return *o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetTagsOk() (*[]ResourceTag, bool) {
	if o == nil || IsNil(o.Tags) {
		return nil, false
	}

	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasTags() bool {
	if o != nil && !IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given []ResourceTag and assigns it to the Tags field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetTags(v []ResourceTag) {
	o.Tags = &v
	o.NullFields = removeNullField(o.NullFields, "Tags")
}

// SetTagsNil sets Tags to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetTagsNil() {
	o.Tags = nil
	o.NullFields = addNullField(o.NullFields, "Tags")
}

// GetTerminationProtectionEnabled returns the TerminationProtectionEnabled field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetTerminationProtectionEnabled() bool {
	if o == nil || IsNil(o.TerminationProtectionEnabled) {
		var ret bool
		return ret
	}
	return *o.TerminationProtectionEnabled
}

// GetTerminationProtectionEnabledOk returns a tuple with the TerminationProtectionEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetTerminationProtectionEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.TerminationProtectionEnabled) {
		return nil, false
	}

	return o.TerminationProtectionEnabled, true
}

// HasTerminationProtectionEnabled returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasTerminationProtectionEnabled() bool {
	if o != nil && !IsNil(o.TerminationProtectionEnabled) {
		return true
	}

	return false
}

// SetTerminationProtectionEnabled gets a reference to the given bool and assigns it to the TerminationProtectionEnabled field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetTerminationProtectionEnabled(v bool) {
	o.TerminationProtectionEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "TerminationProtectionEnabled")
}

// SetTerminationProtectionEnabledNil sets TerminationProtectionEnabled to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetTerminationProtectionEnabledNil() {
	o.TerminationProtectionEnabled = nil
	o.NullFields = addNullField(o.NullFields, "TerminationProtectionEnabled")
}

// GetVersionReleaseSystem returns the VersionReleaseSystem field value if set, zero value otherwise
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetVersionReleaseSystem() string {
	if o == nil || IsNil(o.VersionReleaseSystem) {
		var ret string
		return ret
	}
	return *o.VersionReleaseSystem
}

// GetVersionReleaseSystemOk returns a tuple with the VersionReleaseSystem field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) GetVersionReleaseSystemOk() (*string, bool) {
	if o == nil || IsNil(o.VersionReleaseSystem) {
		return nil, false
	}

	return o.VersionReleaseSystem, true
}

// HasVersionReleaseSystem returns a boolean if a field has been set.
func (o *LegacyAtlasTenantClusterUpgradeRequest) HasVersionReleaseSystem() bool {
	if o != nil && !IsNil(o.VersionReleaseSystem) {
		return true
	}

	return false
}

// SetVersionReleaseSystem gets a reference to the given string and assigns it to the VersionReleaseSystem field.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetVersionReleaseSystem(v string) {
	o.VersionReleaseSystem = &v
	o.NullFields = removeNullField(o.NullFields, "VersionReleaseSystem")
}

// SetVersionReleaseSystemNil sets VersionReleaseSystem to an explicit JSON null when marshaled.
func (o *LegacyAtlasTenantClusterUpgradeRequest) SetVersionReleaseSystemNil() {
	o.VersionReleaseSystem = nil
	o.NullFields = addNullField(o.NullFields, "VersionReleaseSystem")
}
