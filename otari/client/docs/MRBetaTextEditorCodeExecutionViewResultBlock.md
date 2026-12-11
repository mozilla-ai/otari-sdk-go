# MRBetaTextEditorCodeExecutionViewResultBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Content** | **string** |  | 
**FileType** | **string** |  | 
**NumLines** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**StartLine** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**TotalLines** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**Type** | **string** |  | 

## Methods

### NewMRBetaTextEditorCodeExecutionViewResultBlock

`func NewMRBetaTextEditorCodeExecutionViewResultBlock(content string, fileType string, type_ string, ) *MRBetaTextEditorCodeExecutionViewResultBlock`

NewMRBetaTextEditorCodeExecutionViewResultBlock instantiates a new MRBetaTextEditorCodeExecutionViewResultBlock object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMRBetaTextEditorCodeExecutionViewResultBlockWithDefaults

`func NewMRBetaTextEditorCodeExecutionViewResultBlockWithDefaults() *MRBetaTextEditorCodeExecutionViewResultBlock`

NewMRBetaTextEditorCodeExecutionViewResultBlockWithDefaults instantiates a new MRBetaTextEditorCodeExecutionViewResultBlock object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContent

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetContent(v string)`

SetContent sets Content field to given value.


### GetFileType

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetFileType() string`

GetFileType returns the FileType field if non-nil, zero value otherwise.

### GetFileTypeOk

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetFileTypeOk() (*string, bool)`

GetFileTypeOk returns a tuple with the FileType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileType

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetFileType(v string)`

SetFileType sets FileType field to given value.


### GetNumLines

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetNumLines() int32`

GetNumLines returns the NumLines field if non-nil, zero value otherwise.

### GetNumLinesOk

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetNumLinesOk() (*int32, bool)`

GetNumLinesOk returns a tuple with the NumLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumLines

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetNumLines(v int32)`

SetNumLines sets NumLines field to given value.

### HasNumLines

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) HasNumLines() bool`

HasNumLines returns a boolean if a field has been set.

### SetNumLinesNil

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetNumLinesNil(b bool)`

 SetNumLinesNil sets the value for NumLines to be an explicit nil

### UnsetNumLines
`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) UnsetNumLines()`

UnsetNumLines ensures that no value is present for NumLines, not even an explicit nil
### GetStartLine

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetStartLine() int32`

GetStartLine returns the StartLine field if non-nil, zero value otherwise.

### GetStartLineOk

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetStartLineOk() (*int32, bool)`

GetStartLineOk returns a tuple with the StartLine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartLine

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetStartLine(v int32)`

SetStartLine sets StartLine field to given value.

### HasStartLine

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) HasStartLine() bool`

HasStartLine returns a boolean if a field has been set.

### SetStartLineNil

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetStartLineNil(b bool)`

 SetStartLineNil sets the value for StartLine to be an explicit nil

### UnsetStartLine
`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) UnsetStartLine()`

UnsetStartLine ensures that no value is present for StartLine, not even an explicit nil
### GetTotalLines

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetTotalLines() int32`

GetTotalLines returns the TotalLines field if non-nil, zero value otherwise.

### GetTotalLinesOk

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetTotalLinesOk() (*int32, bool)`

GetTotalLinesOk returns a tuple with the TotalLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalLines

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetTotalLines(v int32)`

SetTotalLines sets TotalLines field to given value.

### HasTotalLines

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) HasTotalLines() bool`

HasTotalLines returns a boolean if a field has been set.

### SetTotalLinesNil

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetTotalLinesNil(b bool)`

 SetTotalLinesNil sets the value for TotalLines to be an explicit nil

### UnsetTotalLines
`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) UnsetTotalLines()`

UnsetTotalLines ensures that no value is present for TotalLines, not even an explicit nil
### GetType

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MRBetaTextEditorCodeExecutionViewResultBlock) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


