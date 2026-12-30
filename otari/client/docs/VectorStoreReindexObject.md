# VectorStoreReindexObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompletedAt** | **NullableInt32** |  | 
**CostUsd** | **NullableString** | What its embedding calls have cost so far. Null while none of them had a price. | 
**CreatedAt** | **int32** |  | 
**Error** | [**NullableReindexError**](ReindexError.md) |  | 
**EstimatedCostUsd** | **NullableString** | What the start expected the whole re-index to cost. Null where the model had no known price. | 
**FileCounts** | [**FileCounts**](FileCounts.md) |  | 
**From** | [**EmbeddingSettings**](EmbeddingSettings.md) |  | 
**Id** | **string** |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.reindex"]
**OldIndexKeptUntil** | **NullableInt32** |  | 
**RollsBack** | **NullableString** |  | 
**SearchAccess** | Pointer to [**NullableSearchAccess**](SearchAccess.md) |  | [optional] 
**SkipFailedFiles** | **bool** | Whether it was started to leave out files that cannot be brought over, up to one in ten. Asking again for a re-index under way does not change it. | 
**Status** | **string** |  | 
**To** | [**EmbeddingSettings**](EmbeddingSettings.md) |  | 
**VectorStoreId** | **string** |  | 

## Methods

### NewVectorStoreReindexObject

`func NewVectorStoreReindexObject(completedAt NullableInt32, costUsd NullableString, createdAt int32, error_ NullableReindexError, estimatedCostUsd NullableString, fileCounts FileCounts, from EmbeddingSettings, id string, oldIndexKeptUntil NullableInt32, rollsBack NullableString, skipFailedFiles bool, status string, to EmbeddingSettings, vectorStoreId string, ) *VectorStoreReindexObject`

NewVectorStoreReindexObject instantiates a new VectorStoreReindexObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreReindexObjectWithDefaults

`func NewVectorStoreReindexObjectWithDefaults() *VectorStoreReindexObject`

NewVectorStoreReindexObjectWithDefaults instantiates a new VectorStoreReindexObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompletedAt

`func (o *VectorStoreReindexObject) GetCompletedAt() int32`

GetCompletedAt returns the CompletedAt field if non-nil, zero value otherwise.

### GetCompletedAtOk

`func (o *VectorStoreReindexObject) GetCompletedAtOk() (*int32, bool)`

GetCompletedAtOk returns a tuple with the CompletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletedAt

`func (o *VectorStoreReindexObject) SetCompletedAt(v int32)`

SetCompletedAt sets CompletedAt field to given value.


### SetCompletedAtNil

`func (o *VectorStoreReindexObject) SetCompletedAtNil(b bool)`

 SetCompletedAtNil sets the value for CompletedAt to be an explicit nil

### UnsetCompletedAt
`func (o *VectorStoreReindexObject) UnsetCompletedAt()`

UnsetCompletedAt ensures that no value is present for CompletedAt, not even an explicit nil
### GetCostUsd

`func (o *VectorStoreReindexObject) GetCostUsd() string`

GetCostUsd returns the CostUsd field if non-nil, zero value otherwise.

### GetCostUsdOk

`func (o *VectorStoreReindexObject) GetCostUsdOk() (*string, bool)`

GetCostUsdOk returns a tuple with the CostUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCostUsd

`func (o *VectorStoreReindexObject) SetCostUsd(v string)`

SetCostUsd sets CostUsd field to given value.


### SetCostUsdNil

`func (o *VectorStoreReindexObject) SetCostUsdNil(b bool)`

 SetCostUsdNil sets the value for CostUsd to be an explicit nil

### UnsetCostUsd
`func (o *VectorStoreReindexObject) UnsetCostUsd()`

UnsetCostUsd ensures that no value is present for CostUsd, not even an explicit nil
### GetCreatedAt

`func (o *VectorStoreReindexObject) GetCreatedAt() int32`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *VectorStoreReindexObject) GetCreatedAtOk() (*int32, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *VectorStoreReindexObject) SetCreatedAt(v int32)`

SetCreatedAt sets CreatedAt field to given value.


### GetError

`func (o *VectorStoreReindexObject) GetError() ReindexError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *VectorStoreReindexObject) GetErrorOk() (*ReindexError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *VectorStoreReindexObject) SetError(v ReindexError)`

SetError sets Error field to given value.


### SetErrorNil

`func (o *VectorStoreReindexObject) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *VectorStoreReindexObject) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetEstimatedCostUsd

`func (o *VectorStoreReindexObject) GetEstimatedCostUsd() string`

GetEstimatedCostUsd returns the EstimatedCostUsd field if non-nil, zero value otherwise.

### GetEstimatedCostUsdOk

`func (o *VectorStoreReindexObject) GetEstimatedCostUsdOk() (*string, bool)`

GetEstimatedCostUsdOk returns a tuple with the EstimatedCostUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCostUsd

`func (o *VectorStoreReindexObject) SetEstimatedCostUsd(v string)`

SetEstimatedCostUsd sets EstimatedCostUsd field to given value.


### SetEstimatedCostUsdNil

`func (o *VectorStoreReindexObject) SetEstimatedCostUsdNil(b bool)`

 SetEstimatedCostUsdNil sets the value for EstimatedCostUsd to be an explicit nil

### UnsetEstimatedCostUsd
`func (o *VectorStoreReindexObject) UnsetEstimatedCostUsd()`

