# GroupSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IsAtlasHomePageAiAssistantEnabled** | Pointer to **bool** | Flag that indicates whether the MongoDB Assistant on the Atlas Home Page is enabled for the specified project. | [optional] 
**IsClusterAiAssistantEnabled** | Pointer to **bool** | Flag that indicates whether the AI Cluster Assistant is enabled for the specified project. | [optional] 
**IsCollectDatabaseSpecificsStatisticsEnabled** | Pointer to **bool** | Flag that indicates whether to collect database-specific metrics for the specified project. | [optional] 
**IsDataExplorerEnabled** | Pointer to **bool** | Flag that indicates whether to enable the Data Explorer for the specified project. | [optional] 
**IsDataExplorerGenAIFeaturesEnabled** | Pointer to **bool** | Flag that indicates whether to enable the use of generative AI features which make requests to 3rd party services in Data Explorer for the specified project. | [optional] 
**IsDataExplorerGenAISampleDocumentPassingEnabled** | Pointer to **bool** | Flag that indicates whether to enable the passing of sample field values with the use of generative AI features in the Data Explorer for the specified project. | [optional] [default to false]
**IsDataValidationEnabled** | Pointer to **bool** | Flag that indicates whether data validation is enabled for all clusters in the specified project. | [optional] 
**IsExtendedStorageSizesEnabled** | Pointer to **bool** | Flag that indicates whether to enable extended storage sizes for the specified project. | [optional] 
**IsNativeRerankingEnabled** | Pointer to **bool** | Flag that indicates whether to enable Native Reranking with Voyage AI models in the Aggregation Pipeline for the specified project. | [optional] 
**IsPerformanceAdvisorEnabled** | Pointer to **bool** | Flag that indicates whether to enable the Performance Advisor and Profiler for the specified project. | [optional] 
**IsRealtimePerformancePanelEnabled** | Pointer to **bool** | Flag that indicates whether to enable the Real Time Performance Panel for the specified project. | [optional] 
**IsSchemaAdvisorEnabled** | Pointer to **bool** | Flag that indicates whether to enable the Schema Advisor for the specified project. | [optional] 
**OperationsContactAlertsEnabled** | Pointer to **bool** | Flag that indicates whether Atlas alerts are enabled for project operations contacts. You can set this preference independently of whether any operations contacts are configured. Atlas omits this field from the response when the project has no operations contacts and no saved preference. | [optional] [default to false]
**OperationsContacts** | Pointer to **[]string** | Email addresses registered as project operations contacts, treated as an unordered set. The set must be non-empty and contain no exact duplicates; addresses that differ only in case are treated as distinct. The combined length of all addresses must not exceed 1,024 characters. Pass an explicit null to clear the existing operations contacts. | [optional] 

## Methods

### NewGroupSettings

`func NewGroupSettings() *GroupSettings`

NewGroupSettings instantiates a new GroupSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupSettingsWithDefaults

`func NewGroupSettingsWithDefaults() *GroupSettings`

NewGroupSettingsWithDefaults instantiates a new GroupSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIsAtlasHomePageAiAssistantEnabled

`func (o *GroupSettings) GetIsAtlasHomePageAiAssistantEnabled() bool`

GetIsAtlasHomePageAiAssistantEnabled returns the IsAtlasHomePageAiAssistantEnabled field if non-nil, zero value otherwise.

### GetIsAtlasHomePageAiAssistantEnabledOk

`func (o *GroupSettings) GetIsAtlasHomePageAiAssistantEnabledOk() (*bool, bool)`

GetIsAtlasHomePageAiAssistantEnabledOk returns a tuple with the IsAtlasHomePageAiAssistantEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsAtlasHomePageAiAssistantEnabled

`func (o *GroupSettings) SetIsAtlasHomePageAiAssistantEnabled(v bool)`

SetIsAtlasHomePageAiAssistantEnabled sets IsAtlasHomePageAiAssistantEnabled field to given value.

### HasIsAtlasHomePageAiAssistantEnabled

`func (o *GroupSettings) HasIsAtlasHomePageAiAssistantEnabled() bool`

HasIsAtlasHomePageAiAssistantEnabled returns a boolean if a field has been set.

### SetIsAtlasHomePageAiAssistantEnabledNil

`func (o *GroupSettings) SetIsAtlasHomePageAiAssistantEnabledNil()`

