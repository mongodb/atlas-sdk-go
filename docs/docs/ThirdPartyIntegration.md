# ThirdPartyIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Integration id. | [optional] 
**Type** | Pointer to **string** | Human-readable label that identifies the service to which you want to integrate with MongoDB Cloud. The value must match the third-party service integration type. Possible values are &#x60;PAGER_DUTY&#x60;, &#x60;SLACK&#x60;, &#x60;DATADOG&#x60;, &#x60;NEW_RELIC&#x60;, &#x60;OPS_GENIE&#x60;, &#x60;VICTOR_OPS&#x60;, &#x60;WEBHOOK&#x60;, &#x60;HIP_CHAT&#x60;, &#x60;PROMETHEUS&#x60;, and &#x60;MICROSOFT_TEAMS&#x60;. | [optional] 
**Region** | Pointer to **string** | Two-letter code that indicates which regional URL MongoDB uses to access the OpsGenie API. Possible values are &#x60;US&#x60;, &#x60;EU&#x60;, &#x60;US3&#x60;, &#x60;US5&#x60;, &#x60;AP1&#x60;, &#x60;AP2&#x60;, and &#x60;US1_FED&#x60;. | [optional] [default to "US"]
**ServiceKey** | Pointer to **string** | Service key associated with your PagerDuty account.  **NOTE**: After you create a notification which requires an API or integration key, the key appears partially redacted when you:  * View or edit the alert through the Atlas UI.  * Query the alert for the notification through the Atlas Administration API. | [optional] 
**ApiToken** | Pointer to **string** | Key that allows MongoDB Cloud to access your Slack account.  **NOTE**: After you create a notification which requires an API or integration key, the key appears partially redacted when you:  * View or edit the alert through the Atlas UI.  * Query the alert for the notification through the Atlas Administration API.  **IMPORTANT**: Slack integrations now use the OAuth2 verification method and must  be initially configured, or updated from a legacy integration, through the Atlas  third-party service integrations page. Legacy tokens will soon no longer be  supported. | [optional] 
**ChannelName** | Pointer to **string** | Name of the Slack channel to which MongoDB Cloud sends alert notifications. | [optional] 
**TeamName** | Pointer to **string** | Human-readable label that identifies your Slack team. Set this parameter when you configure a legacy Slack integration. | [optional] 
**ApiKey** | Pointer to **string** | Key that allows MongoDB Cloud to access your VictorOps account.  **NOTE**: After you create a notification which requires an API or integration key, the key appears partially redacted when you:  * View or edit the alert through the Atlas UI.  * Query the alert for the notification through the Atlas Administration API. | [optional] 
**SendCollectionLatencyMetrics** | Pointer to **bool** | Toggle sending collection latency metrics that includes database names and collection names and latency metrics on reads, writes, commands, and transactions. | [optional] [default to false]
**SendDatabaseMetrics** | Pointer to **bool** | Toggle sending database metrics that includes database names and metrics on the number of collections, storage size, and index size. | [optional] [default to false]
**SendQueryStatsMetrics** | Pointer to **bool** | Toggle sending query shape metrics that includes query hash and metrics on latency, execution frequency, documents returned, and timestamps. | [optional] [default to false]
**SendShardingMetrics** | Pointer to **bool** | Toggle sending sharding metrics that includes sharding distribution and chunk metrics per cluster, shard, and collection. | [optional] [default to false]
**SendUserProvidedResourceTags** | Pointer to **bool** | Toggle sending user provided group and cluster resource tags with the Datadog metrics. | [optional] [default to false]
**AccountId** | Pointer to **string** | Unique 40-hexadecimal digit string that identifies your New Relic account. | [optional] 
**LicenseKey** | Pointer to **string** | Unique 40-hexadecimal digit string that identifies your New Relic license.  **IMPORTANT**: Effective Wednesday, June 16th, 2021, New Relic no longer supports the plugin-based integration with MongoDB. We do not recommend that you sign up for the plugin-based integration. Consider configuring an alternative monitoring integration before June 16th to maintain visibility into your MongoDB deployments. | [optional] 
**ReadToken** | Pointer to **string** | Query key used to access your New Relic account. | [optional] 
**WriteToken** | Pointer to **string** | Insert key associated with your New Relic account. | [optional] 
**RoutingKey** | Pointer to **string** | Routing key associated with your Splunk On-Call account. | [optional] 
**BodyTemplate** | Pointer to **string** | HTTP body template for a webhook-based alert. The rendered output MUST be valid JSON — MongoDB Cloud sends the rendered body with &#x60;Content-Type: application/json&#x60;. If the template fails to render, exceeds the 16 KB limit, or renders non-JSON output, MongoDB Cloud sends the webhook with its default JSON payload instead. | [optional] 
**HeadersTemplate** | Pointer to **string** | HTTP headers template for a webhook-based alert. The rendered output MUST be a JSON object mapping header name to header value (e.g. &#x60;{\&quot;X-Custom-Header\&quot;: \&quot;static-value\&quot;, \&quot;X-Alert-Id\&quot;: \&quot;${id}\&quot;}&#x60;). Placeholders may reference any alert-view field plus &#x60;${eventType}&#x60;; the webhook secret and the signature header are NOT exposed to templates. If the template fails to render, exceeds the 4 KB limit, or renders output that is not a valid JSON name→value object, MongoDB Cloud sends the webhook with its default set of headers instead. | [optional] 
**Secret** | Pointer to **string** | An optional field returned if your webhook is configured with a secret.  **NOTE**: When you view or edit the alert for a webhook notification, the secret appears completely redacted. | [optional] 
**Url** | Pointer to **string** | Endpoint web address to which MongoDB Cloud sends notifications.  **NOTE**: When you view or edit the alert for a webhook notification, the URL appears partially redacted. | [optional] 
**Enabled** | Pointer to **bool** | Flag that indicates whether someone has activated the Prometheus integration. | [optional] 
**Password** | Pointer to **string** | Password needed to allow MongoDB Cloud to access your Prometheus account. | [optional] 
**SendUserProvidedResourceTagsEnabled** | Pointer to **bool** | Toggle sending user provided group and cluster resource tags with the Prometheus metrics. | [optional] [default to false]
**ServiceDiscovery** | Pointer to **string** | Desired method to discover the Prometheus service. Possible values are &#x60;http&#x60; and &#x60;file&#x60;. | [optional] 
**Username** | Pointer to **string** | Human-readable label that identifies your Prometheus incoming webhook. | [optional] 
**MicrosoftTeamsWebhookUrl** | Pointer to **string** | Endpoint web address of the Microsoft Teams webhook to which MongoDB Cloud sends notifications.  **NOTE**: When you view or edit the alert for a Microsoft Teams notification, the URL appears partially redacted. | [optional] 

## Methods

### NewThirdPartyIntegration

`func NewThirdPartyIntegration() *ThirdPartyIntegration`

NewThirdPartyIntegration instantiates a new ThirdPartyIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewThirdPartyIntegrationWithDefaults

`func NewThirdPartyIntegrationWithDefaults() *ThirdPartyIntegration`

NewThirdPartyIntegrationWithDefaults instantiates a new ThirdPartyIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ThirdPartyIntegration) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ThirdPartyIntegration) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ThirdPartyIntegration) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ThirdPartyIntegration) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *ThirdPartyIntegration) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetType

`func (o *ThirdPartyIntegration) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ThirdPartyIntegration) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ThirdPartyIntegration) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ThirdPartyIntegration) HasType() bool`

HasType returns a boolean if a field has been set.

### SetTypeNil

`func (o *ThirdPartyIntegration) SetTypeNil()`

SetTypeNil sets Type to an explicit JSON null when marshaled, overriding any value previously set with SetType. Calling SetType again clears the null override.

### GetRegion

`func (o *ThirdPartyIntegration) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ThirdPartyIntegration) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ThirdPartyIntegration) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ThirdPartyIntegration) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *ThirdPartyIntegration) SetRegionNil()`

SetRegionNil sets Region to an explicit JSON null when marshaled, overriding any value previously set with SetRegion. Calling SetRegion again clears the null override.

### GetServiceKey

`func (o *ThirdPartyIntegration) GetServiceKey() string`

GetServiceKey returns the ServiceKey field if non-nil, zero value otherwise.

### GetServiceKeyOk

`func (o *ThirdPartyIntegration) GetServiceKeyOk() (*string, bool)`

GetServiceKeyOk returns a tuple with the ServiceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceKey

`func (o *ThirdPartyIntegration) SetServiceKey(v string)`

SetServiceKey sets ServiceKey field to given value.

### HasServiceKey

