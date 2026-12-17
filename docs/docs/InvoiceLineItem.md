# InvoiceLineItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CloudProvider** | Pointer to **string** | Code identifying the cloud provider this line item&#39;s usage is attributed to. Values map as follows: AWS is Amazon Web Services, GCP is Google Cloud, AZURE is Microsoft Azure, and ATLAS is other Atlas usage not tied to a specific cloud provider. Possible values are &#x60;AWS&#x60;, &#x60;GCP&#x60;, &#x60;AZURE&#x60;, and &#x60;ATLAS&#x60;. | [optional] [readonly] 
**ClusterName** | Pointer to **string** | Human-readable label that identifies the cluster that incurred the charge. | [optional] [readonly] 
**Created** | Pointer to **time.Time** | Date and time when MongoDB Cloud created this line item. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**DiscountCents** | Pointer to **int64** | Sum by which MongoDB discounted this line item. MongoDB Cloud expresses this value in cents (100ths of one US Dollar). The resource returns this parameter when a discount applies. | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | Date and time when when MongoDB Cloud finished charging for this line item. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**GroupId** | Pointer to **string** | Unique 24-hexadecimal digit string that identifies the project associated to this line item. | [optional] [readonly] 
**GroupName** | Pointer to **string** | Human-readable label that identifies the project. | [optional] 
**Note** | Pointer to **string** | Comment that applies to this line item. | [optional] [readonly] 
**PercentDiscount** | Pointer to **float32** | Percentage by which MongoDB discounted this line item. The resource returns this parameter when a discount applies. | [optional] [readonly] 
**Quantity** | Pointer to **float64** | Number of units included for the line item. These can be expressions of storage (GB), time (hours), or other units. | [optional] [readonly] 
**Sku** | Pointer to **string** | Human-readable description of the service that this line item provided. This Stock Keeping Unit (SKU) could be the instance type, a support charge, advanced security, or another service. | [optional] [readonly] 
**StartDate** | Pointer to **time.Time** | Date and time when MongoDB Cloud began charging for this line item. This parameter expresses its value in the ISO 8601 timestamp format in UTC. | [optional] [readonly] 
**StitchAppName** | Pointer to **string** | Human-readable label that identifies the Atlas App Services application associated with this line item. | [optional] [readonly] 
**Tags** | Pointer to **map[string][]string** | A map of key-value pairs corresponding to the tags associated with the line item resource. | [optional] [readonly] 
**TierLowerBound** | Pointer to **float64** | Lower bound for usage amount range in current SKU tier.   **NOTE**: &#x60;lineItems[n].tierLowerBound&#x60; appears only if your &#x60;lineItems[n].sku&#x60; is tiered. | [optional] [readonly] 
**TierUpperBound** | Pointer to **float64** | Upper bound for usage amount range in current SKU tier.   **NOTE**: &#x60;lineItems[n].tierUpperBound&#x60; appears only if your &#x60;lineItems[n].sku&#x60; is tiered. | [optional] [readonly] 
**TotalPriceCents** | Pointer to **int64** | Sum of the cost set for this line item. MongoDB Cloud expresses this value in cents (100ths of one US Dollar) and calculates this value as &#x60;unitPriceDollars&#x60; * &#x60;quantity&#x60; * 100. | [optional] [readonly] 
**Unit** | Pointer to **string** | Element used to express what **quantity** this line item measures. This value can be elements of time, storage capacity, and the like. | [optional] [readonly] 
**UnitPriceDollars** | Pointer to **float64** | Value per **unit** for this line item expressed in US Dollars. | [optional] [readonly] 

## Methods

### NewInvoiceLineItem

`func NewInvoiceLineItem() *InvoiceLineItem`

NewInvoiceLineItem instantiates a new InvoiceLineItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvoiceLineItemWithDefaults

`func NewInvoiceLineItemWithDefaults() *InvoiceLineItem`

NewInvoiceLineItemWithDefaults instantiates a new InvoiceLineItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCloudProvider

`func (o *InvoiceLineItem) GetCloudProvider() string`

GetCloudProvider returns the CloudProvider field if non-nil, zero value otherwise.

### GetCloudProviderOk

`func (o *InvoiceLineItem) GetCloudProviderOk() (*string, bool)`

GetCloudProviderOk returns a tuple with the CloudProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudProvider

`func (o *InvoiceLineItem) SetCloudProvider(v string)`

SetCloudProvider sets CloudProvider field to given value.

### HasCloudProvider

`func (o *InvoiceLineItem) HasCloudProvider() bool`