SetIsAtlasHomePageAiAssistantEnabledNil sets IsAtlasHomePageAiAssistantEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsAtlasHomePageAiAssistantEnabled. Calling SetIsAtlasHomePageAiAssistantEnabled again clears the null override.

### GetIsClusterAiAssistantEnabled

`func (o *GroupSettings) GetIsClusterAiAssistantEnabled() bool`

GetIsClusterAiAssistantEnabled returns the IsClusterAiAssistantEnabled field if non-nil, zero value otherwise.

### GetIsClusterAiAssistantEnabledOk

`func (o *GroupSettings) GetIsClusterAiAssistantEnabledOk() (*bool, bool)`

GetIsClusterAiAssistantEnabledOk returns a tuple with the IsClusterAiAssistantEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsClusterAiAssistantEnabled

`func (o *GroupSettings) SetIsClusterAiAssistantEnabled(v bool)`

SetIsClusterAiAssistantEnabled sets IsClusterAiAssistantEnabled field to given value.

### HasIsClusterAiAssistantEnabled

`func (o *GroupSettings) HasIsClusterAiAssistantEnabled() bool`

HasIsClusterAiAssistantEnabled returns a boolean if a field has been set.

### SetIsClusterAiAssistantEnabledNil

`func (o *GroupSettings) SetIsClusterAiAssistantEnabledNil()`

SetIsClusterAiAssistantEnabledNil sets IsClusterAiAssistantEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsClusterAiAssistantEnabled. Calling SetIsClusterAiAssistantEnabled again clears the null override.

### GetIsCollectDatabaseSpecificsStatisticsEnabled

`func (o *GroupSettings) GetIsCollectDatabaseSpecificsStatisticsEnabled() bool`

GetIsCollectDatabaseSpecificsStatisticsEnabled returns the IsCollectDatabaseSpecificsStatisticsEnabled field if non-nil, zero value otherwise.

### GetIsCollectDatabaseSpecificsStatisticsEnabledOk

`func (o *GroupSettings) GetIsCollectDatabaseSpecificsStatisticsEnabledOk() (*bool, bool)`

GetIsCollectDatabaseSpecificsStatisticsEnabledOk returns a tuple with the IsCollectDatabaseSpecificsStatisticsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCollectDatabaseSpecificsStatisticsEnabled

`func (o *GroupSettings) SetIsCollectDatabaseSpecificsStatisticsEnabled(v bool)`

SetIsCollectDatabaseSpecificsStatisticsEnabled sets IsCollectDatabaseSpecificsStatisticsEnabled field to given value.

### HasIsCollectDatabaseSpecificsStatisticsEnabled

`func (o *GroupSettings) HasIsCollectDatabaseSpecificsStatisticsEnabled() bool`

HasIsCollectDatabaseSpecificsStatisticsEnabled returns a boolean if a field has been set.

### SetIsCollectDatabaseSpecificsStatisticsEnabledNil

`func (o *GroupSettings) SetIsCollectDatabaseSpecificsStatisticsEnabledNil()`

SetIsCollectDatabaseSpecificsStatisticsEnabledNil sets IsCollectDatabaseSpecificsStatisticsEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsCollectDatabaseSpecificsStatisticsEnabled. Calling SetIsCollectDatabaseSpecificsStatisticsEnabled again clears the null override.

### GetIsDataExplorerEnabled

`func (o *GroupSettings) GetIsDataExplorerEnabled() bool`

GetIsDataExplorerEnabled returns the IsDataExplorerEnabled field if non-nil, zero value otherwise.

### GetIsDataExplorerEnabledOk

`func (o *GroupSettings) GetIsDataExplorerEnabledOk() (*bool, bool)`

GetIsDataExplorerEnabledOk returns a tuple with the IsDataExplorerEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDataExplorerEnabled

`func (o *GroupSettings) SetIsDataExplorerEnabled(v bool)`

SetIsDataExplorerEnabled sets IsDataExplorerEnabled field to given value.

### HasIsDataExplorerEnabled

`func (o *GroupSettings) HasIsDataExplorerEnabled() bool`

HasIsDataExplorerEnabled returns a boolean if a field has been set.

### SetIsDataExplorerEnabledNil

`func (o *GroupSettings) SetIsDataExplorerEnabledNil()`

SetIsDataExplorerEnabledNil sets IsDataExplorerEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsDataExplorerEnabled. Calling SetIsDataExplorerEnabled again clears the null override.

### GetIsDataExplorerGenAIFeaturesEnabled

