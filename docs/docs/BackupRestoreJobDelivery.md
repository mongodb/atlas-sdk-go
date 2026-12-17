# BackupRestoreJobDelivery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthHeader** | Pointer to **string** | Header name to use when downloading the restore, used with &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] [readonly] 
**AuthValue** | Pointer to **string** | Header value to use when downloading the restore, used with &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] [readonly] 
**ExpirationHours** | Pointer to **int** | Number of hours after the restore job completes that indicates when the Uniform Resource Locator (URL) for the snapshot download file expires. The resource returns this parameter when &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] 
**Expires** | Pointer to **time.Time** | Date and time when the Uniform Resource Locator (URL) for the snapshot download file expires. This parameter expresses its value in the ISO 8601 timestamp format in UTC. The resource returns this parameter when &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] [readonly] 
**MaxDownloads** | Pointer to **int** | Positive integer that indicates how many times you can use the Uniform Resource Locator (URL) for the snapshot download file. The resource returns this parameter when &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] 
**MethodName** | **string** | Human-readable label that identifies the means for delivering the data. If you set &#x60;\&quot;delivery.methodName\&quot; : \&quot;AUTOMATED_RESTORE\&quot;&#x60;, you must also set: &#x60;delivery.targetGroupId&#x60; and &#x60;delivery.targetClusterName&#x60; or &#x60;delivery.targetClusterId&#x60;. The response returns &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60; as an automated restore uses HyperText Transport Protocol (HTTP) to deliver the restore job to the target host. Possible values are &#x60;CLIENT_PIT_HTTP&#x60;, &#x60;QUERY&#x60;, &#x60;AUTOMATED_RESTORE&#x60;, &#x60;HTTP&#x60;, &#x60;THIRD_PARTY_COPY&#x60;, &#x60;CLIENT_PIT_SCP&#x60;, and &#x60;SCP&#x60;. | 
**StatusName** | Pointer to **string** | State of the downloadable snapshot file when MongoDB Cloud received this request. Possible values are &#x60;NOT_STARTED&#x60;, &#x60;IN_PROGRESS&#x60;, &#x60;READY&#x60;, &#x60;FAILED&#x60;, &#x60;INTERRUPTED&#x60;, &#x60;EXPIRED&#x60;, &#x60;MAX_DOWNLOADS_EXCEEDED&#x60;, and &#x60;PENDING&#x60;. | [optional] [readonly] 
**TargetClusterId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the target cluster. Use the &#x60;clusterId&#x60; returned in the response body of the **Get All Snapshots** and **Get a Snapshot** endpoints. This parameter applies when &#x60;\&quot;delivery.methodName\&quot; : \&quot;AUTOMATED_RESTORE\&quot;&#x60;.   If the target cluster doesn&#39;t have backup enabled, two resources return parameters with empty values:  - **Get All Snapshots** endpoint returns an empty results array without &#x60;clusterId&#x60; elements - **Get a Snapshot** endpoint doesn&#39;t return a &#x60;clusterId&#x60; parameter.  To return a response with the &#x60;clusterId&#x60; parameter, either use the &#x60;delivery.targetClusterName&#x60; parameter or enable backup on the target cluster. | [optional] 
**TargetClusterName** | Pointer to **string** | Human-readable label that identifies the target cluster. Use the &#x60;clusterName&#x60; returned in the response body of the **Get All Snapshots** and **Get a Snapshot** endpoints.  This parameter applies when &#x60;\&quot;delivery.methodName\&quot; : \&quot;AUTOMATED_RESTORE\&quot;&#x60;.  If the target cluster doesn&#39;t have backup enabled, two resources return parameters with empty values:  - **Get All Snapshots** endpoint returns an empty results array without &#x60;clusterId&#x60; elements - **Get a Snapshot** endpoint doesn&#39;t return a &#x60;clusterId&#x60; parameter.  To return a response with the &#x60;clusterId&#x60; parameter, either use the &#x60;delivery.targetClusterName&#x60; parameter or enable backup on the target cluster. | [optional] 
**TargetGroupId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the project that contains the destination cluster for the restore job. The resource returns this parameter when &#x60;\&quot;delivery.methodName\&quot; : \&quot;AUTOMATED_RESTORE\&quot;&#x60;. | [optional] 
**Url** | Pointer to **string** | Deprecated: Uniform Resource Locator (URL) from which you can download the restored snapshot data. URL includes the verification key. The resource returns this parameter when &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] [readonly] 
**UrlV2** | Pointer to **string** | Uniform Resource Locator (URL) from which you can download the restored snapshot data. This should be preferred over &#x60;url&#x60;. The verification key must be sent as an HTTP header. The resource returns this parameter when &#x60;\&quot;delivery.methodName\&quot; : \&quot;HTTP\&quot;&#x60;. | [optional] [readonly] 

