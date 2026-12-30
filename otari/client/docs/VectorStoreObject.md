# VectorStoreObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | **int32** |  | 
**EmbeddingDimension** | **NullableInt32** |  | 
**EmbeddingModel** | **string** |  | 
**ExpiresAfter** | [**NullableExpiresAfter**](ExpiresAfter.md) |  | 
**ExpiresAt** | **NullableInt32** |  | 
**FileCounts** | [**FileCounts**](FileCounts.md) |  | 
**Id** | **string** |  | 
**LastActiveAt** | **NullableInt32** |  | 
**Metadata** | **map[string]string** |  | 
**Name** | **NullableString** |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store"]
**Reindex** | [**NullableLastReindex**](LastReindex.md) |  | 
**Status** | **string** |  | 
**UsageBytes** | **int32** |  | 
**Visibility** | **string** |  | 

## Methods

### NewVectorStoreObject

`func NewVectorStoreObject(createdAt int32, embeddingDimension NullableInt32, embeddingModel string, expiresAfter NullableExpiresAfter, expiresAt NullableInt32, fileCounts FileCounts, id string, lastActiveAt NullableInt32, metadata map[string]string, name NullableString, reindex NullableLastReindex, status string, usageBytes int32, visibility string, ) *VectorStoreObject`

NewVectorStoreObject instantiates a new VectorStoreObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreObjectWithDefaults

`func NewVectorStoreObjectWithDefaults() *VectorStoreObject`

NewVectorStoreObjectWithDefaults instantiates a new VectorStoreObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *VectorStoreObject) GetCreatedAt() int32`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *VectorStoreObject) GetCreatedAtOk() (*int32, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *VectorStoreObject) SetCreatedAt(v int32)`

SetCreatedAt sets CreatedAt field to given value.


### GetEmbeddingDimension

`func (o *VectorStoreObject) GetEmbeddingDimension() int32`

GetEmbeddingDimension returns the EmbeddingDimension field if non-nil, zero value otherwise.

### GetEmbeddingDimensionOk

`func (o *VectorStoreObject) GetEmbeddingDimensionOk() (*int32, bool)`

GetEmbeddingDimensionOk returns a tuple with the EmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingDimension

`func (o *VectorStoreObject) SetEmbeddingDimension(v int32)`

SetEmbeddingDimension sets EmbeddingDimension field to given value.


### SetEmbeddingDimensionNil

`func (o *VectorStoreObject) SetEmbeddingDimensionNil(b bool)`

 SetEmbeddingDimensionNil sets the value for EmbeddingDimension to be an explicit nil

### UnsetEmbeddingDimension
`func (o *VectorStoreObject) UnsetEmbeddingDimension()`

UnsetEmbeddingDimension ensures that no value is present for EmbeddingDimension, not even an explicit nil
### GetEmbeddingModel

`func (o *VectorStoreObject) GetEmbeddingModel() string`

GetEmbeddingModel returns the EmbeddingModel field if non-nil, zero value otherwise.

### GetEmbeddingModelOk

`func (o *VectorStoreObject) GetEmbeddingModelOk() (*string, bool)`

GetEmbeddingModelOk returns a tuple with the EmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbeddingModel

`func (o *VectorStoreObject) SetEmbeddingModel(v string)`

SetEmbeddingModel sets EmbeddingModel field to given value.


### GetExpiresAfter

`func (o *VectorStoreObject) GetExpiresAfter() ExpiresAfter`

GetExpiresAfter returns the ExpiresAfter field if non-nil, zero value otherwise.

### GetExpiresAfterOk

`func (o *VectorStoreObject) GetExpiresAfterOk() (*ExpiresAfter, bool)`

GetExpiresAfterOk returns a tuple with the ExpiresAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAfter

`func (o *VectorStoreObject) SetExpiresAfter(v ExpiresAfter)`

SetExpiresAfter sets ExpiresAfter field to given value.


### SetExpiresAfterNil

`func (o *VectorStoreObject) SetExpiresAfterNil(b bool)`

 SetExpiresAfterNil sets the value for ExpiresAfter to be an explicit nil