`func (o *GroupSettings) GetIsDataExplorerGenAIFeaturesEnabled() bool`

GetIsDataExplorerGenAIFeaturesEnabled returns the IsDataExplorerGenAIFeaturesEnabled field if non-nil, zero value otherwise.

### GetIsDataExplorerGenAIFeaturesEnabledOk

`func (o *GroupSettings) GetIsDataExplorerGenAIFeaturesEnabledOk() (*bool, bool)`

GetIsDataExplorerGenAIFeaturesEnabledOk returns a tuple with the IsDataExplorerGenAIFeaturesEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDataExplorerGenAIFeaturesEnabled

`func (o *GroupSettings) SetIsDataExplorerGenAIFeaturesEnabled(v bool)`

SetIsDataExplorerGenAIFeaturesEnabled sets IsDataExplorerGenAIFeaturesEnabled field to given value.

### HasIsDataExplorerGenAIFeaturesEnabled

`func (o *GroupSettings) HasIsDataExplorerGenAIFeaturesEnabled() bool`

HasIsDataExplorerGenAIFeaturesEnabled returns a boolean if a field has been set.

### SetIsDataExplorerGenAIFeaturesEnabledNil

`func (o *GroupSettings) SetIsDataExplorerGenAIFeaturesEnabledNil()`

SetIsDataExplorerGenAIFeaturesEnabledNil sets IsDataExplorerGenAIFeaturesEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsDataExplorerGenAIFeaturesEnabled. Calling SetIsDataExplorerGenAIFeaturesEnabled again clears the null override.

### GetIsDataExplorerGenAISampleDocumentPassingEnabled

`func (o *GroupSettings) GetIsDataExplorerGenAISampleDocumentPassingEnabled() bool`

GetIsDataExplorerGenAISampleDocumentPassingEnabled returns the IsDataExplorerGenAISampleDocumentPassingEnabled field if non-nil, zero value otherwise.

### GetIsDataExplorerGenAISampleDocumentPassingEnabledOk

`func (o *GroupSettings) GetIsDataExplorerGenAISampleDocumentPassingEnabledOk() (*bool, bool)`

GetIsDataExplorerGenAISampleDocumentPassingEnabledOk returns a tuple with the IsDataExplorerGenAISampleDocumentPassingEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDataExplorerGenAISampleDocumentPassingEnabled

`func (o *GroupSettings) SetIsDataExplorerGenAISampleDocumentPassingEnabled(v bool)`

SetIsDataExplorerGenAISampleDocumentPassingEnabled sets IsDataExplorerGenAISampleDocumentPassingEnabled field to given value.

### HasIsDataExplorerGenAISampleDocumentPassingEnabled

`func (o *GroupSettings) HasIsDataExplorerGenAISampleDocumentPassingEnabled() bool`

HasIsDataExplorerGenAISampleDocumentPassingEnabled returns a boolean if a field has been set.

### SetIsDataExplorerGenAISampleDocumentPassingEnabledNil

`func (o *GroupSettings) SetIsDataExplorerGenAISampleDocumentPassingEnabledNil()`

SetIsDataExplorerGenAISampleDocumentPassingEnabledNil sets IsDataExplorerGenAISampleDocumentPassingEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsDataExplorerGenAISampleDocumentPassingEnabled. Calling SetIsDataExplorerGenAISampleDocumentPassingEnabled again clears the null override.

### GetIsDataValidationEnabled

`func (o *GroupSettings) GetIsDataValidationEnabled() bool`

GetIsDataValidationEnabled returns the IsDataValidationEnabled field if non-nil, zero value otherwise.

### GetIsDataValidationEnabledOk

`func (o *GroupSettings) GetIsDataValidationEnabledOk() (*bool, bool)`

GetIsDataValidationEnabledOk returns a tuple with the IsDataValidationEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDataValidationEnabled

`func (o *GroupSettings) SetIsDataValidationEnabled(v bool)`

SetIsDataValidationEnabled sets IsDataValidationEnabled field to given value.

### HasIsDataValidationEnabled

`func (o *GroupSettings) HasIsDataValidationEnabled() bool`

HasIsDataValidationEnabled returns a boolean if a field has been set.

### SetIsDataValidationEnabledNil

`func (o *GroupSettings) SetIsDataValidationEnabledNil()`

SetIsDataValidationEnabledNil sets IsDataValidationEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsDataValidationEnabled. Calling SetIsDataValidationEnabled again clears the null override.

