# StreamsPrivateLinkConnection

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID of the Private Link connection. | [optional] [readonly] 
**Arn** | Pointer to **string** | Amazon Resource Name (ARN). Required for AWS Provider and MSK vendor. | [optional] 
**AuthenticationScheme** | Pointer to **string** | Authentication mechanism to use with this private networking connection. Possible values are &#x60;TLS&#x60;, &#x60;SASL_SCRAM&#x60;, and &#x60;IAM&#x60;. | [optional] 
**AzureResourceIds** | Pointer to **[]string** | Azure Resource IDs of each availability zone for the Azure Confluent cluster. | [optional] 
**DnsDomain** | Pointer to **string** | The domain hostname. Required for the following provider and vendor combinations: - AWS provider with CONFLUENT vendor. - AZURE provider with EVENTHUB or CONFLUENT vendor. | [optional] 
**DnsSubDomain** | Pointer to **[]string** | Sub-Domain name of Confluent cluster. These are typically your availability zones. Required for AWS Provider and CONFLUENT vendor, if your AWS CONFLUENT cluster doesn&#39;t use subdomains, you must set this to the empty array []. | [optional] 
**ErrorMessage** | Pointer to **string** | Error message if the state is FAILED. | [optional] [readonly] 
**GcpConnectionIds** | Pointer to **[]string** | List of GCP Private Service Connect connection IDs. | [optional] 
**GcpServiceAttachmentUris** | Pointer to **[]string** | Service Attachment URIs of each availability zone for the GCP Confluent cluster. | [optional] 
**InterfaceEndpointId** | Pointer to **string** | Interface endpoint ID that is created from the service endpoint ID provided. | [optional] [readonly] 
**InterfaceEndpointName** | Pointer to **string** | Interface endpoint name that is created from the service endpoint ID provided. | [optional] [readonly] 
**Links** | Pointer to [**[]Link**](Link.md) | List of one or more Uniform Resource Locators (URLs) that point to API sub-resources, related API resources, or both. RFC 5988 outlines these relationships. | [optional] [readonly] 
**Provider** | **string** | Cloud provider where the private endpoint&#39;s target resource is deployed. Valid values are AWS, AZURE, and GCP. | 
**ProviderAccountId** | Pointer to **string** | Account ID from the cloud provider. | [optional] [readonly] 
**Region** | Pointer to **string** | The region of the Provider’s cluster. See [AWS](https://www.mongodb.com/docs/atlas/reference/amazon-aws/#stream-processing-workspaces), [AZURE](https://www.mongodb.com/docs/atlas/reference/microsoft-azure/#stream-processing-workspaces), and [GCP](https://www.mongodb.com/docs/atlas/reference/google-gcp/#stream-processing-workspaces) supported regions. | [optional] 
**ServiceEndpointId** | Pointer to **string** | For AZURE EVENTHUB, this is the [namespace endpoint ID](https://learn.microsoft.com/en-us/rest/api/eventhub/namespaces/get). For AWS CONFLUENT cluster, this is the [VPC Endpoint service name](https://docs.confluent.io/cloud/current/networking/private-links/aws-privatelink.html). | [optional] 
**State** | Pointer to **string** | State the connection is in. | [optional] [readonly] 
**Vendor** | Pointer to **string** | Vendor that manages the cloud service. The list of supported vendor values is: - AWS -- &#x60;MSK&#x60; for AWS MSK Kafka clusters -- &#x60;CONFLUENT&#x60; for Confluent Kafka clusters on AWS -- &#x60;KINESIS&#x60; for AWS Kinesis Data Streams -- &#x60;S3&#x60; for AWS S3 -- &#x60;LAMBDA&#x60; for AWS Lambda  - Azure -- &#x60;EVENTHUB&#x60; for Azure EventHub. -- &#x60;CONFLUENT&#x60; for Confluent Kafka clusters on Azure -- &#x60;AZURE_BLOB_STORAGE&#x60; for Azure Blob Storage  - GCP -- &#x60;CONFLUENT&#x60; for Confluent Kafka clusters on GCP -- &#x60;PUBSUB&#x60; for Google Cloud Pub/Sub  **NOTE** Omitting the vendor field will default to using the GENERIC vendor. | [optional] 

## Methods

### NewStreamsPrivateLinkConnection

`func NewStreamsPrivateLinkConnection(provider string, ) *StreamsPrivateLinkConnection`

NewStreamsPrivateLinkConnection instantiates a new StreamsPrivateLinkConnection object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStreamsPrivateLinkConnectionWithDefaults

`func NewStreamsPrivateLinkConnectionWithDefaults() *StreamsPrivateLinkConnection`

NewStreamsPrivateLinkConnectionWithDefaults instantiates a new StreamsPrivateLinkConnection object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *StreamsPrivateLinkConnection) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *StreamsPrivateLinkConnection) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *StreamsPrivateLinkConnection) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *StreamsPrivateLinkConnection) HasId() bool`

HasId returns a boolean if a field has been set.

### SetIdNil

`func (o *StreamsPrivateLinkConnection) SetIdNil()`

SetIdNil sets Id to an explicit JSON null when marshaled, overriding any value previously set with SetId. Calling SetId again clears the null override.

### GetArn

`func (o *StreamsPrivateLinkConnection) GetArn() string`

GetArn returns the Arn field if non-nil, zero value otherwise.

### GetArnOk

`func (o *StreamsPrivateLinkConnection) GetArnOk() (*string, bool)`

GetArnOk returns a tuple with the Arn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArn

`func (o *StreamsPrivateLinkConnection) SetArn(v string)`

SetArn sets Arn field to given value.

### HasArn

`func (o *StreamsPrivateLinkConnection) HasArn() bool`

HasArn returns a boolean if a field has been set.

### SetArnNil

`func (o *StreamsPrivateLinkConnection) SetArnNil()`

SetArnNil sets Arn to an explicit JSON null when marshaled, overriding any value previously set with SetArn. Calling SetArn again clears the null override.

### GetAuthenticationScheme

`func (o *StreamsPrivateLinkConnection) GetAuthenticationScheme() string`

GetAuthenticationScheme returns the AuthenticationScheme field if non-nil, zero value otherwise.

### GetAuthenticationSchemeOk

`func (o *StreamsPrivateLinkConnection) GetAuthenticationSchemeOk() (*string, bool)`

GetAuthenticationSchemeOk returns a tuple with the AuthenticationScheme field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthenticationScheme

`func (o *StreamsPrivateLinkConnection) SetAuthenticationScheme(v string)`

SetAuthenticationScheme sets AuthenticationScheme field to given value.

### HasAuthenticationScheme

`func (o *StreamsPrivateLinkConnection) HasAuthenticationScheme() bool`

HasAuthenticationScheme returns a boolean if a field has been set.

### SetAuthenticationSchemeNil

`func (o *StreamsPrivateLinkConnection) SetAuthenticationSchemeNil()`

SetAuthenticationSchemeNil sets AuthenticationScheme to an explicit JSON null when marshaled, overriding any value previously set with SetAuthenticationScheme. Calling SetAuthenticationScheme again clears the null override.

### GetAzureResourceIds

`func (o *StreamsPrivateLinkConnection) GetAzureResourceIds() []string`

GetAzureResourceIds returns the AzureResourceIds field if non-nil, zero value otherwise.

### GetAzureResourceIdsOk

`func (o *StreamsPrivateLinkConnection) GetAzureResourceIdsOk() (*[]string, bool)`

GetAzureResourceIdsOk returns a tuple with the AzureResourceIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureResourceIds

`func (o *StreamsPrivateLinkConnection) SetAzureResourceIds(v []string)`

SetAzureResourceIds sets AzureResourceIds field to given value.

### HasAzureResourceIds

`func (o *StreamsPrivateLinkConnection) HasAzureResourceIds() bool`

HasAzureResourceIds returns a boolean if a field has been set.

### SetAzureResourceIdsNil

`func (o *StreamsPrivateLinkConnection) SetAzureResourceIdsNil()`

SetAzureResourceIdsNil sets AzureResourceIds to an explicit JSON null when marshaled, overriding any value previously set with SetAzureResourceIds. Calling SetAzureResourceIds again clears the null override.

### GetDnsDomain

`func (o *StreamsPrivateLinkConnection) GetDnsDomain() string`

GetDnsDomain returns the DnsDomain field if non-nil, zero value otherwise.

### GetDnsDomainOk

`func (o *StreamsPrivateLinkConnection) GetDnsDomainOk() (*string, bool)`

GetDnsDomainOk returns a tuple with the DnsDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsDomain

`func (o *StreamsPrivateLinkConnection) SetDnsDomain(v string)`

SetDnsDomain sets DnsDomain field to given value.

### HasDnsDomain

`func (o *StreamsPrivateLinkConnection) HasDnsDomain() bool`

HasDnsDomain returns a boolean if a field has been set.

### SetDnsDomainNil

`func (o *StreamsPrivateLinkConnection) SetDnsDomainNil()`

SetDnsDomainNil sets DnsDomain to an explicit JSON null when marshaled, overriding any value previously set with SetDnsDomain. Calling SetDnsDomain again clears the null override.

### GetDnsSubDomain

`func (o *StreamsPrivateLinkConnection) GetDnsSubDomain() []string`

GetDnsSubDomain returns the DnsSubDomain field if non-nil, zero value otherwise.

### GetDnsSubDomainOk

`func (o *StreamsPrivateLinkConnection) GetDnsSubDomainOk() (*[]string, bool)`

GetDnsSubDomainOk returns a tuple with the DnsSubDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsSubDomain

`func (o *StreamsPrivateLinkConnection) SetDnsSubDomain(v []string)`

SetDnsSubDomain sets DnsSubDomain field to given value.

### HasDnsSubDomain

`func (o *StreamsPrivateLinkConnection) HasDnsSubDomain() bool`

HasDnsSubDomain returns a boolean if a field has been set.

### SetDnsSubDomainNil

`func (o *StreamsPrivateLinkConnection) SetDnsSubDomainNil()`

SetDnsSubDomainNil sets DnsSubDomain to an explicit JSON null when marshaled, overriding any value previously set with SetDnsSubDomain. Calling SetDnsSubDomain again clears the null override.

### GetErrorMessage

`func (o *StreamsPrivateLinkConnection) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *StreamsPrivateLinkConnection) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *StreamsPrivateLinkConnection) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *StreamsPrivateLinkConnection) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.

