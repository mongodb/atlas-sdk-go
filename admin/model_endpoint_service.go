// Code based on the AtlasAPI V2 OpenAPI file

package admin

// EndpointService struct for EndpointService
type EndpointService struct {
	// Cloud service provider that serves the requested endpoint service. Possible values are `AWS`, `AZURE`, and `GCP`.
	// Read only field.
	CloudProvider string `json:"cloudProvider"`
	// Error message returned when requesting private connection resource. The resource returns `null` if the request succeeded.
	// Read only field.
	ErrorMessage *string `json:"errorMessage,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the Private Endpoint Service.
	// Read only field.
	Id *string `json:"id,omitempty"`
	// Cloud provider region that manages this Private Endpoint Service.
	// Read only field.
	RegionName *string `json:"regionName,omitempty"`
	// State of the Private Endpoint Service connection when MongoDB Cloud received this request. Possible values are `INITIATING`, `AVAILABLE`, `WAITING_FOR_USER`, `FAILED`, and `DELETING`.
	// Read only field.
	Status *string `json:"status,omitempty"`
	// Unique string that identifies the Amazon Web Services (AWS) PrivateLink endpoint service. MongoDB Cloud returns null while it creates the endpoint service.
	// Read only field.
	EndpointServiceName *string `json:"endpointServiceName,omitempty"`
	// List of strings that identify private endpoint interfaces applied to the specified project.
	// Read only field.
	InterfaceEndpoints *[]string `json:"interfaceEndpoints,omitempty"`
	// List of regions that the endpoint service supports. Native cross region support is implemented for AWS only.
	SupportedRemoteRegions *[]string `json:"supportedRemoteRegions,omitempty"`
	// List of private endpoints assigned to this Azure Private Link Service.
	// Read only field.
	PrivateEndpoints *[]string `json:"privateEndpoints,omitempty"`
	// Unique string that identifies the Azure Private Link Service that MongoDB Cloud manages.
	// Read only field.
	PrivateLinkServiceName *string `json:"privateLinkServiceName,omitempty"`
	// Root-relative path that identifies of the Azure Private Link Service that MongoDB Cloud manages. Use this value to create a private endpoint connection to an Azure VNet.
	// Read only field.
	PrivateLinkServiceResourceId *string `json:"privateLinkServiceResourceId,omitempty"`
	// List of Google Cloud network endpoint groups that corresponds to the Private Service Connect endpoint service. If this endpoint service uses PSC port-mapping, this field will only contain a list of one endpoint.
	EndpointGroupNames *[]string `json:"endpointGroupNames,omitempty"`
	// Flag that indicates whether this endpoint service uses PSC port-mapping.
	PortMappingEnabled *bool `json:"portMappingEnabled,omitempty"`
	// List of Uniform Resource Locators (URLs) that identifies endpoints that MongoDB Cloud can use to access one Google Cloud Service across a Google Cloud Virtual Private Connection (VPC) network. If this endpoint service uses PSC port-mapping, this field will only contain a list of one service attachment.
	ServiceAttachmentNames *[]string `json:"serviceAttachmentNames,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o EndpointService) MarshalJSON() ([]byte, error) {
	type noMethod EndpointService
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewEndpointService instantiates a new EndpointService object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewEndpointService(cloudProvider string) *EndpointService {
	this := EndpointService{}
	this.CloudProvider = cloudProvider
	return &this
}

// NewEndpointServiceWithDefaults instantiates a new EndpointService object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewEndpointServiceWithDefaults() *EndpointService {
	this := EndpointService{}
	return &this
}

// GetCloudProvider returns the CloudProvider field value
func (o *EndpointService) GetCloudProvider() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CloudProvider
}

// GetCloudProviderOk returns a tuple with the CloudProvider field value
// and a boolean to check if the value has been set.
func (o *EndpointService) GetCloudProviderOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CloudProvider, true
}

