# AzureKeyVault

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AzureEnvironment** | Pointer to **string** | Azure environment in which your account credentials reside. Possible values are &#x60;AZURE&#x60;, &#x60;AZURE_CHINA&#x60;, and &#x60;AZURE_US_GOVERNMENT&#x60;. | [optional] 
**ClientID** | Pointer to **string** | Unique 36-hexadecimal character string that identifies an Azure application associated with your Azure Active Directory tenant. | [optional] 
**Enabled** | Pointer to **bool** | Flag that indicates whether someone enabled encryption at rest for the specified  project. To disable encryption at rest using customer key management and remove the configuration details, pass only this parameter with a value of &#x60;false&#x60;. | [optional] 
**KeyIdentifier** | Pointer to **string** | Web address with a unique key that identifies for your Azure Key Vault. | [optional] 
**KeyVaultName** | Pointer to **string** | Unique string that identifies the Azure Key Vault that contains your key. This field cannot be modified when you enable and set up private endpoint connections to your Azure Key Vault. | [optional] 
**RequirePrivateNetworking** | Pointer to **bool** | Enable connection to your Azure Key Vault over private networking. | [optional] 
**ResourceGroupName** | Pointer to **string** | Name of the Azure resource group that contains your Azure Key Vault. This field cannot be modified when you enable and set up private endpoint connections to your Azure Key Vault. | [optional] 
**RoleId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the Azure Service Principal that MongoDB Cloud uses to access the Azure Key Vault. | [optional] 
**Secret** | Pointer to **string** | Private data that you need secured and that belongs to the specified Azure Key Vault (AKV) tenant (&#x60;azureKeyVault.tenantID&#x60;). This data can include any type of sensitive data such as passwords, database connection strings, API keys, and the like. AKV stores this information as encrypted binary data. | [optional] 
**SubscriptionID** | Pointer to **string** | Unique 36-hexadecimal character string that identifies your Azure subscription. This field cannot be modified when you enable and set up private endpoint connections to your Azure Key Vault. | [optional] 
**TenantID** | Pointer to **string** | Unique 36-hexadecimal character string that identifies the Azure Active Directory tenant within your Azure subscription. | [optional] 
**Valid** | Pointer to **bool** | Flag that indicates whether the Azure encryption key can encrypt and decrypt data. | [optional] [readonly] 

## Methods

### NewAzureKeyVault

`func NewAzureKeyVault() *AzureKeyVault`

NewAzureKeyVault instantiates a new AzureKeyVault object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureKeyVaultWithDefaults

`func NewAzureKeyVaultWithDefaults() *AzureKeyVault`

NewAzureKeyVaultWithDefaults instantiates a new AzureKeyVault object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAzureEnvironment

`func (o *AzureKeyVault) GetAzureEnvironment() string`

GetAzureEnvironment returns the AzureEnvironment field if non-nil, zero value otherwise.

### GetAzureEnvironmentOk

`func (o *AzureKeyVault) GetAzureEnvironmentOk() (*string, bool)`

GetAzureEnvironmentOk returns a tuple with the AzureEnvironment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureEnvironment

`func (o *AzureKeyVault) SetAzureEnvironment(v string)`

SetAzureEnvironment sets AzureEnvironment field to given value.

### HasAzureEnvironment

`func (o *AzureKeyVault) HasAzureEnvironment() bool`

HasAzureEnvironment returns a boolean if a field has been set.

### SetAzureEnvironmentNil

`func (o *AzureKeyVault) SetAzureEnvironmentNil()`

SetAzureEnvironmentNil sets AzureEnvironment to an explicit JSON null when marshaled, overriding any value previously set with SetAzureEnvironment. Calling SetAzureEnvironment again clears the null override.

### GetClientID

`func (o *AzureKeyVault) GetClientID() string`

GetClientID returns the ClientID field if non-nil, zero value otherwise.

### GetClientIDOk

`func (o *AzureKeyVault) GetClientIDOk() (*string, bool)`

GetClientIDOk returns a tuple with the ClientID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientID

`func (o *AzureKeyVault) SetClientID(v string)`

SetClientID sets ClientID field to given value.

### HasClientID

`func (o *AzureKeyVault) HasClientID() bool`

HasClientID returns a boolean if a field has been set.

### SetClientIDNil

`func (o *AzureKeyVault) SetClientIDNil()`

SetClientIDNil sets ClientID to an explicit JSON null when marshaled, overriding any value previously set with SetClientID. Calling SetClientID again clears the null override.

### GetEnabled

`func (o *AzureKeyVault) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *AzureKeyVault) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *AzureKeyVault) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *AzureKeyVault) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### SetEnabledNil

`func (o *AzureKeyVault) SetEnabledNil()`

SetEnabledNil sets Enabled to an explicit JSON null when marshaled, overriding any value previously set with SetEnabled. Calling SetEnabled again clears the null override.

### GetKeyIdentifier

`func (o *AzureKeyVault) GetKeyIdentifier() string`

GetKeyIdentifier returns the KeyIdentifier field if non-nil, zero value otherwise.

### GetKeyIdentifierOk

`func (o *AzureKeyVault) GetKeyIdentifierOk() (*string, bool)`

GetKeyIdentifierOk returns a tuple with the KeyIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyIdentifier

`func (o *AzureKeyVault) SetKeyIdentifier(v string)`

SetKeyIdentifier sets KeyIdentifier field to given value.

### HasKeyIdentifier

`func (o *AzureKeyVault) HasKeyIdentifier() bool`

HasKeyIdentifier returns a boolean if a field has been set.

### SetKeyIdentifierNil

`func (o *AzureKeyVault) SetKeyIdentifierNil()`

SetKeyIdentifierNil sets KeyIdentifier to an explicit JSON null when marshaled, overriding any value previously set with SetKeyIdentifier. Calling SetKeyIdentifier again clears the null override.

### GetKeyVaultName

`func (o *AzureKeyVault) GetKeyVaultName() string`

GetKeyVaultName returns the KeyVaultName field if non-nil, zero value otherwise.

### GetKeyVaultNameOk

`func (o *AzureKeyVault) GetKeyVaultNameOk() (*string, bool)`

GetKeyVaultNameOk returns a tuple with the KeyVaultName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyVaultName

`func (o *AzureKeyVault) SetKeyVaultName(v string)`

SetKeyVaultName sets KeyVaultName field to given value.

### HasKeyVaultName

`func (o *AzureKeyVault) HasKeyVaultName() bool`

HasKeyVaultName returns a boolean if a field has been set.

### SetKeyVaultNameNil

`func (o *AzureKeyVault) SetKeyVaultNameNil()`

SetKeyVaultNameNil sets KeyVaultName to an explicit JSON null when marshaled, overriding any value previously set with SetKeyVaultName. Calling SetKeyVaultName again clears the null override.

### GetRequirePrivateNetworking

`func (o *AzureKeyVault) GetRequirePrivateNetworking() bool`

GetRequirePrivateNetworking returns the RequirePrivateNetworking field if non-nil, zero value otherwise.

### GetRequirePrivateNetworkingOk

`func (o *AzureKeyVault) GetRequirePrivateNetworkingOk() (*bool, bool)`

GetRequirePrivateNetworkingOk returns a tuple with the RequirePrivateNetworking field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequirePrivateNetworking

`func (o *AzureKeyVault) SetRequirePrivateNetworking(v bool)`

SetRequirePrivateNetworking sets RequirePrivateNetworking field to given value.

### HasRequirePrivateNetworking

`func (o *AzureKeyVault) HasRequirePrivateNetworking() bool`

HasRequirePrivateNetworking returns a boolean if a field has been set.

### SetRequirePrivateNetworkingNil

`func (o *AzureKeyVault) SetRequirePrivateNetworkingNil()`

SetRequirePrivateNetworkingNil sets RequirePrivateNetworking to an explicit JSON null when marshaled, overriding any value previously set with SetRequirePrivateNetworking. Calling SetRequirePrivateNetworking again clears the null override.

### GetResourceGroupName

`func (o *AzureKeyVault) GetResourceGroupName() string`

GetResourceGroupName returns the ResourceGroupName field if non-nil, zero value otherwise.

### GetResourceGroupNameOk

`func (o *AzureKeyVault) GetResourceGroupNameOk() (*string, bool)`

GetResourceGroupNameOk returns a tuple with the ResourceGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceGroupName

`func (o *AzureKeyVault) SetResourceGroupName(v string)`

SetResourceGroupName sets ResourceGroupName field to given value.

### HasResourceGroupName

`func (o *AzureKeyVault) HasResourceGroupName() bool`

HasResourceGroupName returns a boolean if a field has been set.

### SetResourceGroupNameNil

`func (o *AzureKeyVault) SetResourceGroupNameNil()`

SetResourceGroupNameNil sets ResourceGroupName to an explicit JSON null when marshaled, overriding any value previously set with SetResourceGroupName. Calling SetResourceGroupName again clears the null override.

### GetRoleId

`func (o *AzureKeyVault) GetRoleId() string`

GetRoleId returns the RoleId field if non-nil, zero value otherwise.

### GetRoleIdOk

`func (o *AzureKeyVault) GetRoleIdOk() (*string, bool)`

GetRoleIdOk returns a tuple with the RoleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleId

`func (o *AzureKeyVault) SetRoleId(v string)`

SetRoleId sets RoleId field to given value.

### HasRoleId

`func (o *AzureKeyVault) HasRoleId() bool`

HasRoleId returns a boolean if a field has been set.

### SetRoleIdNil

`func (o *AzureKeyVault) SetRoleIdNil()`

SetRoleIdNil sets RoleId to an explicit JSON null when marshaled, overriding any value previously set with SetRoleId. Calling SetRoleId again clears the null override.

### GetSecret

`func (o *AzureKeyVault) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *AzureKeyVault) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *AzureKeyVault) SetSecret(v string)`

SetSecret sets Secret field to given value.

### HasSecret

`func (o *AzureKeyVault) HasSecret() bool`

HasSecret returns a boolean if a field has been set.

### SetSecretNil

`func (o *AzureKeyVault) SetSecretNil()`

SetSecretNil sets Secret to an explicit JSON null when marshaled, overriding any value previously set with SetSecret. Calling SetSecret again clears the null override.

### GetSubscriptionID

`func (o *AzureKeyVault) GetSubscriptionID() string`

GetSubscriptionID returns the SubscriptionID field if non-nil, zero value otherwise.

### GetSubscriptionIDOk

`func (o *AzureKeyVault) GetSubscriptionIDOk() (*string, bool)`

GetSubscriptionIDOk returns a tuple with the SubscriptionID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionID

`func (o *AzureKeyVault) SetSubscriptionID(v string)`

SetSubscriptionID sets SubscriptionID field to given value.

### HasSubscriptionID

`func (o *AzureKeyVault) HasSubscriptionID() bool`

HasSubscriptionID returns a boolean if a field has been set.

### SetSubscriptionIDNil

`func (o *AzureKeyVault) SetSubscriptionIDNil()`

SetSubscriptionIDNil sets SubscriptionID to an explicit JSON null when marshaled, overriding any value previously set with SetSubscriptionID. Calling SetSubscriptionID again clears the null override.

### GetTenantID

`func (o *AzureKeyVault) GetTenantID() string`

GetTenantID returns the TenantID field if non-nil, zero value otherwise.

### GetTenantIDOk

`func (o *AzureKeyVault) GetTenantIDOk() (*string, bool)`

GetTenantIDOk returns a tuple with the TenantID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenantID

`func (o *AzureKeyVault) SetTenantID(v string)`

SetTenantID sets TenantID field to given value.

### HasTenantID

`func (o *AzureKeyVault) HasTenantID() bool`

HasTenantID returns a boolean if a field has been set.

### SetTenantIDNil

`func (o *AzureKeyVault) SetTenantIDNil()`

SetTenantIDNil sets TenantID to an explicit JSON null when marshaled, overriding any value previously set with SetTenantID. Calling SetTenantID again clears the null override.

### GetValid

`func (o *AzureKeyVault) GetValid() bool`

GetValid returns the Valid field if non-nil, zero value otherwise.

### GetValidOk

`func (o *AzureKeyVault) GetValidOk() (*bool, bool)`

GetValidOk returns a tuple with the Valid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValid

`func (o *AzureKeyVault) SetValid(v bool)`

SetValid sets Valid field to given value.

### HasValid

`func (o *AzureKeyVault) HasValid() bool`

HasValid returns a boolean if a field has been set.

### SetValidNil

`func (o *AzureKeyVault) SetValidNil()`

SetValidNil sets Valid to an explicit JSON null when marshaled, overriding any value previously set with SetValid. Calling SetValid again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


