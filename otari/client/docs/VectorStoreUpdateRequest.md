# VectorStoreUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EmbeddingDimension** | Pointer to **NullableInt32** |  | [optional] 
**EmbeddingModel** | Pointer to **NullableString** |  | [optional] 
**ExpiresAfter** | Pointer to [**NullableExpiresAfter**](ExpiresAfter.md) |  | [optional] 
**Metadata** | Pointer to **map[string]string** |  | [optional] 
**Name** | Pointer to **NullableString** |  | [optional] 
**Visibility** | Pointer to **NullableString** | Who in the workspace reaches the store: private, only keys of the user who created it; workspace, every key of the workspace that holds the vector store scopes. Only the store&#39;s creator may change it. | [optional] 

## Methods

### NewVectorStoreUpdateRequest

`func NewVectorStoreUpdateRequest() *VectorStoreUpdateRequest`

NewVectorStoreUpdateRequest instantiates a new VectorStoreUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreUpdateRequestWithDefaults

`func NewVectorStoreUpdateRequestWithDefaults() *VectorStoreUpdateRequest`

NewVectorStoreUpdateRequestWithDefaults instantiates a new VectorStoreUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmbeddingDimension

`func (o *VectorStoreUpdateRequest) GetEmbeddingDimension() int32`

GetEmbeddingDimension returns the EmbeddingDimension field if non-nil, zero value otherwise.

### GetEmbeddingDimensionOk

`func (o *VectorStoreUpdateRequest) GetEmbeddingDimensionOk() (*int32, bool)`

GetEmbeddingDimensionOk returns a tuple with the EmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingDimension

`func (o *VectorStoreUpdateRequest) SetEmbeddingDimension(v int32)`

SetEmbeddingDimension sets EmbeddingDimension field to given value.

### HasEmbeddingDimension

`func (o *VectorStoreUpdateRequest) HasEmbeddingDimension() bool`

HasEmbeddingDimension returns a boolean if a field has been set.

### SetEmbeddingDimensionNil

`func (o *VectorStoreUpdateRequest) SetEmbeddingDimensionNil(b bool)`

 SetEmbeddingDimensionNil sets the value for EmbeddingDimension to be an explicit nil

### UnsetEmbeddingDimension
`func (o *VectorStoreUpdateRequest) UnsetEmbeddingDimension()`

UnsetEmbeddingDimension ensures that no value is present for EmbeddingDimension, not even an explicit nil
### GetEmbeddingModel

`func (o *VectorStoreUpdateRequest) GetEmbeddingModel() string`

GetEmbeddingModel returns the EmbeddingModel field if non-nil, zero value otherwise.

### GetEmbeddingModelOk

`func (o *VectorStoreUpdateRequest) GetEmbeddingModelOk() (*string, bool)`

GetEmbeddingModelOk returns a tuple with the EmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingModel

`func (o *VectorStoreUpdateRequest) SetEmbeddingModel(v string)`

SetEmbeddingModel sets EmbeddingModel field to given value.

### HasEmbeddingModel

`func (o *VectorStoreUpdateRequest) HasEmbeddingModel() bool`

HasEmbeddingModel returns a boolean if a field has been set.

### SetEmbeddingModelNil

`func (o *VectorStoreUpdateRequest) SetEmbeddingModelNil(b bool)`

 SetEmbeddingModelNil sets the value for EmbeddingModel to be an explicit nil

### UnsetEmbeddingModel
`func (o *VectorStoreUpdateRequest) UnsetEmbeddingModel()`

UnsetEmbeddingModel ensures that no value is present for EmbeddingModel, not even an explicit nil
### GetExpiresAfter

`func (o *VectorStoreUpdateRequest) GetExpiresAfter() ExpiresAfter`

GetExpiresAfter returns the ExpiresAfter field if non-nil, zero value otherwise.

### GetExpiresAfterOk

`func (o *VectorStoreUpdateRequest) GetExpiresAfterOk() (*ExpiresAfter, bool)`

GetExpiresAfterOk returns a tuple with the ExpiresAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAfter

`func (o *VectorStoreUpdateRequest) SetExpiresAfter(v ExpiresAfter)`

SetExpiresAfter sets ExpiresAfter field to given value.

### HasExpiresAfter

`func (o *VectorStoreUpdateRequest) HasExpiresAfter() bool`

HasExpiresAfter returns a boolean if a field has been set.

### SetExpiresAfterNil

`func (o *VectorStoreUpdateRequest) SetExpiresAfterNil(b bool)`

 SetExpiresAfterNil sets the value for ExpiresAfter to be an explicit nil

### UnsetExpiresAfter
`func (o *VectorStoreUpdateRequest) UnsetExpiresAfter()`

UnsetExpiresAfter ensures that no value is present for ExpiresAfter, not even an explicit nil
### GetMetadata

`func (o *VectorStoreUpdateRequest) GetMetadata() map[string]string`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *VectorStoreUpdateRequest) GetMetadataOk() (*map[string]string, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *VectorStoreUpdateRequest) SetMetadata(v map[string]string)`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *VectorStoreUpdateRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### SetMetadataNil

`func (o *VectorStoreUpdateRequest) SetMetadataNil(b bool)`

 SetMetadataNil sets the value for Metadata to be an explicit nil

### UnsetMetadata
`func (o *VectorStoreUpdateRequest) UnsetMetadata()`

UnsetMetadata ensures that no value is present for Metadata, not even an explicit nil
### GetName

`func (o *VectorStoreUpdateRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *VectorStoreUpdateRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *VectorStoreUpdateRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *VectorStoreUpdateRequest) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *VectorStoreUpdateRequest) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *VectorStoreUpdateRequest) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetVisibility

`func (o *VectorStoreUpdateRequest) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *VectorStoreUpdateRequest) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *VectorStoreUpdateRequest) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.

### HasVisibility

`func (o *VectorStoreUpdateRequest) HasVisibility() bool`

HasVisibility returns a boolean if a field has been set.

### SetVisibilityNil

`func (o *VectorStoreUpdateRequest) SetVisibilityNil(b bool)`

 SetVisibilityNil sets the value for Visibility to be an explicit nil

### UnsetVisibility
`func (o *VectorStoreUpdateRequest) UnsetVisibility()`

UnsetVisibility ensures that no value is present for Visibility, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


