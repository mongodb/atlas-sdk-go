// Code based on the AtlasAPI V2 OpenAPI file

package admin

// DataLakeStoreSettings Group of settings that define where the data is stored.
type DataLakeStoreSettings struct {
	// Human-readable label that identifies the data store. The **databases.[n].collections.[n].dataSources.[n].storeName** field references this values as part of the mapping configuration. To use MongoDB Cloud as a data store, the data lake requires a serverless instance or an `M10` or higher cluster.
	Name     *string `json:"name,omitempty"`
	Provider string  `json:"provider"`
	// Collection of AWS S3 [storage classes](https://aws.amazon.com/s3/storage-classes/). Atlas Data Lake includes the files in these storage classes in the query results. Possible values are `STANDARD`, `INTELLIGENT_TIERING`, and `STANDARD_IA`.
	AdditionalStorageClasses *[]string `json:"additionalStorageClasses,omitempty"`
	// Human-readable label that identifies the Google Cloud Storage bucket.
	Bucket *string `json:"bucket,omitempty"`
	// Delimiter.
	Delimiter *string `json:"delimiter,omitempty"`
	// Flag that indicates whether to use S3 tags on the files in the given path as additional partition attributes. If set to `true`, data lake adds the S3 tags as additional partition attributes and adds new top-level BSON elements associating each tag to each document.
	IncludeTags *bool `json:"includeTags,omitempty"`
	// Prefix.
	Prefix *string `json:"prefix,omitempty"`
	// Flag that indicates whether the bucket is public. If set to `true`, MongoDB Cloud doesn't use the configured GCP service account to access the bucket. If set to `false`, the configured GCP service acccount must include permissions to access the bucket.
	Public *bool `json:"public,omitempty"`
	// Google Cloud Platform Regions. Possible values are `US_GOV_WEST_1`, `US_GOV_EAST_1`, `US_EAST_1`, `US_EAST_2`, `US_WEST_1`, `US_WEST_2`, `CA_CENTRAL_1`, `EU_NORTH_1`, `EU_WEST_1`, `EU_WEST_2`, `EU_WEST_3`, `EU_CENTRAL_1`, `EU_CENTRAL_2`, `AP_EAST_1`, `AP_NORTHEAST_1`, `AP_NORTHEAST_2`, `AP_NORTHEAST_3`, `AP_SOUTHEAST_1`, `AP_SOUTHEAST_2`, `AP_SOUTHEAST_3`, `AP_SOUTHEAST_4`, `AP_SOUTH_1`, `AP_SOUTH_2`, `SA_EAST_1`, `CN_NORTH_1`, `CN_NORTHWEST_1`, `ME_SOUTH_1`, `ME_CENTRAL_1`, `AF_SOUTH_1`, `EU_SOUTH_1`, `EU_SOUTH_2`, `IL_CENTRAL_1`, `CA_WEST_1`, `GLOBAL`, `US_CENTRAL`, `US_EAST`, `US_NORTH_CENTRAL`, `US_WEST`, `US_SOUTH_CENTRAL`, `EUROPE_NORTH`, `EUROPE_WEST`, `US_WEST_CENTRAL`, `US_WEST_3`, `CANADA_EAST`, `CANADA_CENTRAL`, `BRAZIL_SOUTH`, `BRAZIL_SOUTHEAST`, `AUSTRALIA_CENTRAL`, `AUSTRALIA_CENTRAL_2`, `AUSTRALIA_EAST`, `AUSTRALIA_SOUTH_EAST`, `GERMANY_CENTRAL`, `GERMANY_NORTH_EAST`, `GERMANY_WEST_CENTRAL`, `GERMANY_NORTH`, `SWEDEN_CENTRAL`, `SWEDEN_SOUTH`, `SWITZERLAND_NORTH`, `SWITZERLAND_WEST`, `UK_SOUTH`, `UK_WEST`, `NORWAY_EAST`, `NORWAY_WEST`, `INDIA_CENTRAL`, `INDIA_SOUTH`, `INDIA_WEST`, `CHINA_EAST`, `CHINA_NORTH`, `ASIA_EAST`, `JAPAN_EAST`, `JAPAN_WEST`, `ASIA_SOUTH_EAST`, `KOREA_CENTRAL`, `KOREA_SOUTH`, `FRANCE_CENTRAL`, `FRANCE_SOUTH`, `SOUTH_AFRICA_NORTH`, `SOUTH_AFRICA_WEST`, `UAE_CENTRAL`, `UAE_NORTH`, `QATAR_CENTRAL`, `ASIA_EAST_2`, `ASIA_NORTHEAST_2`, `ASIA_NORTHEAST_3`, `ASIA_SOUTH_1`, `ASIA_SOUTH_2`, `ASIA_SOUTHEAST_2`, `AUSTRALIA_SOUTHEAST_1`, `AUSTRALIA_SOUTHEAST_2`, `CENTRAL_US`, `EASTERN_ASIA_PACIFIC`, `EASTERN_US`, `EUROPE_CENTRAL_2`, `EUROPE_NORTH_1`, `EUROPE_WEST_2`, `EUROPE_WEST_3`, `EUROPE_WEST_4`, `EUROPE_WEST_6`, `EUROPE_WEST_10`, `EUROPE_WEST_12`, `MIDDLE_EAST_CENTRAL_1`, `MIDDLE_EAST_CENTRAL_2`, `MIDDLE_EAST_WEST_1`, `NORTH_AMERICA_NORTHEAST_1`, `NORTH_AMERICA_NORTHEAST_2`, `NORTHEASTERN_ASIA_PACIFIC`, `SOUTH_AMERICA_EAST_1`, `SOUTH_AMERICA_WEST_1`, `SOUTHEASTERN_ASIA_PACIFIC`, `US_EAST_4`, `US_EAST_5`, `US_WEST_4`, `US_SOUTH_1`, `WESTERN_EUROPE`, and `WESTERN_US`.
	Region *string `json:"region,omitempty"`
	// Human-readable label of the MongoDB Cloud cluster on which the store is based.
	ClusterName *string `json:"clusterName,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the project.
	// Read only field.
	ProjectId      *string                           `json:"projectId,omitempty"`
	ReadConcern    *DataLakeAtlasStoreReadConcern    `json:"readConcern,omitempty"`
	ReadPreference *DataLakeAtlasStoreReadPreference `json:"readPreference,omitempty"`
	// Flag that validates the scheme in the specified URLs. If `true`, allows insecure `HTTP` scheme, doesn't verify the server's certificate chain and hostname, and accepts any certificate with any hostname presented by the server. If `false`, allows secure `HTTPS` scheme only.
	AllowInsecure *bool `json:"allowInsecure,omitempty"`
	// Default format that Data Lake assumes if it encounters a file without an extension while searching the `storeName`. If omitted, Data Lake attempts to detect the file type by processing a few bytes of the file. The specified format only applies to the URLs specified in the **databases.[n].collections.[n].dataSources** object.
	DefaultFormat *string `json:"defaultFormat,omitempty"`
	// Comma-separated list of publicly accessible HTTP URLs where data is stored. You can't specify URLs that require authentication.
	Urls *[]string `json:"urls,omitempty"`
	// Human-readable label that identifies the name of the container.
	ContainerName *string `json:"containerName,omitempty"`
	// Replacement Delimiter.
	ReplacementDelimiter *string `json:"replacementDelimiter,omitempty"`
	// Service URL.
	ServiceURL *string `json:"serviceURL,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o DataLakeStoreSettings) MarshalJSON() ([]byte, error) {
	type noMethod DataLakeStoreSettings
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewDataLakeStoreSettings instantiates a new DataLakeStoreSettings object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewDataLakeStoreSettings(provider string) *DataLakeStoreSettings {
	this := DataLakeStoreSettings{}
	this.Provider = provider
	var includeTags bool = false
	this.IncludeTags = &includeTags
	var public bool = false
	this.Public = &public
	var allowInsecure bool = false
	this.AllowInsecure = &allowInsecure
	return &this
}

// NewDataLakeStoreSettingsWithDefaults instantiates a new DataLakeStoreSettings object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewDataLakeStoreSettingsWithDefaults() *DataLakeStoreSettings {
	this := DataLakeStoreSettings{}
	var includeTags bool = false
	this.IncludeTags = &includeTags
	var public bool = false
	this.Public = &public
	var allowInsecure bool = false
	this.AllowInsecure = &allowInsecure
	return &this
}