### UnsetExpiresAfter
`func (o *VectorStoreObject) UnsetExpiresAfter()`

UnsetExpiresAfter ensures that no value is present for ExpiresAfter, not even an explicit nil
### GetExpiresAt

`func (o *VectorStoreObject) GetExpiresAt() int32`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *VectorStoreObject) GetExpiresAtOk() (*int32, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *VectorStoreObject) SetExpiresAt(v int32)`

SetExpiresAt sets ExpiresAt field to given value.


### SetExpiresAtNil

`func (o *VectorStoreObject) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *VectorStoreObject) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetFileCounts

`func (o *VectorStoreObject) GetFileCounts() FileCounts`

GetFileCounts returns the FileCounts field if non-nil, zero value otherwise.

### GetFileCountsOk

`func (o *VectorStoreObject) GetFileCountsOk() (*FileCounts, bool)`

GetFileCountsOk returns a tuple with the FileCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCounts

`func (o *VectorStoreObject) SetFileCounts(v FileCounts)`

SetFileCounts sets FileCounts field to given value.


### GetId

`func (o *VectorStoreObject) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VectorStoreObject) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VectorStoreObject) SetId(v string)`

SetId sets Id field to given value.


### GetLastActiveAt

`func (o *VectorStoreObject) GetLastActiveAt() int32`

GetLastActiveAt returns the LastActiveAt field if non-nil, zero value otherwise.

### GetLastActiveAtOk

`func (o *VectorStoreObject) GetLastActiveAtOk() (*int32, bool)`

GetLastActiveAtOk returns a tuple with the LastActiveAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastActiveAt

`func (o *VectorStoreObject) SetLastActiveAt(v int32)`

SetLastActiveAt sets LastActiveAt field to given value.


### SetLastActiveAtNil

`func (o *VectorStoreObject) SetLastActiveAtNil(b bool)`

 SetLastActiveAtNil sets the value for LastActiveAt to be an explicit nil

### UnsetLastActiveAt
`func (o *VectorStoreObject) UnsetLastActiveAt()`

UnsetLastActiveAt ensures that no value is present for LastActiveAt, not even an explicit nil
### GetMetadata

`func (o *VectorStoreObject) GetMetadata() map[string]string`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *VectorStoreObject) GetMetadataOk() (*map[string]string, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *VectorStoreObject) SetMetadata(v map[string]string)`

SetMetadata sets Metadata field to given value.


### GetName

`func (o *VectorStoreObject) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *VectorStoreObject) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *VectorStoreObject) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *VectorStoreObject) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *VectorStoreObject) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetObject

`func (o *VectorStoreObject) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreObject) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreObject) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreObject) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetReindex

`func (o *VectorStoreObject) GetReindex() LastReindex`

GetReindex returns the Reindex field if non-nil, zero value otherwise.

### GetReindexOk

`func (o *VectorStoreObject) GetReindexOk() (*LastReindex, bool)`

GetReindexOk returns a tuple with the Reindex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReindex

`func (o *VectorStoreObject) SetReindex(v LastReindex)`

SetReindex sets Reindex field to given value.


### SetReindexNil

`func (o *VectorStoreObject) SetReindexNil(b bool)`

 SetReindexNil sets the value for Reindex to be an explicit nil

### UnsetReindex
`func (o *VectorStoreObject) UnsetReindex()`

UnsetReindex ensures that no value is present for Reindex, not even an explicit nil
### GetStatus

`func (o *VectorStoreObject) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *VectorStoreObject) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *VectorStoreObject) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetUsageBytes

`func (o *VectorStoreObject) GetUsageBytes() int32`

GetUsageBytes returns the UsageBytes field if non-nil, zero value otherwise.

### GetUsageBytesOk

`func (o *VectorStoreObject) GetUsageBytesOk() (*int32, bool)`

GetUsageBytesOk returns a tuple with the UsageBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageBytes

`func (o *VectorStoreObject) SetUsageBytes(v int32)`

SetUsageBytes sets UsageBytes field to given value.


### GetVisibility

`func (o *VectorStoreObject) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *VectorStoreObject) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *VectorStoreObject) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


