# WorkspaceReindexResume

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]WorkspaceReindexResumeStore**](WorkspaceReindexResumeStore.md) | Those refused, then those only held up, then those resumed, 500 at most. The counts are of them all. | 
**Left** | **int32** | Those still paused that another call may resume: not reached in time, held up for a reason that passes, refused when their store grew during the call, or paused since this one began, those it resumed included. | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.workspace_reindex.resume"]
**Refused** | **int32** | Those that stay paused until the reason &#x60;data&#x60; gives is put right. | 
**Resumed** | **int32** | The re-indexes this call resumed. | 

## Methods

### NewWorkspaceReindexResume

`func NewWorkspaceReindexResume(data []WorkspaceReindexResumeStore, left int32, refused int32, resumed int32, ) *WorkspaceReindexResume`

NewWorkspaceReindexResume instantiates a new WorkspaceReindexResume object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkspaceReindexResumeWithDefaults

`func NewWorkspaceReindexResumeWithDefaults() *WorkspaceReindexResume`

NewWorkspaceReindexResumeWithDefaults instantiates a new WorkspaceReindexResume object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *WorkspaceReindexResume) GetData() []WorkspaceReindexResumeStore`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *WorkspaceReindexResume) GetDataOk() (*[]WorkspaceReindexResumeStore, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *WorkspaceReindexResume) SetData(v []WorkspaceReindexResumeStore)`

SetData sets Data field to given value.


### GetLeft

`func (o *WorkspaceReindexResume) GetLeft() int32`

GetLeft returns the Left field if non-nil, zero value otherwise.

### GetLeftOk

`func (o *WorkspaceReindexResume) GetLeftOk() (*int32, bool)`

GetLeftOk returns a tuple with the Left field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLeft

`func (o *WorkspaceReindexResume) SetLeft(v int32)`

SetLeft sets Left field to given value.


### GetObject

`func (o *WorkspaceReindexResume) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *WorkspaceReindexResume) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *WorkspaceReindexResume) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *WorkspaceReindexResume) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetRefused

`func (o *WorkspaceReindexResume) GetRefused() int32`

GetRefused returns the Refused field if non-nil, zero value otherwise.

### GetRefusedOk

`func (o *WorkspaceReindexResume) GetRefusedOk() (*int32, bool)`

GetRefusedOk returns a tuple with the Refused field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefused

`func (o *WorkspaceReindexResume) SetRefused(v int32)`

SetRefused sets Refused field to given value.


### GetResumed

`func (o *WorkspaceReindexResume) GetResumed() int32`

GetResumed returns the Resumed field if non-nil, zero value otherwise.

### GetResumedOk

`func (o *WorkspaceReindexResume) GetResumedOk() (*int32, bool)`

GetResumedOk returns a tuple with the Resumed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResumed

`func (o *WorkspaceReindexResume) SetResumed(v int32)`

SetResumed sets Resumed field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