`func (o *ThirdPartyIntegration) HasServiceKey() bool`

HasServiceKey returns a boolean if a field has been set.

### SetServiceKeyNil

`func (o *ThirdPartyIntegration) SetServiceKeyNil()`

SetServiceKeyNil sets ServiceKey to an explicit JSON null when marshaled, overriding any value previously set with SetServiceKey. Calling SetServiceKey again clears the null override.

### GetApiToken

`func (o *ThirdPartyIntegration) GetApiToken() string`

GetApiToken returns the ApiToken field if non-nil, zero value otherwise.

### GetApiTokenOk

`func (o *ThirdPartyIntegration) GetApiTokenOk() (*string, bool)`

GetApiTokenOk returns a tuple with the ApiToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiToken

`func (o *ThirdPartyIntegration) SetApiToken(v string)`

SetApiToken sets ApiToken field to given value.

### HasApiToken

`func (o *ThirdPartyIntegration) HasApiToken() bool`

HasApiToken returns a boolean if a field has been set.

### SetApiTokenNil

`func (o *ThirdPartyIntegration) SetApiTokenNil()`

SetApiTokenNil sets ApiToken to an explicit JSON null when marshaled, overriding any value previously set with SetApiToken. Calling SetApiToken again clears the null override.

### GetChannelName

`func (o *ThirdPartyIntegration) GetChannelName() string`

GetChannelName returns the ChannelName field if non-nil, zero value otherwise.

### GetChannelNameOk

`func (o *ThirdPartyIntegration) GetChannelNameOk() (*string, bool)`

GetChannelNameOk returns a tuple with the ChannelName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelName

`func (o *ThirdPartyIntegration) SetChannelName(v string)`

SetChannelName sets ChannelName field to given value.

### HasChannelName

`func (o *ThirdPartyIntegration) HasChannelName() bool`

HasChannelName returns a boolean if a field has been set.

### SetChannelNameNil

`func (o *ThirdPartyIntegration) SetChannelNameNil()`

SetChannelNameNil sets ChannelName to an explicit JSON null when marshaled, overriding any value previously set with SetChannelName. Calling SetChannelName again clears the null override.

### GetTeamName

`func (o *ThirdPartyIntegration) GetTeamName() string`

GetTeamName returns the TeamName field if non-nil, zero value otherwise.

### GetTeamNameOk

`func (o *ThirdPartyIntegration) GetTeamNameOk() (*string, bool)`

GetTeamNameOk returns a tuple with the TeamName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeamName

`func (o *ThirdPartyIntegration) SetTeamName(v string)`

SetTeamName sets TeamName field to given value.

### HasTeamName

`func (o *ThirdPartyIntegration) HasTeamName() bool`

HasTeamName returns a boolean if a field has been set.

### SetTeamNameNil

`func (o *ThirdPartyIntegration) SetTeamNameNil()`

SetTeamNameNil sets TeamName to an explicit JSON null when marshaled, overriding any value previously set with SetTeamName. Calling SetTeamName again clears the null override.

