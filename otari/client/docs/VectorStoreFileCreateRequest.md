# VectorStoreFileCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**map[string]AttributesValue**](AttributesValue.md) |  | [optional] 
**ChunkingStrategy** | Pointer to [**NullableVectorStoreCreateRequestChunkingStrategy**](VectorStoreCreateRequestChunkingStrategy.md) |  | [optional] 
**FileId** | **string** |  | 

## Methods

### NewVectorStoreFileCreateRequest

`func NewVectorStoreFileCreateRequest(fileId string, ) *VectorStoreFileCreateRequest`

NewVectorStoreFileCreateRequest instantiates a new VectorStoreFileCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreFileCreateRequestWithDefaults

`func NewVectorStoreFileCreateRequestWithDefaults() *VectorStoreFileCreateRequest`

NewVectorStoreFileCreateRequestWithDefaults instantiates a new VectorStoreFileCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *VectorStoreFileCreateRequest) GetAttributes() map[string]AttributesValue`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *VectorStoreFileCreateRequest) GetAttributesOk() (*map[string]AttributesValue, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *VectorStoreFileCreateRequest) SetAttributes(v map[string]AttributesValue)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *VectorStoreFileCreateRequest) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### SetAttributesNil

`func (o *VectorStoreFileCreateRequest) SetAttributesNil(b bool)`

 SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes
`func (o *VectorStoreFileCreateRequest) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil
### GetChunkingStrategy

`func (o *VectorStoreFileCreateRequest) GetChunkingStrategy() VectorStoreCreateRequestChunkingStrategy`

GetChunkingStrategy returns the ChunkingStrategy field if non-nil, zero value otherwise.

### GetChunkingStrategyOk

`func (o *VectorStoreFileCreateRequest) GetChunkingStrategyOk() (*VectorStoreCreateRequestChunkingStrategy, bool)`

GetChunkingStrategyOk returns a tuple with the ChunkingStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChunkingStrategy

`func (o *VectorStoreFileCreateRequest) SetChunkingStrategy(v VectorStoreCreateRequestChunkingStrategy)`

SetChunkingStrategy sets ChunkingStrategy field to given value.

### HasChunkingStrategy

`func (o *VectorStoreFileCreateRequest) HasChunkingStrategy() bool`

HasChunkingStrategy returns a boolean if a field has been set.

### SetChunkingStrategyNil

`func (o *VectorStoreFileCreateRequest) SetChunkingStrategyNil(b bool)`

 SetChunkingStrategyNil sets the value for ChunkingStrategy to be an explicit nil

### UnsetChunkingStrategy
`func (o *VectorStoreFileCreateRequest) UnsetChunkingStrategy()`

UnsetChunkingStrategy ensures that no value is present for ChunkingStrategy, not even an explicit nil
### GetFileId

`func (o *VectorStoreFileCreateRequest) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *VectorStoreFileCreateRequest) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *VectorStoreFileCreateRequest) SetFileId(v string)`

SetFileId sets FileId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