// SetCloudProvider sets field value
func (o *EndpointService) SetCloudProvider(v string) {
	o.CloudProvider = v
}

// GetErrorMessage returns the ErrorMessage field value if set, zero value otherwise
func (o *EndpointService) GetErrorMessage() string {
	if o == nil || IsNil(o.ErrorMessage) {
		var ret string
		return ret
	}
	return *o.ErrorMessage
}

// GetErrorMessageOk returns a tuple with the ErrorMessage field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetErrorMessageOk() (*string, bool) {
	if o == nil || IsNil(o.ErrorMessage) {
		return nil, false
	}

	return o.ErrorMessage, true
}

// HasErrorMessage returns a boolean if a field has been set.
func (o *EndpointService) HasErrorMessage() bool {
	if o != nil && !IsNil(o.ErrorMessage) {
		return true
	}

	return false
}

// SetErrorMessage gets a reference to the given string and assigns it to the ErrorMessage field.
func (o *EndpointService) SetErrorMessage(v string) {
	o.ErrorMessage = &v
	o.NullFields = removeNullField(o.NullFields, "ErrorMessage")
}

// SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled.
func (o *EndpointService) SetErrorMessageNil() {
	o.ErrorMessage = nil
	o.NullFields = addNullField(o.NullFields, "ErrorMessage")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *EndpointService) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *EndpointService) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *EndpointService) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *EndpointService) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetRegionName returns the RegionName field value if set, zero value otherwise
func (o *EndpointService) GetRegionName() string {
	if o == nil || IsNil(o.RegionName) {
		var ret string
		return ret
	}
	return *o.RegionName
}

// GetRegionNameOk returns a tuple with the RegionName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetRegionNameOk() (*string, bool) {
	if o == nil || IsNil(o.RegionName) {
		return nil, false
	}

	return o.RegionName, true
}

// HasRegionName returns a boolean if a field has been set.
func (o *EndpointService) HasRegionName() bool {
	if o != nil && !IsNil(o.RegionName) {
		return true
	}

	return false
}

// SetRegionName gets a reference to the given string and assigns it to the RegionName field.
func (o *EndpointService) SetRegionName(v string) {
	o.RegionName = &v
	o.NullFields = removeNullField(o.NullFields, "RegionName")
}

// SetRegionNameNil sets RegionName to an explicit JSON null when marshaled.
func (o *EndpointService) SetRegionNameNil() {
	o.RegionName = nil
	o.NullFields = addNullField(o.NullFields, "RegionName")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *EndpointService) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *EndpointService) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *EndpointService) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *EndpointService) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}

// GetEndpointServiceName returns the EndpointServiceName field value if set, zero value otherwise
func (o *EndpointService) GetEndpointServiceName() string {
	if o == nil || IsNil(o.EndpointServiceName) {
		var ret string
		return ret
	}
	return *o.EndpointServiceName
}

// GetEndpointServiceNameOk returns a tuple with the EndpointServiceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetEndpointServiceNameOk() (*string, bool) {
	if o == nil || IsNil(o.EndpointServiceName) {
		return nil, false
	}

	return o.EndpointServiceName, true
}

// HasEndpointServiceName returns a boolean if a field has been set.
func (o *EndpointService) HasEndpointServiceName() bool {
	if o != nil && !IsNil(o.EndpointServiceName) {
		return true
	}

	return false
}

// SetEndpointServiceName gets a reference to the given string and assigns it to the EndpointServiceName field.
func (o *EndpointService) SetEndpointServiceName(v string) {
	o.EndpointServiceName = &v
	o.NullFields = removeNullField(o.NullFields, "EndpointServiceName")
}

// SetEndpointServiceNameNil sets EndpointServiceName to an explicit JSON null when marshaled.
func (o *EndpointService) SetEndpointServiceNameNil() {
	o.EndpointServiceName = nil
	o.NullFields = addNullField(o.NullFields, "EndpointServiceName")
}

