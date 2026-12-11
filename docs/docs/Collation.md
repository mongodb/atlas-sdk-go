# Collation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Alternate** | Pointer to **string** | Method to handle whitespace and punctuation as base characters for purposes of comparison. &#x60;\&quot;non-ignorable\&quot;&#x60; will evaluate Whitespace and Punctuation as Base Characters. &#x60;\&quot;shifted\&quot;&#x60; will not, MongoDB Cloud distinguishes these characters when &#x60;\&quot;strength\&quot; &gt; 3&#x60;. Possible values are &#x60;non-ignorable&#x60; and &#x60;shifted&#x60;. | [optional] [default to "non-ignorable"]
**Backwards** | Pointer to **bool** | Flag that indicates whether strings with diacritics sort from back of the string. Some French dictionary orders strings in this way. &#x60;true&#x60; will compare from back to front. &#x60;false&#x60; will compare from front to back. | [optional] [default to false]
**CaseFirst** | Pointer to **string** | Method to handle sort order of case differences during tertiary level comparisons. &#x60;\&quot;upper\&quot;&#x60; sorts Uppercase before lowercase. &#x60;\&quot;lower\&quot;&#x60; sorts Lowercase before uppercase. &#x60;\&quot;off\&quot;&#x60; is similar to \&quot;lower\&quot; with slight differences. Possible values are &#x60;lower&#x60;, &#x60;off&#x60;, and &#x60;upper&#x60;. | [optional] [default to "false"]
**CaseLevel** | Pointer to **bool** | Flag that indicates whether to include case comparison when &#x60;\&quot;strength\&quot; : 1&#x60; or &#x60;\&quot;strength\&quot; : 2&#x60;. - &#x60;true&#x60; - Include casing in comparison   - Strength Level: 1 - Base characters and case.   - Strength Level: 2 - Base characters, diacritics (and possible other secondary differences),   and case. - &#x60;false&#x60; - Case is NOT included in comparison. | [optional] [default to false]
**Locale** | **string** | International Components for Unicode (ICU) code that represents a localized language. To specify simple binary comparison, set &#x60;\&quot;locale\&quot; : \&quot;simple\&quot;&#x60;. Possible values are &#x60;af&#x60;, &#x60;sq&#x60;, &#x60;am&#x60;, &#x60;ar&#x60;, &#x60;hy&#x60;, &#x60;as&#x60;, &#x60;az&#x60;, &#x60;bn&#x60;, &#x60;be&#x60;, &#x60;bs&#x60;, &#x60;bs_Cyrl&#x60;, &#x60;bg&#x60;, &#x60;my&#x60;, &#x60;ca&#x60;, &#x60;chr&#x60;, &#x60;zh&#x60;, &#x60;zh_Hant&#x60;, &#x60;hr&#x60;, &#x60;cs&#x60;, &#x60;da&#x60;, &#x60;nl&#x60;, &#x60;dz&#x60;, &#x60;en&#x60;, &#x60;en_US&#x60;, &#x60;en_US_POSIX&#x60;, &#x60;eo&#x60;, &#x60;et&#x60;, &#x60;ee&#x60;, &#x60;fo&#x60;, &#x60;fil&#x60;, &#x60;fi_FI&#x60;, &#x60;fr&#x60;, &#x60;fr_CA&#x60;, &#x60;gl&#x60;, &#x60;ka&#x60;, &#x60;de&#x60;, &#x60;de_AT&#x60;, &#x60;el&#x60;, &#x60;gu&#x60;, &#x60;ha&#x60;, &#x60;haw&#x60;, &#x60;he&#x60;, &#x60;hi&#x60;, &#x60;hu&#x60;, &#x60;is&#x60;, &#x60;ig&#x60;, &#x60;smn&#x60;, &#x60;id&#x60;, &#x60;ga&#x60;, &#x60;it&#x60;, &#x60;ja&#x60;, &#x60;kl&#x60;, &#x60;kn&#x60;, &#x60;kk&#x60;, &#x60;km&#x60;, &#x60;kok&#x60;, &#x60;ko&#x60;, &#x60;ky&#x60;, &#x60;lk&#x60;, &#x60;lo&#x60;, &#x60;lv&#x60;, &#x60;li&#x60;, &#x60;lt&#x60;, &#x60;dsb&#x60;, &#x60;lb&#x60;, &#x60;mk&#x60;, &#x60;ms&#x60;, &#x60;ml&#x60;, &#x60;mt&#x60;, &#x60;mr&#x60;, &#x60;mn&#x60;, &#x60;ne&#x60;, &#x60;se&#x60;, &#x60;nb&#x60;, &#x60;nn&#x60;, &#x60;or&#x60;, &#x60;om&#x60;, &#x60;ps&#x60;, &#x60;fa&#x60;, &#x60;fa_AF&#x60;, &#x60;pl&#x60;, &#x60;pt&#x60;, &#x60;pa&#x60;, &#x60;ro&#x60;, &#x60;ru&#x60;, &#x60;sr&#x60;, &#x60;sr_Latn&#x60;, &#x60;si&#x60;, &#x60;sk&#x60;, &#x60;sl&#x60;, &#x60;es&#x60;, &#x60;sw&#x60;, &#x60;sv&#x60;, &#x60;ta&#x60;, &#x60;te&#x60;, &#x60;th&#x60;, &#x60;bo&#x60;, &#x60;to&#x60;, &#x60;tr&#x60;, &#x60;uk&#x60;, &#x60;hsb&#x60;, &#x60;ur&#x60;, &#x60;ug&#x60;, &#x60;vi&#x60;, &#x60;wae&#x60;, &#x60;cy&#x60;, &#x60;yi&#x60;, &#x60;yo&#x60;, &#x60;zu&#x60;, and &#x60;simple&#x60;. | 
**MaxVariable** | Pointer to **string** | Field that indicates which characters can be ignored when &#x60;\&quot;alternate\&quot; : \&quot;shifted\&quot;&#x60;.&#x60;\&quot;punct\&quot;&#x60; ignores both whitespace and punctuation. &#x60;\&quot;space\&quot;&#x60; ignores whitespace. This has no affect if &#x60;\&quot;alternate\&quot; : \&quot;non-ignorable\&quot;&#x60;. Possible values are &#x60;punct&#x60; and &#x60;space&#x60;. | [optional] 
**Normalization** | Pointer to **bool** | Flag that indicates whether to check if the text requires normalization and then perform it. Most text doesn&#39;t require this normalization processing.  &#x60;true&#x60; will check if fully normalized and perform normalization to compare text. &#x60;false&#x60; will not check. | [optional] [default to false]
**NumericOrdering** | Pointer to **bool** | Flag that indicates whether to compare sequences of digits as numbers or as strings. &#x60;true&#x60; will compare as numbers, this results in &#x60;10 &gt; 2&#x60;. &#x60;false&#x60; will Compare as strings. This results in &#x60;\&quot;10\&quot; &lt; \&quot;2\&quot;&#x60;. | [optional] [default to false]
**Strength** | Pointer to **int** | Degree of comparison to perform when sorting words.  MongoDB Cloud accepts the following _numeric values_ that correspond to the _comparison level_ and what that _comparison method_ is.  - &#x60;1&#x60; - \&quot;Primary\&quot; - Compares the base characters only, ignoring other differences such as diacritics and case. - &#x60;2&#x60; - \&quot;Secondary\&quot; - Compares base characters (primary) and diacritics (secondary). Primary differences take precedence over secondary differences. - &#x60;3&#x60; - \&quot;Tertiary\&quot; - Compares base characters (primary), diacritics (secondary), and case and variants (tertiary). Differences between base characters takes precedence over secondary differences which take precedence over tertiary differences. - &#x60;4&#x60; - \&quot;Quaternary\&quot; - Compares for the specific use case to consider punctuation when levels 1 through 3 ignore punctuation or for processing Japanese text. - &#x60;5&#x60; - \&quot;Identical\&quot; - Compares for the specific use case of tie breaker. | [optional] [default to 3]

