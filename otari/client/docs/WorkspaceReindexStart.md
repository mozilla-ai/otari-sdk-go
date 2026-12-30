# WorkspaceReindexStart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]WorkspaceReindexStore**](WorkspaceReindexStore.md) |  | 
**EstimatedCostUsd** | **NullableString** | What the re-indexes this call started are expected to cost. Null where the model has no known price, and when none was started. | 
**FirstId** | **NullableString** |  | 
**HasMore** | **bool** |  | 
**LastId** | **NullableString** |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.workspace_reindex"]
**Refusals** | [**[]WorkspaceReindexRefusal**](WorkspaceReindexRefusal.md) | The stores this call tried and could not start, those that only have to wait first, 500 at most. They are still &#x60;to_move&#x60;. | 
**SearchAccess** | [**NullableSearchAccess**](SearchAccess.md) |  | 
**Started** | **int32** | The re-indexes this call started. | 
**StoreCounts** | [**StoreStandings**](StoreStandings.md) |  | 
**To** | [**EmbeddingSettings**](EmbeddingSettings.md) |  | 

## Methods

### NewWorkspaceReindexStart

`func NewWorkspaceReindexStart(data []WorkspaceReindexStore, estimatedCostUsd NullableString, firstId NullableString, hasMore bool, lastId NullableString, refusals []WorkspaceReindexRefusal, searchAccess NullableSearchAccess, started int32, storeCounts StoreStandings, to EmbeddingSettings, ) *WorkspaceReindexStart`

NewWorkspaceReindexStart instantiates a new WorkspaceReindexStart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkspaceReindexStartWithDefaults

`func NewWorkspaceReindexStartWithDefaults() *WorkspaceReindexStart`

NewWorkspaceReindexStartWithDefaults instantiates a new WorkspaceReindexStart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *WorkspaceReindexStart) GetData() []WorkspaceReindexStore`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *WorkspaceReindexStart) GetDataOk() (*[]WorkspaceReindexStore, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *WorkspaceReindexStart) SetData(v []WorkspaceReindexStore)`

SetData sets Data field to given value.


### GetEstimatedCostUsd

`func (o *WorkspaceReindexStart) GetEstimatedCostUsd() string`

GetEstimatedCostUsd returns the EstimatedCostUsd field if non-nil, zero value otherwise.

### GetEstimatedCostUsdOk

`func (o *WorkspaceReindexStart) GetEstimatedCostUsdOk() (*string, bool)`

GetEstimatedCostUsdOk returns a tuple with the EstimatedCostUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCostUsd

`func (o *WorkspaceReindexStart) SetEstimatedCostUsd(v string)`

SetEstimatedCostUsd sets EstimatedCostUsd field to given value.


### SetEstimatedCostUsdNil

`func (o *WorkspaceReindexStart) SetEstimatedCostUsdNil(b bool)`

 SetEstimatedCostUsdNil sets the value for EstimatedCostUsd to be an explicit nil

### UnsetEstimatedCostUsd
`func (o *WorkspaceReindexStart) UnsetEstimatedCostUsd()`

UnsetEstimatedCostUsd ensures that no value is present for EstimatedCostUsd, not even an explicit nil
### GetFirstId

`func (o *WorkspaceReindexStart) GetFirstId() string`

GetFirstId returns the FirstId field if non-nil, zero value otherwise.

### GetFirstIdOk

`func (o *WorkspaceReindexStart) GetFirstIdOk() (*string, bool)`

GetFirstIdOk returns a tuple with the FirstId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstId

`func (o *WorkspaceReindexStart) SetFirstId(v string)`

SetFirstId sets FirstId field to given value.


### SetFirstIdNil

`func (o *WorkspaceReindexStart) SetFirstIdNil(b bool)`

 SetFirstIdNil sets the value for FirstId to be an explicit nil

### UnsetFirstId
`func (o *WorkspaceReindexStart) UnsetFirstId()`

