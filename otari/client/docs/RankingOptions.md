# RankingOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ranker** | Pointer to **string** |  | [optional] [default to "auto"]
**ScoreThreshold** | Pointer to **float32** |  | [optional] [default to 0.0]

## Methods

### NewRankingOptions

`func NewRankingOptions() *RankingOptions`

NewRankingOptions instantiates a new RankingOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRankingOptionsWithDefaults

`func NewRankingOptionsWithDefaults() *RankingOptions`

NewRankingOptionsWithDefaults instantiates a new RankingOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRanker

`func (o *RankingOptions) GetRanker() string`

GetRanker returns the Ranker field if non-nil, zero value otherwise.

### GetRankerOk

`func (o *RankingOptions) GetRankerOk() (*string, bool)`

GetRankerOk returns a tuple with the Ranker field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRanker

`func (o *RankingOptions) SetRanker(v string)`

SetRanker sets Ranker field to given value.

### HasRanker

`func (o *RankingOptions) HasRanker() bool`

HasRanker returns a boolean if a field has been set.

### GetScoreThreshold

`func (o *RankingOptions) GetScoreThreshold() float32`

GetScoreThreshold returns the ScoreThreshold field if non-nil, zero value otherwise.

### GetScoreThresholdOk

`func (o *RankingOptions) GetScoreThresholdOk() (*float32, bool)`

GetScoreThresholdOk returns a tuple with the ScoreThreshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScoreThreshold

`func (o *RankingOptions) SetScoreThreshold(v float32)`

SetScoreThreshold sets ScoreThreshold field to given value.

### HasScoreThreshold

`func (o *RankingOptions) HasScoreThreshold() bool`

HasScoreThreshold returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


