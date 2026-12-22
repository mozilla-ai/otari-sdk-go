# SearchToolsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Config** | [**[]ConfigSearchToolSchema**](ConfigSearchToolSchema.md) |  | 
**HasMore** | **bool** | Whether more stored instances follow this page. | 
**Stored** | [**[]ListedSearchToolSchema**](ListedSearchToolSchema.md) |  | 
**StoredTotal** | **int32** | Total number of stored instances of the requested kind. | 

## Methods

### NewSearchToolsResponse

`func NewSearchToolsResponse(config []ConfigSearchToolSchema, hasMore bool, stored []ListedSearchToolSchema, storedTotal int32, ) *SearchToolsResponse`

NewSearchToolsResponse instantiates a new SearchToolsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchToolsResponseWithDefaults

`func NewSearchToolsResponseWithDefaults() *SearchToolsResponse`

NewSearchToolsResponseWithDefaults instantiates a new SearchToolsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfig

`func (o *SearchToolsResponse) GetConfig() []ConfigSearchToolSchema`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *SearchToolsResponse) GetConfigOk() (*[]ConfigSearchToolSchema, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *SearchToolsResponse) SetConfig(v []ConfigSearchToolSchema)`

SetConfig sets Config field to given value.


### GetHasMore

`func (o *SearchToolsResponse) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *SearchToolsResponse) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *SearchToolsResponse) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetStored

`func (o *SearchToolsResponse) GetStored() []ListedSearchToolSchema`

GetStored returns the Stored field if non-nil, zero value otherwise.

### GetStoredOk

`func (o *SearchToolsResponse) GetStoredOk() (*[]ListedSearchToolSchema, bool)`

GetStoredOk returns a tuple with the Stored field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStored

`func (o *SearchToolsResponse) SetStored(v []ListedSearchToolSchema)`

SetStored sets Stored field to given value.


### GetStoredTotal

`func (o *SearchToolsResponse) GetStoredTotal() int32`

GetStoredTotal returns the StoredTotal field if non-nil, zero value otherwise.

### GetStoredTotalOk

`func (o *SearchToolsResponse) GetStoredTotalOk() (*int32, bool)`

GetStoredTotalOk returns a tuple with the StoredTotal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStoredTotal

`func (o *SearchToolsResponse) SetStoredTotal(v int32)`

SetStoredTotal sets StoredTotal field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