## Methods

### NewBackupRestoreJobDelivery

`func NewBackupRestoreJobDelivery(methodName string, ) *BackupRestoreJobDelivery`

NewBackupRestoreJobDelivery instantiates a new BackupRestoreJobDelivery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupRestoreJobDeliveryWithDefaults

`func NewBackupRestoreJobDeliveryWithDefaults() *BackupRestoreJobDelivery`

NewBackupRestoreJobDeliveryWithDefaults instantiates a new BackupRestoreJobDelivery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthHeader

`func (o *BackupRestoreJobDelivery) GetAuthHeader() string`

GetAuthHeader returns the AuthHeader field if non-nil, zero value otherwise.

### GetAuthHeaderOk

`func (o *BackupRestoreJobDelivery) GetAuthHeaderOk() (*string, bool)`

GetAuthHeaderOk returns a tuple with the AuthHeader field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthHeader

`func (o *BackupRestoreJobDelivery) SetAuthHeader(v string)`

SetAuthHeader sets AuthHeader field to given value.

### HasAuthHeader

`func (o *BackupRestoreJobDelivery) HasAuthHeader() bool`

HasAuthHeader returns a boolean if a field has been set.

### SetAuthHeaderNil

`func (o *BackupRestoreJobDelivery) SetAuthHeaderNil()`

SetAuthHeaderNil sets AuthHeader to an explicit JSON null when marshaled, overriding any value previously set with SetAuthHeader. Calling SetAuthHeader again clears the null override.

### GetAuthValue

`func (o *BackupRestoreJobDelivery) GetAuthValue() string`

GetAuthValue returns the AuthValue field if non-nil, zero value otherwise.

### GetAuthValueOk

`func (o *BackupRestoreJobDelivery) GetAuthValueOk() (*string, bool)`

GetAuthValueOk returns a tuple with the AuthValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthValue

`func (o *BackupRestoreJobDelivery) SetAuthValue(v string)`

SetAuthValue sets AuthValue field to given value.

### HasAuthValue

`func (o *BackupRestoreJobDelivery) HasAuthValue() bool`

HasAuthValue returns a boolean if a field has been set.

### SetAuthValueNil

`func (o *BackupRestoreJobDelivery) SetAuthValueNil()`

SetAuthValueNil sets AuthValue to an explicit JSON null when marshaled, overriding any value previously set with SetAuthValue. Calling SetAuthValue again clears the null override.

### GetExpirationHours

`func (o *BackupRestoreJobDelivery) GetExpirationHours() int`

GetExpirationHours returns the ExpirationHours field if non-nil, zero value otherwise.

### GetExpirationHoursOk

`func (o *BackupRestoreJobDelivery) GetExpirationHoursOk() (*int, bool)`

GetExpirationHoursOk returns a tuple with the ExpirationHours field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationHours

`func (o *BackupRestoreJobDelivery) SetExpirationHours(v int)`

SetExpirationHours sets ExpirationHours field to given value.

### HasExpirationHours

`func (o *BackupRestoreJobDelivery) HasExpirationHours() bool`

HasExpirationHours returns a boolean if a field has been set.

### SetExpirationHoursNil