// GetInterfaceEndpoints returns the InterfaceEndpoints field value if set, zero value otherwise
func (o *EndpointService) GetInterfaceEndpoints() []string {
	if o == nil || IsNil(o.InterfaceEndpoints) {
		var ret []string
		return ret
	}
	return *o.InterfaceEndpoints
}

// GetInterfaceEndpointsOk returns a tuple with the InterfaceEndpoints field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetInterfaceEndpointsOk() (*[]string, bool) {
	if o == nil || IsNil(o.InterfaceEndpoints) {
		return nil, false
	}

	return o.InterfaceEndpoints, true
}

// HasInterfaceEndpoints returns a boolean if a field has been set.
func (o *EndpointService) HasInterfaceEndpoints() bool {
	if o != nil && !IsNil(o.InterfaceEndpoints) {
		return true
	}

	return false
}

// SetInterfaceEndpoints gets a reference to the given []string and assigns it to the InterfaceEndpoints field.
func (o *EndpointService) SetInterfaceEndpoints(v []string) {
	o.InterfaceEndpoints = &v
	o.NullFields = removeNullField(o.NullFields, "InterfaceEndpoints")
}

// SetInterfaceEndpointsNil sets InterfaceEndpoints to an explicit JSON null when marshaled.
func (o *EndpointService) SetInterfaceEndpointsNil() {
	o.InterfaceEndpoints = nil
	o.NullFields = addNullField(o.NullFields, "InterfaceEndpoints")
}

// GetSupportedRemoteRegions returns the SupportedRemoteRegions field value if set, zero value otherwise
func (o *EndpointService) GetSupportedRemoteRegions() []string {
	if o == nil || IsNil(o.SupportedRemoteRegions) {
		var ret []string
		return ret
	}
	return *o.SupportedRemoteRegions
}

// GetSupportedRemoteRegionsOk returns a tuple with the SupportedRemoteRegions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetSupportedRemoteRegionsOk() (*[]string, bool) {
	if o == nil || IsNil(o.SupportedRemoteRegions) {
		return nil, false
	}

	return o.SupportedRemoteRegions, true
}

// HasSupportedRemoteRegions returns a boolean if a field has been set.
func (o *EndpointService) HasSupportedRemoteRegions() bool {
	if o != nil && !IsNil(o.SupportedRemoteRegions) {
		return true
	}

	return false
}

// SetSupportedRemoteRegions gets a reference to the given []string and assigns it to the SupportedRemoteRegions field.
func (o *EndpointService) SetSupportedRemoteRegions(v []string) {
	o.SupportedRemoteRegions = &v
	o.NullFields = removeNullField(o.NullFields, "SupportedRemoteRegions")
}

// SetSupportedRemoteRegionsNil sets SupportedRemoteRegions to an explicit JSON null when marshaled.
func (o *EndpointService) SetSupportedRemoteRegionsNil() {
	o.SupportedRemoteRegions = nil
	o.NullFields = addNullField(o.NullFields, "SupportedRemoteRegions")
}

// GetPrivateEndpoints returns the PrivateEndpoints field value if set, zero value otherwise
func (o *EndpointService) GetPrivateEndpoints() []string {
	if o == nil || IsNil(o.PrivateEndpoints) {
		var ret []string
		return ret
	}
	return *o.PrivateEndpoints
}

// GetPrivateEndpointsOk returns a tuple with the PrivateEndpoints field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetPrivateEndpointsOk() (*[]string, bool) {
	if o == nil || IsNil(o.PrivateEndpoints) {
		return nil, false
	}

	return o.PrivateEndpoints, true
}

// HasPrivateEndpoints returns a boolean if a field has been set.
func (o *EndpointService) HasPrivateEndpoints() bool {
	if o != nil && !IsNil(o.PrivateEndpoints) {
		return true
	}

	return false
}

// SetPrivateEndpoints gets a reference to the given []string and assigns it to the PrivateEndpoints field.
func (o *EndpointService) SetPrivateEndpoints(v []string) {
	o.PrivateEndpoints = &v
	o.NullFields = removeNullField(o.NullFields, "PrivateEndpoints")
}