HasCloudProvider returns a boolean if a field has been set.

### SetCloudProviderNil

`func (o *InvoiceLineItem) SetCloudProviderNil()`

SetCloudProviderNil sets CloudProvider to an explicit JSON null when marshaled, overriding any value previously set with SetCloudProvider. Calling SetCloudProvider again clears the null override.

### GetClusterName

`func (o *InvoiceLineItem) GetClusterName() string`

GetClusterName returns the ClusterName field if non-nil, zero value otherwise.

### GetClusterNameOk

`func (o *InvoiceLineItem) GetClusterNameOk() (*string, bool)`

GetClusterNameOk returns a tuple with the ClusterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterName

`func (o *InvoiceLineItem) SetClusterName(v string)`

SetClusterName sets ClusterName field to given value.

### HasClusterName

`func (o *InvoiceLineItem) HasClusterName() bool`

HasClusterName returns a boolean if a field has been set.

### SetClusterNameNil

`func (o *InvoiceLineItem) SetClusterNameNil()`

SetClusterNameNil sets ClusterName to an explicit JSON null when marshaled, overriding any value previously set with SetClusterName. Calling SetClusterName again clears the null override.

### GetCreated

`func (o *InvoiceLineItem) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *InvoiceLineItem) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *InvoiceLineItem) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *InvoiceLineItem) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### SetCreatedNil

`func (o *InvoiceLineItem) SetCreatedNil()`

SetCreatedNil sets Created to an explicit JSON null when marshaled, overriding any value previously set with SetCreated. Calling SetCreated again clears the null override.

### GetDiscountCents

`func (o *InvoiceLineItem) GetDiscountCents() int64`

GetDiscountCents returns the DiscountCents field if non-nil, zero value otherwise.

### GetDiscountCentsOk

`func (o *InvoiceLineItem) GetDiscountCentsOk() (*int64, bool)`

GetDiscountCentsOk returns a tuple with the DiscountCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscountCents

`func (o *InvoiceLineItem) SetDiscountCents(v int64)`

SetDiscountCents sets DiscountCents field to given value.

### HasDiscountCents

`func (o *InvoiceLineItem) HasDiscountCents() bool`

HasDiscountCents returns a boolean if a field has been set.

### SetDiscountCentsNil

`func (o *InvoiceLineItem) SetDiscountCentsNil()`

SetDiscountCentsNil sets DiscountCents to an explicit JSON null when marshaled, overriding any value previously set with SetDiscountCents. Calling SetDiscountCents again clears the null override.

### GetEndDate

`func (o *InvoiceLineItem) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *InvoiceLineItem) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *InvoiceLineItem) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *InvoiceLineItem) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### SetEndDateNil

`func (o *InvoiceLineItem) SetEndDateNil()`

SetEndDateNil sets EndDate to an explicit JSON null when marshaled, overriding any value previously set with SetEndDate. Calling SetEndDate again clears the null override.

### GetGroupId

