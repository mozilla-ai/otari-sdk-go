# VectorStoreReindexFileList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]VectorStoreReindexFile**](VectorStoreReindexFile.md) |  | 
**FirstId** | **NullableString** |  | 
**HasMore** | **bool** |  | 
**LastId** | **NullableString** |  | 
**Object** | Pointer to **string** |  | [optional] [default to "list"]

## Methods

### NewVectorStoreReindexFileList

`func NewVectorStoreReindexFileList(data []VectorStoreReindexFile, firstId NullableString, hasMore bool, lastId NullableString, ) *VectorStoreReindexFileList`

NewVectorStoreReindexFileList instantiates a new VectorStoreReindexFileList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreReindexFileListWithDefaults

`func NewVectorStoreReindexFileListWithDefaults() *VectorStoreReindexFileList`

NewVectorStoreReindexFileListWithDefaults instantiates a new VectorStoreReindexFileList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *VectorStoreReindexFileList) GetData() []VectorStoreReindexFile`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *VectorStoreReindexFileList) GetDataOk() (*[]VectorStoreReindexFile, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *VectorStoreReindexFileList) SetData(v []VectorStoreReindexFile)`

SetData sets Data field to given value.


### GetFirstId

`func (o *VectorStoreReindexFileList) GetFirstId() string`

GetFirstId returns the FirstId field if non-nil, zero value otherwise.

### GetFirstIdOk

`func (o *VectorStoreReindexFileList) GetFirstIdOk() (*string, bool)`

GetFirstIdOk returns a tuple with the FirstId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstId

`func (o *VectorStoreReindexFileList) SetFirstId(v string)`

SetFirstId sets FirstId field to given value.


### SetFirstIdNil

`func (o *VectorStoreReindexFileList) SetFirstIdNil(b bool)`

 SetFirstIdNil sets the value for FirstId to be an explicit nil

### UnsetFirstId
`func (o *VectorStoreReindexFileList) UnsetFirstId()`

UnsetFirstId ensures that no value is present for FirstId, not even an explicit nil
### GetHasMore

`func (o *VectorStoreReindexFileList) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *VectorStoreReindexFileList) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *VectorStoreReindexFileList) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetLastId

`func (o *VectorStoreReindexFileList) GetLastId() string`

GetLastId returns the LastId field if non-nil, zero value otherwise.

### GetLastIdOk

`func (o *VectorStoreReindexFileList) GetLastIdOk() (*string, bool)`

GetLastIdOk returns a tuple with the LastId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastId

`func (o *VectorStoreReindexFileList) SetLastId(v string)`

SetLastId sets LastId field to given value.


### SetLastIdNil

`func (o *VectorStoreReindexFileList) SetLastIdNil(b bool)`

 SetLastIdNil sets the value for LastId to be an explicit nil

### UnsetLastId
`func (o *VectorStoreReindexFileList) UnsetLastId()`

UnsetLastId ensures that no value is present for LastId, not even an explicit nil
### GetObject

`func (o *VectorStoreReindexFileList) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreReindexFileList) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreReindexFileList) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreReindexFileList) HasObject() bool`

HasObject returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