`func (o *BackupRestoreJobDelivery) SetExpirationHoursNil()`

SetExpirationHoursNil sets ExpirationHours to an explicit JSON null when marshaled, overriding any value previously set with SetExpirationHours. Calling SetExpirationHours again clears the null override.

### GetExpires

`func (o *BackupRestoreJobDelivery) GetExpires() time.Time`

GetExpires returns the Expires field if non-nil, zero value otherwise.

### GetExpiresOk

`func (o *BackupRestoreJobDelivery) GetExpiresOk() (*time.Time, bool)`

GetExpiresOk returns a tuple with the Expires field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpires

`func (o *BackupRestoreJobDelivery) SetExpires(v time.Time)`

SetExpires sets Expires field to given value.

### HasExpires

`func (o *BackupRestoreJobDelivery) HasExpires() bool`

HasExpires returns a boolean if a field has been set.

### SetExpiresNil

`func (o *BackupRestoreJobDelivery) SetExpiresNil()`

SetExpiresNil sets Expires to an explicit JSON null when marshaled, overriding any value previously set with SetExpires. Calling SetExpires again clears the null override.

### GetMaxDownloads

`func (o *BackupRestoreJobDelivery) GetMaxDownloads() int`

GetMaxDownloads returns the MaxDownloads field if non-nil, zero value otherwise.

### GetMaxDownloadsOk

`func (o *BackupRestoreJobDelivery) GetMaxDownloadsOk() (*int, bool)`

GetMaxDownloadsOk returns a tuple with the MaxDownloads field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxDownloads

`func (o *BackupRestoreJobDelivery) SetMaxDownloads(v int)`

SetMaxDownloads sets MaxDownloads field to given value.

### HasMaxDownloads

`func (o *BackupRestoreJobDelivery) HasMaxDownloads() bool`

HasMaxDownloads returns a boolean if a field has been set.

### SetMaxDownloadsNil

`func (o *BackupRestoreJobDelivery) SetMaxDownloadsNil()`

SetMaxDownloadsNil sets MaxDownloads to an explicit JSON null when marshaled, overriding any value previously set with SetMaxDownloads. Calling SetMaxDownloads again clears the null override.

### GetMethodName

`func (o *BackupRestoreJobDelivery) GetMethodName() string`

GetMethodName returns the MethodName field if non-nil, zero value otherwise.

### GetMethodNameOk

`func (o *BackupRestoreJobDelivery) GetMethodNameOk() (*string, bool)`

GetMethodNameOk returns a tuple with the MethodName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethodName

`func (o *BackupRestoreJobDelivery) SetMethodName(v string)`

SetMethodName sets MethodName field to given value.

### GetStatusName

`func (o *BackupRestoreJobDelivery) GetStatusName() string`

GetStatusName returns the StatusName field if non-nil, zero value otherwise.

### GetStatusNameOk

`func (o *BackupRestoreJobDelivery) GetStatusNameOk() (*string, bool)`

GetStatusNameOk returns a tuple with the StatusName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusName

`func (o *BackupRestoreJobDelivery) SetStatusName(v string)`

SetStatusName sets StatusName field to given value.

### HasStatusName

`func (o *BackupRestoreJobDelivery) HasStatusName() bool`

HasStatusName returns a boolean if a field has been set.

### SetStatusNameNil

`func (o *BackupRestoreJobDelivery) SetStatusNameNil()`

SetStatusNameNil sets StatusName to an explicit JSON null when marshaled, overriding any value previously set with SetStatusName. Calling SetStatusName again clears the null override.

### GetTargetClusterId

`func (o *BackupRestoreJobDelivery) GetTargetClusterId() string`

GetTargetClusterId returns the TargetClusterId field if non-nil, zero value otherwise.

### GetTargetClusterIdOk

`func (o *BackupRestoreJobDelivery) GetTargetClusterIdOk() (*string, bool)`

GetTargetClusterIdOk returns a tuple with the TargetClusterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetClusterId

`func (o *BackupRestoreJobDelivery) SetTargetClusterId(v string)`

