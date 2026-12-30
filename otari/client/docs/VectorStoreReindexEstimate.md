# VectorStoreReindexEstimate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EstimatedCostUsd** | **NullableString** | Null where the model has no known price. A deployment that requires prices then refuses the start (402). | 
**EstimatedIndexBytes** | **NullableInt32** | The text and vectors the new index will hold, before what the database adds. Null when embedding_dimension is left out. | 
**EstimatedTokens** | **int32** | Their text at about four bytes a token, overlap included. | 
**FileCount** | **int32** | The files left to embed. | 
**From** | [**EmbeddingSettings**](EmbeddingSettings.md) |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.reindex.estimate"]
**PassagesSplitAboveTokens** | **NullableInt32** | Passages longer than this are cut for the new model. Null where its limit is not known; the re-index then finds it out first. | 
**SearchAccess** | [**NullableSearchAccess**](SearchAccess.md) |  | 
**To** | [**EmbeddingSettings**](EmbeddingSettings.md) |  | 
**VectorStoreId** | **string** |  | 

## Methods

### NewVectorStoreReindexEstimate

`func NewVectorStoreReindexEstimate(estimatedCostUsd NullableString, estimatedIndexBytes NullableInt32, estimatedTokens int32, fileCount int32, from EmbeddingSettings, passagesSplitAboveTokens NullableInt32, searchAccess NullableSearchAccess, to EmbeddingSettings, vectorStoreId string, ) *VectorStoreReindexEstimate`

NewVectorStoreReindexEstimate instantiates a new VectorStoreReindexEstimate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreReindexEstimateWithDefaults

`func NewVectorStoreReindexEstimateWithDefaults() *VectorStoreReindexEstimate`

NewVectorStoreReindexEstimateWithDefaults instantiates a new VectorStoreReindexEstimate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEstimatedCostUsd

`func (o *VectorStoreReindexEstimate) GetEstimatedCostUsd() string`

GetEstimatedCostUsd returns the EstimatedCostUsd field if non-nil, zero value otherwise.

### GetEstimatedCostUsdOk

`func (o *VectorStoreReindexEstimate) GetEstimatedCostUsdOk() (*string, bool)`

GetEstimatedCostUsdOk returns a tuple with the EstimatedCostUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCostUsd

`func (o *VectorStoreReindexEstimate) SetEstimatedCostUsd(v string)`

SetEstimatedCostUsd sets EstimatedCostUsd field to given value.


### SetEstimatedCostUsdNil

`func (o *VectorStoreReindexEstimate) SetEstimatedCostUsdNil(b bool)`

 SetEstimatedCostUsdNil sets the value for EstimatedCostUsd to be an explicit nil

### UnsetEstimatedCostUsd
`func (o *VectorStoreReindexEstimate) UnsetEstimatedCostUsd()`

UnsetEstimatedCostUsd ensures that no value is present for EstimatedCostUsd, not even an explicit nil
### GetEstimatedIndexBytes

`func (o *VectorStoreReindexEstimate) GetEstimatedIndexBytes() int32`

GetEstimatedIndexBytes returns the EstimatedIndexBytes field if non-nil, zero value otherwise.

### GetEstimatedIndexBytesOk

`func (o *VectorStoreReindexEstimate) GetEstimatedIndexBytesOk() (*int32, bool)`

GetEstimatedIndexBytesOk returns a tuple with the EstimatedIndexBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedIndexBytes

`func (o *VectorStoreReindexEstimate) SetEstimatedIndexBytes(v int32)`

SetEstimatedIndexBytes sets EstimatedIndexBytes field to given value.


### SetEstimatedIndexBytesNil

`func (o *VectorStoreReindexEstimate) SetEstimatedIndexBytesNil(b bool)`

 SetEstimatedIndexBytesNil sets the value for EstimatedIndexBytes to be an explicit nil

### UnsetEstimatedIndexBytes
`func (o *VectorStoreReindexEstimate) UnsetEstimatedIndexBytes()`

UnsetEstimatedIndexBytes ensures that no value is present for EstimatedIndexBytes, not even an explicit nil
### GetEstimatedTokens