// GetName returns the Name field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}

	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *DataLakeStoreSettings) SetName(v string) {
	o.Name = &v
	o.NullFields = removeNullField(o.NullFields, "Name")
}

// SetNameNil sets Name to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetNameNil() {
	o.Name = nil
	o.NullFields = addNullField(o.NullFields, "Name")
}

// GetProvider returns the Provider field value
func (o *DataLakeStoreSettings) GetProvider() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Provider
}

// GetProviderOk returns a tuple with the Provider field value
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Provider, true
}

// SetProvider sets field value
func (o *DataLakeStoreSettings) SetProvider(v string) {
	o.Provider = v
}

// GetAdditionalStorageClasses returns the AdditionalStorageClasses field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetAdditionalStorageClasses() []string {
	if o == nil || IsNil(o.AdditionalStorageClasses) {
		var ret []string
		return ret
	}
	return *o.AdditionalStorageClasses
}

// GetAdditionalStorageClassesOk returns a tuple with the AdditionalStorageClasses field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetAdditionalStorageClassesOk() (*[]string, bool) {
	if o == nil || IsNil(o.AdditionalStorageClasses) {
		return nil, false
	}

	return o.AdditionalStorageClasses, true
}

// HasAdditionalStorageClasses returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasAdditionalStorageClasses() bool {
	if o != nil && !IsNil(o.AdditionalStorageClasses) {
		return true
	}

	return false
}

