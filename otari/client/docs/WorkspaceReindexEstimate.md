# WorkspaceReindexEstimate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]WorkspaceReindexStore**](WorkspaceReindexStore.md) |  | 
**EstimatedCostUsd** | **NullableString** | Null where the model has no known price. A deployment that requires prices then refuses the start (402). | 
**EstimatedIndexBytes** | **NullableInt32** | The text and vectors the new indexes will hold, before what the database adds. Null when embedding_dimension is left out. | 
**EstimatedTokens** | **int32** | Their text at about four bytes a token, overlap included. | 
**FileCount** | **int32** |  | 
**FirstId** | **NullableString** |  | 
**HasMore** | **bool** |  | 
**LastId** | **NullableString** |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.workspace_reindex.estimate"]
**PassagesSplitAboveTokens** | **NullableInt32** | Passages longer than this are cut for the new model. Null where its limit is not known. | 
**SearchAccess** | [**NullableSearchAccess**](SearchAccess.md) |  | 
**StoreCounts** | [**StoreStandings**](StoreStandings.md) |  | 
**To** | [**EmbeddingSettings**](EmbeddingSettings.md) |  | 

## Methods

### NewWorkspaceReindexEstimate

`func NewWorkspaceReindexEstimate(data []WorkspaceReindexStore, estimatedCostUsd NullableString, estimatedIndexBytes NullableInt32, estimatedTokens int32, fileCount int32, firstId NullableString, hasMore bool, lastId NullableString, passagesSplitAboveTokens NullableInt32, searchAccess NullableSearchAccess, storeCounts StoreStandings, to EmbeddingSettings, ) *WorkspaceReindexEstimate`

NewWorkspaceReindexEstimate instantiates a new WorkspaceReindexEstimate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkspaceReindexEstimateWithDefaults

`func NewWorkspaceReindexEstimateWithDefaults() *WorkspaceReindexEstimate`

NewWorkspaceReindexEstimateWithDefaults instantiates a new WorkspaceReindexEstimate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *WorkspaceReindexEstimate) GetData() []WorkspaceReindexStore`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *WorkspaceReindexEstimate) GetDataOk() (*[]WorkspaceReindexStore, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *WorkspaceReindexEstimate) SetData(v []WorkspaceReindexStore)`

SetData sets Data field to given value.


### GetEstimatedCostUsd

`func (o *WorkspaceReindexEstimate) GetEstimatedCostUsd() string`

GetEstimatedCostUsd returns the EstimatedCostUsd field if non-nil, zero value otherwise.

### GetEstimatedCostUsdOk

`func (o *WorkspaceReindexEstimate) GetEstimatedCostUsdOk() (*string, bool)`

GetEstimatedCostUsdOk returns a tuple with the EstimatedCostUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCostUsd

`func (o *WorkspaceReindexEstimate) SetEstimatedCostUsd(v string)`

SetEstimatedCostUsd sets EstimatedCostUsd field to given value.


### SetEstimatedCostUsdNil

`func (o *WorkspaceReindexEstimate) SetEstimatedCostUsdNil(b bool)`

 SetEstimatedCostUsdNil sets the value for EstimatedCostUsd to be an explicit nil

### UnsetEstimatedCostUsd
`func (o *WorkspaceReindexEstimate) UnsetEstimatedCostUsd()`

UnsetEstimatedCostUsd ensures that no value is present for EstimatedCostUsd, not even an explicit nil
### GetEstimatedIndexBytes

`func (o *WorkspaceReindexEstimate) GetEstimatedIndexBytes() int32`

GetEstimatedIndexBytes returns the EstimatedIndexBytes field if non-nil, zero value otherwise.

### GetEstimatedIndexBytesOk

`func (o *WorkspaceReindexEstimate) GetEstimatedIndexBytesOk() (*int32, bool)`

GetEstimatedIndexBytesOk returns a tuple with the EstimatedIndexBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedIndexBytes

`func (o *WorkspaceReindexEstimate) SetEstimatedIndexBytes(v int32)`

SetEstimatedIndexBytes sets EstimatedIndexBytes field to given value.


### SetEstimatedIndexBytesNil

`func (o *WorkspaceReindexEstimate) SetEstimatedIndexBytesNil(b bool)`

 SetEstimatedIndexBytesNil sets the value for EstimatedIndexBytes to be an explicit nil

### UnsetEstimatedIndexBytes
`func (o *WorkspaceReindexEstimate) UnsetEstimatedIndexBytes()`

UnsetEstimatedIndexBytes ensures that no value is present for EstimatedIndexBytes, not even an explicit nil
### GetEstimatedTokens

`func (o *WorkspaceReindexEstimate) GetEstimatedTokens() int32`

GetEstimatedTokens returns the EstimatedTokens field if non-nil, zero value otherwise.

### GetEstimatedTokensOk

`func (o *WorkspaceReindexEstimate) GetEstimatedTokensOk() (*int32, bool)`

GetEstimatedTokensOk returns a tuple with the EstimatedTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedTokens

`func (o *WorkspaceReindexEstimate) SetEstimatedTokens(v int32)`

SetEstimatedTokens sets EstimatedTokens field to given value.


### GetFileCount