UnsetEstimatedCostUsd ensures that no value is present for EstimatedCostUsd, not even an explicit nil
### GetFileCounts

`func (o *VectorStoreReindexObject) GetFileCounts() FileCounts`

GetFileCounts returns the FileCounts field if non-nil, zero value otherwise.

### GetFileCountsOk

`func (o *VectorStoreReindexObject) GetFileCountsOk() (*FileCounts, bool)`

GetFileCountsOk returns a tuple with the FileCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCounts

`func (o *VectorStoreReindexObject) SetFileCounts(v FileCounts)`

SetFileCounts sets FileCounts field to given value.


### GetFrom

`func (o *VectorStoreReindexObject) GetFrom() EmbeddingSettings`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *VectorStoreReindexObject) GetFromOk() (*EmbeddingSettings, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *VectorStoreReindexObject) SetFrom(v EmbeddingSettings)`

SetFrom sets From field to given value.


### GetId

`func (o *VectorStoreReindexObject) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VectorStoreReindexObject) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VectorStoreReindexObject) SetId(v string)`

SetId sets Id field to given value.


### GetObject

`func (o *VectorStoreReindexObject) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreReindexObject) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreReindexObject) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreReindexObject) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetOldIndexKeptUntil

`func (o *VectorStoreReindexObject) GetOldIndexKeptUntil() int32`

GetOldIndexKeptUntil returns the OldIndexKeptUntil field if non-nil, zero value otherwise.

### GetOldIndexKeptUntilOk

`func (o *VectorStoreReindexObject) GetOldIndexKeptUntilOk() (*int32, bool)`

GetOldIndexKeptUntilOk returns a tuple with the OldIndexKeptUntil field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOldIndexKeptUntil

`func (o *VectorStoreReindexObject) SetOldIndexKeptUntil(v int32)`

SetOldIndexKeptUntil sets OldIndexKeptUntil field to given value.


### SetOldIndexKeptUntilNil

`func (o *VectorStoreReindexObject) SetOldIndexKeptUntilNil(b bool)`

 SetOldIndexKeptUntilNil sets the value for OldIndexKeptUntil to be an explicit nil

### UnsetOldIndexKeptUntil
`func (o *VectorStoreReindexObject) UnsetOldIndexKeptUntil()`

UnsetOldIndexKeptUntil ensures that no value is present for OldIndexKeptUntil, not even an explicit nil
### GetRollsBack

`func (o *VectorStoreReindexObject) GetRollsBack() string`

GetRollsBack returns the RollsBack field if non-nil, zero value otherwise.

### GetRollsBackOk

`func (o *VectorStoreReindexObject) GetRollsBackOk() (*string, bool)`

GetRollsBackOk returns a tuple with the RollsBack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRollsBack

`func (o *VectorStoreReindexObject) SetRollsBack(v string)`

SetRollsBack sets RollsBack field to given value.


### SetRollsBackNil

`func (o *VectorStoreReindexObject) SetRollsBackNil(b bool)`

 SetRollsBackNil sets the value for RollsBack to be an explicit nil

### UnsetRollsBack
`func (o *VectorStoreReindexObject) UnsetRollsBack()`

UnsetRollsBack ensures that no value is present for RollsBack, not even an explicit nil
### GetSearchAccess

`func (o *VectorStoreReindexObject) GetSearchAccess() SearchAccess`

GetSearchAccess returns the SearchAccess field if non-nil, zero value otherwise.

### GetSearchAccessOk

`func (o *VectorStoreReindexObject) GetSearchAccessOk() (*SearchAccess, bool)`

GetSearchAccessOk returns a tuple with the SearchAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchAccess

`func (o *VectorStoreReindexObject) SetSearchAccess(v SearchAccess)`

SetSearchAccess sets SearchAccess field to given value.

### HasSearchAccess

`func (o *VectorStoreReindexObject) HasSearchAccess() bool`

HasSearchAccess returns a boolean if a field has been set.

### SetSearchAccessNil

`func (o *VectorStoreReindexObject) SetSearchAccessNil(b bool)`

 SetSearchAccessNil sets the value for SearchAccess to be an explicit nil

### UnsetSearchAccess
`func (o *VectorStoreReindexObject) UnsetSearchAccess()`

UnsetSearchAccess ensures that no value is present for SearchAccess, not even an explicit nil
### GetSkipFailedFiles

`func (o *VectorStoreReindexObject) GetSkipFailedFiles() bool`

GetSkipFailedFiles returns the SkipFailedFiles field if non-nil, zero value otherwise.

### GetSkipFailedFilesOk

`func (o *VectorStoreReindexObject) GetSkipFailedFilesOk() (*bool, bool)`

GetSkipFailedFilesOk returns a tuple with the SkipFailedFiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipFailedFiles

`func (o *VectorStoreReindexObject) SetSkipFailedFiles(v bool)`

SetSkipFailedFiles sets SkipFailedFiles field to given value.


### GetStatus

`func (o *VectorStoreReindexObject) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *VectorStoreReindexObject) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *VectorStoreReindexObject) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetTo

`func (o *VectorStoreReindexObject) GetTo() EmbeddingSettings`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *VectorStoreReindexObject) GetToOk() (*EmbeddingSettings, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *VectorStoreReindexObject) SetTo(v EmbeddingSettings)`

SetTo sets To field to given value.


### GetVectorStoreId

`func (o *VectorStoreReindexObject) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *VectorStoreReindexObject) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *VectorStoreReindexObject) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