// SetAdditionalStorageClasses gets a reference to the given []string and assigns it to the AdditionalStorageClasses field.
func (o *DataLakeStoreSettings) SetAdditionalStorageClasses(v []string) {
	o.AdditionalStorageClasses = &v
	o.NullFields = removeNullField(o.NullFields, "AdditionalStorageClasses")
}

// SetAdditionalStorageClassesNil sets AdditionalStorageClasses to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetAdditionalStorageClassesNil() {
	o.AdditionalStorageClasses = nil
	o.NullFields = addNullField(o.NullFields, "AdditionalStorageClasses")
}

// GetBucket returns the Bucket field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetBucket() string {
	if o == nil || IsNil(o.Bucket) {
		var ret string
		return ret
	}
	return *o.Bucket
}

// GetBucketOk returns a tuple with the Bucket field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetBucketOk() (*string, bool) {
	if o == nil || IsNil(o.Bucket) {
		return nil, false
	}

	return o.Bucket, true
}

// HasBucket returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasBucket() bool {
	if o != nil && !IsNil(o.Bucket) {
		return true
	}

	return false
}

// SetBucket gets a reference to the given string and assigns it to the Bucket field.
func (o *DataLakeStoreSettings) SetBucket(v string) {
	o.Bucket = &v
	o.NullFields = removeNullField(o.NullFields, "Bucket")
}

// SetBucketNil sets Bucket to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetBucketNil() {
	o.Bucket = nil
	o.NullFields = addNullField(o.NullFields, "Bucket")
}

// GetDelimiter returns the Delimiter field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetDelimiter() string {
	if o == nil || IsNil(o.Delimiter) {
		var ret string
		return ret
	}
	return *o.Delimiter
}

