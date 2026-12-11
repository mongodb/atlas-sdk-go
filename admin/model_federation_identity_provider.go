// Code based on the AtlasAPI V2 OpenAPI file

package admin

import (
	"time"
)

// FederationIdentityProvider struct for FederationIdentityProvider
type FederationIdentityProvider struct {
	// List that contains the connected organization configurations associated with the identity provider.
	AssociatedOrgs *[]ConnectedOrgConfig `json:"associatedOrgs,omitempty"`
	// Date that the identity provider was created on. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// The description of the identity provider.
	Description *string `json:"description,omitempty"`
	// Human-readable label that identifies the identity provider.
	DisplayName *string `json:"displayName,omitempty"`
	// Unique 24-hexadecimal digit string that identifies the identity provider.
	// Read only field.
	Id string `json:"id"`
	// String enum that indicates the type of the identity provider. Default is WORKFORCE. Possible values are `WORKFORCE` and `WORKLOAD`.
	IdpType *string `json:"idpType,omitempty"`
	// Unique string that identifies the issuer of the SAML Assertion or OIDC metadata/discovery document URL.
	IssuerUri *string `json:"issuerUri,omitempty"`
	// Legacy 20-hexadecimal digit string that identifies the identity provider.
	OktaIdpId string `json:"oktaIdpId"`
	// String enum that indicates the protocol of the identity provider. Either SAML or OIDC. Possible values are `SAML` and `OIDC`.
	Protocol *string `json:"protocol,omitempty"`
	// Date that the identity provider was last updated on. This parameter expresses its value in the ISO 8601 timestamp format in UTC.
	// Read only field.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// URL that points to where to send the SAML response.
	AcsUrl *string `json:"acsUrl,omitempty"`
	// List that contains the domains associated with the identity provider.
	AssociatedDomains *[]string `json:"associatedDomains,omitempty"`
	// Unique string that identifies the intended audience of the SAML assertion.
	AudienceUri *string      `json:"audienceUri,omitempty"`
	PemFileInfo *PemFileInfo `json:"pemFileInfo,omitempty"`
	// SAML Authentication Request Protocol HTTP method binding (POST or REDIRECT) that Federated Authentication uses to send the authentication request. Possible values are `HTTP-POST` and `HTTP-REDIRECT`.
	RequestBinding *string `json:"requestBinding,omitempty"`
	// Signature algorithm that Federated Authentication uses to encrypt the identity provider signature. Possible values are `SHA-1` and `SHA-256`.
	ResponseSignatureAlgorithm *string `json:"responseSignatureAlgorithm,omitempty"`
	// Custom SSO URL for the identity provider.
	Slug *string `json:"slug,omitempty"`
	// Flag that indicates whether the identity provider has SSO debug enabled.
	SsoDebugEnabled *bool `json:"ssoDebugEnabled,omitempty"`
	// URL that points to the receiver of the SAML authentication request.
	SsoUrl *string `json:"ssoUrl,omitempty"`
	// String enum that indicates whether the identity provider is active. Possible values are `ACTIVE` and `INACTIVE`.
	Status *string `json:"status,omitempty"`
	// Identifier of the intended recipient of the token.
	Audience *string `json:"audience,omitempty"`
	// Indicates whether authorization is granted based on group membership or user ID. Possible values are `GROUP` and `USER`.
	AuthorizationType *string `json:"authorizationType,omitempty"`
	// Client identifier that is assigned to an application by the Identity Provider.
	ClientId *string `json:"clientId,omitempty"`
	// Identifier of the claim which contains IdP Group IDs in the token.
	GroupsClaim *string `json:"groupsClaim,omitempty"`
	// Scopes that MongoDB applications will request from the authorization endpoint.
	RequestedScopes *[]string `json:"requestedScopes,omitempty"`
	// Identifier of the claim which contains the user ID in the token.
	UserClaim *string `json:"userClaim,omitempty"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o FederationIdentityProvider) MarshalJSON() ([]byte, error) {
	type noMethod FederationIdentityProvider
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewFederationIdentityProvider instantiates a new FederationIdentityProvider object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewFederationIdentityProvider(id string, oktaIdpId string) *FederationIdentityProvider {
	this := FederationIdentityProvider{}
	this.Id = id
	this.OktaIdpId = oktaIdpId
	return &this
}

// NewFederationIdentityProviderWithDefaults instantiates a new FederationIdentityProvider object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewFederationIdentityProviderWithDefaults() *FederationIdentityProvider {
	this := FederationIdentityProvider{}
	return &this
}

// GetAssociatedOrgs returns the AssociatedOrgs field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetAssociatedOrgs() []ConnectedOrgConfig {
	if o == nil || IsNil(o.AssociatedOrgs) {
		var ret []ConnectedOrgConfig
		return ret
	}
	return *o.AssociatedOrgs
}

// GetAssociatedOrgsOk returns a tuple with the AssociatedOrgs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetAssociatedOrgsOk() (*[]ConnectedOrgConfig, bool) {
	if o == nil || IsNil(o.AssociatedOrgs) {
		return nil, false
	}

	return o.AssociatedOrgs, true
}

// HasAssociatedOrgs returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasAssociatedOrgs() bool {
	if o != nil && !IsNil(o.AssociatedOrgs) {
		return true
	}

	return false
}

// SetAssociatedOrgs gets a reference to the given []ConnectedOrgConfig and assigns it to the AssociatedOrgs field.
func (o *FederationIdentityProvider) SetAssociatedOrgs(v []ConnectedOrgConfig) {
	o.AssociatedOrgs = &v
	o.NullFields = removeNullField(o.NullFields, "AssociatedOrgs")
}

// SetAssociatedOrgsNil sets AssociatedOrgs to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetAssociatedOrgsNil() {
	o.AssociatedOrgs = nil
	o.NullFields = addNullField(o.NullFields, "AssociatedOrgs")
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetCreatedAt() time.Time {
	if o == nil || IsNil(o.CreatedAt) {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.CreatedAt) {
		return nil, false
	}

	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasCreatedAt() bool {
	if o != nil && !IsNil(o.CreatedAt) {
		return true
	}

	return false
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *FederationIdentityProvider) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
	o.NullFields = removeNullField(o.NullFields, "CreatedAt")
}

// SetCreatedAtNil sets CreatedAt to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetCreatedAtNil() {
	o.CreatedAt = nil
	o.NullFields = addNullField(o.NullFields, "CreatedAt")
}

// GetDescription returns the Description field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetDescription() string {
	if o == nil || IsNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetDescriptionOk() (*string, bool) {
	if o == nil || IsNil(o.Description) {
		return nil, false
	}

	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasDescription() bool {
	if o != nil && !IsNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *FederationIdentityProvider) SetDescription(v string) {
	o.Description = &v
	o.NullFields = removeNullField(o.NullFields, "Description")
}

// SetDescriptionNil sets Description to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetDescriptionNil() {
	o.Description = nil
	o.NullFields = addNullField(o.NullFields, "Description")
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}

	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *FederationIdentityProvider) SetDisplayName(v string) {
	o.DisplayName = &v
	o.NullFields = removeNullField(o.NullFields, "DisplayName")
}

// SetDisplayNameNil sets DisplayName to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetDisplayNameNil() {
	o.DisplayName = nil
	o.NullFields = addNullField(o.NullFields, "DisplayName")
}

// GetId returns the Id field value
func (o *FederationIdentityProvider) GetId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value
func (o *FederationIdentityProvider) SetId(v string) {
	o.Id = v
}

// GetIdpType returns the IdpType field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetIdpType() string {
	if o == nil || IsNil(o.IdpType) {
		var ret string
		return ret
	}
	return *o.IdpType
}

// GetIdpTypeOk returns a tuple with the IdpType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetIdpTypeOk() (*string, bool) {
	if o == nil || IsNil(o.IdpType) {
		return nil, false
	}

	return o.IdpType, true
}

// HasIdpType returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasIdpType() bool {
	if o != nil && !IsNil(o.IdpType) {
		return true
	}

	return false
}

// SetIdpType gets a reference to the given string and assigns it to the IdpType field.
func (o *FederationIdentityProvider) SetIdpType(v string) {
	o.IdpType = &v
	o.NullFields = removeNullField(o.NullFields, "IdpType")
}

// SetIdpTypeNil sets IdpType to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetIdpTypeNil() {
	o.IdpType = nil
	o.NullFields = addNullField(o.NullFields, "IdpType")
}

// GetIssuerUri returns the IssuerUri field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetIssuerUri() string {
	if o == nil || IsNil(o.IssuerUri) {
		var ret string
		return ret
	}
	return *o.IssuerUri
}

// GetIssuerUriOk returns a tuple with the IssuerUri field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetIssuerUriOk() (*string, bool) {
	if o == nil || IsNil(o.IssuerUri) {
		return nil, false
	}

	return o.IssuerUri, true
}

// HasIssuerUri returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasIssuerUri() bool {
	if o != nil && !IsNil(o.IssuerUri) {
		return true
	}

	return false
}

// SetIssuerUri gets a reference to the given string and assigns it to the IssuerUri field.
func (o *FederationIdentityProvider) SetIssuerUri(v string) {
	o.IssuerUri = &v
	o.NullFields = removeNullField(o.NullFields, "IssuerUri")
}

// SetIssuerUriNil sets IssuerUri to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetIssuerUriNil() {
	o.IssuerUri = nil
	o.NullFields = addNullField(o.NullFields, "IssuerUri")
}

// GetOktaIdpId returns the OktaIdpId field value
func (o *FederationIdentityProvider) GetOktaIdpId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.OktaIdpId
}

// GetOktaIdpIdOk returns a tuple with the OktaIdpId field value
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetOktaIdpIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OktaIdpId, true
}

// SetOktaIdpId sets field value
func (o *FederationIdentityProvider) SetOktaIdpId(v string) {
	o.OktaIdpId = v
}

// GetProtocol returns the Protocol field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetProtocol() string {
	if o == nil || IsNil(o.Protocol) {
		var ret string
		return ret
	}
	return *o.Protocol
}

// GetProtocolOk returns a tuple with the Protocol field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetProtocolOk() (*string, bool) {
	if o == nil || IsNil(o.Protocol) {
		return nil, false
	}

	return o.Protocol, true
}

// HasProtocol returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasProtocol() bool {
	if o != nil && !IsNil(o.Protocol) {
		return true
	}

	return false
}

// SetProtocol gets a reference to the given string and assigns it to the Protocol field.
func (o *FederationIdentityProvider) SetProtocol(v string) {
	o.Protocol = &v
	o.NullFields = removeNullField(o.NullFields, "Protocol")
}

// SetProtocolNil sets Protocol to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetProtocolNil() {
	o.Protocol = nil
	o.NullFields = addNullField(o.NullFields, "Protocol")
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetUpdatedAt() time.Time {
	if o == nil || IsNil(o.UpdatedAt) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.UpdatedAt) {
		return nil, false
	}

	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasUpdatedAt() bool {
	if o != nil && !IsNil(o.UpdatedAt) {
		return true
	}

	return false
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *FederationIdentityProvider) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
	o.NullFields = removeNullField(o.NullFields, "UpdatedAt")
}

// SetUpdatedAtNil sets UpdatedAt to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetUpdatedAtNil() {
	o.UpdatedAt = nil
	o.NullFields = addNullField(o.NullFields, "UpdatedAt")
}

// GetAcsUrl returns the AcsUrl field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetAcsUrl() string {
	if o == nil || IsNil(o.AcsUrl) {
		var ret string
		return ret
	}
	return *o.AcsUrl
}

// GetAcsUrlOk returns a tuple with the AcsUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetAcsUrlOk() (*string, bool) {
	if o == nil || IsNil(o.AcsUrl) {
		return nil, false
	}

	return o.AcsUrl, true
}

// HasAcsUrl returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasAcsUrl() bool {
	if o != nil && !IsNil(o.AcsUrl) {
		return true
	}

	return false
}

// SetAcsUrl gets a reference to the given string and assigns it to the AcsUrl field.
func (o *FederationIdentityProvider) SetAcsUrl(v string) {
	o.AcsUrl = &v
	o.NullFields = removeNullField(o.NullFields, "AcsUrl")
}

// SetAcsUrlNil sets AcsUrl to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetAcsUrlNil() {
	o.AcsUrl = nil
	o.NullFields = addNullField(o.NullFields, "AcsUrl")
}

// GetAssociatedDomains returns the AssociatedDomains field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetAssociatedDomains() []string {
	if o == nil || IsNil(o.AssociatedDomains) {
		var ret []string
		return ret
	}
	return *o.AssociatedDomains
}

// GetAssociatedDomainsOk returns a tuple with the AssociatedDomains field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetAssociatedDomainsOk() (*[]string, bool) {
	if o == nil || IsNil(o.AssociatedDomains) {
		return nil, false
	}

	return o.AssociatedDomains, true
}

// HasAssociatedDomains returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasAssociatedDomains() bool {
	if o != nil && !IsNil(o.AssociatedDomains) {
		return true
	}

	return false
}

// SetAssociatedDomains gets a reference to the given []string and assigns it to the AssociatedDomains field.
func (o *FederationIdentityProvider) SetAssociatedDomains(v []string) {
	o.AssociatedDomains = &v
	o.NullFields = removeNullField(o.NullFields, "AssociatedDomains")
}

// SetAssociatedDomainsNil sets AssociatedDomains to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetAssociatedDomainsNil() {
	o.AssociatedDomains = nil
	o.NullFields = addNullField(o.NullFields, "AssociatedDomains")
}

// GetAudienceUri returns the AudienceUri field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetAudienceUri() string {
	if o == nil || IsNil(o.AudienceUri) {
		var ret string
		return ret
	}
	return *o.AudienceUri
}

// GetAudienceUriOk returns a tuple with the AudienceUri field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetAudienceUriOk() (*string, bool) {
	if o == nil || IsNil(o.AudienceUri) {
		return nil, false
	}

	return o.AudienceUri, true
}

// HasAudienceUri returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasAudienceUri() bool {
	if o != nil && !IsNil(o.AudienceUri) {
		return true
	}

	return false
}

// SetAudienceUri gets a reference to the given string and assigns it to the AudienceUri field.
func (o *FederationIdentityProvider) SetAudienceUri(v string) {
	o.AudienceUri = &v
	o.NullFields = removeNullField(o.NullFields, "AudienceUri")
}

// SetAudienceUriNil sets AudienceUri to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetAudienceUriNil() {
	o.AudienceUri = nil
	o.NullFields = addNullField(o.NullFields, "AudienceUri")
}

// GetPemFileInfo returns the PemFileInfo field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetPemFileInfo() PemFileInfo {
	if o == nil || IsNil(o.PemFileInfo) {
		var ret PemFileInfo
		return ret
	}
	return *o.PemFileInfo
}

// GetPemFileInfoOk returns a tuple with the PemFileInfo field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetPemFileInfoOk() (*PemFileInfo, bool) {
	if o == nil || IsNil(o.PemFileInfo) {
		return nil, false
	}

	return o.PemFileInfo, true
}

// HasPemFileInfo returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasPemFileInfo() bool {
	if o != nil && !IsNil(o.PemFileInfo) {
		return true
	}

	return false
}

// SetPemFileInfo gets a reference to the given PemFileInfo and assigns it to the PemFileInfo field.
func (o *FederationIdentityProvider) SetPemFileInfo(v PemFileInfo) {
	o.PemFileInfo = &v
	o.NullFields = removeNullField(o.NullFields, "PemFileInfo")
}

// SetPemFileInfoNil sets PemFileInfo to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetPemFileInfoNil() {
	o.PemFileInfo = nil
	o.NullFields = addNullField(o.NullFields, "PemFileInfo")
}

// GetRequestBinding returns the RequestBinding field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetRequestBinding() string {
	if o == nil || IsNil(o.RequestBinding) {
		var ret string
		return ret
	}
	return *o.RequestBinding
}

// GetRequestBindingOk returns a tuple with the RequestBinding field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetRequestBindingOk() (*string, bool) {
	if o == nil || IsNil(o.RequestBinding) {
		return nil, false
	}

	return o.RequestBinding, true
}

// HasRequestBinding returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasRequestBinding() bool {
	if o != nil && !IsNil(o.RequestBinding) {
		return true
	}

	return false
}

// SetRequestBinding gets a reference to the given string and assigns it to the RequestBinding field.
func (o *FederationIdentityProvider) SetRequestBinding(v string) {
	o.RequestBinding = &v
	o.NullFields = removeNullField(o.NullFields, "RequestBinding")
}

// SetRequestBindingNil sets RequestBinding to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetRequestBindingNil() {
	o.RequestBinding = nil
	o.NullFields = addNullField(o.NullFields, "RequestBinding")
}

// GetResponseSignatureAlgorithm returns the ResponseSignatureAlgorithm field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetResponseSignatureAlgorithm() string {
	if o == nil || IsNil(o.ResponseSignatureAlgorithm) {
		var ret string
		return ret
	}
	return *o.ResponseSignatureAlgorithm
}

// GetResponseSignatureAlgorithmOk returns a tuple with the ResponseSignatureAlgorithm field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetResponseSignatureAlgorithmOk() (*string, bool) {
	if o == nil || IsNil(o.ResponseSignatureAlgorithm) {
		return nil, false
	}

	return o.ResponseSignatureAlgorithm, true
}

// HasResponseSignatureAlgorithm returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasResponseSignatureAlgorithm() bool {
	if o != nil && !IsNil(o.ResponseSignatureAlgorithm) {
		return true
	}

	return false
}

// SetResponseSignatureAlgorithm gets a reference to the given string and assigns it to the ResponseSignatureAlgorithm field.
func (o *FederationIdentityProvider) SetResponseSignatureAlgorithm(v string) {
	o.ResponseSignatureAlgorithm = &v
	o.NullFields = removeNullField(o.NullFields, "ResponseSignatureAlgorithm")
}

// SetResponseSignatureAlgorithmNil sets ResponseSignatureAlgorithm to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetResponseSignatureAlgorithmNil() {
	o.ResponseSignatureAlgorithm = nil
	o.NullFields = addNullField(o.NullFields, "ResponseSignatureAlgorithm")
}

// GetSlug returns the Slug field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetSlug() string {
	if o == nil || IsNil(o.Slug) {
		var ret string
		return ret
	}
	return *o.Slug
}

// GetSlugOk returns a tuple with the Slug field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetSlugOk() (*string, bool) {
	if o == nil || IsNil(o.Slug) {
		return nil, false
	}

	return o.Slug, true
}

// HasSlug returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasSlug() bool {
	if o != nil && !IsNil(o.Slug) {
		return true
	}

	return false
}

// SetSlug gets a reference to the given string and assigns it to the Slug field.
func (o *FederationIdentityProvider) SetSlug(v string) {
	o.Slug = &v
	o.NullFields = removeNullField(o.NullFields, "Slug")
}

// SetSlugNil sets Slug to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetSlugNil() {
	o.Slug = nil
	o.NullFields = addNullField(o.NullFields, "Slug")
}

// GetSsoDebugEnabled returns the SsoDebugEnabled field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetSsoDebugEnabled() bool {
	if o == nil || IsNil(o.SsoDebugEnabled) {
		var ret bool
		return ret
	}
	return *o.SsoDebugEnabled
}

// GetSsoDebugEnabledOk returns a tuple with the SsoDebugEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetSsoDebugEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.SsoDebugEnabled) {
		return nil, false
	}

	return o.SsoDebugEnabled, true
}

// HasSsoDebugEnabled returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasSsoDebugEnabled() bool {
	if o != nil && !IsNil(o.SsoDebugEnabled) {
		return true
	}

	return false
}

// SetSsoDebugEnabled gets a reference to the given bool and assigns it to the SsoDebugEnabled field.
func (o *FederationIdentityProvider) SetSsoDebugEnabled(v bool) {
	o.SsoDebugEnabled = &v
	o.NullFields = removeNullField(o.NullFields, "SsoDebugEnabled")
}

// SetSsoDebugEnabledNil sets SsoDebugEnabled to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetSsoDebugEnabledNil() {
	o.SsoDebugEnabled = nil
	o.NullFields = addNullField(o.NullFields, "SsoDebugEnabled")
}

// GetSsoUrl returns the SsoUrl field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetSsoUrl() string {
	if o == nil || IsNil(o.SsoUrl) {
		var ret string
		return ret
	}
	return *o.SsoUrl
}

// GetSsoUrlOk returns a tuple with the SsoUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetSsoUrlOk() (*string, bool) {
	if o == nil || IsNil(o.SsoUrl) {
		return nil, false
	}

	return o.SsoUrl, true
}

// HasSsoUrl returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasSsoUrl() bool {
	if o != nil && !IsNil(o.SsoUrl) {
		return true
	}

	return false
}

// SetSsoUrl gets a reference to the given string and assigns it to the SsoUrl field.
func (o *FederationIdentityProvider) SetSsoUrl(v string) {
	o.SsoUrl = &v
	o.NullFields = removeNullField(o.NullFields, "SsoUrl")
}

// SetSsoUrlNil sets SsoUrl to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetSsoUrlNil() {
	o.SsoUrl = nil
	o.NullFields = addNullField(o.NullFields, "SsoUrl")
}

// GetStatus returns the Status field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetStatus() string {
	if o == nil || IsNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetStatusOk() (*string, bool) {
	if o == nil || IsNil(o.Status) {
		return nil, false
	}

	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasStatus() bool {
	if o != nil && !IsNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *FederationIdentityProvider) SetStatus(v string) {
	o.Status = &v
	o.NullFields = removeNullField(o.NullFields, "Status")
}

// SetStatusNil sets Status to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetStatusNil() {
	o.Status = nil
	o.NullFields = addNullField(o.NullFields, "Status")
}

// GetAudience returns the Audience field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetAudience() string {
	if o == nil || IsNil(o.Audience) {
		var ret string
		return ret
	}
	return *o.Audience
}

// GetAudienceOk returns a tuple with the Audience field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetAudienceOk() (*string, bool) {
	if o == nil || IsNil(o.Audience) {
		return nil, false
	}

	return o.Audience, true
}

// HasAudience returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasAudience() bool {
	if o != nil && !IsNil(o.Audience) {
		return true
	}

	return false
}

// SetAudience gets a reference to the given string and assigns it to the Audience field.
func (o *FederationIdentityProvider) SetAudience(v string) {
	o.Audience = &v
	o.NullFields = removeNullField(o.NullFields, "Audience")
}

// SetAudienceNil sets Audience to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetAudienceNil() {
	o.Audience = nil
	o.NullFields = addNullField(o.NullFields, "Audience")
}

// GetAuthorizationType returns the AuthorizationType field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetAuthorizationType() string {
	if o == nil || IsNil(o.AuthorizationType) {
		var ret string
		return ret
	}
	return *o.AuthorizationType
}

// GetAuthorizationTypeOk returns a tuple with the AuthorizationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetAuthorizationTypeOk() (*string, bool) {
	if o == nil || IsNil(o.AuthorizationType) {
		return nil, false
	}

	return o.AuthorizationType, true
}

// HasAuthorizationType returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasAuthorizationType() bool {
	if o != nil && !IsNil(o.AuthorizationType) {
		return true
	}

	return false
}

// SetAuthorizationType gets a reference to the given string and assigns it to the AuthorizationType field.
func (o *FederationIdentityProvider) SetAuthorizationType(v string) {
	o.AuthorizationType = &v
	o.NullFields = removeNullField(o.NullFields, "AuthorizationType")
}

// SetAuthorizationTypeNil sets AuthorizationType to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetAuthorizationTypeNil() {
	o.AuthorizationType = nil
	o.NullFields = addNullField(o.NullFields, "AuthorizationType")
}

// GetClientId returns the ClientId field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetClientId() string {
	if o == nil || IsNil(o.ClientId) {
		var ret string
		return ret
	}
	return *o.ClientId
}

// GetClientIdOk returns a tuple with the ClientId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetClientIdOk() (*string, bool) {
	if o == nil || IsNil(o.ClientId) {
		return nil, false
	}

	return o.ClientId, true
}

// HasClientId returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasClientId() bool {
	if o != nil && !IsNil(o.ClientId) {
		return true
	}

	return false
}

// SetClientId gets a reference to the given string and assigns it to the ClientId field.
func (o *FederationIdentityProvider) SetClientId(v string) {
	o.ClientId = &v
	o.NullFields = removeNullField(o.NullFields, "ClientId")
}

// SetClientIdNil sets ClientId to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetClientIdNil() {
	o.ClientId = nil
	o.NullFields = addNullField(o.NullFields, "ClientId")
}

// GetGroupsClaim returns the GroupsClaim field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetGroupsClaim() string {
	if o == nil || IsNil(o.GroupsClaim) {
		var ret string
		return ret
	}
	return *o.GroupsClaim
}

// GetGroupsClaimOk returns a tuple with the GroupsClaim field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetGroupsClaimOk() (*string, bool) {
	if o == nil || IsNil(o.GroupsClaim) {
		return nil, false
	}

	return o.GroupsClaim, true
}

// HasGroupsClaim returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasGroupsClaim() bool {
	if o != nil && !IsNil(o.GroupsClaim) {
		return true
	}

	return false
}

// SetGroupsClaim gets a reference to the given string and assigns it to the GroupsClaim field.
func (o *FederationIdentityProvider) SetGroupsClaim(v string) {
	o.GroupsClaim = &v
	o.NullFields = removeNullField(o.NullFields, "GroupsClaim")
}

// SetGroupsClaimNil sets GroupsClaim to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetGroupsClaimNil() {
	o.GroupsClaim = nil
	o.NullFields = addNullField(o.NullFields, "GroupsClaim")
}

// GetRequestedScopes returns the RequestedScopes field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetRequestedScopes() []string {
	if o == nil || IsNil(o.RequestedScopes) {
		var ret []string
		return ret
	}
	return *o.RequestedScopes
}

// GetRequestedScopesOk returns a tuple with the RequestedScopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetRequestedScopesOk() (*[]string, bool) {
	if o == nil || IsNil(o.RequestedScopes) {
		return nil, false
	}

	return o.RequestedScopes, true
}

// HasRequestedScopes returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasRequestedScopes() bool {
	if o != nil && !IsNil(o.RequestedScopes) {
		return true
	}

	return false
}

// SetRequestedScopes gets a reference to the given []string and assigns it to the RequestedScopes field.
func (o *FederationIdentityProvider) SetRequestedScopes(v []string) {
	o.RequestedScopes = &v
	o.NullFields = removeNullField(o.NullFields, "RequestedScopes")
}

// SetRequestedScopesNil sets RequestedScopes to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetRequestedScopesNil() {
	o.RequestedScopes = nil
	o.NullFields = addNullField(o.NullFields, "RequestedScopes")
}

// GetUserClaim returns the UserClaim field value if set, zero value otherwise
func (o *FederationIdentityProvider) GetUserClaim() string {
	if o == nil || IsNil(o.UserClaim) {
		var ret string
		return ret
	}
	return *o.UserClaim
}

// GetUserClaimOk returns a tuple with the UserClaim field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FederationIdentityProvider) GetUserClaimOk() (*string, bool) {
	if o == nil || IsNil(o.UserClaim) {
		return nil, false
	}

	return o.UserClaim, true
}

// HasUserClaim returns a boolean if a field has been set.
func (o *FederationIdentityProvider) HasUserClaim() bool {
	if o != nil && !IsNil(o.UserClaim) {
		return true
	}

	return false
}

// SetUserClaim gets a reference to the given string and assigns it to the UserClaim field.
func (o *FederationIdentityProvider) SetUserClaim(v string) {
	o.UserClaim = &v
	o.NullFields = removeNullField(o.NullFields, "UserClaim")
}

// SetUserClaimNil sets UserClaim to an explicit JSON null when marshaled.
func (o *FederationIdentityProvider) SetUserClaimNil() {
	o.UserClaim = nil
	o.NullFields = addNullField(o.NullFields, "UserClaim")
}
