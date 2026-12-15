# CCKChoiceDelta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Audio** | Pointer to [**NullableCCKChoiceDeltaAudio**](CCKChoiceDeltaAudio.md) |  | [optional] 
**Content** | Pointer to **NullableString** |  | [optional] 
**FunctionCall** | Pointer to [**NullableCCKChoiceDeltaFunctionCall**](CCKChoiceDeltaFunctionCall.md) |  | [optional] 
**Refusal** | Pointer to **NullableString** |  | [optional] 
**Role** | Pointer to **NullableString** |  | [optional] 
**ToolCalls** | Pointer to [**[]CCKChoiceDeltaToolCall**](CCKChoiceDeltaToolCall.md) |  | [optional] 
**Reasoning** | Pointer to **NullableString** | Filter to a single event type or metric name (e.g. &#39;tool_result&#39;, &#39;claude_code.commit.count&#39;) | [optional] 
**Annotations** | Pointer to **[]map[string]interface{}** |  | [optional] 
**ExtraContent** | Pointer to **map[string]interface{}** |  | [optional] 
**Images** | Pointer to [**[]CCKImageContent**](CCKImageContent.md) |  | [optional] 

## Methods

### NewCCKChoiceDelta

`func NewCCKChoiceDelta() *CCKChoiceDelta`

NewCCKChoiceDelta instantiates a new CCKChoiceDelta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCCKChoiceDeltaWithDefaults

`func NewCCKChoiceDeltaWithDefaults() *CCKChoiceDelta`

NewCCKChoiceDeltaWithDefaults instantiates a new CCKChoiceDelta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAudio

`func (o *CCKChoiceDelta) GetAudio() CCKChoiceDeltaAudio`

GetAudio returns the Audio field if non-nil, zero value otherwise.

### GetAudioOk

`func (o *CCKChoiceDelta) GetAudioOk() (*CCKChoiceDeltaAudio, bool)`

GetAudioOk returns a tuple with the Audio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAudio

`func (o *CCKChoiceDelta) SetAudio(v CCKChoiceDeltaAudio)`

SetAudio sets Audio field to given value.

### HasAudio

`func (o *CCKChoiceDelta) HasAudio() bool`

HasAudio returns a boolean if a field has been set.

### SetAudioNil

`func (o *CCKChoiceDelta) SetAudioNil(b bool)`

 SetAudioNil sets the value for Audio to be an explicit nil

### UnsetAudio
`func (o *CCKChoiceDelta) UnsetAudio()`

UnsetAudio ensures that no value is present for Audio, not even an explicit nil
### GetContent

`func (o *CCKChoiceDelta) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *CCKChoiceDelta) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *CCKChoiceDelta) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *CCKChoiceDelta) HasContent() bool`

HasContent returns a boolean if a field has been set.

### SetContentNil

`func (o *CCKChoiceDelta) SetContentNil(b bool)`

 SetContentNil sets the value for Content to be an explicit nil

### UnsetContent
`func (o *CCKChoiceDelta) UnsetContent()`

UnsetContent ensures that no value is present for Content, not even an explicit nil
### GetFunctionCall

`func (o *CCKChoiceDelta) GetFunctionCall() CCKChoiceDeltaFunctionCall`

GetFunctionCall returns the FunctionCall field if non-nil, zero value otherwise.

### GetFunctionCallOk

`func (o *CCKChoiceDelta) GetFunctionCallOk() (*CCKChoiceDeltaFunctionCall, bool)`

GetFunctionCallOk returns a tuple with the FunctionCall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFunctionCall

`func (o *CCKChoiceDelta) SetFunctionCall(v CCKChoiceDeltaFunctionCall)`

SetFunctionCall sets FunctionCall field to given value.

### HasFunctionCall

`func (o *CCKChoiceDelta) HasFunctionCall() bool`

HasFunctionCall returns a boolean if a field has been set.

### SetFunctionCallNil

`func (o *CCKChoiceDelta) SetFunctionCallNil(b bool)`

 SetFunctionCallNil sets the value for FunctionCall to be an explicit nil

### UnsetFunctionCall
`func (o *CCKChoiceDelta) UnsetFunctionCall()`

UnsetFunctionCall ensures that no value is present for FunctionCall, not even an explicit nil
### GetRefusal

`func (o *CCKChoiceDelta) GetRefusal() string`

GetRefusal returns the Refusal field if non-nil, zero value otherwise.

### GetRefusalOk

`func (o *CCKChoiceDelta) GetRefusalOk() (*string, bool)`

GetRefusalOk returns a tuple with the Refusal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefusal

`func (o *CCKChoiceDelta) SetRefusal(v string)`

SetRefusal sets Refusal field to given value.

### HasRefusal

`func (o *CCKChoiceDelta) HasRefusal() bool`

HasRefusal returns a boolean if a field has been set.

### SetRefusalNil

`func (o *CCKChoiceDelta) SetRefusalNil(b bool)`

 SetRefusalNil sets the value for Refusal to be an explicit nil

### UnsetRefusal
`func (o *CCKChoiceDelta) UnsetRefusal()`

UnsetRefusal ensures that no value is present for Refusal, not even an explicit nil
### GetRole

`func (o *CCKChoiceDelta) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *CCKChoiceDelta) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *CCKChoiceDelta) SetRole(v string)`

SetRole sets Role field to given value.

### HasRole

`func (o *CCKChoiceDelta) HasRole() bool`

HasRole returns a boolean if a field has been set.

### SetRoleNil

`func (o *CCKChoiceDelta) SetRoleNil(b bool)`

 SetRoleNil sets the value for Role to be an explicit nil

### UnsetRole
`func (o *CCKChoiceDelta) UnsetRole()`

UnsetRole ensures that no value is present for Role, not even an explicit nil
### GetToolCalls

`func (o *CCKChoiceDelta) GetToolCalls() []CCKChoiceDeltaToolCall`

GetToolCalls returns the ToolCalls field if non-nil, zero value otherwise.

### GetToolCallsOk

`func (o *CCKChoiceDelta) GetToolCallsOk() (*[]CCKChoiceDeltaToolCall, bool)`

GetToolCallsOk returns a tuple with the ToolCalls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToolCalls

`func (o *CCKChoiceDelta) SetToolCalls(v []CCKChoiceDeltaToolCall)`

SetToolCalls sets ToolCalls field to given value.

### HasToolCalls

`func (o *CCKChoiceDelta) HasToolCalls() bool`

HasToolCalls returns a boolean if a field has been set.

### SetToolCallsNil

`func (o *CCKChoiceDelta) SetToolCallsNil(b bool)`

 SetToolCallsNil sets the value for ToolCalls to be an explicit nil

### UnsetToolCalls
`func (o *CCKChoiceDelta) UnsetToolCalls()`

UnsetToolCalls ensures that no value is present for ToolCalls, not even an explicit nil
### GetReasoning

`func (o *CCKChoiceDelta) GetReasoning() string`

GetReasoning returns the Reasoning field if non-nil, zero value otherwise.

### GetReasoningOk

`func (o *CCKChoiceDelta) GetReasoningOk() (*string, bool)`

GetReasoningOk returns a tuple with the Reasoning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasoning

`func (o *CCKChoiceDelta) SetReasoning(v string)`

SetReasoning sets Reasoning field to given value.

### HasReasoning

`func (o *CCKChoiceDelta) HasReasoning() bool`

HasReasoning returns a boolean if a field has been set.

### SetReasoningNil

`func (o *CCKChoiceDelta) SetReasoningNil(b bool)`

 SetReasoningNil sets the value for Reasoning to be an explicit nil

### UnsetReasoning
`func (o *CCKChoiceDelta) UnsetReasoning()`

UnsetReasoning ensures that no value is present for Reasoning, not even an explicit nil
### GetAnnotations

`func (o *CCKChoiceDelta) GetAnnotations() []map[string]interface{}`

GetAnnotations returns the Annotations field if non-nil, zero value otherwise.

### GetAnnotationsOk

`func (o *CCKChoiceDelta) GetAnnotationsOk() (*[]map[string]interface{}, bool)`

GetAnnotationsOk returns a tuple with the Annotations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnnotations

`func (o *CCKChoiceDelta) SetAnnotations(v []map[string]interface{})`

SetAnnotations sets Annotations field to given value.

### HasAnnotations

`func (o *CCKChoiceDelta) HasAnnotations() bool`

HasAnnotations returns a boolean if a field has been set.

### SetAnnotationsNil

`func (o *CCKChoiceDelta) SetAnnotationsNil(b bool)`

 SetAnnotationsNil sets the value for Annotations to be an explicit nil

### UnsetAnnotations
`func (o *CCKChoiceDelta) UnsetAnnotations()`

UnsetAnnotations ensures that no value is present for Annotations, not even an explicit nil
### GetExtraContent

`func (o *CCKChoiceDelta) GetExtraContent() map[string]interface{}`

GetExtraContent returns the ExtraContent field if non-nil, zero value otherwise.

### GetExtraContentOk

`func (o *CCKChoiceDelta) GetExtraContentOk() (*map[string]interface{}, bool)`

GetExtraContentOk returns a tuple with the ExtraContent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtraContent

`func (o *CCKChoiceDelta) SetExtraContent(v map[string]interface{})`

SetExtraContent sets ExtraContent field to given value.

### HasExtraContent

`func (o *CCKChoiceDelta) HasExtraContent() bool`

HasExtraContent returns a boolean if a field has been set.

### SetExtraContentNil

`func (o *CCKChoiceDelta) SetExtraContentNil(b bool)`

 SetExtraContentNil sets the value for ExtraContent to be an explicit nil

### UnsetExtraContent
`func (o *CCKChoiceDelta) UnsetExtraContent()`

UnsetExtraContent ensures that no value is present for ExtraContent, not even an explicit nil
### GetImages

`func (o *CCKChoiceDelta) GetImages() []CCKImageContent`

GetImages returns the Images field if non-nil, zero value otherwise.

### GetImagesOk

`func (o *CCKChoiceDelta) GetImagesOk() (*[]CCKImageContent, bool)`

GetImagesOk returns a tuple with the Images field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImages

`func (o *CCKChoiceDelta) SetImages(v []CCKImageContent)`

SetImages sets Images field to given value.

### HasImages

`func (o *CCKChoiceDelta) HasImages() bool`

HasImages returns a boolean if a field has been set.

### SetImagesNil

`func (o *CCKChoiceDelta) SetImagesNil(b bool)`

 SetImagesNil sets the value for Images to be an explicit nil

### UnsetImages
`func (o *CCKChoiceDelta) UnsetImages()`

UnsetImages ensures that no value is present for Images, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