// GetDelimiterOk returns a tuple with the Delimiter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetDelimiterOk() (*string, bool) {
	if o == nil || IsNil(o.Delimiter) {
		return nil, false
	}

	return o.Delimiter, true
}

// HasDelimiter returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasDelimiter() bool {
	if o != nil && !IsNil(o.Delimiter) {
		return true
	}

	return false
}

// SetDelimiter gets a reference to the given string and assigns it to the Delimiter field.
func (o *DataLakeStoreSettings) SetDelimiter(v string) {
	o.Delimiter = &v
	o.NullFields = removeNullField(o.NullFields, "Delimiter")
}

// SetDelimiterNil sets Delimiter to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetDelimiterNil() {
	o.Delimiter = nil
	o.NullFields = addNullField(o.NullFields, "Delimiter")
}

// GetIncludeTags returns the IncludeTags field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetIncludeTags() bool {
	if o == nil || IsNil(o.IncludeTags) {
		var ret bool
		return ret
	}
	return *o.IncludeTags
}

// GetIncludeTagsOk returns a tuple with the IncludeTags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetIncludeTagsOk() (*bool, bool) {
	if o == nil || IsNil(o.IncludeTags) {
		return nil, false
	}

	return o.IncludeTags, true
}

// HasIncludeTags returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasIncludeTags() bool {
	if o != nil && !IsNil(o.IncludeTags) {
		return true
	}

	return false
}

// SetIncludeTags gets a reference to the given bool and assigns it to the IncludeTags field.
func (o *DataLakeStoreSettings) SetIncludeTags(v bool) {
	o.IncludeTags = &v
	o.NullFields = removeNullField(o.NullFields, "IncludeTags")
}

// SetIncludeTagsNil sets IncludeTags to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetIncludeTagsNil() {
	o.IncludeTags = nil
	o.NullFields = addNullField(o.NullFields, "IncludeTags")
}

// GetPrefix returns the Prefix field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetPrefix() string {
	if o == nil || IsNil(o.Prefix) {
		var ret string
		return ret
	}
	return *o.Prefix
}

// GetPrefixOk returns a tuple with the Prefix field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetPrefixOk() (*string, bool) {
	if o == nil || IsNil(o.Prefix) {
		return nil, false
	}

	return o.Prefix, true
}

// HasPrefix returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasPrefix() bool {
	if o != nil && !IsNil(o.Prefix) {
		return true
	}

	return false
}

// SetPrefix gets a reference to the given string and assigns it to the Prefix field.
func (o *DataLakeStoreSettings) SetPrefix(v string) {
	o.Prefix = &v
	o.NullFields = removeNullField(o.NullFields, "Prefix")
}

// SetPrefixNil sets Prefix to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetPrefixNil() {
	o.Prefix = nil
	o.NullFields = addNullField(o.NullFields, "Prefix")
}

// GetPublic returns the Public field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetPublic() bool {
	if o == nil || IsNil(o.Public) {
		var ret bool
		return ret
	}
	return *o.Public
}

// GetPublicOk returns a tuple with the Public field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetPublicOk() (*bool, bool) {
	if o == nil || IsNil(o.Public) {
		return nil, false
	}

	return o.Public, true
}

// HasPublic returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasPublic() bool {
	if o != nil && !IsNil(o.Public) {
		return true
	}

	return false
}

// SetPublic gets a reference to the given bool and assigns it to the Public field.
func (o *DataLakeStoreSettings) SetPublic(v bool) {
	o.Public = &v
	o.NullFields = removeNullField(o.NullFields, "Public")
}

// SetPublicNil sets Public to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetPublicNil() {
	o.Public = nil
	o.NullFields = addNullField(o.NullFields, "Public")
}

// GetRegion returns the Region field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetRegion() string {
	if o == nil || IsNil(o.Region) {
		var ret string
		return ret
	}
	return *o.Region
}

// GetRegionOk returns a tuple with the Region field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetRegionOk() (*string, bool) {
	if o == nil || IsNil(o.Region) {
		return nil, false
	}

	return o.Region, true
}

