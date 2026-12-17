# DataLakeStoreSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Human-readable label that identifies the data store. The **databases.[n].collections.[n].dataSources.[n].storeName** field references this values as part of the mapping configuration. To use MongoDB Cloud as a data store, the data lake requires a serverless instance or an &#x60;M10&#x60; or higher cluster. | [optional] 
**Provider** | **string** |  | 
**AdditionalStorageClasses** | Pointer to **[]string** | Collection of AWS S3 [storage classes](https://aws.amazon.com/s3/storage-classes/). Atlas Data Lake includes the files in these storage classes in the query results. Possible values are &#x60;STANDARD&#x60;, &#x60;INTELLIGENT_TIERING&#x60;, and &#x60;STANDARD_IA&#x60;. | [optional] 
**Bucket** | Pointer to **string** | Human-readable label that identifies the Google Cloud Storage bucket. | [optional] 
**Delimiter** | Pointer to **string** | Delimiter. | [optional] 
**IncludeTags** | Pointer to **bool** | Flag that indicates whether to use S3 tags on the files in the given path as additional partition attributes. If set to &#x60;true&#x60;, data lake adds the S3 tags as additional partition attributes and adds new top-level BSON elements associating each tag to each document. | [optional] [default to false]
**Prefix** | Pointer to **string** | Prefix. | [optional] 
**Public** | Pointer to **bool** | Flag that indicates whether the bucket is public. If set to &#x60;true&#x60;, MongoDB Cloud doesn&#39;t use the configured GCP service account to access the bucket. If set to &#x60;false&#x60;, the configured GCP service acccount must include permissions to access the bucket. | [optional] [default to false]
**Region** | Pointer to **string** | Google Cloud Platform Regions. Possible values are &#x60;US_GOV_WEST_1&#x60;, &#x60;US_GOV_EAST_1&#x60;, &#x60;US_EAST_1&#x60;, &#x60;US_EAST_2&#x60;, &#x60;US_WEST_1&#x60;, &#x60;US_WEST_2&#x60;, &#x60;CA_CENTRAL_1&#x60;, &#x60;EU_NORTH_1&#x60;, &#x60;EU_WEST_1&#x60;, &#x60;EU_WEST_2&#x60;, &#x60;EU_WEST_3&#x60;, &#x60;EU_CENTRAL_1&#x60;, &#x60;EU_CENTRAL_2&#x60;, &#x60;AP_EAST_1&#x60;, &#x60;AP_NORTHEAST_1&#x60;, &#x60;AP_NORTHEAST_2&#x60;, &#x60;AP_NORTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_1&#x60;, &#x60;AP_SOUTHEAST_2&#x60;, &#x60;AP_SOUTHEAST_3&#x60;, &#x60;AP_SOUTHEAST_4&#x60;, &#x60;AP_SOUTH_1&#x60;, &#x60;AP_SOUTH_2&#x60;, &#x60;SA_EAST_1&#x60;, &#x60;CN_NORTH_1&#x60;, &#x60;CN_NORTHWEST_1&#x60;, &#x60;ME_SOUTH_1&#x60;, &#x60;ME_CENTRAL_1&#x60;, &#x60;AF_SOUTH_1&#x60;, &#x60;EU_SOUTH_1&#x60;, &#x60;EU_SOUTH_2&#x60;, &#x60;IL_CENTRAL_1&#x60;, &#x60;CA_WEST_1&#x60;, &#x60;GLOBAL&#x60;, &#x60;US_CENTRAL&#x60;, &#x60;US_EAST&#x60;, &#x60;US_NORTH_CENTRAL&#x60;, &#x60;US_WEST&#x60;, &#x60;US_SOUTH_CENTRAL&#x60;, &#x60;EUROPE_NORTH&#x60;, &#x60;EUROPE_WEST&#x60;, &#x60;US_WEST_CENTRAL&#x60;, &#x60;US_WEST_3&#x60;, &#x60;CANADA_EAST&#x60;, &#x60;CANADA_CENTRAL&#x60;, &#x60;BRAZIL_SOUTH&#x60;, &#x60;BRAZIL_SOUTHEAST&#x60;, &#x60;AUSTRALIA_CENTRAL&#x60;, &#x60;AUSTRALIA_CENTRAL_2&#x60;, &#x60;AUSTRALIA_EAST&#x60;, &#x60;AUSTRALIA_SOUTH_EAST&#x60;, &#x60;GERMANY_CENTRAL&#x60;, &#x60;GERMANY_NORTH_EAST&#x60;, &#x60;GERMANY_WEST_CENTRAL&#x60;, &#x60;GERMANY_NORTH&#x60;, &#x60;SWEDEN_CENTRAL&#x60;, &#x60;SWEDEN_SOUTH&#x60;, &#x60;SWITZERLAND_NORTH&#x60;, &#x60;SWITZERLAND_WEST&#x60;, &#x60;UK_SOUTH&#x60;, &#x60;UK_WEST&#x60;, &#x60;NORWAY_EAST&#x60;, &#x60;NORWAY_WEST&#x60;, &#x60;INDIA_CENTRAL&#x60;, &#x60;INDIA_SOUTH&#x60;, &#x60;INDIA_WEST&#x60;, &#x60;CHINA_EAST&#x60;, &#x60;CHINA_NORTH&#x60;, &#x60;ASIA_EAST&#x60;, &#x60;JAPAN_EAST&#x60;, &#x60;JAPAN_WEST&#x60;, &#x60;ASIA_SOUTH_EAST&#x60;, &#x60;KOREA_CENTRAL&#x60;, &#x60;KOREA_SOUTH&#x60;, &#x60;FRANCE_CENTRAL&#x60;, &#x60;FRANCE_SOUTH&#x60;, &#x60;SOUTH_AFRICA_NORTH&#x60;, &#x60;SOUTH_AFRICA_WEST&#x60;, &#x60;UAE_CENTRAL&#x60;, &#x60;UAE_NORTH&#x60;, &#x60;QATAR_CENTRAL&#x60;, &#x60;ASIA_EAST_2&#x60;, &#x60;ASIA_NORTHEAST_2&#x60;, &#x60;ASIA_NORTHEAST_3&#x60;, &#x60;ASIA_SOUTH_1&#x60;, &#x60;ASIA_SOUTH_2&#x60;, &#x60;ASIA_SOUTHEAST_2&#x60;, &#x60;AUSTRALIA_SOUTHEAST_1&#x60;, &#x60;AUSTRALIA_SOUTHEAST_2&#x60;, &#x60;CENTRAL_US&#x60;, &#x60;EASTERN_ASIA_PACIFIC&#x60;, &#x60;EASTERN_US&#x60;, &#x60;EUROPE_CENTRAL_2&#x60;, &#x60;EUROPE_NORTH_1&#x60;, &#x60;EUROPE_WEST_2&#x60;, &#x60;EUROPE_WEST_3&#x60;, &#x60;EUROPE_WEST_4&#x60;, &#x60;EUROPE_WEST_6&#x60;, &#x60;EUROPE_WEST_10&#x60;, &#x60;EUROPE_WEST_12&#x60;, &#x60;MIDDLE_EAST_CENTRAL_1&#x60;, &#x60;MIDDLE_EAST_CENTRAL_2&#x60;, &#x60;MIDDLE_EAST_WEST_1&#x60;, &#x60;NORTH_AMERICA_NORTHEAST_1&#x60;, &#x60;NORTH_AMERICA_NORTHEAST_2&#x60;, &#x60;NORTHEASTERN_ASIA_PACIFIC&#x60;, &#x60;SOUTH_AMERICA_EAST_1&#x60;, &#x60;SOUTH_AMERICA_WEST_1&#x60;, &#x60;SOUTHEASTERN_ASIA_PACIFIC&#x60;, &#x60;US_EAST_4&#x60;, &#x60;US_EAST_5&#x60;, &#x60;US_WEST_4&#x60;, &#x60;US_SOUTH_1&#x60;, &#x60;WESTERN_EUROPE&#x60;, and &#x60;WESTERN_US&#x60;. | [optional] 
**ClusterName** | Pointer to **string** | Human-readable label of the MongoDB Cloud cluster on which the store is based. | [optional] 
**ProjectId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the project. | [optional] [readonly] 
**ReadConcern** | Pointer to [**DataLakeAtlasStoreReadConcern**](DataLakeAtlasStoreReadConcern.md) |  | [optional] 
**ReadPreference** | Pointer to [**DataLakeAtlasStoreReadPreference**](DataLakeAtlasStoreReadPreference.md) |  | [optional] 
**AllowInsecure** | Pointer to **bool** | Flag that validates the scheme in the specified URLs. If &#x60;true&#x60;, allows insecure &#x60;HTTP&#x60; scheme, doesn&#39;t verify the server&#39;s certificate chain and hostname, and accepts any certificate with any hostname presented by the server. If &#x60;false&#x60;, allows secure &#x60;HTTPS&#x60; scheme only. | [optional] [default to false]
**DefaultFormat** | Pointer to **string** | Default format that Data Lake assumes if it encounters a file without an extension while searching the &#x60;storeName&#x60;. If omitted, Data Lake attempts to detect the file type by processing a few bytes of the file. The specified format only applies to the URLs specified in the **databases.[n].collections.[n].dataSources** object. | [optional] 
**Urls** | Pointer to **[]string** | Comma-separated list of publicly accessible HTTP URLs where data is stored. You can&#39;t specify URLs that require authentication. | [optional] 
**ContainerName** | Pointer to **string** | Human-readable label that identifies the name of the container. | [optional] 
**ReplacementDelimiter** | Pointer to **string** | Replacement Delimiter. | [optional] 
**ServiceURL** | Pointer to **string** | Service URL. | [optional] 

## Methods

### NewDataLakeStoreSettings

`func NewDataLakeStoreSettings(provider string, ) *DataLakeStoreSettings`

NewDataLakeStoreSettings instantiates a new DataLakeStoreSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataLakeStoreSettingsWithDefaults

`func NewDataLakeStoreSettingsWithDefaults() *DataLakeStoreSettings`

NewDataLakeStoreSettingsWithDefaults instantiates a new DataLakeStoreSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *DataLakeStoreSettings) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DataLakeStoreSettings) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DataLakeStoreSettings) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DataLakeStoreSettings) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *DataLakeStoreSettings) SetNameNil()`

SetNameNil sets Name to an explicit JSON null when marshaled, overriding any value previously set with SetName. Calling SetName again clears the null override.

### GetProvider

`func (o *DataLakeStoreSettings) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *DataLakeStoreSettings) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *DataLakeStoreSettings) SetProvider(v string)`

SetProvider sets Provider field to given value.

### GetAdditionalStorageClasses

`func (o *DataLakeStoreSettings) GetAdditionalStorageClasses() []string`

GetAdditionalStorageClasses returns the AdditionalStorageClasses field if non-nil, zero value otherwise.

### GetAdditionalStorageClassesOk

`func (o *DataLakeStoreSettings) GetAdditionalStorageClassesOk() (*[]string, bool)`

GetAdditionalStorageClassesOk returns a tuple with the AdditionalStorageClasses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalStorageClasses

`func (o *DataLakeStoreSettings) SetAdditionalStorageClasses(v []string)`

SetAdditionalStorageClasses sets AdditionalStorageClasses field to given value.

### HasAdditionalStorageClasses

`func (o *DataLakeStoreSettings) HasAdditionalStorageClasses() bool`

HasAdditionalStorageClasses returns a boolean if a field has been set.

### SetAdditionalStorageClassesNil

`func (o *DataLakeStoreSettings) SetAdditionalStorageClassesNil()`

SetAdditionalStorageClassesNil sets AdditionalStorageClasses to an explicit JSON null when marshaled, overriding any value previously set with SetAdditionalStorageClasses. Calling SetAdditionalStorageClasses again clears the null override.

### GetBucket

`func (o *DataLakeStoreSettings) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *DataLakeStoreSettings) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *DataLakeStoreSettings) SetBucket(v string)`

SetBucket sets Bucket field to given value.

### HasBucket

`func (o *DataLakeStoreSettings) HasBucket() bool`

HasBucket returns a boolean if a field has been set.

### SetBucketNil

`func (o *DataLakeStoreSettings) SetBucketNil()`

SetBucketNil sets Bucket to an explicit JSON null when marshaled, overriding any value previously set with SetBucket. Calling SetBucket again clears the null override.

### GetDelimiter

`func (o *DataLakeStoreSettings) GetDelimiter() string`

GetDelimiter returns the Delimiter field if non-nil, zero value otherwise.

### GetDelimiterOk

`func (o *DataLakeStoreSettings) GetDelimiterOk() (*string, bool)`

GetDelimiterOk returns a tuple with the Delimiter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelimiter

`func (o *DataLakeStoreSettings) SetDelimiter(v string)`

SetDelimiter sets Delimiter field to given value.

### HasDelimiter

`func (o *DataLakeStoreSettings) HasDelimiter() bool`

HasDelimiter returns a boolean if a field has been set.

### SetDelimiterNil

`func (o *DataLakeStoreSettings) SetDelimiterNil()`

SetDelimiterNil sets Delimiter to an explicit JSON null when marshaled, overriding any value previously set with SetDelimiter. Calling SetDelimiter again clears the null override.

### GetIncludeTags

`func (o *DataLakeStoreSettings) GetIncludeTags() bool`

GetIncludeTags returns the IncludeTags field if non-nil, zero value otherwise.

### GetIncludeTagsOk

`func (o *DataLakeStoreSettings) GetIncludeTagsOk() (*bool, bool)`

GetIncludeTagsOk returns a tuple with the IncludeTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeTags

`func (o *DataLakeStoreSettings) SetIncludeTags(v bool)`

SetIncludeTags sets IncludeTags field to given value.

### HasIncludeTags

`func (o *DataLakeStoreSettings) HasIncludeTags() bool`

HasIncludeTags returns a boolean if a field has been set.

### SetIncludeTagsNil

`func (o *DataLakeStoreSettings) SetIncludeTagsNil()`

SetIncludeTagsNil sets IncludeTags to an explicit JSON null when marshaled, overriding any value previously set with SetIncludeTags. Calling SetIncludeTags again clears the null override.

### GetPrefix

`func (o *DataLakeStoreSettings) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *DataLakeStoreSettings) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *DataLakeStoreSettings) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *DataLakeStoreSettings) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### SetPrefixNil

