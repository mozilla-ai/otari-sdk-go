# ActivityWorkPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**At** | **[]int32** | When the first call began. | 
**CacheRead** | **[]int32** | Tokens of &#x60;tokens_in&#x60; read from the provider&#39;s cache, 0 when unknown. | 
**Cost** | **[]float32** | USD. What a session cost beside its calls is with its last one, so they add up to its cost. | 
**Failed** | **[]int32** | How many calls failed. With those of &#x60;took&#x60;, they are all the calls: an attempt a fallback recovered is none of its own, and adds its time, tokens and cost only where it used or cost anything. | 
**Model** | **[]int32** | Index into &#x60;models&#x60;, or -1. | 
**Ms** | **[]int32** | How long all of the calls took, added up. | 
**Session** | **[]int32** | Index into &#x60;sessions&#x60;. | 
**Task** | **[]int32** | Index into &#x60;tasks&#x60; of the branch its receipt is under, or -1. | 
**TokensIn** | **[]int32** | Input tokens, cache reads and writes included. | 
**TokensOut** | **[]int32** |  | 
**Took** | **[][]int32** | How long each call that did not fail took, in tenths of a second. | 
**Until** | **[]int32** | When the last call ended, which can be after the quarter has. | 

## Methods

### NewActivityWorkPublic

`func NewActivityWorkPublic(at []int32, cacheRead []int32, cost []float32, failed []int32, model []int32, ms []int32, session []int32, task []int32, tokensIn []int32, tokensOut []int32, took [][]int32, until []int32, ) *ActivityWorkPublic`

NewActivityWorkPublic instantiates a new ActivityWorkPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivityWorkPublicWithDefaults

`func NewActivityWorkPublicWithDefaults() *ActivityWorkPublic`

NewActivityWorkPublicWithDefaults instantiates a new ActivityWorkPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAt

`func (o *ActivityWorkPublic) GetAt() []int32`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *ActivityWorkPublic) GetAtOk() (*[]int32, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *ActivityWorkPublic) SetAt(v []int32)`

SetAt sets At field to given value.


### GetCacheRead

`func (o *ActivityWorkPublic) GetCacheRead() []int32`

GetCacheRead returns the CacheRead field if non-nil, zero value otherwise.

### GetCacheReadOk

`func (o *ActivityWorkPublic) GetCacheReadOk() (*[]int32, bool)`

GetCacheReadOk returns a tuple with the CacheRead field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheRead

`func (o *ActivityWorkPublic) SetCacheRead(v []int32)`

SetCacheRead sets CacheRead field to given value.


### GetCost

`func (o *ActivityWorkPublic) GetCost() []float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *ActivityWorkPublic) GetCostOk() (*[]float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *ActivityWorkPublic) SetCost(v []float32)`

SetCost sets Cost field to given value.


### GetFailed

`func (o *ActivityWorkPublic) GetFailed() []int32`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *ActivityWorkPublic) GetFailedOk() (*[]int32, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *ActivityWorkPublic) SetFailed(v []int32)`

SetFailed sets Failed field to given value.


### GetModel

`func (o *ActivityWorkPublic) GetModel() []int32`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ActivityWorkPublic) GetModelOk() (*[]int32, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ActivityWorkPublic) SetModel(v []int32)`

SetModel sets Model field to given value.


### GetMs

`func (o *ActivityWorkPublic) GetMs() []int32`

GetMs returns the Ms field if non-nil, zero value otherwise.

### GetMsOk

`func (o *ActivityWorkPublic) GetMsOk() (*[]int32, bool)`

GetMsOk returns a tuple with the Ms field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMs

`func (o *ActivityWorkPublic) SetMs(v []int32)`

SetMs sets Ms field to given value.


### GetSession

`func (o *ActivityWorkPublic) GetSession() []int32`

GetSession returns the Session field if non-nil, zero value otherwise.

### GetSessionOk

`func (o *ActivityWorkPublic) GetSessionOk() (*[]int32, bool)`

GetSessionOk returns a tuple with the Session field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSession

`func (o *ActivityWorkPublic) SetSession(v []int32)`

SetSession sets Session field to given value.


### GetTask

`func (o *ActivityWorkPublic) GetTask() []int32`

GetTask returns the Task field if non-nil, zero value otherwise.

### GetTaskOk

`func (o *ActivityWorkPublic) GetTaskOk() (*[]int32, bool)`

GetTaskOk returns a tuple with the Task field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTask

`func (o *ActivityWorkPublic) SetTask(v []int32)`

SetTask sets Task field to given value.


### GetTokensIn

`func (o *ActivityWorkPublic) GetTokensIn() []int32`

GetTokensIn returns the TokensIn field if non-nil, zero value otherwise.

### GetTokensInOk

`func (o *ActivityWorkPublic) GetTokensInOk() (*[]int32, bool)`

GetTokensInOk returns a tuple with the TokensIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokensIn

`func (o *ActivityWorkPublic) SetTokensIn(v []int32)`

SetTokensIn sets TokensIn field to given value.


### GetTokensOut

`func (o *ActivityWorkPublic) GetTokensOut() []int32`

GetTokensOut returns the TokensOut field if non-nil, zero value otherwise.

### GetTokensOutOk

`func (o *ActivityWorkPublic) GetTokensOutOk() (*[]int32, bool)`

GetTokensOutOk returns a tuple with the TokensOut field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokensOut

`func (o *ActivityWorkPublic) SetTokensOut(v []int32)`

SetTokensOut sets TokensOut field to given value.


### GetTook

`func (o *ActivityWorkPublic) GetTook() [][]int32`

GetTook returns the Took field if non-nil, zero value otherwise.

### GetTookOk

`func (o *ActivityWorkPublic) GetTookOk() (*[][]int32, bool)`

GetTookOk returns a tuple with the Took field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTook

`func (o *ActivityWorkPublic) SetTook(v [][]int32)`

SetTook sets Took field to given value.


### GetUntil

`func (o *ActivityWorkPublic) GetUntil() []int32`

GetUntil returns the Until field if non-nil, zero value otherwise.

### GetUntilOk

`func (o *ActivityWorkPublic) GetUntilOk() (*[]int32, bool)`

GetUntilOk returns a tuple with the Until field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntil

`func (o *ActivityWorkPublic) SetUntil(v []int32)`

SetUntil sets Until field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