// HasRegion returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasRegion() bool {
	if o != nil && !IsNil(o.Region) {
		return true
	}

	return false
}

// SetRegion gets a reference to the given string and assigns it to the Region field.
func (o *DataLakeStoreSettings) SetRegion(v string) {
	o.Region = &v
	o.NullFields = removeNullField(o.NullFields, "Region")
}

// SetRegionNil sets Region to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetRegionNil() {
	o.Region = nil
	o.NullFields = addNullField(o.NullFields, "Region")
}

// GetClusterName returns the ClusterName field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetClusterName() string {
	if o == nil || IsNil(o.ClusterName) {
		var ret string
		return ret
	}
	return *o.ClusterName
}

// GetClusterNameOk returns a tuple with the ClusterName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetClusterNameOk() (*string, bool) {
	if o == nil || IsNil(o.ClusterName) {
		return nil, false
	}

	return o.ClusterName, true
}

// HasClusterName returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasClusterName() bool {
	if o != nil && !IsNil(o.ClusterName) {
		return true
	}

	return false
}

// SetClusterName gets a reference to the given string and assigns it to the ClusterName field.
func (o *DataLakeStoreSettings) SetClusterName(v string) {
	o.ClusterName = &v
	o.NullFields = removeNullField(o.NullFields, "ClusterName")
}

// SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetClusterNameNil() {
	o.ClusterName = nil
	o.NullFields = addNullField(o.NullFields, "ClusterName")
}

// GetProjectId returns the ProjectId field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetProjectId() string {
	if o == nil || IsNil(o.ProjectId) {
		var ret string
		return ret
	}
	return *o.ProjectId
}

// GetProjectIdOk returns a tuple with the ProjectId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetProjectIdOk() (*string, bool) {
	if o == nil || IsNil(o.ProjectId) {
		return nil, false
	}

	return o.ProjectId, true
}

// HasProjectId returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasProjectId() bool {
	if o != nil && !IsNil(o.ProjectId) {
		return true
	}

	return false
}

// SetProjectId gets a reference to the given string and assigns it to the ProjectId field.
func (o *DataLakeStoreSettings) SetProjectId(v string) {
	o.ProjectId = &v
	o.NullFields = removeNullField(o.NullFields, "ProjectId")
}

// SetProjectIdNil sets ProjectId to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetProjectIdNil() {
	o.ProjectId = nil
	o.NullFields = addNullField(o.NullFields, "ProjectId")
}

// GetReadConcern returns the ReadConcern field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetReadConcern() DataLakeAtlasStoreReadConcern {
	if o == nil || IsNil(o.ReadConcern) {
		var ret DataLakeAtlasStoreReadConcern
		return ret
	}
	return *o.ReadConcern
}

// GetReadConcernOk returns a tuple with the ReadConcern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetReadConcernOk() (*DataLakeAtlasStoreReadConcern, bool) {
	if o == nil || IsNil(o.ReadConcern) {
		return nil, false
	}

	return o.ReadConcern, true
}

// HasReadConcern returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasReadConcern() bool {
	if o != nil && !IsNil(o.ReadConcern) {
		return true
	}

	return false
}

// SetReadConcern gets a reference to the given DataLakeAtlasStoreReadConcern and assigns it to the ReadConcern field.
func (o *DataLakeStoreSettings) SetReadConcern(v DataLakeAtlasStoreReadConcern) {
	o.ReadConcern = &v
	o.NullFields = removeNullField(o.NullFields, "ReadConcern")
}

// SetReadConcernNil sets ReadConcern to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetReadConcernNil() {
	o.ReadConcern = nil
	o.NullFields = addNullField(o.NullFields, "ReadConcern")
}

// GetReadPreference returns the ReadPreference field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetReadPreference() DataLakeAtlasStoreReadPreference {
	if o == nil || IsNil(o.ReadPreference) {
		var ret DataLakeAtlasStoreReadPreference
		return ret
	}
	return *o.ReadPreference
}