`func (o *DataLakeStoreSettings) SetPrefixNil()`

SetPrefixNil sets Prefix to an explicit JSON null when marshaled, overriding any value previously set with SetPrefix. Calling SetPrefix again clears the null override.

### GetPublic

`func (o *DataLakeStoreSettings) GetPublic() bool`

GetPublic returns the Public field if non-nil, zero value otherwise.

### GetPublicOk

`func (o *DataLakeStoreSettings) GetPublicOk() (*bool, bool)`

GetPublicOk returns a tuple with the Public field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublic

`func (o *DataLakeStoreSettings) SetPublic(v bool)`

SetPublic sets Public field to given value.

### HasPublic

`func (o *DataLakeStoreSettings) HasPublic() bool`

HasPublic returns a boolean if a field has been set.

### SetPublicNil

`func (o *DataLakeStoreSettings) SetPublicNil()`

SetPublicNil sets Public to an explicit JSON null when marshaled, overriding any value previously set with SetPublic. Calling SetPublic again clears the null override.

### GetRegion

`func (o *DataLakeStoreSettings) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *DataLakeStoreSettings) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *DataLakeStoreSettings) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *DataLakeStoreSettings) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *DataLakeStoreSettings) SetRegionNil()`

SetRegionNil sets Region to an explicit JSON null when marshaled, overriding any value previously set with SetRegion. Calling SetRegion again clears the null override.