UnsetFirstId ensures that no value is present for FirstId, not even an explicit nil
### GetHasMore

`func (o *WorkspaceReindexStart) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *WorkspaceReindexStart) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *WorkspaceReindexStart) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetLastId

`func (o *WorkspaceReindexStart) GetLastId() string`

GetLastId returns the LastId field if non-nil, zero value otherwise.

### GetLastIdOk

`func (o *WorkspaceReindexStart) GetLastIdOk() (*string, bool)`

GetLastIdOk returns a tuple with the LastId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastId

`func (o *WorkspaceReindexStart) SetLastId(v string)`

SetLastId sets LastId field to given value.


### SetLastIdNil

`func (o *WorkspaceReindexStart) SetLastIdNil(b bool)`

 SetLastIdNil sets the value for LastId to be an explicit nil

### UnsetLastId
`func (o *WorkspaceReindexStart) UnsetLastId()`

UnsetLastId ensures that no value is present for LastId, not even an explicit nil
### GetObject

`func (o *WorkspaceReindexStart) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *WorkspaceReindexStart) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *WorkspaceReindexStart) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *WorkspaceReindexStart) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetRefusals

`func (o *WorkspaceReindexStart) GetRefusals() []WorkspaceReindexRefusal`

GetRefusals returns the Refusals field if non-nil, zero value otherwise.

### GetRefusalsOk

`func (o *WorkspaceReindexStart) GetRefusalsOk() (*[]WorkspaceReindexRefusal, bool)`

GetRefusalsOk returns a tuple with the Refusals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefusals

`func (o *WorkspaceReindexStart) SetRefusals(v []WorkspaceReindexRefusal)`

SetRefusals sets Refusals field to given value.


### GetSearchAccess

`func (o *WorkspaceReindexStart) GetSearchAccess() SearchAccess`

GetSearchAccess returns the SearchAccess field if non-nil, zero value otherwise.

### GetSearchAccessOk

`func (o *WorkspaceReindexStart) GetSearchAccessOk() (*SearchAccess, bool)`

GetSearchAccessOk returns a tuple with the SearchAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchAccess

`func (o *WorkspaceReindexStart) SetSearchAccess(v SearchAccess)`

SetSearchAccess sets SearchAccess field to given value.


### SetSearchAccessNil

`func (o *WorkspaceReindexStart) SetSearchAccessNil(b bool)`

 SetSearchAccessNil sets the value for SearchAccess to be an explicit nil

### UnsetSearchAccess
`func (o *WorkspaceReindexStart) UnsetSearchAccess()`

UnsetSearchAccess ensures that no value is present for SearchAccess, not even an explicit nil
### GetStarted

`func (o *WorkspaceReindexStart) GetStarted() int32`

GetStarted returns the Started field if non-nil, zero value otherwise.

### GetStartedOk

`func (o *WorkspaceReindexStart) GetStartedOk() (*int32, bool)`

GetStartedOk returns a tuple with the Started field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStarted

`func (o *WorkspaceReindexStart) SetStarted(v int32)`

SetStarted sets Started field to given value.


### GetStoreCounts

`func (o *WorkspaceReindexStart) GetStoreCounts() StoreStandings`

GetStoreCounts returns the StoreCounts field if non-nil, zero value otherwise.

### GetStoreCountsOk

`func (o *WorkspaceReindexStart) GetStoreCountsOk() (*StoreStandings, bool)`

GetStoreCountsOk returns a tuple with the StoreCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStoreCounts

`func (o *WorkspaceReindexStart) SetStoreCounts(v StoreStandings)`

SetStoreCounts sets StoreCounts field to given value.


### GetTo

`func (o *WorkspaceReindexStart) GetTo() EmbeddingSettings`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *WorkspaceReindexStart) GetToOk() (*EmbeddingSettings, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *WorkspaceReindexStart) SetTo(v EmbeddingSettings)`

SetTo sets To field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


