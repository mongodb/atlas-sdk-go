# SearchSynonymMappingDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Analyzer** | **string** | Specific pre-defined method chosen to apply to the synonyms to be searched. Possible values are &#x60;lucene.standard&#x60;, &#x60;lucene.simple&#x60;, &#x60;lucene.whitespace&#x60;, &#x60;lucene.keyword&#x60;, &#x60;lucene.arabic&#x60;, &#x60;lucene.armenian&#x60;, &#x60;lucene.basque&#x60;, &#x60;lucene.bengali&#x60;, &#x60;lucene.brazilian&#x60;, &#x60;lucene.bulgarian&#x60;, &#x60;lucene.catalan&#x60;, &#x60;lucene.chinese&#x60;, &#x60;lucene.cjk&#x60;, &#x60;lucene.czech&#x60;, &#x60;lucene.danish&#x60;, &#x60;lucene.dutch&#x60;, &#x60;lucene.english&#x60;, &#x60;lucene.finnish&#x60;, &#x60;lucene.french&#x60;, &#x60;lucene.galician&#x60;, &#x60;lucene.german&#x60;, &#x60;lucene.greek&#x60;, &#x60;lucene.hindi&#x60;, &#x60;lucene.hungarian&#x60;, &#x60;lucene.indonesian&#x60;, &#x60;lucene.irish&#x60;, &#x60;lucene.italian&#x60;, &#x60;lucene.japanese&#x60;, &#x60;lucene.korean&#x60;, &#x60;lucene.kuromoji&#x60;, &#x60;lucene.latvian&#x60;, &#x60;lucene.lithuanian&#x60;, &#x60;lucene.morfologik&#x60;, &#x60;lucene.nori&#x60;, &#x60;lucene.norwegian&#x60;, &#x60;lucene.persian&#x60;, &#x60;lucene.portuguese&#x60;, &#x60;lucene.romanian&#x60;, &#x60;lucene.russian&#x60;, &#x60;lucene.smartcn&#x60;, &#x60;lucene.sorani&#x60;, &#x60;lucene.spanish&#x60;, &#x60;lucene.swedish&#x60;, &#x60;lucene.thai&#x60;, &#x60;lucene.turkish&#x60;, and &#x60;lucene.ukrainian&#x60;. | 
**Name** | **string** | Label that identifies the synonym definition. Each &#x60;synonym.name&#x60; must be unique within the same index definition. | 
**Source** | [**SynonymSource**](SynonymSource.md) |  | 

## Methods

### NewSearchSynonymMappingDefinition

`func NewSearchSynonymMappingDefinition(analyzer string, name string, source SynonymSource, ) *SearchSynonymMappingDefinition`

NewSearchSynonymMappingDefinition instantiates a new SearchSynonymMappingDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchSynonymMappingDefinitionWithDefaults

`func NewSearchSynonymMappingDefinitionWithDefaults() *SearchSynonymMappingDefinition`

NewSearchSynonymMappingDefinitionWithDefaults instantiates a new SearchSynonymMappingDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAnalyzer

`func (o *SearchSynonymMappingDefinition) GetAnalyzer() string`

GetAnalyzer returns the Analyzer field if non-nil, zero value otherwise.

### GetAnalyzerOk

`func (o *SearchSynonymMappingDefinition) GetAnalyzerOk() (*string, bool)`

GetAnalyzerOk returns a tuple with the Analyzer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnalyzer

`func (o *SearchSynonymMappingDefinition) SetAnalyzer(v string)`

SetAnalyzer sets Analyzer field to given value.

### GetName

`func (o *SearchSynonymMappingDefinition) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SearchSynonymMappingDefinition) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SearchSynonymMappingDefinition) SetName(v string)`

SetName sets Name field to given value.

### GetSource

`func (o *SearchSynonymMappingDefinition) GetSource() SynonymSource`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *SearchSynonymMappingDefinition) GetSourceOk() (*SynonymSource, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *SearchSynonymMappingDefinition) SetSource(v SynonymSource)`

SetSource sets Source field to given value.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


