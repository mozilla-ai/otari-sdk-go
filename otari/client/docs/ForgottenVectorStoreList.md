# ForgottenVectorStoreList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]ForgottenVectorStorePublic**](ForgottenVectorStorePublic.md) |  | 
**FirstId** | **NullableString** |  | 
**HasMore** | **bool** |  | 
**LastId** | **NullableString** |  | 

## Methods

### NewForgottenVectorStoreList

`func NewForgottenVectorStoreList(data []ForgottenVectorStorePublic, firstId NullableString, hasMore bool, lastId NullableString, ) *ForgottenVectorStoreList`

NewForgottenVectorStoreList instantiates a new ForgottenVectorStoreList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewForgottenVectorStoreListWithDefaults

`func NewForgottenVectorStoreListWithDefaults() *ForgottenVectorStoreList`

NewForgottenVectorStoreListWithDefaults instantiates a new ForgottenVectorStoreList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ForgottenVectorStoreList) GetData() []ForgottenVectorStorePublic`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ForgottenVectorStoreList) GetDataOk() (*[]ForgottenVectorStorePublic, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ForgottenVectorStoreList) SetData(v []ForgottenVectorStorePublic)`

SetData sets Data field to given value.


### GetFirstId

`func (o *ForgottenVectorStoreList) GetFirstId() string`

GetFirstId returns the FirstId field if non-nil, zero value otherwise.

### GetFirstIdOk

`func (o *ForgottenVectorStoreList) GetFirstIdOk() (*string, bool)`

GetFirstIdOk returns a tuple with the FirstId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstId

`func (o *ForgottenVectorStoreList) SetFirstId(v string)`

SetFirstId sets FirstId field to given value.


### SetFirstIdNil

`func (o *ForgottenVectorStoreList) SetFirstIdNil(b bool)`

 SetFirstIdNil sets the value for FirstId to be an explicit nil

### UnsetFirstId
`func (o *ForgottenVectorStoreList) UnsetFirstId()`

UnsetFirstId ensures that no value is present for FirstId, not even an explicit nil
### GetHasMore

`func (o *ForgottenVectorStoreList) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *ForgottenVectorStoreList) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *ForgottenVectorStoreList) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetLastId

`func (o *ForgottenVectorStoreList) GetLastId() string`

GetLastId returns the LastId field if non-nil, zero value otherwise.

### GetLastIdOk

`func (o *ForgottenVectorStoreList) GetLastIdOk() (*string, bool)`

GetLastIdOk returns a tuple with the LastId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastId

`func (o *ForgottenVectorStoreList) SetLastId(v string)`

SetLastId sets LastId field to given value.


### SetLastIdNil

`func (o *ForgottenVectorStoreList) SetLastIdNil(b bool)`

 SetLastIdNil sets the value for LastId to be an explicit nil

### UnsetLastId
`func (o *ForgottenVectorStoreList) UnsetLastId()`

UnsetLastId ensures that no value is present for LastId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