### GetApiKey

`func (o *ThirdPartyIntegration) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *ThirdPartyIntegration) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *ThirdPartyIntegration) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *ThirdPartyIntegration) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### SetApiKeyNil

`func (o *ThirdPartyIntegration) SetApiKeyNil()`

SetApiKeyNil sets ApiKey to an explicit JSON null when marshaled, overriding any value previously set with SetApiKey. Calling SetApiKey again clears the null override.

### GetSendCollectionLatencyMetrics

`func (o *ThirdPartyIntegration) GetSendCollectionLatencyMetrics() bool`

GetSendCollectionLatencyMetrics returns the SendCollectionLatencyMetrics field if non-nil, zero value otherwise.

### GetSendCollectionLatencyMetricsOk

`func (o *ThirdPartyIntegration) GetSendCollectionLatencyMetricsOk() (*bool, bool)`

GetSendCollectionLatencyMetricsOk returns a tuple with the SendCollectionLatencyMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendCollectionLatencyMetrics

`func (o *ThirdPartyIntegration) SetSendCollectionLatencyMetrics(v bool)`

SetSendCollectionLatencyMetrics sets SendCollectionLatencyMetrics field to given value.

### HasSendCollectionLatencyMetrics

`func (o *ThirdPartyIntegration) HasSendCollectionLatencyMetrics() bool`

HasSendCollectionLatencyMetrics returns a boolean if a field has been set.

### SetSendCollectionLatencyMetricsNil

`func (o *ThirdPartyIntegration) SetSendCollectionLatencyMetricsNil()`

SetSendCollectionLatencyMetricsNil sets SendCollectionLatencyMetrics to an explicit JSON null when marshaled, overriding any value previously set with SetSendCollectionLatencyMetrics. Calling SetSendCollectionLatencyMetrics again clears the null override.

### GetSendDatabaseMetrics

`func (o *ThirdPartyIntegration) GetSendDatabaseMetrics() bool`

GetSendDatabaseMetrics returns the SendDatabaseMetrics field if non-nil, zero value otherwise.

### GetSendDatabaseMetricsOk

`func (o *ThirdPartyIntegration) GetSendDatabaseMetricsOk() (*bool, bool)`

GetSendDatabaseMetricsOk returns a tuple with the SendDatabaseMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendDatabaseMetrics

`func (o *ThirdPartyIntegration) SetSendDatabaseMetrics(v bool)`

SetSendDatabaseMetrics sets SendDatabaseMetrics field to given value.

### HasSendDatabaseMetrics

`func (o *ThirdPartyIntegration) HasSendDatabaseMetrics() bool`

HasSendDatabaseMetrics returns a boolean if a field has been set.

### SetSendDatabaseMetricsNil

`func (o *ThirdPartyIntegration) SetSendDatabaseMetricsNil()`

SetSendDatabaseMetricsNil sets SendDatabaseMetrics to an explicit JSON null when marshaled, overriding any value previously set with SetSendDatabaseMetrics. Calling SetSendDatabaseMetrics again clears the null override.

### GetSendQueryStatsMetrics

`func (o *ThirdPartyIntegration) GetSendQueryStatsMetrics() bool`

GetSendQueryStatsMetrics returns the SendQueryStatsMetrics field if non-nil, zero value otherwise.

### GetSendQueryStatsMetricsOk

`func (o *ThirdPartyIntegration) GetSendQueryStatsMetricsOk() (*bool, bool)`

GetSendQueryStatsMetricsOk returns a tuple with the SendQueryStatsMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendQueryStatsMetrics

`func (o *ThirdPartyIntegration) SetSendQueryStatsMetrics(v bool)`

SetSendQueryStatsMetrics sets SendQueryStatsMetrics field to given value.

### HasSendQueryStatsMetrics

`func (o *ThirdPartyIntegration) HasSendQueryStatsMetrics() bool`

HasSendQueryStatsMetrics returns a boolean if a field has been set.

### SetSendQueryStatsMetricsNil

`func (o *ThirdPartyIntegration) SetSendQueryStatsMetricsNil()`

SetSendQueryStatsMetricsNil sets SendQueryStatsMetrics to an explicit JSON null when marshaled, overriding any value previously set with SetSendQueryStatsMetrics. Calling SetSendQueryStatsMetrics again clears the null override.

### GetSendShardingMetrics

`func (o *ThirdPartyIntegration) GetSendShardingMetrics() bool`

GetSendShardingMetrics returns the SendShardingMetrics field if non-nil, zero value otherwise.

### GetSendShardingMetricsOk

`func (o *ThirdPartyIntegration) GetSendShardingMetricsOk() (*bool, bool)`

GetSendShardingMetricsOk returns a tuple with the SendShardingMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendShardingMetrics

`func (o *ThirdPartyIntegration) SetSendShardingMetrics(v bool)`

SetSendShardingMetrics sets SendShardingMetrics field to given value.

### HasSendShardingMetrics

`func (o *ThirdPartyIntegration) HasSendShardingMetrics() bool`

HasSendShardingMetrics returns a boolean if a field has been set.

### SetSendShardingMetricsNil

`func (o *ThirdPartyIntegration) SetSendShardingMetricsNil()`

SetSendShardingMetricsNil sets SendShardingMetrics to an explicit JSON null when marshaled, overriding any value previously set with SetSendShardingMetrics. Calling SetSendShardingMetrics again clears the null override.

### GetSendUserProvidedResourceTags

`func (o *ThirdPartyIntegration) GetSendUserProvidedResourceTags() bool`

GetSendUserProvidedResourceTags returns the SendUserProvidedResourceTags field if non-nil, zero value otherwise.

### GetSendUserProvidedResourceTagsOk

`func (o *ThirdPartyIntegration) GetSendUserProvidedResourceTagsOk() (*bool, bool)`

GetSendUserProvidedResourceTagsOk returns a tuple with the SendUserProvidedResourceTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendUserProvidedResourceTags

`func (o *ThirdPartyIntegration) SetSendUserProvidedResourceTags(v bool)`

SetSendUserProvidedResourceTags sets SendUserProvidedResourceTags field to given value.

### HasSendUserProvidedResourceTags

`func (o *ThirdPartyIntegration) HasSendUserProvidedResourceTags() bool`

HasSendUserProvidedResourceTags returns a boolean if a field has been set.

### SetSendUserProvidedResourceTagsNil

`func (o *ThirdPartyIntegration) SetSendUserProvidedResourceTagsNil()`

SetSendUserProvidedResourceTagsNil sets SendUserProvidedResourceTags to an explicit JSON null when marshaled, overriding any value previously set with SetSendUserProvidedResourceTags. Calling SetSendUserProvidedResourceTags again clears the null override.

### GetAccountId

`func (o *ThirdPartyIntegration) GetAccountId() string`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *ThirdPartyIntegration) GetAccountIdOk() (*string, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *ThirdPartyIntegration) SetAccountId(v string)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *ThirdPartyIntegration) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.

### SetAccountIdNil

`func (o *ThirdPartyIntegration) SetAccountIdNil()`

SetAccountIdNil sets AccountId to an explicit JSON null when marshaled, overriding any value previously set with SetAccountId. Calling SetAccountId again clears the null override.

### GetLicenseKey

`func (o *ThirdPartyIntegration) GetLicenseKey() string`

GetLicenseKey returns the LicenseKey field if non-nil, zero value otherwise.

### GetLicenseKeyOk

`func (o *ThirdPartyIntegration) GetLicenseKeyOk() (*string, bool)`

GetLicenseKeyOk returns a tuple with the LicenseKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseKey

`func (o *ThirdPartyIntegration) SetLicenseKey(v string)`

SetLicenseKey sets LicenseKey field to given value.

### HasLicenseKey

`func (o *ThirdPartyIntegration) HasLicenseKey() bool`

HasLicenseKey returns a boolean if a field has been set.

### SetLicenseKeyNil

`func (o *ThirdPartyIntegration) SetLicenseKeyNil()`

SetLicenseKeyNil sets LicenseKey to an explicit JSON null when marshaled, overriding any value previously set with SetLicenseKey. Calling SetLicenseKey again clears the null override.

### GetReadToken

`func (o *ThirdPartyIntegration) GetReadToken() string`

GetReadToken returns the ReadToken field if non-nil, zero value otherwise.

### GetReadTokenOk

`func (o *ThirdPartyIntegration) GetReadTokenOk() (*string, bool)`

GetReadTokenOk returns a tuple with the ReadToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadToken

`func (o *ThirdPartyIntegration) SetReadToken(v string)`

SetReadToken sets ReadToken field to given value.

### HasReadToken

`func (o *ThirdPartyIntegration) HasReadToken() bool`

HasReadToken returns a boolean if a field has been set.

### SetReadTokenNil

`func (o *ThirdPartyIntegration) SetReadTokenNil()`

SetReadTokenNil sets ReadToken to an explicit JSON null when marshaled, overriding any value previously set with SetReadToken. Calling SetReadToken again clears the null override.

### GetWriteToken

`func (o *ThirdPartyIntegration) GetWriteToken() string`

GetWriteToken returns the WriteToken field if non-nil, zero value otherwise.

### GetWriteTokenOk

`func (o *ThirdPartyIntegration) GetWriteTokenOk() (*string, bool)`

GetWriteTokenOk returns a tuple with the WriteToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWriteToken

`func (o *ThirdPartyIntegration) SetWriteToken(v string)`

SetWriteToken sets WriteToken field to given value.

### HasWriteToken

`func (o *ThirdPartyIntegration) HasWriteToken() bool`

HasWriteToken returns a boolean if a field has been set.

### SetWriteTokenNil

`func (o *ThirdPartyIntegration) SetWriteTokenNil()`

SetWriteTokenNil sets WriteToken to an explicit JSON null when marshaled, overriding any value previously set with SetWriteToken. Calling SetWriteToken again clears the null override.

### GetRoutingKey

`func (o *ThirdPartyIntegration) GetRoutingKey() string`

GetRoutingKey returns the RoutingKey field if non-nil, zero value otherwise.

### GetRoutingKeyOk

`func (o *ThirdPartyIntegration) GetRoutingKeyOk() (*string, bool)`

GetRoutingKeyOk returns a tuple with the RoutingKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutingKey

`func (o *ThirdPartyIntegration) SetRoutingKey(v string)`

SetRoutingKey sets RoutingKey field to given value.

### HasRoutingKey

`func (o *ThirdPartyIntegration) HasRoutingKey() bool`

HasRoutingKey returns a boolean if a field has been set.

### SetRoutingKeyNil

`func (o *ThirdPartyIntegration) SetRoutingKeyNil()`

SetRoutingKeyNil sets RoutingKey to an explicit JSON null when marshaled, overriding any value previously set with SetRoutingKey. Calling SetRoutingKey again clears the null override.

### GetBodyTemplate

`func (o *ThirdPartyIntegration) GetBodyTemplate() string`

GetBodyTemplate returns the BodyTemplate field if non-nil, zero value otherwise.

### GetBodyTemplateOk

`func (o *ThirdPartyIntegration) GetBodyTemplateOk() (*string, bool)`

GetBodyTemplateOk returns a tuple with the BodyTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBodyTemplate

`func (o *ThirdPartyIntegration) SetBodyTemplate(v string)`

SetBodyTemplate sets BodyTemplate field to given value.

### HasBodyTemplate

`func (o *ThirdPartyIntegration) HasBodyTemplate() bool`

HasBodyTemplate returns a boolean if a field has been set.

### SetBodyTemplateNil

`func (o *ThirdPartyIntegration) SetBodyTemplateNil()`

SetBodyTemplateNil sets BodyTemplate to an explicit JSON null when marshaled, overriding any value previously set with SetBodyTemplate. Calling SetBodyTemplate again clears the null override.

### GetHeadersTemplate

`func (o *ThirdPartyIntegration) GetHeadersTemplate() string`

GetHeadersTemplate returns the HeadersTemplate field if non-nil, zero value otherwise.

### GetHeadersTemplateOk

`func (o *ThirdPartyIntegration) GetHeadersTemplateOk() (*string, bool)`

GetHeadersTemplateOk returns a tuple with the HeadersTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadersTemplate

`func (o *ThirdPartyIntegration) SetHeadersTemplate(v string)`

SetHeadersTemplate sets HeadersTemplate field to given value.

### HasHeadersTemplate

`func (o *ThirdPartyIntegration) HasHeadersTemplate() bool`

HasHeadersTemplate returns a boolean if a field has been set.

### SetHeadersTemplateNil

`func (o *ThirdPartyIntegration) SetHeadersTemplateNil()`

SetHeadersTemplateNil sets HeadersTemplate to an explicit JSON null when marshaled, overriding any value previously set with SetHeadersTemplate. Calling SetHeadersTemplate again clears the null override.

### GetSecret

`func (o *ThirdPartyIntegration) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *ThirdPartyIntegration) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *ThirdPartyIntegration) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *ThirdPartyIntegration) HasSecret() bool`

HasSecret returns a boolean if a field has been set.

### SetSecretNil

`func (o *ThirdPartyIntegration) SetSecretNil()`

SetSecretNil sets Secret to an explicit JSON null when marshaled, overriding any value previously set with SetSecret. Calling SetSecret again clears the null override.

### GetUrl

`func (o *ThirdPartyIntegration) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ThirdPartyIntegration) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ThirdPartyIntegration) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *ThirdPartyIntegration) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *ThirdPartyIntegration) SetUrlNil()`

SetUrlNil sets Url to an explicit JSON null when marshaled, overriding any value previously set with SetUrl. Calling SetUrl again clears the null override.

### GetEnabled

`func (o *ThirdPartyIntegration) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ThirdPartyIntegration) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ThirdPartyIntegration) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *ThirdPartyIntegration) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### SetEnabledNil

