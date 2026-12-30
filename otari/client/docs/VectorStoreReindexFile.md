# VectorStoreReindexFile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | **int32** |  | 
**Id** | **string** |  | 
**LastError** | [**NullableLastError**](LastError.md) |  | 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.reindex.file"]
**ReindexId** | **string** |  | 
**Skipped** | **bool** |  | 
**Status** | **string** |  | 
**VectorStoreId** | **string** |  | 

## Methods

### NewVectorStoreReindexFile

`func NewVectorStoreReindexFile(createdAt int32, id string, lastError NullableLastError, reindexId string, skipped bool, status string, vectorStoreId string, ) *VectorStoreReindexFile`

NewVectorStoreReindexFile instantiates a new VectorStoreReindexFile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreReindexFileWithDefaults

`func NewVectorStoreReindexFileWithDefaults() *VectorStoreReindexFile`

NewVectorStoreReindexFileWithDefaults instantiates a new VectorStoreReindexFile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *VectorStoreReindexFile) GetCreatedAt() int32`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *VectorStoreReindexFile) GetCreatedAtOk() (*int32, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *VectorStoreReindexFile) SetCreatedAt(v int32)`

SetCreatedAt sets CreatedAt field to given value.


### GetId

`func (o *VectorStoreReindexFile) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VectorStoreReindexFile) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VectorStoreReindexFile) SetId(v string)`

SetId sets Id field to given value.


### GetLastError

`func (o *VectorStoreReindexFile) GetLastError() LastError`

GetLastError returns the LastError field if non-nil, zero value otherwise.

### GetLastErrorOk

`func (o *VectorStoreReindexFile) GetLastErrorOk() (*LastError, bool)`

GetLastErrorOk returns a tuple with the LastError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastError

`func (o *VectorStoreReindexFile) SetLastError(v LastError)`

SetLastError sets LastError field to given value.


### SetLastErrorNil

`func (o *VectorStoreReindexFile) SetLastErrorNil(b bool)`

 SetLastErrorNil sets the value for LastError to be an explicit nil

### UnsetLastError
`func (o *VectorStoreReindexFile) UnsetLastError()`

UnsetLastError ensures that no value is present for LastError, not even an explicit nil
### GetObject

`func (o *VectorStoreReindexFile) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreReindexFile) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreReindexFile) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreReindexFile) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetReindexId

`func (o *VectorStoreReindexFile) GetReindexId() string`

GetReindexId returns the ReindexId field if non-nil, zero value otherwise.

### GetReindexIdOk

`func (o *VectorStoreReindexFile) GetReindexIdOk() (*string, bool)`

GetReindexIdOk returns a tuple with the ReindexId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReindexId

`func (o *VectorStoreReindexFile) SetReindexId(v string)`

SetReindexId sets ReindexId field to given value.


### GetSkipped

`func (o *VectorStoreReindexFile) GetSkipped() bool`

GetSkipped returns the Skipped field if non-nil, zero value otherwise.

### GetSkippedOk

`func (o *VectorStoreReindexFile) GetSkippedOk() (*bool, bool)`

GetSkippedOk returns a tuple with the Skipped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipped

`func (o *VectorStoreReindexFile) SetSkipped(v bool)`

SetSkipped sets Skipped field to given value.


### GetStatus

`func (o *VectorStoreReindexFile) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *VectorStoreReindexFile) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *VectorStoreReindexFile) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetVectorStoreId

`func (o *VectorStoreReindexFile) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *VectorStoreReindexFile) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *VectorStoreReindexFile) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


