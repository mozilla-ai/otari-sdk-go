# ReindexTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EmbeddingDimension** | Pointer to **NullableInt32** | The dimension to ask the model for. Omit it for the model&#39;s own. | [optional] 
**EmbeddingModel** | **string** | The embedding model to move the store to, as provider:model. | 

## Methods

### NewReindexTarget

`func NewReindexTarget(embeddingModel string, ) *ReindexTarget`

NewReindexTarget instantiates a new ReindexTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReindexTargetWithDefaults

`func NewReindexTargetWithDefaults() *ReindexTarget`

NewReindexTargetWithDefaults instantiates a new ReindexTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmbeddingDimension

`func (o *ReindexTarget) GetEmbeddingDimension() int32`

GetEmbeddingDimension returns the EmbeddingDimension field if non-nil, zero value otherwise.

### GetEmbeddingDimensionOk

`func (o *ReindexTarget) GetEmbeddingDimensionOk() (*int32, bool)`

GetEmbeddingDimensionOk returns a tuple with the EmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingDimension

`func (o *ReindexTarget) SetEmbeddingDimension(v int32)`

SetEmbeddingDimension sets EmbeddingDimension field to given value.

### HasEmbeddingDimension

`func (o *ReindexTarget) HasEmbeddingDimension() bool`

HasEmbeddingDimension returns a boolean if a field has been set.

### SetEmbeddingDimensionNil

`func (o *ReindexTarget) SetEmbeddingDimensionNil(b bool)`

 SetEmbeddingDimensionNil sets the value for EmbeddingDimension to be an explicit nil

### UnsetEmbeddingDimension
`func (o *ReindexTarget) UnsetEmbeddingDimension()`

UnsetEmbeddingDimension ensures that no value is present for EmbeddingDimension, not even an explicit nil
### GetEmbeddingModel

`func (o *ReindexTarget) GetEmbeddingModel() string`

GetEmbeddingModel returns the EmbeddingModel field if non-nil, zero value otherwise.

### GetEmbeddingModelOk

`func (o *ReindexTarget) GetEmbeddingModelOk() (*string, bool)`

GetEmbeddingModelOk returns a tuple with the EmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingModel

`func (o *ReindexTarget) SetEmbeddingModel(v string)`

SetEmbeddingModel sets EmbeddingModel field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


