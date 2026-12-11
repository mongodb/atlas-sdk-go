// Code based on the AtlasAPI V2 OpenAPI file

package admin

// ObjectStoragePrivateEndpointResponse struct for ObjectStoragePrivateEndpointResponse
type ObjectStoragePrivateEndpointResponse struct {
	// Human-readable label that identifies the cloud provider. Possible values are `AWS`.
	CloudProvider *string `json:"cloudProvider,omitempty"`
	// Error message for failures associated with the Object Storage private endpoint.
	// Read only field.
	ErrorMessage *string `json:"errorMessage,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the Private Endpoint Service.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// Connection name of the Private Endpoint.
	// Read only field.
	PrivateEndpointConnectionName *string `json:"privateEndpointConnectionName,omitempty"`
	// Cloud provider region in which the Object Storage bucket is located. For cross-region endpoints, this differs from `vpcRegionName`, which is the region in which the VPC interface endpoint is deployed. Possible values are `US_GOV_WEST_1`, `US_GOV_EAST_1`, `US_EAST_1`, `US_EAST_2`, `US_WEST_1`, `US_WEST_2`, `CA_CENTRAL_1`, `EU_NORTH_1`, `EU_WEST_1`, `EU_WEST_2`, `EU_WEST_3`, `EU_CENTRAL_1`, `AP_EAST_1`, `AP_NORTHEAST_1`, `AP_NORTHEAST_2`, `AP_NORTHEAST_3`, `AP_SOUTHEAST_1`, `AP_SOUTHEAST_2`, `AP_SOUTHEAST_3`, `AP_SOUTH_1`, `SA_EAST_1`, `CN_NORTH_1`, `CN_NORTHWEST_1`, `ME_SOUTH_1`, `AF_SOUTH_1`, `EU_SOUTH_1`, and `GLOBAL`.
	RegionName *string `json:"regionName,omitempty"`
	// State of the Object Storage private endpoint. Possible values are `INITIATING`, `PENDING_ACCEPTANCE`, `ACTIVE`, `FAILED`, `PENDING_RECREATION`, and `DELETING`.
	// Read only field.
	Status *string `json:"status,omitempty"`
	// Cloud provider region in which the VPC interface endpoint is deployed. Echoes `regionName` for same-region endpoints. Possible values are `US_GOV_WEST_1`, `US_GOV_EAST_1`, `US_EAST_1`, `US_EAST_2`, `US_WEST_1`, `US_WEST_2`, `CA_CENTRAL_1`, `EU_NORTH_1`, `EU_WEST_1`, `EU_WEST_2`, `EU_WEST_3`, `EU_CENTRAL_1`, `AP_EAST_1`, `AP_NORTHEAST_1`, `AP_NORTHEAST_2`, `AP_NORTHEAST_3`, `AP_SOUTHEAST_1`, `AP_SOUTHEAST_2`, `AP_SOUTHEAST_3`, `AP_SOUTH_1`, `SA_EAST_1`, `CN_NORTH_1`, `CN_NORTHWEST_1`, `ME_SOUTH_1`, `AF_SOUTH_1`, `EU_SOUTH_1`, and `GLOBAL`.
	VpcRegionName *string `json:"vpcRegionName,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o ObjectStoragePrivateEndpointResponse) MarshalJSON() ([]byte, error) {
	type noMethod ObjectStoragePrivateEndpointResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewObjectStoragePrivateEndpointResponse instantiates a new ObjectStoragePrivateEndpointResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewObjectStoragePrivateEndpointResponse() *ObjectStoragePrivateEndpointResponse {
	this := ObjectStoragePrivateEndpointResponse{}
	return &this
}

// NewObjectStoragePrivateEndpointResponseWithDefaults instantiates a new ObjectStoragePrivateEndpointResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewObjectStoragePrivateEndpointResponseWithDefaults() *ObjectStoragePrivateEndpointResponse {
	this := ObjectStoragePrivateEndpointResponse{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetCloudProvider() string {
	if o == nil || IsNil(o.CloudProvider) {
		var ret string
		return ret
	}
	return *o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetCloudProviderOk() (*string, bool) {
	if o == nil || IsNil(o.CloudProvider) {
		return nil, false
	}

	return o.CloudProvider, true
}

// HasCloudProvider returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasCloudProvider() bool {
	if o != nil && !IsNil(o.CloudProvider) {
		return true
	}

	return false
}

// SetCloudProvider gets a reference to the given string and assigns it to the CloudProvider field.
func (o *ObjectStoragePrivateEndpointResponse) SetCloudProvider(v string) {
	o.CloudProvider = &v
	o.NullFields = removeNullField(o.NullFields, "CloudProvider")
}

// SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetCloudProviderNil() {
	o.CloudProvider = nil
	o.NullFields = addNullField(o.NullFields, "CloudProvider")
}

// GetErrorMessage returns the ErrorMessage field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetErrorMessage() string {
	if o == nil || IsNil(o.ErrorMessage) {
		var ret string
		return ret
	}
	return *o.ErrorMessage
}

