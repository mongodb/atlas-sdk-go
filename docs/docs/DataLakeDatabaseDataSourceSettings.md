# DataLakeDatabaseDataSourceSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowInsecure** | Pointer to **bool** | Flag that validates the scheme in the specified URLs. If &#x60;true&#x60;, allows insecure &#x60;HTTP&#x60; scheme, doesn&#39;t verify the server&#39;s certificate chain and hostname, and accepts any certificate with any hostname presented by the server. If &#x60;false&#x60;, allows secure &#x60;HTTPS&#x60; scheme only. | [optional] [default to false]
**Collection** | Pointer to **string** | Human-readable label that identifies the collection in the database. For creating a wildcard (&#x60;*&#x60;) collection, you must omit this parameter. | [optional] 
**CollectionRegex** | Pointer to **string** | Regex pattern to use for creating the wildcard (*) collection. To learn more about the regex syntax, see [Go programming language](https://pkg.go.dev/regexp). | [optional] 
**Database** | Pointer to **string** | Human-readable label that identifies the database, which contains the collection in the cluster. You must omit this parameter to generate wildcard (&#x60;*&#x60;) collections for dynamically generated databases. | [optional] 
**DatabaseRegex** | Pointer to **string** | Regex pattern to use for creating the wildcard (*) database. To learn more about the regex syntax, see [Go programming language](https://pkg.go.dev/regexp). | [optional] 
**DatasetName** | Pointer to **string** | Human-readable label that identifies the dataset that Atlas generates for an ingestion pipeline run or Online Archive. | [optional] 
**DatasetPrefix** | Pointer to **string** | Human-readable label that matches against the dataset names for ingestion pipeline runs or Online Archives. | [optional] 
**DefaultFormat** | Pointer to **string** | File format that MongoDB Cloud uses if it encounters a file without a file extension while searching **storeName**. Possible values are &#x60;.avro&#x60;, &#x60;.avro.bz2&#x60;, &#x60;.avro.gz&#x60;, &#x60;.bson&#x60;, &#x60;.bson.bz2&#x60;, &#x60;.bson.gz&#x60;, &#x60;.bsonx&#x60;, &#x60;.csv&#x60;, &#x60;.csv.bz2&#x60;, &#x60;.csv.gz&#x60;, &#x60;.json&#x60;, &#x60;.json.bz2&#x60;, &#x60;.json.gz&#x60;, &#x60;.orc&#x60;, &#x60;.parquet&#x60;, &#x60;.tsv&#x60;, &#x60;.tsv.bz2&#x60;, and &#x60;.tsv.gz&#x60;. | [optional] 
**Path** | Pointer to **string** | File path that controls how MongoDB Cloud searches for and parses files in the **storeName** before mapping them to a collection.Specify &#x60;&#x60;/&#x60;&#x60; to capture all files and folders from the &#x60;&#x60;prefix&#x60;&#x60; path. | [optional] 
**ProvenanceFieldName** | Pointer to **string** | Name for the field that includes the provenance of the documents in the results. MongoDB Cloud returns different fields in the results for each supported provider. | [optional] 
**StoreName** | Pointer to **string** | Human-readable label that identifies the data store that MongoDB Cloud maps to the collection. | [optional] 
**TrimLevel** | Pointer to **int** | Unsigned integer that specifies how many fields of the dataset name to trim from the left of the dataset name before mapping the remaining fields to a wildcard collection name. | [optional] 
**Urls** | Pointer to **[]string** | URLs of the publicly accessible data files. You can&#39;t specify URLs that require authentication. Atlas Data Lake creates a partition for each URL. If empty or omitted, Data Lake uses the URLs from the store specified in the **dataSources.storeName** parameter. | [optional] 

## Methods

### NewDataLakeDatabaseDataSourceSettings

`func NewDataLakeDatabaseDataSourceSettings() *DataLakeDatabaseDataSourceSettings`

NewDataLakeDatabaseDataSourceSettings instantiates a new DataLakeDatabaseDataSourceSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataLakeDatabaseDataSourceSettingsWithDefaults

`func NewDataLakeDatabaseDataSourceSettingsWithDefaults() *DataLakeDatabaseDataSourceSettings`

NewDataLakeDatabaseDataSourceSettingsWithDefaults instantiates a new DataLakeDatabaseDataSourceSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowInsecure

`func (o *DataLakeDatabaseDataSourceSettings) GetAllowInsecure() bool`

GetAllowInsecure returns the AllowInsecure field if non-nil, zero value otherwise.

### GetAllowInsecureOk

`func (o *DataLakeDatabaseDataSourceSettings) GetAllowInsecureOk() (*bool, bool)`

GetAllowInsecureOk returns a tuple with the AllowInsecure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowInsecure

`func (o *DataLakeDatabaseDataSourceSettings) SetAllowInsecure(v bool)`

SetAllowInsecure sets AllowInsecure field to given value.

### HasAllowInsecure

`func (o *DataLakeDatabaseDataSourceSettings) HasAllowInsecure() bool`

HasAllowInsecure returns a boolean if a field has been set.

### SetAllowInsecureNil

`func (o *DataLakeDatabaseDataSourceSettings) SetAllowInsecureNil()`

SetAllowInsecureNil sets AllowInsecure to an explicit JSON null when marshaled, overriding any value previously set with SetAllowInsecure. Calling SetAllowInsecure again clears the null override.

### GetCollection

`func (o *DataLakeDatabaseDataSourceSettings) GetCollection() string`

GetCollection returns the Collection field if non-nil, zero value otherwise.

### GetCollectionOk

`func (o *DataLakeDatabaseDataSourceSettings) GetCollectionOk() (*string, bool)`

GetCollectionOk returns a tuple with the Collection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollection

`func (o *DataLakeDatabaseDataSourceSettings) SetCollection(v string)`

SetCollection sets Collection field to given value.

### HasCollection

`func (o *DataLakeDatabaseDataSourceSettings) HasCollection() bool`

HasCollection returns a boolean if a field has been set.

### SetCollectionNil

`func (o *DataLakeDatabaseDataSourceSettings) SetCollectionNil()`

SetCollectionNil sets Collection to an explicit JSON null when marshaled, overriding any value previously set with SetCollection. Calling SetCollection again clears the null override.

### GetCollectionRegex

`func (o *DataLakeDatabaseDataSourceSettings) GetCollectionRegex() string`

GetCollectionRegex returns the CollectionRegex field if non-nil, zero value otherwise.

### GetCollectionRegexOk

`func (o *DataLakeDatabaseDataSourceSettings) GetCollectionRegexOk() (*string, bool)`

GetCollectionRegexOk returns a tuple with the CollectionRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionRegex

`func (o *DataLakeDatabaseDataSourceSettings) SetCollectionRegex(v string)`

SetCollectionRegex sets CollectionRegex field to given value.

### HasCollectionRegex

`func (o *DataLakeDatabaseDataSourceSettings) HasCollectionRegex() bool`

HasCollectionRegex returns a boolean if a field has been set.

### SetCollectionRegexNil

`func (o *DataLakeDatabaseDataSourceSettings) SetCollectionRegexNil()`

SetCollectionRegexNil sets CollectionRegex to an explicit JSON null when marshaled, overriding any value previously set with SetCollectionRegex. Calling SetCollectionRegex again clears the null override.

### GetDatabase

`func (o *DataLakeDatabaseDataSourceSettings) GetDatabase() string`

GetDatabase returns the Database field if non-nil, zero value otherwise.

### GetDatabaseOk

`func (o *DataLakeDatabaseDataSourceSettings) GetDatabaseOk() (*string, bool)`

GetDatabaseOk returns a tuple with the Database field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabase

`func (o *DataLakeDatabaseDataSourceSettings) SetDatabase(v string)`

SetDatabase sets Database field to given value.

### HasDatabase

`func (o *DataLakeDatabaseDataSourceSettings) HasDatabase() bool`

HasDatabase returns a boolean if a field has been set.

### SetDatabaseNil

`func (o *DataLakeDatabaseDataSourceSettings) SetDatabaseNil()`

SetDatabaseNil sets Database to an explicit JSON null when marshaled, overriding any value previously set with SetDatabase. Calling SetDatabase again clears the null override.

### GetDatabaseRegex

`func (o *DataLakeDatabaseDataSourceSettings) GetDatabaseRegex() string`

GetDatabaseRegex returns the DatabaseRegex field if non-nil, zero value otherwise.

### GetDatabaseRegexOk

`func (o *DataLakeDatabaseDataSourceSettings) GetDatabaseRegexOk() (*string, bool)`

GetDatabaseRegexOk returns a tuple with the DatabaseRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatabaseRegex

`func (o *DataLakeDatabaseDataSourceSettings) SetDatabaseRegex(v string)`

SetDatabaseRegex sets DatabaseRegex field to given value.

### HasDatabaseRegex

`func (o *DataLakeDatabaseDataSourceSettings) HasDatabaseRegex() bool`

HasDatabaseRegex returns a boolean if a field has been set.

### SetDatabaseRegexNil

`func (o *DataLakeDatabaseDataSourceSettings) SetDatabaseRegexNil()`

SetDatabaseRegexNil sets DatabaseRegex to an explicit JSON null when marshaled, overriding any value previously set with SetDatabaseRegex. Calling SetDatabaseRegex again clears the null override.

### GetDatasetName

`func (o *DataLakeDatabaseDataSourceSettings) GetDatasetName() string`

GetDatasetName returns the DatasetName field if non-nil, zero value otherwise.

### GetDatasetNameOk

`func (o *DataLakeDatabaseDataSourceSettings) GetDatasetNameOk() (*string, bool)`

GetDatasetNameOk returns a tuple with the DatasetName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatasetName

`func (o *DataLakeDatabaseDataSourceSettings) SetDatasetName(v string)`

SetDatasetName sets DatasetName field to given value.

### HasDatasetName

`func (o *DataLakeDatabaseDataSourceSettings) HasDatasetName() bool`

HasDatasetName returns a boolean if a field has been set.

### SetDatasetNameNil

`func (o *DataLakeDatabaseDataSourceSettings) SetDatasetNameNil()`

SetDatasetNameNil sets DatasetName to an explicit JSON null when marshaled, overriding any value previously set with SetDatasetName. Calling SetDatasetName again clears the null override.

### GetDatasetPrefix

`func (o *DataLakeDatabaseDataSourceSettings) GetDatasetPrefix() string`

GetDatasetPrefix returns the DatasetPrefix field if non-nil, zero value otherwise.

### GetDatasetPrefixOk

`func (o *DataLakeDatabaseDataSourceSettings) GetDatasetPrefixOk() (*string, bool)`

GetDatasetPrefixOk returns a tuple with the DatasetPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatasetPrefix

`func (o *DataLakeDatabaseDataSourceSettings) SetDatasetPrefix(v string)`

SetDatasetPrefix sets DatasetPrefix field to given value.

### HasDatasetPrefix

`func (o *DataLakeDatabaseDataSourceSettings) HasDatasetPrefix() bool`

HasDatasetPrefix returns a boolean if a field has been set.

### SetDatasetPrefixNil

`func (o *DataLakeDatabaseDataSourceSettings) SetDatasetPrefixNil()`

SetDatasetPrefixNil sets DatasetPrefix to an explicit JSON null when marshaled, overriding any value previously set with SetDatasetPrefix. Calling SetDatasetPrefix again clears the null override.

### GetDefaultFormat

`func (o *DataLakeDatabaseDataSourceSettings) GetDefaultFormat() string`

GetDefaultFormat returns the DefaultFormat field if non-nil, zero value otherwise.

### GetDefaultFormatOk

`func (o *DataLakeDatabaseDataSourceSettings) GetDefaultFormatOk() (*string, bool)`

GetDefaultFormatOk returns a tuple with the DefaultFormat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultFormat

`func (o *DataLakeDatabaseDataSourceSettings) SetDefaultFormat(v string)`

SetDefaultFormat sets DefaultFormat field to given value.

### HasDefaultFormat

`func (o *DataLakeDatabaseDataSourceSettings) HasDefaultFormat() bool`

HasDefaultFormat returns a boolean if a field has been set.

### SetDefaultFormatNil

`func (o *DataLakeDatabaseDataSourceSettings) SetDefaultFormatNil()`

SetDefaultFormatNil sets DefaultFormat to an explicit JSON null when marshaled, overriding any value previously set with SetDefaultFormat. Calling SetDefaultFormat again clears the null override.

### GetPath

`func (o *DataLakeDatabaseDataSourceSettings) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *DataLakeDatabaseDataSourceSettings) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *DataLakeDatabaseDataSourceSettings) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *DataLakeDatabaseDataSourceSettings) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *DataLakeDatabaseDataSourceSettings) SetPathNil()`

SetPathNil sets Path to an explicit JSON null when marshaled, overriding any value previously set with SetPath. Calling SetPath again clears the null override.

### GetProvenanceFieldName

`func (o *DataLakeDatabaseDataSourceSettings) GetProvenanceFieldName() string`

GetProvenanceFieldName returns the ProvenanceFieldName field if non-nil, zero value otherwise.

### GetProvenanceFieldNameOk

`func (o *DataLakeDatabaseDataSourceSettings) GetProvenanceFieldNameOk() (*string, bool)`

GetProvenanceFieldNameOk returns a tuple with the ProvenanceFieldName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvenanceFieldName

`func (o *DataLakeDatabaseDataSourceSettings) SetProvenanceFieldName(v string)`

SetProvenanceFieldName sets ProvenanceFieldName field to given value.

### HasProvenanceFieldName

`func (o *DataLakeDatabaseDataSourceSettings) HasProvenanceFieldName() bool`

HasProvenanceFieldName returns a boolean if a field has been set.

### SetProvenanceFieldNameNil

`func (o *DataLakeDatabaseDataSourceSettings) SetProvenanceFieldNameNil()`

SetProvenanceFieldNameNil sets ProvenanceFieldName to an explicit JSON null when marshaled, overriding any value previously set with SetProvenanceFieldName. Calling SetProvenanceFieldName again clears the null override.

### GetStoreName

`func (o *DataLakeDatabaseDataSourceSettings) GetStoreName() string`

GetStoreName returns the StoreName field if non-nil, zero value otherwise.

### GetStoreNameOk

`func (o *DataLakeDatabaseDataSourceSettings) GetStoreNameOk() (*string, bool)`

GetStoreNameOk returns a tuple with the StoreName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStoreName

`func (o *DataLakeDatabaseDataSourceSettings) SetStoreName(v string)`

SetStoreName sets StoreName field to given value.

### HasStoreName

`func (o *DataLakeDatabaseDataSourceSettings) HasStoreName() bool`

HasStoreName returns a boolean if a field has been set.

### SetStoreNameNil

`func (o *DataLakeDatabaseDataSourceSettings) SetStoreNameNil()`

SetStoreNameNil sets StoreName to an explicit JSON null when marshaled, overriding any value previously set with SetStoreName. Calling SetStoreName again clears the null override.

### GetTrimLevel

`func (o *DataLakeDatabaseDataSourceSettings) GetTrimLevel() int`

GetTrimLevel returns the TrimLevel field if non-nil, zero value otherwise.

### GetTrimLevelOk

`func (o *DataLakeDatabaseDataSourceSettings) GetTrimLevelOk() (*int, bool)`

GetTrimLevelOk returns a tuple with the TrimLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrimLevel

`func (o *DataLakeDatabaseDataSourceSettings) SetTrimLevel(v int)`

SetTrimLevel sets TrimLevel field to given value.

### HasTrimLevel

`func (o *DataLakeDatabaseDataSourceSettings) HasTrimLevel() bool`

HasTrimLevel returns a boolean if a field has been set.

### SetTrimLevelNil

`func (o *DataLakeDatabaseDataSourceSettings) SetTrimLevelNil()`

SetTrimLevelNil sets TrimLevel to an explicit JSON null when marshaled, overriding any value previously set with SetTrimLevel. Calling SetTrimLevel again clears the null override.

### GetUrls

`func (o *DataLakeDatabaseDataSourceSettings) GetUrls() []string`

GetUrls returns the Urls field if non-nil, zero value otherwise.

### GetUrlsOk

`func (o *DataLakeDatabaseDataSourceSettings) GetUrlsOk() (*[]string, bool)`

GetUrlsOk returns a tuple with the Urls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrls

`func (o *DataLakeDatabaseDataSourceSettings) SetUrls(v []string)`

SetUrls sets Urls field to given value.

### HasUrls

`func (o *DataLakeDatabaseDataSourceSettings) HasUrls() bool`

HasUrls returns a boolean if a field has been set.

### SetUrlsNil

`func (o *DataLakeDatabaseDataSourceSettings) SetUrlsNil()`

SetUrlsNil sets Urls to an explicit JSON null when marshaled, overriding any value previously set with SetUrls. Calling SetUrls again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


