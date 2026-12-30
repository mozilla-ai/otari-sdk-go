# VectorStoreCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChunkingStrategy** | Pointer to [**NullableVectorStoreCreateRequestChunkingStrategy**](VectorStoreCreateRequestChunkingStrategy.md) |  | [optional] 
**EmbeddingDimension** | Pointer to **NullableInt32** | The dimension of the model&#39;s vectors. When it is known the store&#39;s collection is created at once; otherwise the first ingested file sets it. | [optional] 
**EmbeddingModel** | Pointer to **NullableString** | The embedding model the store is pinned to, as provider:model. Defaults to the workspace&#39;s connection&#39;s default, then the deployment&#39;s. A re-index changes it later. | [optional] 
**ExpiresAfter** | Pointer to [**NullableExpiresAfter**](ExpiresAfter.md) |  | [optional] 
**FileIds** | Pointer to **[]string** |  | [optional] 
**Metadata** | Pointer to **map[string]string** |  | [optional] 
**Name** | Pointer to **NullableString** |  | [optional] 
**Visibility** | Pointer to **string** | Who in the workspace reaches the store: private, only keys of the user who created it; workspace, every key of the workspace that holds the vector store scopes. Only the store&#39;s creator may change it. Defaults to private. | [optional] [default to "private"]

## Methods

### NewVectorStoreCreateRequest

`func NewVectorStoreCreateRequest() *VectorStoreCreateRequest`

NewVectorStoreCreateRequest instantiates a new VectorStoreCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreCreateRequestWithDefaults

`func NewVectorStoreCreateRequestWithDefaults() *VectorStoreCreateRequest`

NewVectorStoreCreateRequestWithDefaults instantiates a new VectorStoreCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChunkingStrategy

`func (o *VectorStoreCreateRequest) GetChunkingStrategy() VectorStoreCreateRequestChunkingStrategy`

GetChunkingStrategy returns the ChunkingStrategy field if non-nil, zero value otherwise.

### GetChunkingStrategyOk

`func (o *VectorStoreCreateRequest) GetChunkingStrategyOk() (*VectorStoreCreateRequestChunkingStrategy, bool)`

GetChunkingStrategyOk returns a tuple with the ChunkingStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChunkingStrategy

`func (o *VectorStoreCreateRequest) SetChunkingStrategy(v VectorStoreCreateRequestChunkingStrategy)`

SetChunkingStrategy sets ChunkingStrategy field to given value.

### HasChunkingStrategy

`func (o *VectorStoreCreateRequest) HasChunkingStrategy() bool`

HasChunkingStrategy returns a boolean if a field has been set.

### SetChunkingStrategyNil

`func (o *VectorStoreCreateRequest) SetChunkingStrategyNil(b bool)`

 SetChunkingStrategyNil sets the value for ChunkingStrategy to be an explicit nil

### UnsetChunkingStrategy
`func (o *VectorStoreCreateRequest) UnsetChunkingStrategy()`

UnsetChunkingStrategy ensures that no value is present for ChunkingStrategy, not even an explicit nil
### GetEmbeddingDimension

`func (o *VectorStoreCreateRequest) GetEmbeddingDimension() int32`

GetEmbeddingDimension returns the EmbeddingDimension field if non-nil, zero value otherwise.

### GetEmbeddingDimensionOk

`func (o *VectorStoreCreateRequest) GetEmbeddingDimensionOk() (*int32, bool)`

GetEmbeddingDimensionOk returns a tuple with the EmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingDimension

`func (o *VectorStoreCreateRequest) SetEmbeddingDimension(v int32)`

SetEmbeddingDimension sets EmbeddingDimension field to given value.

### HasEmbeddingDimension

`func (o *VectorStoreCreateRequest) HasEmbeddingDimension() bool`

HasEmbeddingDimension returns a boolean if a field has been set.

### SetEmbeddingDimensionNil

`func (o *VectorStoreCreateRequest) SetEmbeddingDimensionNil(b bool)`

 SetEmbeddingDimensionNil sets the value for EmbeddingDimension to be an explicit nil

### UnsetEmbeddingDimension
`func (o *VectorStoreCreateRequest) UnsetEmbeddingDimension()`

UnsetEmbeddingDimension ensures that no value is present for EmbeddingDimension, not even an explicit nil
### GetEmbeddingModel