// GetReadPreferenceOk returns a tuple with the ReadPreference field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetReadPreferenceOk() (*DataLakeAtlasStoreReadPreference, bool) {
	if o == nil || IsNil(o.ReadPreference) {
		return nil, false
	}

	return o.ReadPreference, true
}

// HasReadPreference returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasReadPreference() bool {
	if o != nil && !IsNil(o.ReadPreference) {
		return true
	}

	return false
}

// SetReadPreference gets a reference to the given DataLakeAtlasStoreReadPreference and assigns it to the ReadPreference field.
func (o *DataLakeStoreSettings) SetReadPreference(v DataLakeAtlasStoreReadPreference) {
	o.ReadPreference = &v
	o.NullFields = removeNullField(o.NullFields, "ReadPreference")
}

// SetReadPreferenceNil sets ReadPreference to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetReadPreferenceNil() {
	o.ReadPreference = nil
	o.NullFields = addNullField(o.NullFields, "ReadPreference")
}

// GetAllowInsecure returns the AllowInsecure field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetAllowInsecure() bool {
	if o == nil || IsNil(o.AllowInsecure) {
		var ret bool
		return ret
	}
	return *o.AllowInsecure
}

// GetAllowInsecureOk returns a tuple with the AllowInsecure field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetAllowInsecureOk() (*bool, bool) {
	if o == nil || IsNil(o.AllowInsecure) {
		return nil, false
	}

	return o.AllowInsecure, true
}

// HasAllowInsecure returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasAllowInsecure() bool {
	if o != nil && !IsNil(o.AllowInsecure) {
		return true
	}

	return false
}

// SetAllowInsecure gets a reference to the given bool and assigns it to the AllowInsecure field.
func (o *DataLakeStoreSettings) SetAllowInsecure(v bool) {
	o.AllowInsecure = &v
	o.NullFields = removeNullField(o.NullFields, "AllowInsecure")
}

// SetAllowInsecureNil sets AllowInsecure to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetAllowInsecureNil() {
	o.AllowInsecure = nil
	o.NullFields = addNullField(o.NullFields, "AllowInsecure")
}

// GetDefaultFormat returns the DefaultFormat field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetDefaultFormat() string {
	if o == nil || IsNil(o.DefaultFormat) {
		var ret string
		return ret
	}
	return *o.DefaultFormat
}

// GetDefaultFormatOk returns a tuple with the DefaultFormat field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetDefaultFormatOk() (*string, bool) {
	if o == nil || IsNil(o.DefaultFormat) {
		return nil, false
	}

	return o.DefaultFormat, true
}

// HasDefaultFormat returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasDefaultFormat() bool {
	if o != nil && !IsNil(o.DefaultFormat) {
		return true
	}

	return false
}

// SetDefaultFormat gets a reference to the given string and assigns it to the DefaultFormat field.
func (o *DataLakeStoreSettings) SetDefaultFormat(v string) {
	o.DefaultFormat = &v
	o.NullFields = removeNullField(o.NullFields, "DefaultFormat")
}

// SetDefaultFormatNil sets DefaultFormat to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetDefaultFormatNil() {
	o.DefaultFormat = nil
	o.NullFields = addNullField(o.NullFields, "DefaultFormat")
}

// GetUrls returns the Urls field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetUrls() []string {
	if o == nil || IsNil(o.Urls) {
		var ret []string
		return ret
	}
	return *o.Urls
}

// GetUrlsOk returns a tuple with the Urls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetUrlsOk() (*[]string, bool) {
	if o == nil || IsNil(o.Urls) {
		return nil, false
	}

	return o.Urls, true
}

// HasUrls returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasUrls() bool {
	if o != nil && !IsNil(o.Urls) {
		return true
	}

	return false
}

