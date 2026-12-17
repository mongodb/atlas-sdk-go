# StreamsConnection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorMessage** | Pointer to **string** | Connection error message. | [optional] [readonly] 
**Id** | Pointer to **string** | Unique identifier of the connection. | [optional] [readonly] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**Name** | Pointer to **string** | Human-readable label that identifies the stream connection. For the Sample type, this is the name of the sample source. | [optional] 
**Region** | Pointer to **string** | Connection region. | [optional] 
**State** | Pointer to **string** | Connection state. Possible values are &#x60;PENDING&#x60;, &#x60;READY&#x60;, &#x60;DELETING&#x60;, and &#x60;FAILED&#x60;. | [optional] [readonly] 
**Type** | Pointer to **string** | Connection type. Possible values are &#x60;Kafka&#x60;, &#x60;Cluster&#x60;, &#x60;Sample&#x60;, &#x60;Https&#x60;, &#x60;AzureBlobStorage&#x60;, &#x60;AWSLambda&#x60;, &#x60;AWSKinesisDataStreams&#x60;, &#x60;SchemaRegistry&#x60;, &#x60;GCPPubSub&#x60;, and &#x60;DataCatalog&#x60;. | [optional] 
**ClusterGroupId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the project that contains the configured cluster. Required if the ID does not match the project containing the streams workspace. You must first enable the organization setting. | [optional] 
**ClusterName** | Pointer to **string** | Name of the cluster configured for this connection. | [optional] 
**DbRoleToExecute** | Pointer to [**DBRoleToExecute**](DBRoleToExecute.md) |  | [optional] 
**Authentication** | Pointer to [**StreamsKafkaAuthentication**](StreamsKafkaAuthentication.md) |  | [optional] 
**BootstrapServers** | Pointer to **string** | Comma separated list of server addresses. | [optional] 
**Config** | Pointer to **map[string]string** | Map of Kafka key-value pairs for optional configuration. This object is flat, and keys can have &#39;.&#39; characters. | [optional] 
**Networking** | Pointer to [**StreamsKafkaNetworking**](StreamsKafkaNetworking.md) |  | [optional] 
**Security** | Pointer to [**StreamsKafkaSecurity**](StreamsKafkaSecurity.md) |  | [optional] 
**Headers** | Pointer to **map[string]string** | A map of key-value pairs that will be passed as headers for the request. | [optional] 
**Url** | Pointer to **string** | The URL to be used for the request. | [optional] 
**Aws** | Pointer to [**StreamsAWSConnectionConfig**](StreamsAWSConnectionConfig.md) |  | [optional] 
**PublicPrivateNetworking** | Pointer to [**StreamsPublicPrivateLinkNetworking**](StreamsPublicPrivateLinkNetworking.md) |  | [optional] 
**Provider** | Pointer to **string** | The Schema Registry provider. Possible values are &#x60;CONFLUENT&#x60;. | [optional] 
**SchemaRegistryAuthentication** | Pointer to [**SchemaRegistryAuthentication**](SchemaRegistryAuthentication.md) |  | [optional] 
**SchemaRegistryUrls** | Pointer to **[]string** | List of Schema Registry endpoint URLs used by this connection. Each URL must use the http or https scheme and specify a valid host and optional port. | [optional] 
**Azure** | Pointer to [**AzureConnection**](AzureConnection.md) |  | [optional] 
**Gcp** | Pointer to [**StreamsGCPConnectionConfig**](StreamsGCPConnectionConfig.md) |  | [optional] 
**CatalogProvider** | Pointer to **string** | Catalog system the connection points at. Cannot be changed after creation. Possible values are &#x60;DATABRICKS_UNITY&#x60; and &#x60;SNOWFLAKE_HORIZON&#x60;. | [optional] 
**Databricks** | Pointer to [**StreamsDatabricksConnectionConfig**](StreamsDatabricksConnectionConfig.md) |  | [optional] 
**Snowflake** | Pointer to [**StreamsSnowflakeConnectionConfig**](StreamsSnowflakeConnectionConfig.md) |  | [optional] 
**CatalogUrl** | Pointer to **string** | Base HTTPS URL of the catalog. Must be on the provider&#39;s domain: &#x60;*.cloud.databricks.com&#x60; or &#x60;*.azuredatabricks.net&#x60; for Databricks Unity, and &#x60;*.snowflakecomputing.com&#x60; for Snowflake Horizon. | [optional] 

