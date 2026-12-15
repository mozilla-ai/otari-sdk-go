# VectorStoreFileObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**map[string]AttributesValue**](AttributesValue.md) |  | 
**ChunkingStrategy** | [**StaticChunkingStrategy**](StaticChunkingStrategy.md) |  | 
**CreatedAt** | **int32** |  | 
**Id** | **string** |  | 
**LastError** | [**NullableLastError**](LastError.md) |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.file"]
**Status** | **string** |  | 
**UsageBytes** | **int32** |  | 
**VectorStoreId** | **string** |  | 

## Methods

### NewVectorStoreFileObject

`func NewVectorStoreFileObject(attributes map[string]AttributesValue, chunkingStrategy StaticChunkingStrategy, createdAt int32, id string, lastError NullableLastError, status string, usageBytes int32, vectorStoreId string, ) *VectorStoreFileObject`

NewVectorStoreFileObject instantiates a new VectorStoreFileObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreFileObjectWithDefaults

`func NewVectorStoreFileObjectWithDefaults() *VectorStoreFileObject`

NewVectorStoreFileObjectWithDefaults instantiates a new VectorStoreFileObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *VectorStoreFileObject) GetAttributes() map[string]AttributesValue`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *VectorStoreFileObject) GetAttributesOk() (*map[string]AttributesValue, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *VectorStoreFileObject) SetAttributes(v map[string]AttributesValue)`

SetAttributes sets Attributes field to given value.


### SetAttributesNil

`func (o *VectorStoreFileObject) SetAttributesNil(b bool)`

 SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes
`func (o *VectorStoreFileObject) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil
### GetChunkingStrategy

`func (o *VectorStoreFileObject) GetChunkingStrategy() StaticChunkingStrategy`

GetChunkingStrategy returns the ChunkingStrategy field if non-nil, zero value otherwise.

### GetChunkingStrategyOk

`func (o *VectorStoreFileObject) GetChunkingStrategyOk() (*StaticChunkingStrategy, bool)`

GetChunkingStrategyOk returns a tuple with the ChunkingStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChunkingStrategy

`func (o *VectorStoreFileObject) SetChunkingStrategy(v StaticChunkingStrategy)`

SetChunkingStrategy sets ChunkingStrategy field to given value.


### GetCreatedAt

`func (o *VectorStoreFileObject) GetCreatedAt() int32`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *VectorStoreFileObject) GetCreatedAtOk() (*int32, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *VectorStoreFileObject) SetCreatedAt(v int32)`

SetCreatedAt sets CreatedAt field to given value.


### GetId

`func (o *VectorStoreFileObject) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VectorStoreFileObject) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VectorStoreFileObject) SetId(v string)`

SetId sets Id field to given value.


### GetLastError

`func (o *VectorStoreFileObject) GetLastError() LastError`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *VectorStoreFileObject) GetLastErrorOk() (*LastError, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *VectorStoreFileObject) SetLastError(v LastError)`

SetLastError sets LastError field to given value.


### SetLastErrorNil

`func (o *VectorStoreFileObject) SetLastErrorNil(b bool)`

 SetLastErrorNil sets the value for LastError to be an explicit nil

### UnsetLastError
`func (o *VectorStoreFileObject) UnsetLastError()`

UnsetLastError ensures that no value is present for LastError, not even an explicit nil
### GetObject

`func (o *VectorStoreFileObject) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreFileObject) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreFileObject) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreFileObject) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetStatus

`func (o *VectorStoreFileObject) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *VectorStoreFileObject) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *VectorStoreFileObject) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetUsageBytes

`func (o *VectorStoreFileObject) GetUsageBytes() int32`

GetUsageBytes returns the UsageBytes field if non-nil, zero value otherwise.

### GetUsageBytesOk

`func (o *VectorStoreFileObject) GetUsageBytesOk() (*int32, bool)`

GetUsageBytesOk returns a tuple with the UsageBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageBytes

`func (o *VectorStoreFileObject) SetUsageBytes(v int32)`

SetUsageBytes sets UsageBytes field to given value.


### GetVectorStoreId

`func (o *VectorStoreFileObject) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *VectorStoreFileObject) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *VectorStoreFileObject) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