### GetClusterName

`func (o *DataLakeStoreSettings) GetClusterName() string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *DataLakeStoreSettings) GetClusterNameOk() (*string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *DataLakeStoreSettings) SetClusterName(v string)`

SetClusterName sets ClusterName field to given value.

### HasClusterName

`func (o *DataLakeStoreSettings) HasClusterName() bool`

HasClusterName returns a boolean if a field has been set.

### SetClusterNameNil

`func (o *DataLakeStoreSettings) SetClusterNameNil()`

SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled, overriding any value previously set with SetClusterName. Calling SetClusterName again clears the null override.

### GetProjectId

`func (o *DataLakeStoreSettings) GetProjectId() string`

GetProjectId returns the ProjectId field if non-nil, zero value otherwise.

### GetProjectIdOk

`func (o *DataLakeStoreSettings) GetProjectIdOk() (*string, bool)`

GetProjectIdOk returns a tuple with the ProjectId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjectId

`func (o *DataLakeStoreSettings) SetProjectId(v string)`

SetProjectId sets ProjectId field to given value.

### HasProjectId

`func (o *DataLakeStoreSettings) HasProjectId() bool`

HasProjectId returns a boolean if a field has been set.

### SetProjectIdNil

`func (o *DataLakeStoreSettings) SetProjectIdNil()`

