# VectorStoreCreateRequestChunkingStrategy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to **string** |  | [optional] [default to "auto"]
**Static** | [**StaticChunking**](StaticChunking.md) |  | 

## Methods

### NewVectorStoreCreateRequestChunkingStrategy

`func NewVectorStoreCreateRequestChunkingStrategy(static StaticChunking, ) *VectorStoreCreateRequestChunkingStrategy`

NewVectorStoreCreateRequestChunkingStrategy instantiates a new VectorStoreCreateRequestChunkingStrategy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreCreateRequestChunkingStrategyWithDefaults

`func NewVectorStoreCreateRequestChunkingStrategyWithDefaults() *VectorStoreCreateRequestChunkingStrategy`

NewVectorStoreCreateRequestChunkingStrategyWithDefaults instantiates a new VectorStoreCreateRequestChunkingStrategy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *VectorStoreCreateRequestChunkingStrategy) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *VectorStoreCreateRequestChunkingStrategy) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *VectorStoreCreateRequestChunkingStrategy) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *VectorStoreCreateRequestChunkingStrategy) HasType() bool`

HasType returns a boolean if a field has been set.

### GetStatic

`func (o *VectorStoreCreateRequestChunkingStrategy) GetStatic() StaticChunking`

GetStatic returns the Static field if non-nil, zero value otherwise.

### GetStaticOk

`func (o *VectorStoreCreateRequestChunkingStrategy) GetStaticOk() (*StaticChunking, bool)`

GetStaticOk returns a tuple with the Static field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatic

`func (o *VectorStoreCreateRequestChunkingStrategy) SetStatic(v StaticChunking)`

SetStatic sets Static field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