### GetIsExtendedStorageSizesEnabled

`func (o *GroupSettings) GetIsExtendedStorageSizesEnabled() bool`

GetIsExtendedStorageSizesEnabled returns the IsExtendedStorageSizesEnabled field if non-nil, zero value otherwise.

### GetIsExtendedStorageSizesEnabledOk

`func (o *GroupSettings) GetIsExtendedStorageSizesEnabledOk() (*bool, bool)`

GetIsExtendedStorageSizesEnabledOk returns a tuple with the IsExtendedStorageSizesEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsExtendedStorageSizesEnabled

`func (o *GroupSettings) SetIsExtendedStorageSizesEnabled(v bool)`

SetIsExtendedStorageSizesEnabled sets IsExtendedStorageSizesEnabled field to given value.

### HasIsExtendedStorageSizesEnabled

`func (o *GroupSettings) HasIsExtendedStorageSizesEnabled() bool`

HasIsExtendedStorageSizesEnabled returns a boolean if a field has been set.

### SetIsExtendedStorageSizesEnabledNil

`func (o *GroupSettings) SetIsExtendedStorageSizesEnabledNil()`

SetIsExtendedStorageSizesEnabledNil sets IsExtendedStorageSizesEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsExtendedStorageSizesEnabled. Calling SetIsExtendedStorageSizesEnabled again clears the null override.

### GetIsNativeRerankingEnabled

`func (o *GroupSettings) GetIsNativeRerankingEnabled() bool`

GetIsNativeRerankingEnabled returns the IsNativeRerankingEnabled field if non-nil, zero value otherwise.

### GetIsNativeRerankingEnabledOk

`func (o *GroupSettings) GetIsNativeRerankingEnabledOk() (*bool, bool)`

GetIsNativeRerankingEnabledOk returns a tuple with the IsNativeRerankingEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsNativeRerankingEnabled

`func (o *GroupSettings) SetIsNativeRerankingEnabled(v bool)`

SetIsNativeRerankingEnabled sets IsNativeRerankingEnabled field to given value.

### HasIsNativeRerankingEnabled

`func (o *GroupSettings) HasIsNativeRerankingEnabled() bool`

HasIsNativeRerankingEnabled returns a boolean if a field has been set.

### SetIsNativeRerankingEnabledNil

`func (o *GroupSettings) SetIsNativeRerankingEnabledNil()`

SetIsNativeRerankingEnabledNil sets IsNativeRerankingEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsNativeRerankingEnabled. Calling SetIsNativeRerankingEnabled again clears the null override.

### GetIsPerformanceAdvisorEnabled

`func (o *GroupSettings) GetIsPerformanceAdvisorEnabled() bool`

GetIsPerformanceAdvisorEnabled returns the IsPerformanceAdvisorEnabled field if non-nil, zero value otherwise.

### GetIsPerformanceAdvisorEnabledOk

`func (o *GroupSettings) GetIsPerformanceAdvisorEnabledOk() (*bool, bool)`

GetIsPerformanceAdvisorEnabledOk returns a tuple with the IsPerformanceAdvisorEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPerformanceAdvisorEnabled

`func (o *GroupSettings) SetIsPerformanceAdvisorEnabled(v bool)`

SetIsPerformanceAdvisorEnabled sets IsPerformanceAdvisorEnabled field to given value.

### HasIsPerformanceAdvisorEnabled

`func (o *GroupSettings) HasIsPerformanceAdvisorEnabled() bool`

HasIsPerformanceAdvisorEnabled returns a boolean if a field has been set.

### SetIsPerformanceAdvisorEnabledNil

`func (o *GroupSettings) SetIsPerformanceAdvisorEnabledNil()`

SetIsPerformanceAdvisorEnabledNil sets IsPerformanceAdvisorEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsPerformanceAdvisorEnabled. Calling SetIsPerformanceAdvisorEnabled again clears the null override.

### GetIsRealtimePerformancePanelEnabled

`func (o *GroupSettings) GetIsRealtimePerformancePanelEnabled() bool`

GetIsRealtimePerformancePanelEnabled returns the IsRealtimePerformancePanelEnabled field if non-nil, zero value otherwise.

### GetIsRealtimePerformancePanelEnabledOk

`func (o *GroupSettings) GetIsRealtimePerformancePanelEnabledOk() (*bool, bool)`