## Methods

### NewStreamsConnection

`func NewStreamsConnection() *StreamsConnection`

NewStreamsConnection instantiates a new StreamsConnection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamsConnectionWithDefaults

`func NewStreamsConnectionWithDefaults() *StreamsConnection`

NewStreamsConnectionWithDefaults instantiates a new StreamsConnection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorMessage

`func (o *StreamsConnection) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *StreamsConnection) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *StreamsConnection) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *StreamsConnection) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### SetErrorMessageNil

`func (o *StreamsConnection) SetErrorMessageNil()`

SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled, overriding any value previously set with SetErrorMessage. Calling SetErrorMessage again clears the null override.

### GetId

`func (o *StreamsConnection) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *StreamsConnection) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *StreamsConnection) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *StreamsConnection) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *StreamsConnection) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetLinks

`func (o *StreamsConnection) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *StreamsConnection) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *StreamsConnection) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *StreamsConnection) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *StreamsConnection) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetName

`func (o *StreamsConnection) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *StreamsConnection) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *StreamsConnection) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *StreamsConnection) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *StreamsConnection) SetNameNil()`

SetNameNil sets Name to an explicit JSON null when marshaled, overriding any value previously set with SetName. Calling SetName again clears the null override.

### GetRegion

`func (o *StreamsConnection) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *StreamsConnection) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *StreamsConnection) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *StreamsConnection) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *StreamsConnection) SetRegionNil()`

SetRegionNil sets Region to an explicit JSON null when marshaled, overriding any value previously set with SetRegion. Calling SetRegion again clears the null override.

### GetState

`func (o *StreamsConnection) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *StreamsConnection) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *StreamsConnection) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *StreamsConnection) HasState() bool`

HasState returns a boolean if a field has been set.

### SetStateNil

`func (o *StreamsConnection) SetStateNil()`

SetStateNil sets State to an explicit JSON null when marshaled, overriding any value previously set with SetState. Calling SetState again clears the null override.

### GetType

`func (o *StreamsConnection) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *StreamsConnection) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *StreamsConnection) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *StreamsConnection) HasType() bool`

HasType returns a boolean if a field has been set.

### SetTypeNil

`func (o *StreamsConnection) SetTypeNil()`

SetTypeNil sets Type to an explicit JSON null when marshaled, overriding any value previously set with SetType. Calling SetType again clears the null override.

### GetClusterGroupId

`func (o *StreamsConnection) GetClusterGroupId() string`

GetClusterGroupId returns the ClusterGroupId field if non-nil, zero value otherwise.

### GetClusterGroupIdOk

`func (o *StreamsConnection) GetClusterGroupIdOk() (*string, bool)`

GetClusterGroupIdOk returns a tuple with the ClusterGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterGroupId

`func (o *StreamsConnection) SetClusterGroupId(v string)`

SetClusterGroupId sets ClusterGroupId field to given value.

### HasClusterGroupId

`func (o *StreamsConnection) HasClusterGroupId() bool`

HasClusterGroupId returns a boolean if a field has been set.

### SetClusterGroupIdNil

`func (o *StreamsConnection) SetClusterGroupIdNil()`

SetClusterGroupIdNil sets ClusterGroupId to an explicit JSON null when marshaled, overriding any value previously set with SetClusterGroupId. Calling SetClusterGroupId again clears the null override.

### GetClusterName

`func (o *StreamsConnection) GetClusterName() string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *StreamsConnection) GetClusterNameOk() (*string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *StreamsConnection) SetClusterName(v string)`

SetClusterName sets ClusterName field to given value.

### HasClusterName

`func (o *StreamsConnection) HasClusterName() bool`

HasClusterName returns a boolean if a field has been set.

### SetClusterNameNil

`func (o *StreamsConnection) SetClusterNameNil()`

SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled, overriding any value previously set with SetClusterName. Calling SetClusterName again clears the null override.

### GetDbRoleToExecute

`func (o *StreamsConnection) GetDbRoleToExecute() DBRoleToExecute`

GetDbRoleToExecute returns the DbRoleToExecute field if non-nil, zero value otherwise.

### GetDbRoleToExecuteOk

`func (o *StreamsConnection) GetDbRoleToExecuteOk() (*DBRoleToExecute, bool)`

GetDbRoleToExecuteOk returns a tuple with the DbRoleToExecute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDbRoleToExecute

`func (o *StreamsConnection) SetDbRoleToExecute(v DBRoleToExecute)`

SetDbRoleToExecute sets DbRoleToExecute field to given value.

### HasDbRoleToExecute

`func (o *StreamsConnection) HasDbRoleToExecute() bool`

HasDbRoleToExecute returns a boolean if a field has been set.

### SetDbRoleToExecuteNil

`func (o *StreamsConnection) SetDbRoleToExecuteNil()`

SetDbRoleToExecuteNil sets DbRoleToExecute to an explicit JSON null when marshaled, overriding any value previously set with SetDbRoleToExecute. Calling SetDbRoleToExecute again clears the null override.

### GetAuthentication

`func (o *StreamsConnection) GetAuthentication() StreamsKafkaAuthentication`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *StreamsConnection) GetAuthenticationOk() (*StreamsKafkaAuthentication, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *StreamsConnection) SetAuthentication(v StreamsKafkaAuthentication)`

