# VectorStoreSearchResultsPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]VectorStoreSearchResult**](VectorStoreSearchResult.md) |  | 
**HasMore** | Pointer to **bool** |  | [optional] [default to false]
**Incomplete** | Pointer to **bool** | Otari&#39;s own: true when more chunks may match than are returned, because the search reached the 200 chunks it looks at before finding max_num_results, a file the filter still selects was ingested again while it ran (except in a store past the file limits, where the files are not named to the database), or checking the hits reached its one-second limit before max_num_results were found while the database could have had more. | [optional] [default to false]
**NextPage** | Pointer to **NullableString** |  | [optional] 
**Object** | Pointer to **string** |  | [optional] [default to "vector_store.search_results.page"]
**SearchMode** | **NullableString** | Otari&#39;s own: the search that ran, or null where none ran because the store had nothing to search. | 
**SearchQuery** | **[]string** |  | 

## Methods

### NewVectorStoreSearchResultsPage

`func NewVectorStoreSearchResultsPage(data []VectorStoreSearchResult, searchMode NullableString, searchQuery []string, ) *VectorStoreSearchResultsPage`

NewVectorStoreSearchResultsPage instantiates a new VectorStoreSearchResultsPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreSearchResultsPageWithDefaults

`func NewVectorStoreSearchResultsPageWithDefaults() *VectorStoreSearchResultsPage`

NewVectorStoreSearchResultsPageWithDefaults instantiates a new VectorStoreSearchResultsPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *VectorStoreSearchResultsPage) GetData() []VectorStoreSearchResult`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *VectorStoreSearchResultsPage) GetDataOk() (*[]VectorStoreSearchResult, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *VectorStoreSearchResultsPage) SetData(v []VectorStoreSearchResult)`

SetData sets Data field to given value.


### GetHasMore

`func (o *VectorStoreSearchResultsPage) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *VectorStoreSearchResultsPage) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *VectorStoreSearchResultsPage) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.

### HasHasMore

`func (o *VectorStoreSearchResultsPage) HasHasMore() bool`

HasHasMore returns a boolean if a field has been set.

### GetIncomplete

`func (o *VectorStoreSearchResultsPage) GetIncomplete() bool`

GetIncomplete returns the Incomplete field if non-nil, zero value otherwise.

### GetIncompleteOk

`func (o *VectorStoreSearchResultsPage) GetIncompleteOk() (*bool, bool)`

GetIncompleteOk returns a tuple with the Incomplete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncomplete

`func (o *VectorStoreSearchResultsPage) SetIncomplete(v bool)`

SetIncomplete sets Incomplete field to given value.

### HasIncomplete

`func (o *VectorStoreSearchResultsPage) HasIncomplete() bool`

HasIncomplete returns a boolean if a field has been set.

### GetNextPage

`func (o *VectorStoreSearchResultsPage) GetNextPage() string`

GetNextPage returns the NextPage field if non-nil, zero value otherwise.

### GetNextPageOk

`func (o *VectorStoreSearchResultsPage) GetNextPageOk() (*string, bool)`

GetNextPageOk returns a tuple with the NextPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPage

`func (o *VectorStoreSearchResultsPage) SetNextPage(v string)`

SetNextPage sets NextPage field to given value.

### HasNextPage

`func (o *VectorStoreSearchResultsPage) HasNextPage() bool`

HasNextPage returns a boolean if a field has been set.

### SetNextPageNil

`func (o *VectorStoreSearchResultsPage) SetNextPageNil(b bool)`

 SetNextPageNil sets the value for NextPage to be an explicit nil

### UnsetNextPage
`func (o *VectorStoreSearchResultsPage) UnsetNextPage()`

UnsetNextPage ensures that no value is present for NextPage, not even an explicit nil
### GetObject

`func (o *VectorStoreSearchResultsPage) GetObject() string`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *VectorStoreSearchResultsPage) GetObjectOk() (*string, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *VectorStoreSearchResultsPage) SetObject(v string)`

SetObject sets Object field to given value.

### HasObject

`func (o *VectorStoreSearchResultsPage) HasObject() bool`

HasObject returns a boolean if a field has been set.

### GetSearchMode

`func (o *VectorStoreSearchResultsPage) GetSearchMode() string`

GetSearchMode returns the SearchMode field if non-nil, zero value otherwise.

### GetSearchModeOk

`func (o *VectorStoreSearchResultsPage) GetSearchModeOk() (*string, bool)`

GetSearchModeOk returns a tuple with the SearchMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchMode

`func (o *VectorStoreSearchResultsPage) SetSearchMode(v string)`

SetSearchMode sets SearchMode field to given value.


### SetSearchModeNil

`func (o *VectorStoreSearchResultsPage) SetSearchModeNil(b bool)`

 SetSearchModeNil sets the value for SearchMode to be an explicit nil

### UnsetSearchMode
`func (o *VectorStoreSearchResultsPage) UnsetSearchMode()`

UnsetSearchMode ensures that no value is present for SearchMode, not even an explicit nil
### GetSearchQuery

`func (o *VectorStoreSearchResultsPage) GetSearchQuery() []string`

GetSearchQuery returns the SearchQuery field if non-nil, zero value otherwise.

### GetSearchQueryOk

`func (o *VectorStoreSearchResultsPage) GetSearchQueryOk() (*[]string, bool)`

GetSearchQueryOk returns a tuple with the SearchQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchQuery

`func (o *VectorStoreSearchResultsPage) SetSearchQuery(v []string)`

SetSearchQuery sets SearchQuery field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


