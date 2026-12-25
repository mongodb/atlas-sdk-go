// Code based on the AtlasAPI V2 OpenAPI file

package admin

// PaginatedApiAtlasFreeClusterBackupRestoreJob20261209 struct for PaginatedApiAtlasFreeClusterBackupRestoreJob20261209
type PaginatedApiAtlasFreeClusterBackupRestoreJob20261209 struct {
	// List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships.
	// Read only field.
	Links *[]Link `json:"links,omitempty"`
	// List of returned documents that MongoDB Cloud provides when completing this request.
	// Read only field.
	Results []FreeClusterBackupRestoreJob20261209Response `json:"results"`
	// Total number of documents available. When `includeCount` is set to `false`, MongoDB Cloud may omit this value or return it when the count is available without additional calculation. The total number is an estimate and may not be exact.
	// Read only field.
	TotalCount *int `json:"totalCount,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) MarshalJSON() ([]byte, error) {
	type noMethod PaginatedApiAtlasFreeClusterBackupRestoreJob20261209
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewPaginatedApiAtlasFreeClusterBackupRestoreJob20261209 instantiates a new PaginatedApiAtlasFreeClusterBackupRestoreJob20261209 object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewPaginatedApiAtlasFreeClusterBackupRestoreJob20261209(results []FreeClusterBackupRestoreJob20261209Response) *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209 {
	this := PaginatedApiAtlasFreeClusterBackupRestoreJob20261209{}
	this.Results = results
	return &this
}

// NewPaginatedApiAtlasFreeClusterBackupRestoreJob20261209WithDefaults instantiates a new PaginatedApiAtlasFreeClusterBackupRestoreJob20261209 object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewPaginatedApiAtlasFreeClusterBackupRestoreJob20261209WithDefaults() *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209 {
	this := PaginatedApiAtlasFreeClusterBackupRestoreJob20261209{}
	return &this
}

// GetLinks returns the Links field value if set, zero value otherwise
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) GetLinks() []Link {
	if o == nil || IsNil(o.Links) {
		var ret []Link
		return ret
	}
	return *o.Links
}

// GetLinksOk returns a tuple with the Links field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) GetLinksOk() (*[]Link, bool) {
	if o == nil || IsNil(o.Links) {
		return nil, false
	}

	return o.Links, true
}

// HasLinks returns a boolean if a field has been set.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) HasLinks() bool {
	if o != nil && !IsNil(o.Links) {
		return true
	}

	return false
}

// SetLinks gets a reference to the given []Link and assigns it to the Links field.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) SetLinks(v []Link) {
	o.Links = &v
	o.NullFields = removeNullField(o.NullFields, "Links")
}

// SetLinksNil sets Links to an explicit JSON null when marshaled.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) SetLinksNil() {
	o.Links = nil
	o.NullFields = addNullField(o.NullFields, "Links")
}

// GetResults returns the Results field value
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) GetResults() []FreeClusterBackupRestoreJob20261209Response {
	if o == nil {
		var ret []FreeClusterBackupRestoreJob20261209Response
		return ret
	}

	return o.Results
}

// GetResultsOk returns a tuple with the Results field value
// and a boolean to check if the value has been set.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) GetResultsOk() (*[]FreeClusterBackupRestoreJob20261209Response, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Results, true
}

// SetResults sets field value
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) SetResults(v []FreeClusterBackupRestoreJob20261209Response) {
	o.Results = v
}

// GetTotalCount returns the TotalCount field value if set, zero value otherwise
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) GetTotalCount() int {
	if o == nil || IsNil(o.TotalCount) {
		var ret int
		return ret
	}
	return *o.TotalCount
}

// GetTotalCountOk returns a tuple with the TotalCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) GetTotalCountOk() (*int, bool) {
	if o == nil || IsNil(o.TotalCount) {
		return nil, false
	}

	return o.TotalCount, true
}

// HasTotalCount returns a boolean if a field has been set.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) HasTotalCount() bool {
	if o != nil && !IsNil(o.TotalCount) {
		return true
	}

	return false
}

// SetTotalCount gets a reference to the given int and assigns it to the TotalCount field.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) SetTotalCount(v int) {
	o.TotalCount = &v
	o.NullFields = removeNullField(o.NullFields, "TotalCount")
}

// SetTotalCountNil sets TotalCount to an explicit JSON null when marshaled.
func (o *PaginatedApiAtlasFreeClusterBackupRestoreJob20261209) SetTotalCountNil() {
	o.TotalCount = nil
	o.NullFields = addNullField(o.NullFields, "TotalCount")
}