SetAuthentication sets Authentication field to given value.

### HasAuthentication

`func (o *StreamsConnection) HasAuthentication() bool`

HasAuthentication returns a boolean if a field has been set.

### SetAuthenticationNil

`func (o *StreamsConnection) SetAuthenticationNil()`

SetAuthenticationNil sets Authentication to an explicit JSON null when marshaled, overriding any value previously set with SetAuthentication. Calling SetAuthentication again clears the null override.

### GetBootstrapServers

`func (o *StreamsConnection) GetBootstrapServers() string`

GetBootstrapServers returns the BootstrapServers field if non-nil, zero value otherwise.

### GetBootstrapServersOk

`func (o *StreamsConnection) GetBootstrapServersOk() (*string, bool)`

GetBootstrapServersOk returns a tuple with the BootstrapServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBootstrapServers

`func (o *StreamsConnection) SetBootstrapServers(v string)`

SetBootstrapServers sets BootstrapServers field to given value.

### HasBootstrapServers

`func (o *StreamsConnection) HasBootstrapServers() bool`

HasBootstrapServers returns a boolean if a field has been set.

### SetBootstrapServersNil

`func (o *StreamsConnection) SetBootstrapServersNil()`

SetBootstrapServersNil sets BootstrapServers to an explicit JSON null when marshaled, overriding any value previously set with SetBootstrapServers. Calling SetBootstrapServers again clears the null override.

### GetConfig