SetProjectIdNil sets ProjectId to an explicit JSON null when marshaled, overriding any value previously set with SetProjectId. Calling SetProjectId again clears the null override.

### GetReadConcern

`func (o *DataLakeStoreSettings) GetReadConcern() DataLakeAtlasStoreReadConcern`

GetReadConcern returns the ReadConcern field if non-nil, zero value otherwise.

### GetReadConcernOk

`func (o *DataLakeStoreSettings) GetReadConcernOk() (*DataLakeAtlasStoreReadConcern, bool)`

GetReadConcernOk returns a tuple with the ReadConcern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadConcern

`func (o *DataLakeStoreSettings) SetReadConcern(v DataLakeAtlasStoreReadConcern)`

SetReadConcern sets ReadConcern field to given value.

### HasReadConcern

`func (o *DataLakeStoreSettings) HasReadConcern() bool`

HasReadConcern returns a boolean if a field has been set.

### SetReadConcernNil

`func (o *DataLakeStoreSettings) SetReadConcernNil()`

SetReadConcernNil sets ReadConcern to an explicit JSON null when marshaled, overriding any value previously set with SetReadConcern. Calling SetReadConcern again clears the null override.

### GetReadPreference

`func (o *DataLakeStoreSettings) GetReadPreference() DataLakeAtlasStoreReadPreference`