`func (o *VectorStoreCreateRequest) GetEmbeddingModel() string`

GetEmbeddingModel returns the EmbeddingModel field if non-nil, zero value otherwise.

### GetEmbeddingModelOk

`func (o *VectorStoreCreateRequest) GetEmbeddingModelOk() (*string, bool)`

GetEmbeddingModelOk returns a tuple with the EmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingModel

`func (o *VectorStoreCreateRequest) SetEmbeddingModel(v string)`

SetEmbeddingModel sets EmbeddingModel field to given value.

### HasEmbeddingModel

`func (o *VectorStoreCreateRequest) HasEmbeddingModel() bool`

HasEmbeddingModel returns a boolean if a field has been set.

### SetEmbeddingModelNil

`func (o *VectorStoreCreateRequest) SetEmbeddingModelNil(b bool)`

 SetEmbeddingModelNil sets the value for EmbeddingModel to be an explicit nil

### UnsetEmbeddingModel
`func (o *VectorStoreCreateRequest) UnsetEmbeddingModel()`

UnsetEmbeddingModel ensures that no value is present for EmbeddingModel, not even an explicit nil
### GetExpiresAfter

`func (o *VectorStoreCreateRequest) GetExpiresAfter() ExpiresAfter`

GetExpiresAfter returns the ExpiresAfter field if non-nil, zero value otherwise.

### GetExpiresAfterOk

`func (o *VectorStoreCreateRequest) GetExpiresAfterOk() (*ExpiresAfter, bool)`

GetExpiresAfterOk returns a tuple with the ExpiresAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAfter

`func (o *VectorStoreCreateRequest) SetExpiresAfter(v ExpiresAfter)`

SetExpiresAfter sets ExpiresAfter field to given value.

### HasExpiresAfter

`func (o *VectorStoreCreateRequest) HasExpiresAfter() bool`

HasExpiresAfter returns a boolean if a field has been set.

### SetExpiresAfterNil

`func (o *VectorStoreCreateRequest) SetExpiresAfterNil(b bool)`

 SetExpiresAfterNil sets the value for ExpiresAfter to be an explicit nil

### UnsetExpiresAfter
`func (o *VectorStoreCreateRequest) UnsetExpiresAfter()`

UnsetExpiresAfter ensures that no value is present for ExpiresAfter, not even an explicit nil
### GetFileIds

`func (o *VectorStoreCreateRequest) GetFileIds() []string`

GetFileIds returns the FileIds field if non-nil, zero value otherwise.

### GetFileIdsOk

`func (o *VectorStoreCreateRequest) GetFileIdsOk() (*[]string, bool)`

GetFileIdsOk returns a tuple with the FileIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileIds

`func (o *VectorStoreCreateRequest) SetFileIds(v []string)`

SetFileIds sets FileIds field to given value.

### HasFileIds

`func (o *VectorStoreCreateRequest) HasFileIds() bool`

HasFileIds returns a boolean if a field has been set.

### SetFileIdsNil

`func (o *VectorStoreCreateRequest) SetFileIdsNil(b bool)`

 SetFileIdsNil sets the value for FileIds to be an explicit nil

### UnsetFileIds
`func (o *VectorStoreCreateRequest) UnsetFileIds()`

UnsetFileIds ensures that no value is present for FileIds, not even an explicit nil
### GetMetadata

`func (o *VectorStoreCreateRequest) GetMetadata() map[string]string`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *VectorStoreCreateRequest) GetMetadataOk() (*map[string]string, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *VectorStoreCreateRequest) SetMetadata(v map[string]string)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *VectorStoreCreateRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### SetMetadataNil

`func (o *VectorStoreCreateRequest) SetMetadataNil(b bool)`

 SetMetadataNil sets the value for Metadata to be an explicit nil

### UnsetMetadata
`func (o *VectorStoreCreateRequest) UnsetMetadata()`

UnsetMetadata ensures that no value is present for Metadata, not even an explicit nil
### GetName

`func (o *VectorStoreCreateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *VectorStoreCreateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *VectorStoreCreateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *VectorStoreCreateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *VectorStoreCreateRequest) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *VectorStoreCreateRequest) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetVisibility

`func (o *VectorStoreCreateRequest) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *VectorStoreCreateRequest) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *VectorStoreCreateRequest) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.

### HasVisibility

`func (o *VectorStoreCreateRequest) HasVisibility() bool`

HasVisibility returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