## Methods

### NewCollation

`func NewCollation(locale string, ) *Collation`

NewCollation instantiates a new Collation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCollationWithDefaults

`func NewCollationWithDefaults() *Collation`

NewCollationWithDefaults instantiates a new Collation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlternate

`func (o *Collation) GetAlternate() string`

GetAlternate returns the Alternate field if non-nil, zero value otherwise.

### GetAlternateOk

`func (o *Collation) GetAlternateOk() (*string, bool)`

GetAlternateOk returns a tuple with the Alternate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlternate

`func (o *Collation) SetAlternate(v string)`

SetAlternate sets Alternate field to given value.

### HasAlternate

`func (o *Collation) HasAlternate() bool`

HasAlternate returns a boolean if a field has been set.

### SetAlternateNil

`func (o *Collation) SetAlternateNil()`

SetAlternateNil sets Alternate to an explicit JSON null when marshaled, overriding any value previously set with SetAlternate. Calling SetAlternate again clears the null override.

### GetBackwards

`func (o *Collation) GetBackwards() bool`

GetBackwards returns the Backwards field if non-nil, zero value otherwise.

### GetBackwardsOk

`func (o *Collation) GetBackwardsOk() (*bool, bool)`

GetBackwardsOk returns a tuple with the Backwards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackwards

`func (o *Collation) SetBackwards(v bool)`

SetBackwards sets Backwards field to given value.

### HasBackwards

`func (o *Collation) HasBackwards() bool`

HasBackwards returns a boolean if a field has been set.

### SetBackwardsNil

`func (o *Collation) SetBackwardsNil()`

SetBackwardsNil sets Backwards to an explicit JSON null when marshaled, overriding any value previously set with SetBackwards. Calling SetBackwards again clears the null override.

### GetCaseFirst

`func (o *Collation) GetCaseFirst() string`

GetCaseFirst returns the CaseFirst field if non-nil, zero value otherwise.

### GetCaseFirstOk

`func (o *Collation) GetCaseFirstOk() (*string, bool)`