`func (o *InvoiceLineItem) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *InvoiceLineItem) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *InvoiceLineItem) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *InvoiceLineItem) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.

### SetGroupIdNil

`func (o *InvoiceLineItem) SetGroupIdNil()`

SetGroupIdNil sets GroupId to an explicit JSON null when marshaled, overriding any value previously set with SetGroupId. Calling SetGroupId again clears the null override.

### GetGroupName

`func (o *InvoiceLineItem) GetGroupName() string`

GetGroupName returns the GroupName field if non-nil, zero value otherwise.

### GetGroupNameOk

`func (o *InvoiceLineItem) GetGroupNameOk() (*string, bool)`

GetGroupNameOk returns a tuple with the GroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupName

`func (o *InvoiceLineItem) SetGroupName(v string)`

SetGroupName sets GroupName field to given value.

### HasGroupName

`func (o *InvoiceLineItem) HasGroupName() bool`

HasGroupName returns a boolean if a field has been set.

### SetGroupNameNil

`func (o *InvoiceLineItem) SetGroupNameNil()`

SetGroupNameNil sets GroupName to an explicit JSON null when marshaled, overriding any value previously set with SetGroupName. Calling SetGroupName again clears the null override.

### GetNote

`func (o *InvoiceLineItem) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *InvoiceLineItem) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *InvoiceLineItem) SetNote(v string)`

SetNote sets Note field to given value.

### HasNote

`func (o *InvoiceLineItem) HasNote() bool`

HasNote returns a boolean if a field has been set.

### SetNoteNil

`func (o *InvoiceLineItem) SetNoteNil()`

SetNoteNil sets Note to an explicit JSON null when marshaled, overriding any value previously set with SetNote. Calling SetNote again clears the null override.

### GetPercentDiscount

`func (o *InvoiceLineItem) GetPercentDiscount() float32`

GetPercentDiscount returns the PercentDiscount field if non-nil, zero value otherwise.

### GetPercentDiscountOk

`func (o *InvoiceLineItem) GetPercentDiscountOk() (*float32, bool)`

GetPercentDiscountOk returns a tuple with the PercentDiscount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentDiscount

`func (o *InvoiceLineItem) SetPercentDiscount(v float32)`

SetPercentDiscount sets PercentDiscount field to given value.

### HasPercentDiscount

`func (o *InvoiceLineItem) HasPercentDiscount() bool`

HasPercentDiscount returns a boolean if a field has been set.

### SetPercentDiscountNil

`func (o *InvoiceLineItem) SetPercentDiscountNil()`

SetPercentDiscountNil sets PercentDiscount to an explicit JSON null when marshaled, overriding any value previously set with SetPercentDiscount. Calling SetPercentDiscount again clears the null override.

### GetQuantity

`func (o *InvoiceLineItem) GetQuantity() float64`

GetQuantity returns the Quantity field if non-nil, zero value otherwise.

### GetQuantityOk

`func (o *InvoiceLineItem) GetQuantityOk() (*float64, bool)`

GetQuantityOk returns a tuple with the Quantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuantity

`func (o *InvoiceLineItem) SetQuantity(v float64)`

SetQuantity sets Quantity field to given value.

### HasQuantity

`func (o *InvoiceLineItem) HasQuantity() bool`

HasQuantity returns a boolean if a field has been set.

### SetQuantityNil

`func (o *InvoiceLineItem) SetQuantityNil()`

SetQuantityNil sets Quantity to an explicit JSON null when marshaled, overriding any value previously set with SetQuantity. Calling SetQuantity again clears the null override.

### GetSku

`func (o *InvoiceLineItem) GetSku() string`

GetSku returns the Sku field if non-nil, zero value otherwise.

### GetSkuOk

`func (o *InvoiceLineItem) GetSkuOk() (*string, bool)`

GetSkuOk returns a tuple with the Sku field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSku

`func (o *InvoiceLineItem) SetSku(v string)`

SetSku sets Sku field to given value.

### HasSku

`func (o *InvoiceLineItem) HasSku() bool`

HasSku returns a boolean if a field has been set.

### SetSkuNil

`func (o *InvoiceLineItem) SetSkuNil()`

SetSkuNil sets Sku to an explicit JSON null when marshaled, overriding any value previously set with SetSku. Calling SetSku again clears the null override.

### GetStartDate

`func (o *InvoiceLineItem) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *InvoiceLineItem) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *InvoiceLineItem) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *InvoiceLineItem) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.

### SetStartDateNil

`func (o *InvoiceLineItem) SetStartDateNil()`

SetStartDateNil sets StartDate to an explicit JSON null when marshaled, overriding any value previously set with SetStartDate. Calling SetStartDate again clears the null override.

### GetStitchAppName

`func (o *InvoiceLineItem) GetStitchAppName() string`

GetStitchAppName returns the StitchAppName field if non-nil, zero value otherwise.

### GetStitchAppNameOk

`func (o *InvoiceLineItem) GetStitchAppNameOk() (*string, bool)`

GetStitchAppNameOk returns a tuple with the StitchAppName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStitchAppName

`func (o *InvoiceLineItem) SetStitchAppName(v string)`

SetStitchAppName sets StitchAppName field to given value.

### HasStitchAppName

`func (o *InvoiceLineItem) HasStitchAppName() bool`

HasStitchAppName returns a boolean if a field has been set.

### SetStitchAppNameNil

`func (o *InvoiceLineItem) SetStitchAppNameNil()`

SetStitchAppNameNil sets StitchAppName to an explicit JSON null when marshaled, overriding any value previously set with SetStitchAppName. Calling SetStitchAppName again clears the null override.

### GetTags

`func (o *InvoiceLineItem) GetTags() map[string][]string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *InvoiceLineItem) GetTagsOk() (*map[string][]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *InvoiceLineItem) SetTags(v map[string][]string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *InvoiceLineItem) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *InvoiceLineItem) SetTagsNil()`

SetTagsNil sets Tags to an explicit JSON null when marshaled, overriding any value previously set with SetTags. Calling SetTags again clears the null override.

### GetTierLowerBound