SetTargetClusterId sets TargetClusterId field to given value.

### HasTargetClusterId

`func (o *BackupRestoreJobDelivery) HasTargetClusterId() bool`

HasTargetClusterId returns a boolean if a field has been set.

### SetTargetClusterIdNil

`func (o *BackupRestoreJobDelivery) SetTargetClusterIdNil()`

SetTargetClusterIdNil sets TargetClusterId to an explicit JSON null when marshaled, overriding any value previously set with SetTargetClusterId. Calling SetTargetClusterId again clears the null override.

### GetTargetClusterName

`func (o *BackupRestoreJobDelivery) GetTargetClusterName() string`

GetTargetClusterName returns the TargetClusterName field if non-nil, zero value otherwise.

### GetTargetClusterNameOk

`func (o *BackupRestoreJobDelivery) GetTargetClusterNameOk() (*string, bool)`

GetTargetClusterNameOk returns a tuple with the TargetClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetClusterName

`func (o *BackupRestoreJobDelivery) SetTargetClusterName(v string)`

SetTargetClusterName sets TargetClusterName field to given value.

### HasTargetClusterName

`func (o *BackupRestoreJobDelivery) HasTargetClusterName() bool`

HasTargetClusterName returns a boolean if a field has been set.

### SetTargetClusterNameNil

`func (o *BackupRestoreJobDelivery) SetTargetClusterNameNil()`

SetTargetClusterNameNil sets TargetClusterName to an explicit JSON null when marshaled, overriding any value previously set with SetTargetClusterName. Calling SetTargetClusterName again clears the null override.

### GetTargetGroupId

`func (o *BackupRestoreJobDelivery) GetTargetGroupId() string`

GetTargetGroupId returns the TargetGroupId field if non-nil, zero value otherwise.

### GetTargetGroupIdOk

`func (o *BackupRestoreJobDelivery) GetTargetGroupIdOk() (*string, bool)`

GetTargetGroupIdOk returns a tuple with the TargetGroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetGroupId

`func (o *BackupRestoreJobDelivery) SetTargetGroupId(v string)`

SetTargetGroupId sets TargetGroupId field to given value.

### HasTargetGroupId

`func (o *BackupRestoreJobDelivery) HasTargetGroupId() bool`

HasTargetGroupId returns a boolean if a field has been set.

### SetTargetGroupIdNil

`func (o *BackupRestoreJobDelivery) SetTargetGroupIdNil()`

SetTargetGroupIdNil sets TargetGroupId to an explicit JSON null when marshaled, overriding any value previously set with SetTargetGroupId. Calling SetTargetGroupId again clears the null override.

### GetUrl

`func (o *BackupRestoreJobDelivery) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *BackupRestoreJobDelivery) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *BackupRestoreJobDelivery) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *BackupRestoreJobDelivery) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *BackupRestoreJobDelivery) SetUrlNil()`

SetUrlNil sets Url to an explicit JSON null when marshaled, overriding any value previously set with SetUrl. Calling SetUrl again clears the null override.

### GetUrlV2

`func (o *BackupRestoreJobDelivery) GetUrlV2() string`

GetUrlV2 returns the UrlV2 field if non-nil, zero value otherwise.

### GetUrlV2Ok

`func (o *BackupRestoreJobDelivery) GetUrlV2Ok() (*string, bool)`

GetUrlV2Ok returns a tuple with the UrlV2 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrlV2

`func (o *BackupRestoreJobDelivery) SetUrlV2(v string)`

SetUrlV2 sets UrlV2 field to given value.

### HasUrlV2

`func (o *BackupRestoreJobDelivery) HasUrlV2() bool`

HasUrlV2 returns a boolean if a field has been set.

### SetUrlV2Nil

`func (o *BackupRestoreJobDelivery) SetUrlV2Nil()`

SetUrlV2Nil sets UrlV2 to an explicit JSON null when marshaled, overriding any value previously set with SetUrlV2. Calling SetUrlV2 again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


