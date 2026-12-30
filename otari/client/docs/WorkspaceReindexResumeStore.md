# WorkspaceReindexResumeStore

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Refusal** | [**NullableReindexRefusal**](ReindexRefusal.md) | Null when it was resumed, even if it has paused again since. | 
**ReindexId** | **string** |  | 
**Resumed** | **bool** |  | 
**VectorStoreId** | **string** |  | 

## Methods

### NewWorkspaceReindexResumeStore

`func NewWorkspaceReindexResumeStore(refusal NullableReindexRefusal, reindexId string, resumed bool, vectorStoreId string, ) *WorkspaceReindexResumeStore`

NewWorkspaceReindexResumeStore instantiates a new WorkspaceReindexResumeStore object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkspaceReindexResumeStoreWithDefaults

`func NewWorkspaceReindexResumeStoreWithDefaults() *WorkspaceReindexResumeStore`

NewWorkspaceReindexResumeStoreWithDefaults instantiates a new WorkspaceReindexResumeStore object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRefusal

`func (o *WorkspaceReindexResumeStore) GetRefusal() ReindexRefusal`

GetRefusal returns the Refusal field if non-nil, zero value otherwise.

### GetRefusalOk

`func (o *WorkspaceReindexResumeStore) GetRefusalOk() (*ReindexRefusal, bool)`

GetRefusalOk returns a tuple with the Refusal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefusal

`func (o *WorkspaceReindexResumeStore) SetRefusal(v ReindexRefusal)`

SetRefusal sets Refusal field to given value.


### SetRefusalNil

`func (o *WorkspaceReindexResumeStore) SetRefusalNil(b bool)`

 SetRefusalNil sets the value for Refusal to be an explicit nil

### UnsetRefusal
`func (o *WorkspaceReindexResumeStore) UnsetRefusal()`

UnsetRefusal ensures that no value is present for Refusal, not even an explicit nil
### GetReindexId

`func (o *WorkspaceReindexResumeStore) GetReindexId() string`

GetReindexId returns the ReindexId field if non-nil, zero value otherwise.

### GetReindexIdOk

`func (o *WorkspaceReindexResumeStore) GetReindexIdOk() (*string, bool)`

GetReindexIdOk returns a tuple with the ReindexId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReindexId

`func (o *WorkspaceReindexResumeStore) SetReindexId(v string)`

SetReindexId sets ReindexId field to given value.


### GetResumed

`func (o *WorkspaceReindexResumeStore) GetResumed() bool`

GetResumed returns the Resumed field if non-nil, zero value otherwise.

### GetResumedOk

`func (o *WorkspaceReindexResumeStore) GetResumedOk() (*bool, bool)`

GetResumedOk returns a tuple with the Resumed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResumed

`func (o *WorkspaceReindexResumeStore) SetResumed(v bool)`

SetResumed sets Resumed field to given value.


### GetVectorStoreId

`func (o *WorkspaceReindexResumeStore) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *WorkspaceReindexResumeStore) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *WorkspaceReindexResumeStore) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