`func (o *InvoiceLineItem) GetTierLowerBound() float64`

GetTierLowerBound returns the TierLowerBound field if non-nil, zero value otherwise.

### GetTierLowerBoundOk

`func (o *InvoiceLineItem) GetTierLowerBoundOk() (*float64, bool)`

GetTierLowerBoundOk returns a tuple with the TierLowerBound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTierLowerBound

`func (o *InvoiceLineItem) SetTierLowerBound(v float64)`

SetTierLowerBound sets TierLowerBound field to given value.

### HasTierLowerBound

`func (o *InvoiceLineItem) HasTierLowerBound() bool`

HasTierLowerBound returns a boolean if a field has been set.

### SetTierLowerBoundNil

`func (o *InvoiceLineItem) SetTierLowerBoundNil()`

SetTierLowerBoundNil sets TierLowerBound to an explicit JSON null when marshaled, overriding any value previously set with SetTierLowerBound. Calling SetTierLowerBound again clears the null override.

### GetTierUpperBound

`func (o *InvoiceLineItem) GetTierUpperBound() float64`

GetTierUpperBound returns the TierUpperBound field if non-nil, zero value otherwise.

### GetTierUpperBoundOk

`func (o *InvoiceLineItem) GetTierUpperBoundOk() (*float64, bool)`

GetTierUpperBoundOk returns a tuple with the TierUpperBound field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTierUpperBound

`func (o *InvoiceLineItem) SetTierUpperBound(v float64)`

SetTierUpperBound sets TierUpperBound field to given value.

### HasTierUpperBound

`func (o *InvoiceLineItem) HasTierUpperBound() bool`

HasTierUpperBound returns a boolean if a field has been set.

### SetTierUpperBoundNil

`func (o *InvoiceLineItem) SetTierUpperBoundNil()`

SetTierUpperBoundNil sets TierUpperBound to an explicit JSON null when marshaled, overriding any value previously set with SetTierUpperBound. Calling SetTierUpperBound again clears the null override.

### GetTotalPriceCents

`func (o *InvoiceLineItem) GetTotalPriceCents() int64`

GetTotalPriceCents returns the TotalPriceCents field if non-nil, zero value otherwise.

### GetTotalPriceCentsOk

`func (o *InvoiceLineItem) GetTotalPriceCentsOk() (*int64, bool)`

GetTotalPriceCentsOk returns a tuple with the TotalPriceCents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalPriceCents

`func (o *InvoiceLineItem) SetTotalPriceCents(v int64)`

SetTotalPriceCents sets TotalPriceCents field to given value.

### HasTotalPriceCents

`func (o *InvoiceLineItem) HasTotalPriceCents() bool`

HasTotalPriceCents returns a boolean if a field has been set.

### SetTotalPriceCentsNil

`func (o *InvoiceLineItem) SetTotalPriceCentsNil()`

SetTotalPriceCentsNil sets TotalPriceCents to an explicit JSON null when marshaled, overriding any value previously set with SetTotalPriceCents. Calling SetTotalPriceCents again clears the null override.

### GetUnit

`func (o *InvoiceLineItem) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *InvoiceLineItem) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *InvoiceLineItem) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *InvoiceLineItem) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### SetUnitNil

`func (o *InvoiceLineItem) SetUnitNil()`

SetUnitNil sets Unit to an explicit JSON null when marshaled, overriding any value previously set with SetUnit. Calling SetUnit again clears the null override.

### GetUnitPriceDollars

`func (o *InvoiceLineItem) GetUnitPriceDollars() float64`

GetUnitPriceDollars returns the UnitPriceDollars field if non-nil, zero value otherwise.

### GetUnitPriceDollarsOk

`func (o *InvoiceLineItem) GetUnitPriceDollarsOk() (*float64, bool)`

GetUnitPriceDollarsOk returns a tuple with the UnitPriceDollars field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitPriceDollars

`func (o *InvoiceLineItem) SetUnitPriceDollars(v float64)`

SetUnitPriceDollars sets UnitPriceDollars field to given value.

### HasUnitPriceDollars

`func (o *InvoiceLineItem) HasUnitPriceDollars() bool`

HasUnitPriceDollars returns a boolean if a field has been set.

### SetUnitPriceDollarsNil

`func (o *InvoiceLineItem) SetUnitPriceDollarsNil()`

SetUnitPriceDollarsNil sets UnitPriceDollars to an explicit JSON null when marshaled, overriding any value previously set with SetUnitPriceDollars. Calling SetUnitPriceDollars again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