// SetPrivateEndpointsNil sets PrivateEndpoints to an explicit JSON null when marshaled.
func (o *EndpointService) SetPrivateEndpointsNil() {
	o.PrivateEndpoints = nil
	o.NullFields = addNullField(o.NullFields, "PrivateEndpoints")
}

// GetPrivateLinkServiceName returns the PrivateLinkServiceName field value if set, zero value otherwise
func (o *EndpointService) GetPrivateLinkServiceName() string {
	if o == nil || IsNil(o.PrivateLinkServiceName) {
		var ret string
		return ret
	}
	return *o.PrivateLinkServiceName
}

// GetPrivateLinkServiceNameOk returns a tuple with the PrivateLinkServiceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetPrivateLinkServiceNameOk() (*string, bool) {
	if o == nil || IsNil(o.PrivateLinkServiceName) {
		return nil, false
	}

	return o.PrivateLinkServiceName, true
}

// HasPrivateLinkServiceName returns a boolean if a field has been set.
func (o *EndpointService) HasPrivateLinkServiceName() bool {
	if o != nil && !IsNil(o.PrivateLinkServiceName) {
		return true
	}

	return false
}

// SetPrivateLinkServiceName gets a reference to the given string and assigns it to the PrivateLinkServiceName field.
func (o *EndpointService) SetPrivateLinkServiceName(v string) {
	o.PrivateLinkServiceName = &v
	o.NullFields = removeNullField(o.NullFields, "PrivateLinkServiceName")
}

// SetPrivateLinkServiceNameNil sets PrivateLinkServiceName to an explicit JSON null when marshaled.
func (o *EndpointService) SetPrivateLinkServiceNameNil() {
	o.PrivateLinkServiceName = nil
	o.NullFields = addNullField(o.NullFields, "PrivateLinkServiceName")
}

// GetPrivateLinkServiceResourceId returns the PrivateLinkServiceResourceId field value if set, zero value otherwise
func (o *EndpointService) GetPrivateLinkServiceResourceId() string {
	if o == nil || IsNil(o.PrivateLinkServiceResourceId) {
		var ret string
		return ret
	}
	return *o.PrivateLinkServiceResourceId
}

// GetPrivateLinkServiceResourceIdOk returns a tuple with the PrivateLinkServiceResourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetPrivateLinkServiceResourceIdOk() (*string, bool) {
	if o == nil || IsNil(o.PrivateLinkServiceResourceId) {
		return nil, false
	}

	return o.PrivateLinkServiceResourceId, true
}

// HasPrivateLinkServiceResourceId returns a boolean if a field has been set.
func (o *EndpointService) HasPrivateLinkServiceResourceId() bool {
	if o != nil && !IsNil(o.PrivateLinkServiceResourceId) {
		return true
	}

	return false
}

// SetPrivateLinkServiceResourceId gets a reference to the given string and assigns it to the PrivateLinkServiceResourceId field.
func (o *EndpointService) SetPrivateLinkServiceResourceId(v string) {
	o.PrivateLinkServiceResourceId = &v
	o.NullFields = removeNullField(o.NullFields, "PrivateLinkServiceResourceId")
}

// SetPrivateLinkServiceResourceIdNil sets PrivateLinkServiceResourceId to an explicit JSON null when marshaled.
func (o *EndpointService) SetPrivateLinkServiceResourceIdNil() {
	o.PrivateLinkServiceResourceId = nil
	o.NullFields = addNullField(o.NullFields, "PrivateLinkServiceResourceId")
}

// GetEndpointGroupNames returns the EndpointGroupNames field value if set, zero value otherwise
func (o *EndpointService) GetEndpointGroupNames() []string {
	if o == nil || IsNil(o.EndpointGroupNames) {
		var ret []string
		return ret
	}
	return *o.EndpointGroupNames
}