`func (o *ThirdPartyIntegration) SetEnabledNil()`

SetEnabledNil sets Enabled to an explicit JSON null when marshaled, overriding any value previously set with SetEnabled. Calling SetEnabled again clears the null override.

### GetPassword

`func (o *ThirdPartyIntegration) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *ThirdPartyIntegration) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *ThirdPartyIntegration) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *ThirdPartyIntegration) HasPassword() bool`

HasPassword returns a boolean if a field has been set.

### SetPasswordNil

`func (o *ThirdPartyIntegration) SetPasswordNil()`

SetPasswordNil sets Password to an explicit JSON null when marshaled, overriding any value previously set with SetPassword. Calling SetPassword again clears the null override.

### GetSendUserProvidedResourceTagsEnabled

`func (o *ThirdPartyIntegration) GetSendUserProvidedResourceTagsEnabled() bool`

GetSendUserProvidedResourceTagsEnabled returns the SendUserProvidedResourceTagsEnabled field if non-nil, zero value otherwise.

### GetSendUserProvidedResourceTagsEnabledOk

`func (o *ThirdPartyIntegration) GetSendUserProvidedResourceTagsEnabledOk() (*bool, bool)`

GetSendUserProvidedResourceTagsEnabledOk returns a tuple with the SendUserProvidedResourceTagsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendUserProvidedResourceTagsEnabled

`func (o *ThirdPartyIntegration) SetSendUserProvidedResourceTagsEnabled(v bool)`

SetSendUserProvidedResourceTagsEnabled sets SendUserProvidedResourceTagsEnabled field to given value.

### HasSendUserProvidedResourceTagsEnabled

`func (o *ThirdPartyIntegration) HasSendUserProvidedResourceTagsEnabled() bool`

HasSendUserProvidedResourceTagsEnabled returns a boolean if a field has been set.

### SetSendUserProvidedResourceTagsEnabledNil

`func (o *ThirdPartyIntegration) SetSendUserProvidedResourceTagsEnabledNil()`

SetSendUserProvidedResourceTagsEnabledNil sets SendUserProvidedResourceTagsEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetSendUserProvidedResourceTagsEnabled. Calling SetSendUserProvidedResourceTagsEnabled again clears the null override.

### GetServiceDiscovery

`func (o *ThirdPartyIntegration) GetServiceDiscovery() string`

GetServiceDiscovery returns the ServiceDiscovery field if non-nil, zero value otherwise.

### GetServiceDiscoveryOk

`func (o *ThirdPartyIntegration) GetServiceDiscoveryOk() (*string, bool)`

GetServiceDiscoveryOk returns a tuple with the ServiceDiscovery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceDiscovery

`func (o *ThirdPartyIntegration) SetServiceDiscovery(v string)`

SetServiceDiscovery sets ServiceDiscovery field to given value.

### HasServiceDiscovery

`func (o *ThirdPartyIntegration) HasServiceDiscovery() bool`

HasServiceDiscovery returns a boolean if a field has been set.

### SetServiceDiscoveryNil

`func (o *ThirdPartyIntegration) SetServiceDiscoveryNil()`

SetServiceDiscoveryNil sets ServiceDiscovery to an explicit JSON null when marshaled, overriding any value previously set with SetServiceDiscovery. Calling SetServiceDiscovery again clears the null override.

### GetUsername

`func (o *ThirdPartyIntegration) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *ThirdPartyIntegration) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *ThirdPartyIntegration) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *ThirdPartyIntegration) HasUsername() bool`

HasUsername returns a boolean if a field has been set.

### SetUsernameNil

`func (o *ThirdPartyIntegration) SetUsernameNil()`

SetUsernameNil sets Username to an explicit JSON null when marshaled, overriding any value previously set with SetUsername. Calling SetUsername again clears the null override.

### GetMicrosoftTeamsWebhookUrl

`func (o *ThirdPartyIntegration) GetMicrosoftTeamsWebhookUrl() string`

GetMicrosoftTeamsWebhookUrl returns the MicrosoftTeamsWebhookUrl field if non-nil, zero value otherwise.

### GetMicrosoftTeamsWebhookUrlOk

`func (o *ThirdPartyIntegration) GetMicrosoftTeamsWebhookUrlOk() (*string, bool)`

GetMicrosoftTeamsWebhookUrlOk returns a tuple with the MicrosoftTeamsWebhookUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMicrosoftTeamsWebhookUrl

`func (o *ThirdPartyIntegration) SetMicrosoftTeamsWebhookUrl(v string)`

SetMicrosoftTeamsWebhookUrl sets MicrosoftTeamsWebhookUrl field to given value.

### HasMicrosoftTeamsWebhookUrl

`func (o *ThirdPartyIntegration) HasMicrosoftTeamsWebhookUrl() bool`

HasMicrosoftTeamsWebhookUrl returns a boolean if a field has been set.

### SetMicrosoftTeamsWebhookUrlNil

`func (o *ThirdPartyIntegration) SetMicrosoftTeamsWebhookUrlNil()`

SetMicrosoftTeamsWebhookUrlNil sets MicrosoftTeamsWebhookUrl to an explicit JSON null when marshaled, overriding any value previously set with SetMicrosoftTeamsWebhookUrl. Calling SetMicrosoftTeamsWebhookUrl again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


