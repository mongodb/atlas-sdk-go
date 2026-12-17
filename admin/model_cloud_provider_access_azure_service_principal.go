// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// CloudProviderAccessAzureServicePrincipal struct for CloudProviderAccessAzureServicePrincipal
type CloudProviderAccessAzureServicePrincipal struct {
	// Human-readable label that identifies the cloud provider of the role. Possible values are `AWS`, `AZURE`, and `GCP`.
	ProviderName string `json:"providerName"`
	// Amazon Resource Name that identifies the Amazon Web Services (AWS) user account that MongoDB Cloud uses when it assumes the Identity and Access Management (IAM) role.
	// Read only field.
	AtlasAWSAccountArn *string `json:"atlasAWSAccountArn,omitempty"`
	// Unique external ID that MongoDB Cloud uses when it assumes the IAM role in your Amazon Web Services (AWS) account.
	// Read only field.
	AtlasAssumedRoleExternalId *string `json:"atlasAssumedRoleExternalId,omitempty"`
	// Date and time when someone authorized this role for the specified cloud service provider. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	AuthorizedDate *time.Time `json:"authorizedDate,omitempty"`
	// Date and time when this Azure Service Principal was created. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// List that contains application features associated with this Azure Service Principal.
	// Read only field.
	FeatureUsages *[]CloudProviderAccessFeatureUsage `json:"featureUsages,omitempty"`
	// Amazon Resource Name (ARN) that identifies the Amazon Web Services (AWS) Identity and Access Management (IAM) role that MongoDB Cloud assumes when it accesses resources in your AWS account.
	IamAssumedRoleArn *string `json:"iamAssumedRoleArn,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the role.
	// Read only field.
	RoleId *string `json:"roleId,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the role. Pass this value as the `roleId` path parameter when you request, update, or remove this Azure Service Principal. Azure Service Principals return this identifier as `_id`, while Amazon Web Services (AWS) IAM roles and Google Service Accounts return it as `roleId`.
	// Read only field.
	Id *string `json:"_id,omitempty"`
	// Azure Active Directory Application ID of Atlas. This field is optional and will be derived from the Azure subscription if not provided.
	AtlasAzureAppId *string `json:"atlasAzureAppId,omitempty"`
	// Date and time when this Azure Service Principal was last updated. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	LastUpdatedDate *time.Time `json:"lastUpdatedDate,omitempty"`
	// UUID string that identifies the Azure Service Principal.
	ServicePrincipalId *string `json:"servicePrincipalId,omitempty"`
	// UUID String that identifies the Azure Active Directory Tenant ID.
	TenantId *string `json:"tenantId,omitempty"`
	// Email address for the Google Service Account created by Atlas.
	GcpServiceAccountForAtlas *string `json:"gcpServiceAccountForAtlas,omitempty"`
	// Provision status of the service account. Possible values are `IN_PROGRESS`, `COMPLETE`, `FAILED`, and `NOT_INITIATED`.
	// Read only field.
	Status *string `json:"status,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o CloudProviderAccessAzureServicePrincipal) MarshalJSON() ([]byte, error) {
	type noMethod CloudProviderAccessAzureServicePrincipal
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewCloudProviderAccessAzureServicePrincipal instantiates a new CloudProviderAccessAzureServicePrincipal object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCloudProviderAccessAzureServicePrincipal(providerName string) *CloudProviderAccessAzureServicePrincipal {
	this := CloudProviderAccessAzureServicePrincipal{}
	this.ProviderName = providerName
	return &this
}

// NewCloudProviderAccessAzureServicePrincipalWithDefaults instantiates a new CloudProviderAccessAzureServicePrincipal object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCloudProviderAccessAzureServicePrincipalWithDefaults() *CloudProviderAccessAzureServicePrincipal {
	this := CloudProviderAccessAzureServicePrincipal{}
	return &this
}

// GetProviderName returns the ProviderName field value
func (o *CloudProviderAccessAzureServicePrincipal) GetProviderName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderName
}

// GetProviderNameOk returns a tuple with the ProviderName field value
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetProviderNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderName, true
}

// SetProviderName sets field value
func (o *CloudProviderAccessAzureServicePrincipal) SetProviderName(v string) {
	o.ProviderName = v
}

// GetAtlasAWSAccountArn returns the AtlasAWSAccountArn field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetAtlasAWSAccountArn() string {
	if o == nil || IsNil(o.AtlasAWSAccountArn) {
		var ret string
		return ret
	}
	return *o.AtlasAWSAccountArn
}

// GetAtlasAWSAccountArnOk returns a tuple with the AtlasAWSAccountArn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetAtlasAWSAccountArnOk() (*string, bool) {
	if o == nil || IsNil(o.AtlasAWSAccountArn) {
		return nil, false
	}

	return o.AtlasAWSAccountArn, true
}

// HasAtlasAWSAccountArn returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasAtlasAWSAccountArn() bool {
	if o != nil && !IsNil(o.AtlasAWSAccountArn) {
		return true
	}

	return false
}

// SetAtlasAWSAccountArn gets a reference to the given string and assigns it to the AtlasAWSAccountArn field.
func (o *CloudProviderAccessAzureServicePrincipal) SetAtlasAWSAccountArn(v string) {
	o.AtlasAWSAccountArn = &v
	o.NullFields = removeNullField(o.NullFields, "AtlasAWSAccountArn")
}

// SetAtlasAWSAccountArnNil sets AtlasAWSAccountArn to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetAtlasAWSAccountArnNil() {
	o.AtlasAWSAccountArn = nil
	o.NullFields = addNullField(o.NullFields, "AtlasAWSAccountArn")
}

// GetAtlasAssumedRoleExternalId returns the AtlasAssumedRoleExternalId field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetAtlasAssumedRoleExternalId() string {
	if o == nil || IsNil(o.AtlasAssumedRoleExternalId) {
		var ret string
		return ret
	}
	return *o.AtlasAssumedRoleExternalId
}

// GetAtlasAssumedRoleExternalIdOk returns a tuple with the AtlasAssumedRoleExternalId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetAtlasAssumedRoleExternalIdOk() (*string, bool) {
	if o == nil || IsNil(o.AtlasAssumedRoleExternalId) {
		return nil, false
	}

	return o.AtlasAssumedRoleExternalId, true
}

// HasAtlasAssumedRoleExternalId returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasAtlasAssumedRoleExternalId() bool {
	if o != nil && !IsNil(o.AtlasAssumedRoleExternalId) {
		return true
	}

	return false
}

// SetAtlasAssumedRoleExternalId gets a reference to the given string and assigns it to the AtlasAssumedRoleExternalId field.
func (o *CloudProviderAccessAzureServicePrincipal) SetAtlasAssumedRoleExternalId(v string) {
	o.AtlasAssumedRoleExternalId = &v
	o.NullFields = removeNullField(o.NullFields, "AtlasAssumedRoleExternalId")
}

// SetAtlasAssumedRoleExternalIdNil sets AtlasAssumedRoleExternalId to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetAtlasAssumedRoleExternalIdNil() {
	o.AtlasAssumedRoleExternalId = nil
	o.NullFields = addNullField(o.NullFields, "AtlasAssumedRoleExternalId")
}

// GetAuthorizedDate returns the AuthorizedDate field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetAuthorizedDate() time.Time {
	if o == nil || IsNil(o.AuthorizedDate) {
		var ret time.Time
		return ret
	}
	return *o.AuthorizedDate
}

// GetAuthorizedDateOk returns a tuple with the AuthorizedDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetAuthorizedDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.AuthorizedDate) {
		return nil, false
	}

	return o.AuthorizedDate, true
}

// HasAuthorizedDate returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasAuthorizedDate() bool {
	if o != nil && !IsNil(o.AuthorizedDate) {
		return true
	}

	return false
}

// SetAuthorizedDate gets a reference to the given time.Time and assigns it to the AuthorizedDate field.
func (o *CloudProviderAccessAzureServicePrincipal) SetAuthorizedDate(v time.Time) {
	o.AuthorizedDate = &v
	o.NullFields = removeNullField(o.NullFields, "AuthorizedDate")
}

// SetAuthorizedDateNil sets AuthorizedDate to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetAuthorizedDateNil() {
	o.AuthorizedDate = nil
	o.NullFields = addNullField(o.NullFields, "AuthorizedDate")
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetCreatedDate() time.Time {
	if o == nil || IsNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetCreatedDateOk returns a tuple with the CreatedDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetCreatedDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.CreatedDate) {
		return nil, false
	}

	return o.CreatedDate, true
}

// HasCreatedDate returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasCreatedDate() bool {
	if o != nil && !IsNil(o.CreatedDate) {
		return true
	}

	return false
}

// SetCreatedDate gets a reference to the given time.Time and assigns it to the CreatedDate field.
func (o *CloudProviderAccessAzureServicePrincipal) SetCreatedDate(v time.Time) {
	o.CreatedDate = &v
	o.NullFields = removeNullField(o.NullFields, "CreatedDate")
}

// SetCreatedDateNil sets CreatedDate to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetCreatedDateNil() {
	o.CreatedDate = nil
	o.NullFields = addNullField(o.NullFields, "CreatedDate")
}

// GetFeatureUsages returns the FeatureUsages field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetFeatureUsages() []CloudProviderAccessFeatureUsage {
	if o == nil || IsNil(o.FeatureUsages) {
		var ret []CloudProviderAccessFeatureUsage
		return ret
	}
	return *o.FeatureUsages
}

// GetFeatureUsagesOk returns a tuple with the FeatureUsages field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetFeatureUsagesOk() (*[]CloudProviderAccessFeatureUsage, bool) {
	if o == nil || IsNil(o.FeatureUsages) {
		return nil, false
	}

	return o.FeatureUsages, true
}

// HasFeatureUsages returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasFeatureUsages() bool {
	if o != nil && !IsNil(o.FeatureUsages) {
		return true
	}

	return false
}

// SetFeatureUsages gets a reference to the given []CloudProviderAccessFeatureUsage and assigns it to the FeatureUsages field.
func (o *CloudProviderAccessAzureServicePrincipal) SetFeatureUsages(v []CloudProviderAccessFeatureUsage) {
	o.FeatureUsages = &v
	o.NullFields = removeNullField(o.NullFields, "FeatureUsages")
}

// SetFeatureUsagesNil sets FeatureUsages to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetFeatureUsagesNil() {
	o.FeatureUsages = nil
	o.NullFields = addNullField(o.NullFields, "FeatureUsages")
}

// GetIamAssumedRoleArn returns the IamAssumedRoleArn field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetIamAssumedRoleArn() string {
	if o == nil || IsNil(o.IamAssumedRoleArn) {
		var ret string
		return ret
	}
	return *o.IamAssumedRoleArn
}

// GetIamAssumedRoleArnOk returns a tuple with the IamAssumedRoleArn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetIamAssumedRoleArnOk() (*string, bool) {
	if o == nil || IsNil(o.IamAssumedRoleArn) {
		return nil, false
	}

	return o.IamAssumedRoleArn, true
}

// HasIamAssumedRoleArn returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasIamAssumedRoleArn() bool {
	if o != nil && !IsNil(o.IamAssumedRoleArn) {
		return true
	}

	return false
}

// SetIamAssumedRoleArn gets a reference to the given string and assigns it to the IamAssumedRoleArn field.
func (o *CloudProviderAccessAzureServicePrincipal) SetIamAssumedRoleArn(v string) {
	o.IamAssumedRoleArn = &v
	o.NullFields = removeNullField(o.NullFields, "IamAssumedRoleArn")
}

// SetIamAssumedRoleArnNil sets IamAssumedRoleArn to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetIamAssumedRoleArnNil() {
	o.IamAssumedRoleArn = nil
	o.NullFields = addNullField(o.NullFields, "IamAssumedRoleArn")
}

// GetRoleId returns the RoleId field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetRoleId() string {
	if o == nil || IsNil(o.RoleId) {
		var ret string
		return ret
	}
	return *o.RoleId
}

// GetRoleIdOk returns a tuple with the RoleId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetRoleIdOk() (*string, bool) {
	if o == nil || IsNil(o.RoleId) {
		return nil, false
	}

	return o.RoleId, true
}

// HasRoleId returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasRoleId() bool {
	if o != nil && !IsNil(o.RoleId) {
		return true
	}

	return false
}

// SetRoleId gets a reference to the given string and assigns it to the RoleId field.
func (o *CloudProviderAccessAzureServicePrincipal) SetRoleId(v string) {
	o.RoleId = &v
	o.NullFields = removeNullField(o.NullFields, "RoleId")
}

// SetRoleIdNil sets RoleId to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetRoleIdNil() {
	o.RoleId = nil
	o.NullFields = addNullField(o.NullFields, "RoleId")
}

// GetId returns the Id field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}

	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *CloudProviderAccessAzureServicePrincipal) SetId(v string) {
	o.Id = &v
	o.NullFields = removeNullField(o.NullFields, "Id")
}

// SetIdNil sets Id to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetIdNil() {
	o.Id = nil
	o.NullFields = addNullField(o.NullFields, "Id")
}

// GetAtlasAzureAppId returns the AtlasAzureAppId field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetAtlasAzureAppId() string {
	if o == nil || IsNil(o.AtlasAzureAppId) {
		var ret string
		return ret
	}
	return *o.AtlasAzureAppId
}

// GetAtlasAzureAppIdOk returns a tuple with the AtlasAzureAppId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetAtlasAzureAppIdOk() (*string, bool) {
	if o == nil || IsNil(o.AtlasAzureAppId) {
		return nil, false
	}

	return o.AtlasAzureAppId, true
}

// HasAtlasAzureAppId returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasAtlasAzureAppId() bool {
	if o != nil && !IsNil(o.AtlasAzureAppId) {
		return true
	}

	return false
}

// SetAtlasAzureAppId gets a reference to the given string and assigns it to the AtlasAzureAppId field.
func (o *CloudProviderAccessAzureServicePrincipal) SetAtlasAzureAppId(v string) {
	o.AtlasAzureAppId = &v
	o.NullFields = removeNullField(o.NullFields, "AtlasAzureAppId")
}

// SetAtlasAzureAppIdNil sets AtlasAzureAppId to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetAtlasAzureAppIdNil() {
	o.AtlasAzureAppId = nil
	o.NullFields = addNullField(o.NullFields, "AtlasAzureAppId")
}

// GetLastUpdatedDate returns the LastUpdatedDate field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetLastUpdatedDate() time.Time {
	if o == nil || IsNil(o.LastUpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.LastUpdatedDate
}

// GetLastUpdatedDateOk returns a tuple with the LastUpdatedDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetLastUpdatedDateOk() (*time.Time, bool) {
	if o == nil || IsNil(o.LastUpdatedDate) {
		return nil, false
	}

	return o.LastUpdatedDate, true
}

// HasLastUpdatedDate returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasLastUpdatedDate() bool {
	if o != nil && !IsNil(o.LastUpdatedDate) {
		return true
	}

	return false
}

// SetLastUpdatedDate gets a reference to the given time.Time and assigns it to the LastUpdatedDate field.
func (o *CloudProviderAccessAzureServicePrincipal) SetLastUpdatedDate(v time.Time) {
	o.LastUpdatedDate = &v
	o.NullFields = removeNullField(o.NullFields, "LastUpdatedDate")
}

// SetLastUpdatedDateNil sets LastUpdatedDate to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetLastUpdatedDateNil() {
	o.LastUpdatedDate = nil
	o.NullFields = addNullField(o.NullFields, "LastUpdatedDate")
}

// GetServicePrincipalId returns the ServicePrincipalId field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetServicePrincipalId() string {
	if o == nil || IsNil(o.ServicePrincipalId) {
		var ret string
		return ret
	}
	return *o.ServicePrincipalId
}

// GetServicePrincipalIdOk returns a tuple with the ServicePrincipalId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetServicePrincipalIdOk() (*string, bool) {
	if o == nil || IsNil(o.ServicePrincipalId) {
		return nil, false
	}

	return o.ServicePrincipalId, true
}

// HasServicePrincipalId returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasServicePrincipalId() bool {
	if o != nil && !IsNil(o.ServicePrincipalId) {
		return true
	}

	return false
}

// SetServicePrincipalId gets a reference to the given string and assigns it to the ServicePrincipalId field.
func (o *CloudProviderAccessAzureServicePrincipal) SetServicePrincipalId(v string) {
	o.ServicePrincipalId = &v
	o.NullFields = removeNullField(o.NullFields, "ServicePrincipalId")
}

// SetServicePrincipalIdNil sets ServicePrincipalId to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetServicePrincipalIdNil() {
	o.ServicePrincipalId = nil
	o.NullFields = addNullField(o.NullFields, "ServicePrincipalId")
}

// GetTenantId returns the TenantId field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetTenantId() string {
	if o == nil || IsNil(o.TenantId) {
		var ret string
		return ret
	}
	return *o.TenantId
}

// GetTenantIdOk returns a tuple with the TenantId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetTenantIdOk() (*string, bool) {
	if o == nil || IsNil(o.TenantId) {
		return nil, false
	}

	return o.TenantId, true
}

// HasTenantId returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasTenantId() bool {
	if o != nil && !IsNil(o.TenantId) {
		return true
	}

	return false
}

// SetTenantId gets a reference to the given string and assigns it to the TenantId field.
func (o *CloudProviderAccessAzureServicePrincipal) SetTenantId(v string) {
	o.TenantId = &v
	o.NullFields = removeNullField(o.NullFields, "TenantId")
}

// SetTenantIdNil sets TenantId to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetTenantIdNil() {
	o.TenantId = nil
	o.NullFields = addNullField(o.NullFields, "TenantId")
}

// GetGcpServiceAccountForAtlas returns the GcpServiceAccountForAtlas field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetGcpServiceAccountForAtlas() string {
	if o == nil || IsNil(o.GcpServiceAccountForAtlas) {
		var ret string
		return ret
	}
	return *o.GcpServiceAccountForAtlas
}

// GetGcpServiceAccountForAtlasOk returns a tuple with the GcpServiceAccountForAtlas field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetGcpServiceAccountForAtlasOk() (*string, bool) {
	if o == nil || IsNil(o.GcpServiceAccountForAtlas) {
		return nil, false
	}

	return o.GcpServiceAccountForAtlas, true
}

// HasGcpServiceAccountForAtlas returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasGcpServiceAccountForAtlas() bool {
	if o != nil && !IsNil(o.GcpServiceAccountForAtlas) {
		return true
	}

	return false
}

// SetGcpServiceAccountForAtlas gets a reference to the given string and assigns it to the GcpServiceAccountForAtlas field.
func (o *CloudProviderAccessAzureServicePrincipal) SetGcpServiceAccountForAtlas(v string) {
	o.GcpServiceAccountForAtlas = &v
	o.NullFields = removeNullField(o.NullFields, "GcpServiceAccountForAtlas")
}

// SetGcpServiceAccountForAtlasNil sets GcpServiceAccountForAtlas to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetGcpServiceAccountForAtlasNil() {
	o.GcpServiceAccountForAtlas = nil
	o.NullFields = addNullField(o.NullFields, "GcpServiceAccountForAtlas")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *CloudProviderAccessAzureServicePrincipal) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CloudProviderAccessAzureServicePrincipal) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *CloudProviderAccessAzureServicePrincipal) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *CloudProviderAccessAzureServicePrincipal) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *CloudProviderAccessAzureServicePrincipal) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}