// GetEndpointGroupNamesOk returns a tuple with the EndpointGroupNames field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetEndpointGroupNamesOk() (*[]string, bool) {
	if o == nil || IsNil(o.EndpointGroupNames) {
		return nil, false
	}

	return o.EndpointGroupNames, true
}

// HasEndpointGroupNames returns a boolean if a field has been set.
func (o *EndpointService) HasEndpointGroupNames() bool {
	if o != nil && !IsNil(o.EndpointGroupNames) {
		return true
	}

	return false
}

// SetEndpointGroupNames gets a reference to the given []string and assigns it to the EndpointGroupNames field.
func (o *EndpointService) SetEndpointGroupNames(v []string) {
	o.EndpointGroupNames = &v
	o.NullFields = removeNullField(o.NullFields, "EndpointGroupNames")
}

// SetEndpointGroupNamesNil sets EndpointGroupNames to an explicit JSON null when marshaled.
func (o *EndpointService) SetEndpointGroupNamesNil() {
	o.EndpointGroupNames = nil
	o.NullFields = addNullField(o.NullFields, "EndpointGroupNames")
}

// GetPortMappingEnabled returns the PortMappingEnabled field value if set, zero value otherwise
func (o *EndpointService) GetPortMappingEnabled() bool {
	if o == nil || IsNil(o.PortMappingEnabled) {
		var ret bool
		return ret
	}
	return *o.PortMappingEnabled
}

// GetPortMappingEnabledOk returns a tuple with the PortMappingEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetPortMappingEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.PortMappingEnabled) {
		return nil, false
	}

	return o.PortMappingEnabled, true
}

// HasPortMappingEnabled returns a boolean if a field has been set.
func (o *EndpointService) HasPortMappingEnabled() bool {
	if o != nil && !IsNil(o.PortMappingEnabled) {
		return true
	}

	return false
}

// SetPortMappingEnabled gets a reference to the given bool and assigns it to the PortMappingEnabled field.
func (o *EndpointService) SetPortMappingEnabled(v bool) {
	o.PortMappingEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "PortMappingEnabled")
}

// SetPortMappingEnabledNil sets PortMappingEnabled to an explicit JSON null when marshaled.
func (o *EndpointService) SetPortMappingEnabledNil() {
	o.PortMappingEnabled = nil
	o.NullFields = addNullField(o.NullFields, "PortMappingEnabled")
}

// GetServiceAttachmentNames returns the ServiceAttachmentNames field value if set, zero value otherwise
func (o *EndpointService) GetServiceAttachmentNames() []string {
	if o == nil || IsNil(o.ServiceAttachmentNames) {
		var ret []string
		return ret
	}
	return *o.ServiceAttachmentNames
}

// GetServiceAttachmentNamesOk returns a tuple with the ServiceAttachmentNames field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EndpointService) GetServiceAttachmentNamesOk() (*[]string, bool) {
	if o == nil || IsNil(o.ServiceAttachmentNames) {
		return nil, false
	}

	return o.ServiceAttachmentNames, true
}

// HasServiceAttachmentNames returns a boolean if a field has been set.
func (o *EndpointService) HasServiceAttachmentNames() bool {
	if o != nil && !IsNil(o.ServiceAttachmentNames) {
		return true
	}

	return false
}

// SetServiceAttachmentNames gets a reference to the given []string and assigns it to the ServiceAttachmentNames field.
func (o *EndpointService) SetServiceAttachmentNames(v []string) {
	o.ServiceAttachmentNames = &v
	o.NullFields = removeNullField(o.NullFields, "ServiceAttachmentNames")
}

// SetServiceAttachmentNamesNil sets ServiceAttachmentNames to an explicit JSON null when marshaled.
func (o *EndpointService) SetServiceAttachmentNamesNil() {
	o.ServiceAttachmentNames = nil
	o.NullFields = addNullField(o.NullFields, "ServiceAttachmentNames")
}