GetReadPreference returns the ReadPreference field if non-nil, zero value otherwise.

### GetReadPreferenceOk

`func (o *DataLakeStoreSettings) GetReadPreferenceOk() (*DataLakeAtlasStoreReadPreference, bool)`

GetReadPreferenceOk returns a tuple with the ReadPreference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadPreference

`func (o *DataLakeStoreSettings) SetReadPreference(v DataLakeAtlasStoreReadPreference)`

SetReadPreference sets ReadPreference field to given value.

### HasReadPreference

`func (o *DataLakeStoreSettings) HasReadPreference() bool`

HasReadPreference returns a boolean if a field has been set.

### SetReadPreferenceNil

`func (o *DataLakeStoreSettings) SetReadPreferenceNil()`

SetReadPreferenceNil sets ReadPreference to an explicit JSON null when marshaled, overriding any value previously set with SetReadPreference. Calling SetReadPreference again clears the null override.

### GetAllowInsecure

`func (o *DataLakeStoreSettings) GetAllowInsecure() bool`

GetAllowInsecure returns the AllowInsecure field if non-nil, zero value otherwise.

### GetAllowInsecureOk

`func (o *DataLakeStoreSettings) GetAllowInsecureOk() (*bool, bool)`

GetAllowInsecureOk returns a tuple with the AllowInsecure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowInsecure

`func (o *DataLakeStoreSettings) SetAllowInsecure(v bool)`

SetAllowInsecure sets AllowInsecure field to given value.

### HasAllowInsecure

`func (o *DataLakeStoreSettings) HasAllowInsecure() bool`

HasAllowInsecure returns a boolean if a field has been set.

### SetAllowInsecureNil

`func (o *DataLakeStoreSettings) SetAllowInsecureNil()`

SetAllowInsecureNil sets AllowInsecure to an explicit JSON null when marshaled, overriding any value previously set with SetAllowInsecure. Calling SetAllowInsecure again clears the null override.

### GetDefaultFormat

`func (o *DataLakeStoreSettings) GetDefaultFormat() string`

GetDefaultFormat returns the DefaultFormat field if non-nil, zero value otherwise.

### GetDefaultFormatOk

`func (o *DataLakeStoreSettings) GetDefaultFormatOk() (*string, bool)`

GetDefaultFormatOk returns a tuple with the DefaultFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultFormat

`func (o *DataLakeStoreSettings) SetDefaultFormat(v string)`