`func (o *StreamsConnection) GetConfig() map[string]string`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *StreamsConnection) GetConfigOk() (*map[string]string, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *StreamsConnection) SetConfig(v map[string]string)`

SetConfig sets Config field to given value.

### HasConfig

`func (o *StreamsConnection) HasConfig() bool`

HasConfig returns a boolean if a field has been set.

### SetConfigNil

`func (o *StreamsConnection) SetConfigNil()`

SetConfigNil sets Config to an explicit JSON null when marshaled, overriding any value previously set with SetConfig. Calling SetConfig again clears the null override.

### GetNetworking

`func (o *StreamsConnection) GetNetworking() StreamsKafkaNetworking`

GetNetworking returns the Networking field if non-nil, zero value otherwise.

### GetNetworkingOk

`func (o *StreamsConnection) GetNetworkingOk() (*StreamsKafkaNetworking, bool)`

GetNetworkingOk returns a tuple with the Networking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworking

`func (o *StreamsConnection) SetNetworking(v StreamsKafkaNetworking)`

SetNetworking sets Networking field to given value.

### HasNetworking

`func (o *StreamsConnection) HasNetworking() bool`

HasNetworking returns a boolean if a field has been set.

### SetNetworkingNil

`func (o *StreamsConnection) SetNetworkingNil()`

SetNetworkingNil sets Networking to an explicit JSON null when marshaled, overriding any value previously set with SetNetworking. Calling SetNetworking again clears the null override.

### GetSecurity

`func (o *StreamsConnection) GetSecurity() StreamsKafkaSecurity`

GetSecurity returns the Security field if non-nil, zero value otherwise.

### GetSecurityOk

`func (o *StreamsConnection) GetSecurityOk() (*StreamsKafkaSecurity, bool)`

GetSecurityOk returns a tuple with the Security field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecurity

`func (o *StreamsConnection) SetSecurity(v StreamsKafkaSecurity)`

SetSecurity sets Security field to given value.

### HasSecurity

`func (o *StreamsConnection) HasSecurity() bool`

HasSecurity returns a boolean if a field has been set.

### SetSecurityNil

`func (o *StreamsConnection) SetSecurityNil()`

SetSecurityNil sets Security to an explicit JSON null when marshaled, overriding any value previously set with SetSecurity. Calling SetSecurity again clears the null override.

### GetHeaders

`func (o *StreamsConnection) GetHeaders() map[string]string`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *StreamsConnection) GetHeadersOk() (*map[string]string, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *StreamsConnection) SetHeaders(v map[string]string)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *StreamsConnection) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.

### SetHeadersNil

`func (o *StreamsConnection) SetHeadersNil()`

SetHeadersNil sets Headers to an explicit JSON null when marshaled, overriding any value previously set with SetHeaders. Calling SetHeaders again clears the null override.

### GetUrl

`func (o *StreamsConnection) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *StreamsConnection) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *StreamsConnection) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *StreamsConnection) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *StreamsConnection) SetUrlNil()`

SetUrlNil sets Url to an explicit JSON null when marshaled, overriding any value previously set with SetUrl. Calling SetUrl again clears the null override.

### GetAws

`func (o *StreamsConnection) GetAws() StreamsAWSConnectionConfig`

GetAws returns the Aws field if non-nil, zero value otherwise.

### GetAwsOk

`func (o *StreamsConnection) GetAwsOk() (*StreamsAWSConnectionConfig, bool)`

GetAwsOk returns a tuple with the Aws field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAws

`func (o *StreamsConnection) SetAws(v StreamsAWSConnectionConfig)`

SetAws sets Aws field to given value.

### HasAws

`func (o *StreamsConnection) HasAws() bool`

HasAws returns a boolean if a field has been set.

### SetAwsNil

`func (o *StreamsConnection) SetAwsNil()`

SetAwsNil sets Aws to an explicit JSON null when marshaled, overriding any value previously set with SetAws. Calling SetAws again clears the null override.

### GetPublicPrivateNetworking

`func (o *StreamsConnection) GetPublicPrivateNetworking() StreamsPublicPrivateLinkNetworking`

GetPublicPrivateNetworking returns the PublicPrivateNetworking field if non-nil, zero value otherwise.

### GetPublicPrivateNetworkingOk

`func (o *StreamsConnection) GetPublicPrivateNetworkingOk() (*StreamsPublicPrivateLinkNetworking, bool)`

GetPublicPrivateNetworkingOk returns a tuple with the PublicPrivateNetworking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicPrivateNetworking

`func (o *StreamsConnection) SetPublicPrivateNetworking(v StreamsPublicPrivateLinkNetworking)`

SetPublicPrivateNetworking sets PublicPrivateNetworking field to given value.

### HasPublicPrivateNetworking

`func (o *StreamsConnection) HasPublicPrivateNetworking() bool`

HasPublicPrivateNetworking returns a boolean if a field has been set.

### SetPublicPrivateNetworkingNil

`func (o *StreamsConnection) SetPublicPrivateNetworkingNil()`

SetPublicPrivateNetworkingNil sets PublicPrivateNetworking to an explicit JSON null when marshaled, overriding any value previously set with SetPublicPrivateNetworking. Calling SetPublicPrivateNetworking again clears the null override.

### GetProvider

`func (o *StreamsConnection) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *StreamsConnection) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *StreamsConnection) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *StreamsConnection) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### SetProviderNil