GetIsRealtimePerformancePanelEnabledOk returns a tuple with the IsRealtimePerformancePanelEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsRealtimePerformancePanelEnabled

`func (o *GroupSettings) SetIsRealtimePerformancePanelEnabled(v bool)`

SetIsRealtimePerformancePanelEnabled sets IsRealtimePerformancePanelEnabled field to given value.

### HasIsRealtimePerformancePanelEnabled

`func (o *GroupSettings) HasIsRealtimePerformancePanelEnabled() bool`

HasIsRealtimePerformancePanelEnabled returns a boolean if a field has been set.

### SetIsRealtimePerformancePanelEnabledNil

`func (o *GroupSettings) SetIsRealtimePerformancePanelEnabledNil()`

SetIsRealtimePerformancePanelEnabledNil sets IsRealtimePerformancePanelEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsRealtimePerformancePanelEnabled. Calling SetIsRealtimePerformancePanelEnabled again clears the null override.

### GetIsSchemaAdvisorEnabled

`func (o *GroupSettings) GetIsSchemaAdvisorEnabled() bool`

GetIsSchemaAdvisorEnabled returns the IsSchemaAdvisorEnabled field if non-nil, zero value otherwise.

### GetIsSchemaAdvisorEnabledOk

`func (o *GroupSettings) GetIsSchemaAdvisorEnabledOk() (*bool, bool)`

GetIsSchemaAdvisorEnabledOk returns a tuple with the IsSchemaAdvisorEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSchemaAdvisorEnabled

`func (o *GroupSettings) SetIsSchemaAdvisorEnabled(v bool)`

SetIsSchemaAdvisorEnabled sets IsSchemaAdvisorEnabled field to given value.

### HasIsSchemaAdvisorEnabled

`func (o *GroupSettings) HasIsSchemaAdvisorEnabled() bool`

HasIsSchemaAdvisorEnabled returns a boolean if a field has been set.

### SetIsSchemaAdvisorEnabledNil

`func (o *GroupSettings) SetIsSchemaAdvisorEnabledNil()`

SetIsSchemaAdvisorEnabledNil sets IsSchemaAdvisorEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetIsSchemaAdvisorEnabled. Calling SetIsSchemaAdvisorEnabled again clears the null override.

### GetOperationsContactAlertsEnabled

`func (o *GroupSettings) GetOperationsContactAlertsEnabled() bool`

GetOperationsContactAlertsEnabled returns the OperationsContactAlertsEnabled field if non-nil, zero value otherwise.

### GetOperationsContactAlertsEnabledOk

`func (o *GroupSettings) GetOperationsContactAlertsEnabledOk() (*bool, bool)`

GetOperationsContactAlertsEnabledOk returns a tuple with the OperationsContactAlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationsContactAlertsEnabled

`func (o *GroupSettings) SetOperationsContactAlertsEnabled(v bool)`

SetOperationsContactAlertsEnabled sets OperationsContactAlertsEnabled field to given value.

### HasOperationsContactAlertsEnabled

`func (o *GroupSettings) HasOperationsContactAlertsEnabled() bool`

HasOperationsContactAlertsEnabled returns a boolean if a field has been set.

### SetOperationsContactAlertsEnabledNil

`func (o *GroupSettings) SetOperationsContactAlertsEnabledNil()`

SetOperationsContactAlertsEnabledNil sets OperationsContactAlertsEnabled to an explicit JSON null when marshaled, overriding any value previously set with SetOperationsContactAlertsEnabled. Calling SetOperationsContactAlertsEnabled again clears the null override.

### GetOperationsContacts

`func (o *GroupSettings) GetOperationsContacts() []string`

GetOperationsContacts returns the OperationsContacts field if non-nil, zero value otherwise.

### GetOperationsContactsOk

`func (o *GroupSettings) GetOperationsContactsOk() (*[]string, bool)`

GetOperationsContactsOk returns a tuple with the OperationsContacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationsContacts

`func (o *GroupSettings) SetOperationsContacts(v []string)`

SetOperationsContacts sets OperationsContacts field to given value.

### HasOperationsContacts

`func (o *GroupSettings) HasOperationsContacts() bool`

HasOperationsContacts returns a boolean if a field has been set.

### SetOperationsContactsNil

`func (o *GroupSettings) SetOperationsContactsNil()`

SetOperationsContactsNil sets OperationsContacts to an explicit JSON null when marshaled, overriding any value previously set with SetOperationsContacts. Calling SetOperationsContacts again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