GetCaseFirstOk returns a tuple with the CaseFirst field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaseFirst

`func (o *Collation) SetCaseFirst(v string)`

SetCaseFirst sets CaseFirst field to given value.

### HasCaseFirst

`func (o *Collation) HasCaseFirst() bool`

HasCaseFirst returns a boolean if a field has been set.

### SetCaseFirstNil

`func (o *Collation) SetCaseFirstNil()`

SetCaseFirstNil sets CaseFirst to an explicit JSON null when marshaled, overriding any value previously set with SetCaseFirst. Calling SetCaseFirst again clears the null override.

### GetCaseLevel

`func (o *Collation) GetCaseLevel() bool`

GetCaseLevel returns the CaseLevel field if non-nil, zero value otherwise.

### GetCaseLevelOk

`func (o *Collation) GetCaseLevelOk() (*bool, bool)`

GetCaseLevelOk returns a tuple with the CaseLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaseLevel

`func (o *Collation) SetCaseLevel(v bool)`

SetCaseLevel sets CaseLevel field to given value.

### HasCaseLevel

`func (o *Collation) HasCaseLevel() bool`

HasCaseLevel returns a boolean if a field has been set.

### SetCaseLevelNil

`func (o *Collation) SetCaseLevelNil()`

SetCaseLevelNil sets CaseLevel to an explicit JSON null when marshaled, overriding any value previously set with SetCaseLevel. Calling SetCaseLevel again clears the null override.

### GetLocale

`func (o *Collation) GetLocale() string`

GetLocale returns the Locale field if non-nil, zero value otherwise.

### GetLocaleOk

`func (o *Collation) GetLocaleOk() (*string, bool)`

GetLocaleOk returns a tuple with the Locale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocale

`func (o *Collation) SetLocale(v string)`

SetLocale sets Locale field to given value.

### GetMaxVariable

`func (o *Collation) GetMaxVariable() string`

GetMaxVariable returns the MaxVariable field if non-nil, zero value otherwise.

### GetMaxVariableOk

`func (o *Collation) GetMaxVariableOk() (*string, bool)`

GetMaxVariableOk returns a tuple with the MaxVariable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxVariable

`func (o *Collation) SetMaxVariable(v string)`

SetMaxVariable sets MaxVariable field to given value.

### HasMaxVariable

`func (o *Collation) HasMaxVariable() bool`

HasMaxVariable returns a boolean if a field has been set.

### SetMaxVariableNil

`func (o *Collation) SetMaxVariableNil()`

SetMaxVariableNil sets MaxVariable to an explicit JSON null when marshaled, overriding any value previously set with SetMaxVariable. Calling SetMaxVariable again clears the null override.

### GetNormalization

`func (o *Collation) GetNormalization() bool`

GetNormalization returns the Normalization field if non-nil, zero value otherwise.

### GetNormalizationOk

`func (o *Collation) GetNormalizationOk() (*bool, bool)`

GetNormalizationOk returns a tuple with the Normalization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNormalization

`func (o *Collation) SetNormalization(v bool)`

SetNormalization sets Normalization field to given value.

### HasNormalization

`func (o *Collation) HasNormalization() bool`

HasNormalization returns a boolean if a field has been set.

### SetNormalizationNil

`func (o *Collation) SetNormalizationNil()`

SetNormalizationNil sets Normalization to an explicit JSON null when marshaled, overriding any value previously set with SetNormalization. Calling SetNormalization again clears the null override.

### GetNumericOrdering

`func (o *Collation) GetNumericOrdering() bool`

GetNumericOrdering returns the NumericOrdering field if non-nil, zero value otherwise.

### GetNumericOrderingOk

`func (o *Collation) GetNumericOrderingOk() (*bool, bool)`

GetNumericOrderingOk returns a tuple with the NumericOrdering field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumericOrdering

`func (o *Collation) SetNumericOrdering(v bool)`

SetNumericOrdering sets NumericOrdering field to given value.

### HasNumericOrdering

`func (o *Collation) HasNumericOrdering() bool`

HasNumericOrdering returns a boolean if a field has been set.

### SetNumericOrderingNil

`func (o *Collation) SetNumericOrderingNil()`

SetNumericOrderingNil sets NumericOrdering to an explicit JSON null when marshaled, overriding any value previously set with SetNumericOrdering. Calling SetNumericOrdering again clears the null override.

### GetStrength

`func (o *Collation) GetStrength() int`

GetStrength returns the Strength field if non-nil, zero value otherwise.

### GetStrengthOk

`func (o *Collation) GetStrengthOk() (*int, bool)`

GetStrengthOk returns a tuple with the Strength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrength

`func (o *Collation) SetStrength(v int)`

SetStrength sets Strength field to given value.

### HasStrength

`func (o *Collation) HasStrength() bool`

HasStrength returns a boolean if a field has been set.

### SetStrengthNil

`func (o *Collation) SetStrengthNil()`

SetStrengthNil sets Strength to an explicit JSON null when marshaled, overriding any value previously set with SetStrength. Calling SetStrength again clears the null override.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