### SetErrorMessageNil

`func (o *StreamsPrivateLinkConnection) SetErrorMessageNil()`

SetErrorMessageNil sets ErrorMessage to an explicit JSON null when marshaled, overriding any value previously set with SetErrorMessage. Calling SetErrorMessage again clears the null override.

### GetGcpConnectionIds

`func (o *StreamsPrivateLinkConnection) GetGcpConnectionIds() []string`

GetGcpConnectionIds returns the GcpConnectionIds field if non-nil, zero value otherwise.

### GetGcpConnectionIdsOk

`func (o *StreamsPrivateLinkConnection) GetGcpConnectionIdsOk() (*[]string, bool)`

GetGcpConnectionIdsOk returns a tuple with the GcpConnectionIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpConnectionIds

`func (o *StreamsPrivateLinkConnection) SetGcpConnectionIds(v []string)`

SetGcpConnectionIds sets GcpConnectionIds field to given value.

### HasGcpConnectionIds

`func (o *StreamsPrivateLinkConnection) HasGcpConnectionIds() bool`

HasGcpConnectionIds returns a boolean if a field has been set.

### SetGcpConnectionIdsNil

`func (o *StreamsPrivateLinkConnection) SetGcpConnectionIdsNil()`

SetGcpConnectionIdsNil sets GcpConnectionIds to an explicit JSON null when marshaled, overriding any value previously set with SetGcpConnectionIds. Calling SetGcpConnectionIds again clears the null override.