`func (o *WorkspaceReindexEstimate) GetFileCount() int32`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *WorkspaceReindexEstimate) GetFileCountOk() (*int32, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *WorkspaceReindexEstimate) SetFileCount(v int32)`

SetFileCount sets FileCount field to given value.


### GetFirstId

`func (o *WorkspaceReindexEstimate) GetFirstId() string`

GetFirstId returns the FirstId field if non-nil, zero value otherwise.

### GetFirstIdOk

`func (o *WorkspaceReindexEstimate) GetFirstIdOk() (*string, bool)`

GetFirstIdOk returns a tuple with the FirstId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstId

`func (o *WorkspaceReindexEstimate) SetFirstId(v string)`

SetFirstId sets FirstId field to given value.


### SetFirstIdNil

`func (o *WorkspaceReindexEstimate) SetFirstIdNil(b bool)`

 SetFirstIdNil sets the value for FirstId to be an explicit nil

### UnsetFirstId
`func (o *WorkspaceReindexEstimate) UnsetFirstId()`

UnsetFirstId ensures that no value is present for FirstId, not even an explicit nil
### GetHasMore

`func (o *WorkspaceReindexEstimate) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *WorkspaceReindexEstimate) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *WorkspaceReindexEstimate) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetLastId

`func (o *WorkspaceReindexEstimate) GetLastId() string`

GetLastId returns the LastId field if non-nil, zero value otherwise.

### GetLastIdOk

`func (o *WorkspaceReindexEstimate) GetLastIdOk() (*string, bool)`

GetLastIdOk returns a tuple with the LastId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastId

`func (o *WorkspaceReindexEstimate) SetLastId(v string)`

SetLastId sets LastId field to given value.


### SetLastIdNil

`func (o *WorkspaceReindexEstimate) SetLastIdNil(b bool)`

 SetLastIdNil sets the value for LastId to be an explicit nil

### UnsetLastId
`func (o *WorkspaceReindexEstimate) UnsetLastId()`

UnsetLastId ensures that no value is present for LastId, not even an explicit nil
### GetObject

`func (o *WorkspaceReindexEstimate) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *WorkspaceReindexEstimate) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *WorkspaceReindexEstimate) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *WorkspaceReindexEstimate) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetPassagesSplitAboveTokens

`func (o *WorkspaceReindexEstimate) GetPassagesSplitAboveTokens() int32`

GetPassagesSplitAboveTokens returns the PassagesSplitAboveTokens field if non-nil, zero value otherwise.

### GetPassagesSplitAboveTokensOk

`func (o *WorkspaceReindexEstimate) GetPassagesSplitAboveTokensOk() (*int32, bool)`

GetPassagesSplitAboveTokensOk returns a tuple with the PassagesSplitAboveTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassagesSplitAboveTokens

`func (o *WorkspaceReindexEstimate) SetPassagesSplitAboveTokens(v int32)`

SetPassagesSplitAboveTokens sets PassagesSplitAboveTokens field to given value.


### SetPassagesSplitAboveTokensNil

`func (o *WorkspaceReindexEstimate) SetPassagesSplitAboveTokensNil(b bool)`

 SetPassagesSplitAboveTokensNil sets the value for PassagesSplitAboveTokens to be an explicit nil

### UnsetPassagesSplitAboveTokens
`func (o *WorkspaceReindexEstimate) UnsetPassagesSplitAboveTokens()`

UnsetPassagesSplitAboveTokens ensures that no value is present for PassagesSplitAboveTokens, not even an explicit nil
### GetSearchAccess

`func (o *WorkspaceReindexEstimate) GetSearchAccess() SearchAccess`

GetSearchAccess returns the SearchAccess field if non-nil, zero value otherwise.

### GetSearchAccessOk

`func (o *WorkspaceReindexEstimate) GetSearchAccessOk() (*SearchAccess, bool)`

GetSearchAccessOk returns a tuple with the SearchAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchAccess

`func (o *WorkspaceReindexEstimate) SetSearchAccess(v SearchAccess)`

SetSearchAccess sets SearchAccess field to given value.


### SetSearchAccessNil

`func (o *WorkspaceReindexEstimate) SetSearchAccessNil(b bool)`

 SetSearchAccessNil sets the value for SearchAccess to be an explicit nil

### UnsetSearchAccess
`func (o *WorkspaceReindexEstimate) UnsetSearchAccess()`

UnsetSearchAccess ensures that no value is present for SearchAccess, not even an explicit nil
### GetStoreCounts

`func (o *WorkspaceReindexEstimate) GetStoreCounts() StoreStandings`

GetStoreCounts returns the StoreCounts field if non-nil, zero value otherwise.

### GetStoreCountsOk

`func (o *WorkspaceReindexEstimate) GetStoreCountsOk() (*StoreStandings, bool)`

GetStoreCountsOk returns a tuple with the StoreCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStoreCounts

`func (o *WorkspaceReindexEstimate) SetStoreCounts(v StoreStandings)`

SetStoreCounts sets StoreCounts field to given value.


### GetTo

`func (o *WorkspaceReindexEstimate) GetTo() EmbeddingSettings`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *WorkspaceReindexEstimate) GetToOk() (*EmbeddingSettings, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *WorkspaceReindexEstimate) SetTo(v EmbeddingSettings)`

SetTo sets To field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


