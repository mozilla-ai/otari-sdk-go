# VectorStoreReindexCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EmbeddingDimension** | Pointer to **NullableInt32** | The dimension to ask the model for. Omit it for the model&#39;s own. | [optional] 
**EmbeddingModel** | **string** | The embedding model to move the store to, as provider:model. | 
**SkipFailedFiles** | Pointer to **bool** | Leave out files that cannot be brought over, as long as they are no more than one in ten. By default any such file pauses the re-index before the store changes. | [optional] [default to false]

## Methods

### NewVectorStoreReindexCreateRequest

`func NewVectorStoreReindexCreateRequest(embeddingModel string, ) *VectorStoreReindexCreateRequest`

NewVectorStoreReindexCreateRequest instantiates a new VectorStoreReindexCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreReindexCreateRequestWithDefaults

`func NewVectorStoreReindexCreateRequestWithDefaults() *VectorStoreReindexCreateRequest`

NewVectorStoreReindexCreateRequestWithDefaults instantiates a new VectorStoreReindexCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmbeddingDimension

`func (o *VectorStoreReindexCreateRequest) GetEmbeddingDimension() int32`

GetEmbeddingDimension returns the EmbeddingDimension field if non-nil, zero value otherwise.

### GetEmbeddingDimensionOk

`func (o *VectorStoreReindexCreateRequest) GetEmbeddingDimensionOk() (*int32, bool)`

GetEmbeddingDimensionOk returns a tuple with the EmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingDimension

`func (o *VectorStoreReindexCreateRequest) SetEmbeddingDimension(v int32)`

SetEmbeddingDimension sets EmbeddingDimension field to given value.

### HasEmbeddingDimension

`func (o *VectorStoreReindexCreateRequest) HasEmbeddingDimension() bool`

HasEmbeddingDimension returns a boolean if a field has been set.

### SetEmbeddingDimensionNil

`func (o *VectorStoreReindexCreateRequest) SetEmbeddingDimensionNil(b bool)`

 SetEmbeddingDimensionNil sets the value for EmbeddingDimension to be an explicit nil

### UnsetEmbeddingDimension
`func (o *VectorStoreReindexCreateRequest) UnsetEmbeddingDimension()`

UnsetEmbeddingDimension ensures that no value is present for EmbeddingDimension, not even an explicit nil
### GetEmbeddingModel

`func (o *VectorStoreReindexCreateRequest) GetEmbeddingModel() string`

GetEmbeddingModel returns the EmbeddingModel field if non-nil, zero value otherwise.

### GetEmbeddingModelOk

`func (o *VectorStoreReindexCreateRequest) GetEmbeddingModelOk() (*string, bool)`

GetEmbeddingModelOk returns a tuple with the EmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingModel

`func (o *VectorStoreReindexCreateRequest) SetEmbeddingModel(v string)`

SetEmbeddingModel sets EmbeddingModel field to given value.


### GetSkipFailedFiles

`func (o *VectorStoreReindexCreateRequest) GetSkipFailedFiles() bool`

GetSkipFailedFiles returns the SkipFailedFiles field if non-nil, zero value otherwise.

### GetSkipFailedFilesOk

`func (o *VectorStoreReindexCreateRequest) GetSkipFailedFilesOk() (*bool, bool)`

GetSkipFailedFilesOk returns a tuple with the SkipFailedFiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipFailedFiles

`func (o *VectorStoreReindexCreateRequest) SetSkipFailedFiles(v bool)`

SetSkipFailedFiles sets SkipFailedFiles field to given value.

### HasSkipFailedFiles

`func (o *VectorStoreReindexCreateRequest) HasSkipFailedFiles() bool`

HasSkipFailedFiles returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