### GetGcpServiceAttachmentUris

`func (o *StreamsPrivateLinkConnection) GetGcpServiceAttachmentUris() []string`

GetGcpServiceAttachmentUris returns the GcpServiceAttachmentUris field if non-nil, zero value otherwise.

### GetGcpServiceAttachmentUrisOk

`func (o *StreamsPrivateLinkConnection) GetGcpServiceAttachmentUrisOk() (*[]string, bool)`

GetGcpServiceAttachmentUrisOk returns a tuple with the GcpServiceAttachmentUris field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGcpServiceAttachmentUris

`func (o *StreamsPrivateLinkConnection) SetGcpServiceAttachmentUris(v []string)`

SetGcpServiceAttachmentUris sets GcpServiceAttachmentUris field to given value.

### HasGcpServiceAttachmentUris

`func (o *StreamsPrivateLinkConnection) HasGcpServiceAttachmentUris() bool`

HasGcpServiceAttachmentUris returns a boolean if a field has been set.

### SetGcpServiceAttachmentUrisNil

`func (o *StreamsPrivateLinkConnection) SetGcpServiceAttachmentUrisNil()`

SetGcpServiceAttachmentUrisNil sets GcpServiceAttachmentUris to an explicit JSON null when marshaled, overriding any value previously set with SetGcpServiceAttachmentUris. Calling SetGcpServiceAttachmentUris again clears the null override.

