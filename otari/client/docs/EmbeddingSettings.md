# EmbeddingSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EmbeddingDimension** | **NullableInt32** |  | 
**EmbeddingModel** | **string** |  | 

## Methods

### NewEmbeddingSettings

`func NewEmbeddingSettings(embeddingDimension NullableInt32, embeddingModel string, ) *EmbeddingSettings`

NewEmbeddingSettings instantiates a new EmbeddingSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmbeddingSettingsWithDefaults

`func NewEmbeddingSettingsWithDefaults() *EmbeddingSettings`

NewEmbeddingSettingsWithDefaults instantiates a new EmbeddingSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmbeddingDimension

`func (o *EmbeddingSettings) GetEmbeddingDimension() int32`

GetEmbeddingDimension returns the EmbeddingDimension field if non-nil, zero value otherwise.

### GetEmbeddingDimensionOk

`func (o *EmbeddingSettings) GetEmbeddingDimensionOk() (*int32, bool)`

GetEmbeddingDimensionOk returns a tuple with the EmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingDimension

`func (o *EmbeddingSettings) SetEmbeddingDimension(v int32)`

SetEmbeddingDimension sets EmbeddingDimension field to given value.


### SetEmbeddingDimensionNil

`func (o *EmbeddingSettings) SetEmbeddingDimensionNil(b bool)`

 SetEmbeddingDimensionNil sets the value for EmbeddingDimension to be an explicit nil

### UnsetEmbeddingDimension
`func (o *EmbeddingSettings) UnsetEmbeddingDimension()`

UnsetEmbeddingDimension ensures that no value is present for EmbeddingDimension, not even an explicit nil
### GetEmbeddingModel

`func (o *EmbeddingSettings) GetEmbeddingModel() string`

GetEmbeddingModel returns the EmbeddingModel field if non-nil, zero value otherwise.

### GetEmbeddingModelOk

`func (o *EmbeddingSettings) GetEmbeddingModelOk() (*string, bool)`

GetEmbeddingModelOk returns a tuple with the EmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingModel

`func (o *EmbeddingSettings) SetEmbeddingModel(v string)`

SetEmbeddingModel sets EmbeddingModel field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