`func (o *StreamsConnection) SetProviderNil()`

SetProviderNil sets Provider to an explicit JSON null when marshaled, overriding any value previously set with SetProvider. Calling SetProvider again clears the null override.

### GetSchemaRegistryAuthentication

`func (o *StreamsConnection) GetSchemaRegistryAuthentication() SchemaRegistryAuthentication`

GetSchemaRegistryAuthentication returns the SchemaRegistryAuthentication field if non-nil, zero value otherwise.

### GetSchemaRegistryAuthenticationOk

`func (o *StreamsConnection) GetSchemaRegistryAuthenticationOk() (*SchemaRegistryAuthentication, bool)`

GetSchemaRegistryAuthenticationOk returns a tuple with the SchemaRegistryAuthentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaRegistryAuthentication

`func (o *StreamsConnection) SetSchemaRegistryAuthentication(v SchemaRegistryAuthentication)`

SetSchemaRegistryAuthentication sets SchemaRegistryAuthentication field to given value.

### HasSchemaRegistryAuthentication

`func (o *StreamsConnection) HasSchemaRegistryAuthentication() bool`

HasSchemaRegistryAuthentication returns a boolean if a field has been set.

### SetSchemaRegistryAuthenticationNil

`func (o *StreamsConnection) SetSchemaRegistryAuthenticationNil()`

SetSchemaRegistryAuthenticationNil sets SchemaRegistryAuthentication to an explicit JSON null when marshaled, overriding any value previously set with SetSchemaRegistryAuthentication. Calling SetSchemaRegistryAuthentication again clears the null override.

### GetSchemaRegistryUrls

`func (o *StreamsConnection) GetSchemaRegistryUrls() []string`

GetSchemaRegistryUrls returns the SchemaRegistryUrls field if non-nil, zero value otherwise.

### GetSchemaRegistryUrlsOk

`func (o *StreamsConnection) GetSchemaRegistryUrlsOk() (*[]string, bool)`

GetSchemaRegistryUrlsOk returns a tuple with the SchemaRegistryUrls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaRegistryUrls

`func (o *StreamsConnection) SetSchemaRegistryUrls(v []string)`

SetSchemaRegistryUrls sets SchemaRegistryUrls field to given value.

### HasSchemaRegistryUrls

`func (o *StreamsConnection) HasSchemaRegistryUrls() bool`

HasSchemaRegistryUrls returns a boolean if a field has been set.

### SetSchemaRegistryUrlsNil

`func (o *StreamsConnection) SetSchemaRegistryUrlsNil()`

SetSchemaRegistryUrlsNil sets SchemaRegistryUrls to an explicit JSON null when marshaled, overriding any value previously set with SetSchemaRegistryUrls. Calling SetSchemaRegistryUrls again clears the null override.

### GetAzure

`func (o *StreamsConnection) GetAzure() AzureConnection`

GetAzure returns the Azure field if non-nil, zero value otherwise.

### GetAzureOk

`func (o *StreamsConnection) GetAzureOk() (*AzureConnection, bool)`

GetAzureOk returns a tuple with the Azure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzure

`func (o *StreamsConnection) SetAzure(v AzureConnection)`

SetAzure sets Azure field to given value.

### HasAzure

`func (o *StreamsConnection) HasAzure() bool`

HasAzure returns a boolean if a field has been set.

### SetAzureNil

`func (o *StreamsConnection) SetAzureNil()`

SetAzureNil sets Azure to an explicit JSON null when marshaled, overriding any value previously set with SetAzure. Calling SetAzure again clears the null override.

### GetGcp

`func (o *StreamsConnection) GetGcp() StreamsGCPConnectionConfig`

GetGcp returns the Gcp field if non-nil, zero value otherwise.

### GetGcpOk

`func (o *StreamsConnection) GetGcpOk() (*StreamsGCPConnectionConfig, bool)`

GetGcpOk returns a tuple with the Gcp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcp

`func (o *StreamsConnection) SetGcp(v StreamsGCPConnectionConfig)`

SetGcp sets Gcp field to given value.