// GetErrorMessageOk returns a tuple with the ErrorMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetErrorMessageOk() (*string, bool) {
	if o == nil || IsNil(o.ErrorMessage) {
		return nil, false
	}

	return o.ErrorMessage, true
}

// HasErrorMessage returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasErrorMessage() bool {
	if o != nil && !IsNil(o.ErrorMessage) {
		return true
	}

	return false
}

// SetErrorMessage gets a reference to the given string and assigns it to the ErrorMessage field.
func (o *ObjectStoragePrivateEndpointResponse) SetErrorMessage(v string) {
	o.ErrorMessage = &v
	o.NullFields = removeNullField(o.NullFields, "ErrorMessage")
}

// SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetErrorMessageNil() {
	o.ErrorMessage = nil
	o.NullFields = addNullField(o.NullFields, "ErrorMessage")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *ObjectStoragePrivateEndpointResponse) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetPrivateEndpointConnectionName returns the PrivateEndpointConnectionName field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetPrivateEndpointConnectionName() string {
	if o == nil || IsNil(o.PrivateEndpointConnectionName) {
		var ret string
		return ret
	}
	return *o.PrivateEndpointConnectionName
}

// GetPrivateEndpointConnectionNameOk returns a tuple with the PrivateEndpointConnectionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetPrivateEndpointConnectionNameOk() (*string, bool) {
	if o == nil || IsNil(o.PrivateEndpointConnectionName) {
		return nil, false
	}

	return o.PrivateEndpointConnectionName, true
}

// HasPrivateEndpointConnectionName returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasPrivateEndpointConnectionName() bool {
	if o != nil && !IsNil(o.PrivateEndpointConnectionName) {
		return true
	}

	return false
}

// SetPrivateEndpointConnectionName gets a reference to the given string and assigns it to the PrivateEndpointConnectionName field.
func (o *ObjectStoragePrivateEndpointResponse) SetPrivateEndpointConnectionName(v string) {
	o.PrivateEndpointConnectionName = &v
	o.NullFields = removeNullField(o.NullFields, "PrivateEndpointConnectionName")
}

// SetPrivateEndpointConnectionNameNil sets PrivateEndpointConnectionName to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetPrivateEndpointConnectionNameNil() {
	o.PrivateEndpointConnectionName = nil
	o.NullFields = addNullField(o.NullFields, "PrivateEndpointConnectionName")
}

// GetRegionName returns the RegionName field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetRegionName() string {
	if o == nil || IsNil(o.RegionName) {
		var ret string
		return ret
	}
	return *o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetRegionNameOk() (*string, bool) {
	if o == nil || IsNil(o.RegionName) {
		return nil, false
	}

	return o.RegionName, true
}

// HasRegionName returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasRegionName() bool {
	if o != nil && !IsNil(o.RegionName) {
		return true
	}

	return false
}

// SetRegionName gets a reference to the given string and assigns it to the RegionName field.
func (o *ObjectStoragePrivateEndpointResponse) SetRegionName(v string) {
	o.RegionName = &v
	o.NullFields = removeNullField(o.NullFields, "RegionName")
}

// SetRegionNameNil sets RegionName to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetRegionNameNil() {
	o.RegionName = nil
	o.NullFields = addNullField(o.NullFields, "RegionName")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *ObjectStoragePrivateEndpointResponse) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}

// GetVpcRegionName returns the VpcRegionName field value if set, zero value otherwise
func (o *ObjectStoragePrivateEndpointResponse) GetVpcRegionName() string {
	if o == nil || IsNil(o.VpcRegionName) {
		var ret string
		return ret
	}
	return *o.VpcRegionName
}

// GetVpcRegionNameOk returns a tuple with the VpcRegionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ObjectStoragePrivateEndpointResponse) GetVpcRegionNameOk() (*string, bool) {
	if o == nil || IsNil(o.VpcRegionName) {
		return nil, false
	}

	return o.VpcRegionName, true
}

// HasVpcRegionName returns a boolean if a field has been set.
func (o *ObjectStoragePrivateEndpointResponse) HasVpcRegionName() bool {
	if o != nil && !IsNil(o.VpcRegionName) {
		return true
	}

	return false
}

// SetVpcRegionName gets a reference to the given string and assigns it to the VpcRegionName field.
func (o *ObjectStoragePrivateEndpointResponse) SetVpcRegionName(v string) {
	o.VpcRegionName = &v
	o.NullFields = removeNullField(o.NullFields, "VpcRegionName")
}

// SetVpcRegionNameNil sets VpcRegionName to an explicit JSON null when marshaled.
func (o *ObjectStoragePrivateEndpointResponse) SetVpcRegionNameNil() {
	o.VpcRegionName = nil
	o.NullFields = addNullField(o.NullFields, "VpcRegionName")
}
