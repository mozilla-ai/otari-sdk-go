# StoreMoveSize

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EstimatedCostUsd** | **NullableString** | Null where the model has no known price. A deployment that requires prices then refuses the start (402). | 
**EstimatedTokens** | **int32** |  | 
**FileCount** | **int32** |  | 

## Methods

### NewStoreMoveSize

`func NewStoreMoveSize(estimatedCostUsd NullableString, estimatedTokens int32, fileCount int32, ) *StoreMoveSize`

NewStoreMoveSize instantiates a new StoreMoveSize object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStoreMoveSizeWithDefaults

`func NewStoreMoveSizeWithDefaults() *StoreMoveSize`

NewStoreMoveSizeWithDefaults instantiates a new StoreMoveSize object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEstimatedCostUsd

`func (o *StoreMoveSize) GetEstimatedCostUsd() string`

GetEstimatedCostUsd returns the EstimatedCostUsd field if non-nil, zero value otherwise.

### GetEstimatedCostUsdOk

`func (o *StoreMoveSize) GetEstimatedCostUsdOk() (*string, bool)`

GetEstimatedCostUsdOk returns a tuple with the EstimatedCostUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedCostUsd

`func (o *StoreMoveSize) SetEstimatedCostUsd(v string)`

SetEstimatedCostUsd sets EstimatedCostUsd field to given value.


### SetEstimatedCostUsdNil

`func (o *StoreMoveSize) SetEstimatedCostUsdNil(b bool)`

 SetEstimatedCostUsdNil sets the value for EstimatedCostUsd to be an explicit nil

### UnsetEstimatedCostUsd
`func (o *StoreMoveSize) UnsetEstimatedCostUsd()`

UnsetEstimatedCostUsd ensures that no value is present for EstimatedCostUsd, not even an explicit nil
### GetEstimatedTokens

`func (o *StoreMoveSize) GetEstimatedTokens() int32`

GetEstimatedTokens returns the EstimatedTokens field if non-nil, zero value otherwise.

### GetEstimatedTokensOk

`func (o *StoreMoveSize) GetEstimatedTokensOk() (*int32, bool)`

GetEstimatedTokensOk returns a tuple with the EstimatedTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedTokens

`func (o *StoreMoveSize) SetEstimatedTokens(v int32)`

SetEstimatedTokens sets EstimatedTokens field to given value.


### GetFileCount

`func (o *StoreMoveSize) GetFileCount() int32`

GetFileCount returns the FileCount field if non-nil, zero value otherwise.

### GetFileCountOk

`func (o *StoreMoveSize) GetFileCountOk() (*int32, bool)`

GetFileCountOk returns a tuple with the FileCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileCount

`func (o *StoreMoveSize) SetFileCount(v int32)`

SetFileCount sets FileCount field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