### GetInterfaceEndpointId

`func (o *StreamsPrivateLinkConnection) GetInterfaceEndpointId() string`

GetInterfaceEndpointId returns the InterfaceEndpointId field if non-nil, zero value otherwise.

### GetInterfaceEndpointIdOk

`func (o *StreamsPrivateLinkConnection) GetInterfaceEndpointIdOk() (*string, bool)`

GetInterfaceEndpointIdOk returns a tuple with the InterfaceEndpointId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceEndpointId

`func (o *StreamsPrivateLinkConnection) SetInterfaceEndpointId(v string)`

SetInterfaceEndpointId sets InterfaceEndpointId field to given value.

### HasInterfaceEndpointId

`func (o *StreamsPrivateLinkConnection) HasInterfaceEndpointId() bool`

HasInterfaceEndpointId returns a boolean if a field has been set.

### SetInterfaceEndpointIdNil

`func (o *StreamsPrivateLinkConnection) SetInterfaceEndpointIdNil()`

SetInterfaceEndpointIdNil sets InterfaceEndpointId to an explicit JSON null when marshaled, overriding any value previously set with SetInterfaceEndpointId. Calling SetInterfaceEndpointId again clears the null override.

### GetInterfaceEndpointName

`func (o *StreamsPrivateLinkConnection) GetInterfaceEndpointName() string`

GetInterfaceEndpointName returns the InterfaceEndpointName field if non-nil, zero value otherwise.

### GetInterfaceEndpointNameOk

`func (o *StreamsPrivateLinkConnection) GetInterfaceEndpointNameOk() (*string, bool)`

GetInterfaceEndpointNameOk returns a tuple with the InterfaceEndpointName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceEndpointName

`func (o *StreamsPrivateLinkConnection) SetInterfaceEndpointName(v string)`

SetInterfaceEndpointName sets InterfaceEndpointName field to given value.

### HasInterfaceEndpointName

`func (o *StreamsPrivateLinkConnection) HasInterfaceEndpointName() bool`

HasInterfaceEndpointName returns a boolean if a field has been set.

### SetInterfaceEndpointNameNil

`func (o *StreamsPrivateLinkConnection) SetInterfaceEndpointNameNil()`

SetInterfaceEndpointNameNil sets InterfaceEndpointName to an explicit JSON null when marshaled, overriding any value previously set with SetInterfaceEndpointName. Calling SetInterfaceEndpointName again clears the null override.

### GetLinks

