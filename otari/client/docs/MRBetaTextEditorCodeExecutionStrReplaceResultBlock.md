# MRBetaTextEditorCodeExecutionStrReplaceResultBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Lines** | Pointer to **[]string** |  | [optional] 
**NewLines** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**NewStart** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**OldLines** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**OldStart** | Pointer to **NullableInt32** | Filter to a single failure status code (e.g. 429 for provider rate limits, 402 for missing-pricing rejections). Only error rows carry one, so this filter also restricts to status&#x3D;&#39;error&#39; unless &#39;status&#39; is given explicitly | [optional] 
**Type** | **string** |  | 

## Methods

### NewMRBetaTextEditorCodeExecutionStrReplaceResultBlock

`func NewMRBetaTextEditorCodeExecutionStrReplaceResultBlock(type_ string, ) *MRBetaTextEditorCodeExecutionStrReplaceResultBlock`

NewMRBetaTextEditorCodeExecutionStrReplaceResultBlock instantiates a new MRBetaTextEditorCodeExecutionStrReplaceResultBlock object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMRBetaTextEditorCodeExecutionStrReplaceResultBlockWithDefaults

`func NewMRBetaTextEditorCodeExecutionStrReplaceResultBlockWithDefaults() *MRBetaTextEditorCodeExecutionStrReplaceResultBlock`

NewMRBetaTextEditorCodeExecutionStrReplaceResultBlockWithDefaults instantiates a new MRBetaTextEditorCodeExecutionStrReplaceResultBlock object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetLines() []string`

GetLines returns the Lines field if non-nil, zero value otherwise.

### GetLinesOk

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetLinesOk() (*[]string, bool)`

GetLinesOk returns a tuple with the Lines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetLines(v []string)`

SetLines sets Lines field to given value.

### HasLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) HasLines() bool`

HasLines returns a boolean if a field has been set.

### SetLinesNil

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetLinesNil(b bool)`

 SetLinesNil sets the value for Lines to be an explicit nil

### UnsetLines
`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) UnsetLines()`

UnsetLines ensures that no value is present for Lines, not even an explicit nil
### GetNewLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetNewLines() int32`

GetNewLines returns the NewLines field if non-nil, zero value otherwise.

### GetNewLinesOk

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetNewLinesOk() (*int32, bool)`

GetNewLinesOk returns a tuple with the NewLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetNewLines(v int32)`

SetNewLines sets NewLines field to given value.

### HasNewLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) HasNewLines() bool`

HasNewLines returns a boolean if a field has been set.

### SetNewLinesNil

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetNewLinesNil(b bool)`

 SetNewLinesNil sets the value for NewLines to be an explicit nil

### UnsetNewLines
`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) UnsetNewLines()`

UnsetNewLines ensures that no value is present for NewLines, not even an explicit nil
### GetNewStart

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetNewStart() int32`

GetNewStart returns the NewStart field if non-nil, zero value otherwise.

### GetNewStartOk

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetNewStartOk() (*int32, bool)`

GetNewStartOk returns a tuple with the NewStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewStart

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetNewStart(v int32)`

SetNewStart sets NewStart field to given value.

### HasNewStart

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) HasNewStart() bool`

HasNewStart returns a boolean if a field has been set.

### SetNewStartNil

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetNewStartNil(b bool)`

 SetNewStartNil sets the value for NewStart to be an explicit nil

### UnsetNewStart
`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) UnsetNewStart()`

UnsetNewStart ensures that no value is present for NewStart, not even an explicit nil
### GetOldLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetOldLines() int32`

GetOldLines returns the OldLines field if non-nil, zero value otherwise.

### GetOldLinesOk

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetOldLinesOk() (*int32, bool)`

GetOldLinesOk returns a tuple with the OldLines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOldLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetOldLines(v int32)`

SetOldLines sets OldLines field to given value.

### HasOldLines

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) HasOldLines() bool`

HasOldLines returns a boolean if a field has been set.

### SetOldLinesNil

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetOldLinesNil(b bool)`

 SetOldLinesNil sets the value for OldLines to be an explicit nil

### UnsetOldLines
`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) UnsetOldLines()`

UnsetOldLines ensures that no value is present for OldLines, not even an explicit nil
### GetOldStart

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetOldStart() int32`

GetOldStart returns the OldStart field if non-nil, zero value otherwise.

### GetOldStartOk

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetOldStartOk() (*int32, bool)`

GetOldStartOk returns a tuple with the OldStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOldStart

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetOldStart(v int32)`

SetOldStart sets OldStart field to given value.

### HasOldStart

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) HasOldStart() bool`

HasOldStart returns a boolean if a field has been set.

### SetOldStartNil

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetOldStartNil(b bool)`

 SetOldStartNil sets the value for OldStart to be an explicit nil

### UnsetOldStart
`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) UnsetOldStart()`

UnsetOldStart ensures that no value is present for OldStart, not even an explicit nil
### GetType

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MRBetaTextEditorCodeExecutionStrReplaceResultBlock) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


