# VectorStoreSearchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | Pointer to [**NullableFilters**](Filters.md) |  | [optional] 
**MaxNumResults** | Pointer to **int32** |  | [optional] [default to 10]
**Query** | [**Query**](Query.md) |  | 
**RankingOptions** | Pointer to [**NullableRankingOptions**](RankingOptions.md) |  | [optional] 
**RewriteQuery** | Pointer to **bool** | Not supported: true is refused with 400. | [optional] [default to false]
**SearchMode** | Pointer to **string** | Otari&#39;s own. auto runs hybrid search where the database supports it and no positive score_threshold is set, and vector search otherwise; hybrid and vector force one, and hybrid is refused with 400 where the database cannot run it or a positive score_threshold is set. | [optional] [default to "auto"]

## Methods

### NewVectorStoreSearchRequest

`func NewVectorStoreSearchRequest(query Query, ) *VectorStoreSearchRequest`

NewVectorStoreSearchRequest instantiates a new VectorStoreSearchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreSearchRequestWithDefaults

`func NewVectorStoreSearchRequestWithDefaults() *VectorStoreSearchRequest`

NewVectorStoreSearchRequestWithDefaults instantiates a new VectorStoreSearchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *VectorStoreSearchRequest) GetFilters() Filters`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *VectorStoreSearchRequest) GetFiltersOk() (*Filters, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *VectorStoreSearchRequest) SetFilters(v Filters)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *VectorStoreSearchRequest) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### SetFiltersNil

`func (o *VectorStoreSearchRequest) SetFiltersNil(b bool)`

 SetFiltersNil sets the value for Filters to be an explicit nil

### UnsetFilters
`func (o *VectorStoreSearchRequest) UnsetFilters()`

UnsetFilters ensures that no value is present for Filters, not even an explicit nil
### GetMaxNumResults

`func (o *VectorStoreSearchRequest) GetMaxNumResults() int32`

GetMaxNumResults returns the MaxNumResults field if non-nil, zero value otherwise.

### GetMaxNumResultsOk

`func (o *VectorStoreSearchRequest) GetMaxNumResultsOk() (*int32, bool)`

GetMaxNumResultsOk returns a tuple with the MaxNumResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxNumResults

`func (o *VectorStoreSearchRequest) SetMaxNumResults(v int32)`

SetMaxNumResults sets MaxNumResults field to given value.

### HasMaxNumResults

`func (o *VectorStoreSearchRequest) HasMaxNumResults() bool`

HasMaxNumResults returns a boolean if a field has been set.

### GetQuery

`func (o *VectorStoreSearchRequest) GetQuery() Query`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *VectorStoreSearchRequest) GetQueryOk() (*Query, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *VectorStoreSearchRequest) SetQuery(v Query)`

SetQuery sets Query field to given value.


### GetRankingOptions

`func (o *VectorStoreSearchRequest) GetRankingOptions() RankingOptions`

GetRankingOptions returns the RankingOptions field if non-nil, zero value otherwise.

### GetRankingOptionsOk

`func (o *VectorStoreSearchRequest) GetRankingOptionsOk() (*RankingOptions, bool)`

GetRankingOptionsOk returns a tuple with the RankingOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRankingOptions

`func (o *VectorStoreSearchRequest) SetRankingOptions(v RankingOptions)`

SetRankingOptions sets RankingOptions field to given value.

### HasRankingOptions

`func (o *VectorStoreSearchRequest) HasRankingOptions() bool`

HasRankingOptions returns a boolean if a field has been set.

### SetRankingOptionsNil

`func (o *VectorStoreSearchRequest) SetRankingOptionsNil(b bool)`

 SetRankingOptionsNil sets the value for RankingOptions to be an explicit nil

### UnsetRankingOptions
`func (o *VectorStoreSearchRequest) UnsetRankingOptions()`

UnsetRankingOptions ensures that no value is present for RankingOptions, not even an explicit nil
### GetRewriteQuery

`func (o *VectorStoreSearchRequest) GetRewriteQuery() bool`

GetRewriteQuery returns the RewriteQuery field if non-nil, zero value otherwise.

### GetRewriteQueryOk

`func (o *VectorStoreSearchRequest) GetRewriteQueryOk() (*bool, bool)`

GetRewriteQueryOk returns a tuple with the RewriteQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRewriteQuery

`func (o *VectorStoreSearchRequest) SetRewriteQuery(v bool)`

SetRewriteQuery sets RewriteQuery field to given value.

### HasRewriteQuery

`func (o *VectorStoreSearchRequest) HasRewriteQuery() bool`

HasRewriteQuery returns a boolean if a field has been set.

### GetSearchMode

`func (o *VectorStoreSearchRequest) GetSearchMode() string`

GetSearchMode returns the SearchMode field if non-nil, zero value otherwise.

### GetSearchModeOk

`func (o *VectorStoreSearchRequest) GetSearchModeOk() (*string, bool)`

GetSearchModeOk returns a tuple with the SearchMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchMode

`func (o *VectorStoreSearchRequest) SetSearchMode(v string)`

SetSearchMode sets SearchMode field to given value.

### HasSearchMode

`func (o *VectorStoreSearchRequest) HasSearchMode() bool`

HasSearchMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