`func (o *StreamsPrivateLinkConnection) GetLinks() []Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *StreamsPrivateLinkConnection) GetLinksOk() (*[]Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *StreamsPrivateLinkConnection) SetLinks(v []Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *StreamsPrivateLinkConnection) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### SetLinksNil

`func (o *StreamsPrivateLinkConnection) SetLinksNil()`

SetLinksNil sets Links to an explicit JSON null when marshaled, overriding any value previously set with SetLinks. Calling SetLinks again clears the null override.

### GetProvider

`func (o *StreamsPrivateLinkConnection) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *StreamsPrivateLinkConnection) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *StreamsPrivateLinkConnection) SetProvider(v string)`

SetProvider sets Provider field to given value.

### GetProviderAccountId

`func (o *StreamsPrivateLinkConnection) GetProviderAccountId() string`

GetProviderAccountId returns the ProviderAccountId field if non-nil, zero value otherwise.

### GetProviderAccountIdOk

`func (o *StreamsPrivateLinkConnection) GetProviderAccountIdOk() (*string, bool)`

GetProviderAccountIdOk returns a tuple with the ProviderAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderAccountId

`func (o *StreamsPrivateLinkConnection) SetProviderAccountId(v string)`

SetProviderAccountId sets ProviderAccountId field to given value.

### HasProviderAccountId

`func (o *StreamsPrivateLinkConnection) HasProviderAccountId() bool`

HasProviderAccountId returns a boolean if a field has been set.

### SetProviderAccountIdNil

`func (o *StreamsPrivateLinkConnection) SetProviderAccountIdNil()`

SetProviderAccountIdNil sets ProviderAccountId to an explicit JSON null when marshaled, overriding any value previously set with SetProviderAccountId. Calling SetProviderAccountId again clears the null override.

### GetRegion

`func (o *StreamsPrivateLinkConnection) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *StreamsPrivateLinkConnection) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *StreamsPrivateLinkConnection) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *StreamsPrivateLinkConnection) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *StreamsPrivateLinkConnection) SetRegionNil()`

SetRegionNil sets Region to an explicit JSON null when marshaled, overriding any value previously set with SetRegion. Calling SetRegion again clears the null override.

### GetServiceEndpointId

`func (o *StreamsPrivateLinkConnection) GetServiceEndpointId() string`

GetServiceEndpointId returns the ServiceEndpointId field if non-nil, zero value otherwise.

### GetServiceEndpointIdOk

`func (o *StreamsPrivateLinkConnection) GetServiceEndpointIdOk() (*string, bool)`

GetServiceEndpointIdOk returns a tuple with the ServiceEndpointId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceEndpointId

`func (o *StreamsPrivateLinkConnection) SetServiceEndpointId(v string)`

SetServiceEndpointId sets ServiceEndpointId field to given value.

### HasServiceEndpointId

`func (o *StreamsPrivateLinkConnection) HasServiceEndpointId() bool`

HasServiceEndpointId returns a boolean if a field has been set.

### SetServiceEndpointIdNil

`func (o *StreamsPrivateLinkConnection) SetServiceEndpointIdNil()`

SetServiceEndpointIdNil sets ServiceEndpointId to an explicit JSON null when marshaled, overriding any value previously set with SetServiceEndpointId. Calling SetServiceEndpointId again clears the null override.

### GetState

`func (o *StreamsPrivateLinkConnection) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *StreamsPrivateLinkConnection) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *StreamsPrivateLinkConnection) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *StreamsPrivateLinkConnection) HasState() bool`

HasState returns a boolean if a field has been set.

### SetStateNil

`func (o *StreamsPrivateLinkConnection) SetStateNil()`

SetStateNil sets State to an explicit JSON null when marshaled, overriding any value previously set with SetState. Calling SetState again clears the null override.

### GetVendor

`func (o *StreamsPrivateLinkConnection) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *StreamsPrivateLinkConnection) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *StreamsPrivateLinkConnection) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *StreamsPrivateLinkConnection) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### SetVendorNil

`func (o *StreamsPrivateLinkConnection) SetVendorNil()`

SetVendorNil sets Vendor to an explicit JSON null when marshaled, overriding any value previously set with SetVendor. Calling SetVendor again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