// SetUrls gets a reference to the given []string and assigns it to the Urls field.
func (o *DataLakeStoreSettings) SetUrls(v []string) {
	o.Urls = &v
	o.NullFields = removeNullField(o.NullFields, "Urls")
}

// SetUrlsNil sets Urls to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetUrlsNil() {
	o.Urls = nil
	o.NullFields = addNullField(o.NullFields, "Urls")
}

// GetContainerName returns the ContainerName field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetContainerName() string {
	if o == nil || IsNil(o.ContainerName) {
		var ret string
		return ret
	}
	return *o.ContainerName
}

// GetContainerNameOk returns a tuple with the ContainerName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetContainerNameOk() (*string, bool) {
	if o == nil || IsNil(o.ContainerName) {
		return nil, false
	}

	return o.ContainerName, true
}

// HasContainerName returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasContainerName() bool {
	if o != nil && !IsNil(o.ContainerName) {
		return true
	}

	return false
}

// SetContainerName gets a reference to the given string and assigns it to the ContainerName field.
func (o *DataLakeStoreSettings) SetContainerName(v string) {
	o.ContainerName = &v
	o.NullFields = removeNullField(o.NullFields, "ContainerName")
}

// SetContainerNameNil sets ContainerName to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetContainerNameNil() {
	o.ContainerName = nil
	o.NullFields = addNullField(o.NullFields, "ContainerName")
}

// GetReplacementDelimiter returns the ReplacementDelimiter field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetReplacementDelimiter() string {
	if o == nil || IsNil(o.ReplacementDelimiter) {
		var ret string
		return ret
	}
	return *o.ReplacementDelimiter
}

// GetReplacementDelimiterOk returns a tuple with the ReplacementDelimiter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetReplacementDelimiterOk() (*string, bool) {
	if o == nil || IsNil(o.ReplacementDelimiter) {
		return nil, false
	}

	return o.ReplacementDelimiter, true
}

// HasReplacementDelimiter returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasReplacementDelimiter() bool {
	if o != nil && !IsNil(o.ReplacementDelimiter) {
		return true
	}

	return false
}

// SetReplacementDelimiter gets a reference to the given string and assigns it to the ReplacementDelimiter field.
func (o *DataLakeStoreSettings) SetReplacementDelimiter(v string) {
	o.ReplacementDelimiter = &v
	o.NullFields = removeNullField(o.NullFields, "ReplacementDelimiter")
}

// SetReplacementDelimiterNil sets ReplacementDelimiter to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetReplacementDelimiterNil() {
	o.ReplacementDelimiter = nil
	o.NullFields = addNullField(o.NullFields, "ReplacementDelimiter")
}

// GetServiceURL returns the ServiceURL field value if set, zero value otherwise
func (o *DataLakeStoreSettings) GetServiceURL() string {
	if o == nil || IsNil(o.ServiceURL) {
		var ret string
		return ret
	}
	return *o.ServiceURL
}

// GetServiceURLOk returns a tuple with the ServiceURL field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataLakeStoreSettings) GetServiceURLOk() (*string, bool) {
	if o == nil || IsNil(o.ServiceURL) {
		return nil, false
	}

	return o.ServiceURL, true
}

// HasServiceURL returns a boolean if a field has been set.
func (o *DataLakeStoreSettings) HasServiceURL() bool {
	if o != nil && !IsNil(o.ServiceURL) {
		return true
	}

	return false
}

// SetServiceURL gets a reference to the given string and assigns it to the ServiceURL field.
func (o *DataLakeStoreSettings) SetServiceURL(v string) {
	o.ServiceURL = &v
	o.NullFields = removeNullField(o.NullFields, "ServiceURL")
}

// SetServiceURLNil sets ServiceURL to an explicit JSON null when marshaled.
func (o *DataLakeStoreSettings) SetServiceURLNil() {
	o.ServiceURL = nil
	o.NullFields = addNullField(o.NullFields, "ServiceURL")
}