SetDefaultFormat sets DefaultFormat field to given value.

### HasDefaultFormat

`func (o *DataLakeStoreSettings) HasDefaultFormat() bool`

HasDefaultFormat returns a boolean if a field has been set.

### SetDefaultFormatNil

`func (o *DataLakeStoreSettings) SetDefaultFormatNil()`

SetDefaultFormatNil sets DefaultFormat to an explicit JSON null when marshaled, overriding any value previously set with SetDefaultFormat. Calling SetDefaultFormat again clears the null override.

### GetUrls

`func (o *DataLakeStoreSettings) GetUrls() []string`

GetUrls returns the Urls field if non-nil, zero value otherwise.

### GetUrlsOk

`func (o *DataLakeStoreSettings) GetUrlsOk() (*[]string, bool)`

GetUrlsOk returns a tuple with the Urls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrls

`func (o *DataLakeStoreSettings) SetUrls(v []string)`

SetUrls sets Urls field to given value.

### HasUrls

`func (o *DataLakeStoreSettings) HasUrls() bool`

HasUrls returns a boolean if a field has been set.

### SetUrlsNil

`func (o *DataLakeStoreSettings) SetUrlsNil()`

SetUrlsNil sets Urls to an explicit JSON null when marshaled, overriding any value previously set with SetUrls. Calling SetUrls again clears the null override.

### GetContainerName

`func (o *DataLakeStoreSettings) GetContainerName() string`

GetContainerName returns the ContainerName field if non-nil, zero value otherwise.

### GetContainerNameOk

`func (o *DataLakeStoreSettings) GetContainerNameOk() (*string, bool)`

GetContainerNameOk returns a tuple with the ContainerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerName

`func (o *DataLakeStoreSettings) SetContainerName(v string)`

SetContainerName sets ContainerName field to given value.

### HasContainerName

`func (o *DataLakeStoreSettings) HasContainerName() bool`

HasContainerName returns a boolean if a field has been set.

### SetContainerNameNil

`func (o *DataLakeStoreSettings) SetContainerNameNil()`

SetContainerNameNil sets ContainerName to an explicit JSON null when marshaled, overriding any value previously set with SetContainerName. Calling SetContainerName again clears the null override.

### GetReplacementDelimiter

`func (o *DataLakeStoreSettings) GetReplacementDelimiter() string`

GetReplacementDelimiter returns the ReplacementDelimiter field if non-nil, zero value otherwise.

### GetReplacementDelimiterOk

`func (o *DataLakeStoreSettings) GetReplacementDelimiterOk() (*string, bool)`

GetReplacementDelimiterOk returns a tuple with the ReplacementDelimiter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplacementDelimiter

`func (o *DataLakeStoreSettings) SetReplacementDelimiter(v string)`

SetReplacementDelimiter sets ReplacementDelimiter field to given value.

### HasReplacementDelimiter

`func (o *DataLakeStoreSettings) HasReplacementDelimiter() bool`

HasReplacementDelimiter returns a boolean if a field has been set.

### SetReplacementDelimiterNil

`func (o *DataLakeStoreSettings) SetReplacementDelimiterNil()`

SetReplacementDelimiterNil sets ReplacementDelimiter to an explicit JSON null when marshaled, overriding any value previously set with SetReplacementDelimiter. Calling SetReplacementDelimiter again clears the null override.

### GetServiceURL

`func (o *DataLakeStoreSettings) GetServiceURL() string`

GetServiceURL returns the ServiceURL field if non-nil, zero value otherwise.

### GetServiceURLOk

`func (o *DataLakeStoreSettings) GetServiceURLOk() (*string, bool)`

GetServiceURLOk returns a tuple with the ServiceURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceURL

`func (o *DataLakeStoreSettings) SetServiceURL(v string)`

SetServiceURL sets ServiceURL field to given value.

### HasServiceURL

`func (o *DataLakeStoreSettings) HasServiceURL() bool`

HasServiceURL returns a boolean if a field has been set.

### SetServiceURLNil

`func (o *DataLakeStoreSettings) SetServiceURLNil()`

SetServiceURLNil sets ServiceURL to an explicit JSON null when marshaled, overriding any value previously set with SetServiceURL. Calling SetServiceURL again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