`func (o *VectorStoreReindexEstimate) GetEstimatedTokens() int32`

GetEstimatedTokens returns the EstimatedTokens field if non-nil, zero value otherwise.

### GetEstimatedTokensOk

`func (o *VectorStoreReindexEstimate) GetEstimatedTokensOk() (*int32, bool)`

GetEstimatedTokensOk returns a tuple with the EstimatedTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedTokens

`func (o *VectorStoreReindexEstimate) SetEstimatedTokens(v int32)`

SetEstimatedTokens sets EstimatedTokens field to given value.


### GetFileCount

`func (o *VectorStoreReindexEstimate) GetFileCount() int32`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *VectorStoreReindexEstimate) GetFileCountOk() (*int32, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *VectorStoreReindexEstimate) SetFileCount(v int32)`

SetFileCount sets FileCount field to given value.


### GetFrom

`func (o *VectorStoreReindexEstimate) GetFrom() EmbeddingSettings`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *VectorStoreReindexEstimate) GetFromOk() (*EmbeddingSettings, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *VectorStoreReindexEstimate) SetFrom(v EmbeddingSettings)`

SetFrom sets From field to given value.


### GetObject

`func (o *VectorStoreReindexEstimate) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreReindexEstimate) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreReindexEstimate) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreReindexEstimate) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetPassagesSplitAboveTokens

`func (o *VectorStoreReindexEstimate) GetPassagesSplitAboveTokens() int32`

GetPassagesSplitAboveTokens returns the PassagesSplitAboveTokens field if non-nil, zero value otherwise.

### GetPassagesSplitAboveTokensOk

`func (o *VectorStoreReindexEstimate) GetPassagesSplitAboveTokensOk() (*int32, bool)`

GetPassagesSplitAboveTokensOk returns a tuple with the PassagesSplitAboveTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassagesSplitAboveTokens

`func (o *VectorStoreReindexEstimate) SetPassagesSplitAboveTokens(v int32)`

SetPassagesSplitAboveTokens sets PassagesSplitAboveTokens field to given value.


### SetPassagesSplitAboveTokensNil

`func (o *VectorStoreReindexEstimate) SetPassagesSplitAboveTokensNil(b bool)`

 SetPassagesSplitAboveTokensNil sets the value for PassagesSplitAboveTokens to be an explicit nil

### UnsetPassagesSplitAboveTokens
`func (o *VectorStoreReindexEstimate) UnsetPassagesSplitAboveTokens()`

UnsetPassagesSplitAboveTokens ensures that no value is present for PassagesSplitAboveTokens, not even an explicit nil
### GetSearchAccess

`func (o *VectorStoreReindexEstimate) GetSearchAccess() SearchAccess`

GetSearchAccess returns the SearchAccess field if non-nil, zero value otherwise.

### GetSearchAccessOk

`func (o *VectorStoreReindexEstimate) GetSearchAccessOk() (*SearchAccess, bool)`

GetSearchAccessOk returns a tuple with the SearchAccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchAccess

`func (o *VectorStoreReindexEstimate) SetSearchAccess(v SearchAccess)`

SetSearchAccess sets SearchAccess field to given value.


### SetSearchAccessNil

`func (o *VectorStoreReindexEstimate) SetSearchAccessNil(b bool)`

 SetSearchAccessNil sets the value for SearchAccess to be an explicit nil

### UnsetSearchAccess
`func (o *VectorStoreReindexEstimate) UnsetSearchAccess()`

UnsetSearchAccess ensures that no value is present for SearchAccess, not even an explicit nil
### GetTo

`func (o *VectorStoreReindexEstimate) GetTo() EmbeddingSettings`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *VectorStoreReindexEstimate) GetToOk() (*EmbeddingSettings, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *VectorStoreReindexEstimate) SetTo(v EmbeddingSettings)`

SetTo sets To field to given value.


### GetVectorStoreId

`func (o *VectorStoreReindexEstimate) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *VectorStoreReindexEstimate) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *VectorStoreReindexEstimate) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