### HasGcp

`func (o *StreamsConnection) HasGcp() bool`

HasGcp returns a boolean if a field has been set.

### SetGcpNil

`func (o *StreamsConnection) SetGcpNil()`

SetGcpNil sets Gcp to an explicit JSON null when marshaled, overriding any value previously set with SetGcp. Calling SetGcp again clears the null override.

### GetCatalogProvider

`func (o *StreamsConnection) GetCatalogProvider() string`

GetCatalogProvider returns the CatalogProvider field if non-nil, zero value otherwise.

### GetCatalogProviderOk

`func (o *StreamsConnection) GetCatalogProviderOk() (*string, bool)`

GetCatalogProviderOk returns a tuple with the CatalogProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalogProvider

`func (o *StreamsConnection) SetCatalogProvider(v string)`

SetCatalogProvider sets CatalogProvider field to given value.

### HasCatalogProvider

`func (o *StreamsConnection) HasCatalogProvider() bool`

HasCatalogProvider returns a boolean if a field has been set.

### SetCatalogProviderNil

`func (o *StreamsConnection) SetCatalogProviderNil()`

SetCatalogProviderNil sets CatalogProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCatalogProvider. Calling SetCatalogProvider again clears the null override.

### GetDatabricks

`func (o *StreamsConnection) GetDatabricks() StreamsDatabricksConnectionConfig`

GetDatabricks returns the Databricks field if non-nil, zero value otherwise.

### GetDatabricksOk

`func (o *StreamsConnection) GetDatabricksOk() (*StreamsDatabricksConnectionConfig, bool)`

GetDatabricksOk returns a tuple with the Databricks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabricks

`func (o *StreamsConnection) SetDatabricks(v StreamsDatabricksConnectionConfig)`

SetDatabricks sets Databricks field to given value.

### HasDatabricks

`func (o *StreamsConnection) HasDatabricks() bool`

HasDatabricks returns a boolean if a field has been set.

### SetDatabricksNil

`func (o *StreamsConnection) SetDatabricksNil()`

SetDatabricksNil sets Databricks to an explicit JSON null when marshaled, overriding any value previously set with SetDatabricks. Calling SetDatabricks again clears the null override.

### GetSnowflake

`func (o *StreamsConnection) GetSnowflake() StreamsSnowflakeConnectionConfig`

GetSnowflake returns the Snowflake field if non-nil, zero value otherwise.

### GetSnowflakeOk

`func (o *StreamsConnection) GetSnowflakeOk() (*StreamsSnowflakeConnectionConfig, bool)`

GetSnowflakeOk returns a tuple with the Snowflake field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnowflake

`func (o *StreamsConnection) SetSnowflake(v StreamsSnowflakeConnectionConfig)`

SetSnowflake sets Snowflake field to given value.

### HasSnowflake

`func (o *StreamsConnection) HasSnowflake() bool`

HasSnowflake returns a boolean if a field has been set.

### SetSnowflakeNil

`func (o *StreamsConnection) SetSnowflakeNil()`

SetSnowflakeNil sets Snowflake to an explicit JSON null when marshaled, overriding any value previously set with SetSnowflake. Calling SetSnowflake again clears the null override.

### GetCatalogUrl

`func (o *StreamsConnection) GetCatalogUrl() string`

GetCatalogUrl returns the CatalogUrl field if non-nil, zero value otherwise.

### GetCatalogUrlOk

`func (o *StreamsConnection) GetCatalogUrlOk() (*string, bool)`

GetCatalogUrlOk returns a tuple with the CatalogUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCatalogUrl

`func (o *StreamsConnection) SetCatalogUrl(v string)`

SetCatalogUrl sets CatalogUrl field to given value.

### HasCatalogUrl

`func (o *StreamsConnection) HasCatalogUrl() bool`

HasCatalogUrl returns a boolean if a field has been set.

### SetCatalogUrlNil

`func (o *StreamsConnection) SetCatalogUrlNil()`

SetCatalogUrlNil sets CatalogUrl to an explicit JSON null when marshaled, overriding any value previously set with SetCatalogUrl. Calling SetCatalogUrl again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


