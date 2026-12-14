# ReceiptDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** |  | 
**ByModel** | [**[]ReceiptModel**](ReceiptModel.md) | Dearest first, at most 100. Past that, the models listed add up to less than &#x60;cost&#x60;. | 
**Cost** | **float32** |  | 
**Repo** | **string** |  | 
**Requests** | **int32** |  | 
**Sessions** | [**[]ReceiptSession**](ReceiptSession.md) | Newest first, at most 200. | 
**Tokens** | **int32** |  | 

## Methods

### NewReceiptDetail

`func NewReceiptDetail(branch string, byModel []ReceiptModel, cost float32, repo string, requests int32, sessions []ReceiptSession, tokens int32, ) *ReceiptDetail`

NewReceiptDetail instantiates a new ReceiptDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReceiptDetailWithDefaults

`func NewReceiptDetailWithDefaults() *ReceiptDetail`

NewReceiptDetailWithDefaults instantiates a new ReceiptDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBranch

`func (o *ReceiptDetail) GetBranch() string`

GetBranch returns the Branch field if non-nil, zero value otherwise.

### GetBranchOk

`func (o *ReceiptDetail) GetBranchOk() (*string, bool)`

GetBranchOk returns a tuple with the Branch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranch

`func (o *ReceiptDetail) SetBranch(v string)`

SetBranch sets Branch field to given value.


### GetByModel

`func (o *ReceiptDetail) GetByModel() []ReceiptModel`

GetByModel returns the ByModel field if non-nil, zero value otherwise.

### GetByModelOk

`func (o *ReceiptDetail) GetByModelOk() (*[]ReceiptModel, bool)`

GetByModelOk returns a tuple with the ByModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByModel

`func (o *ReceiptDetail) SetByModel(v []ReceiptModel)`

SetByModel sets ByModel field to given value.


### GetCost

`func (o *ReceiptDetail) GetCost() float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *ReceiptDetail) GetCostOk() (*float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *ReceiptDetail) SetCost(v float32)`

SetCost sets Cost field to given value.


### GetRepo

`func (o *ReceiptDetail) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *ReceiptDetail) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *ReceiptDetail) SetRepo(v string)`

SetRepo sets Repo field to given value.


### GetRequests

`func (o *ReceiptDetail) GetRequests() int32`

GetRequests returns the Requests field if non-nil, zero value otherwise.

### GetRequestsOk

`func (o *ReceiptDetail) GetRequestsOk() (*int32, bool)`

GetRequestsOk returns a tuple with the Requests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequests

`func (o *ReceiptDetail) SetRequests(v int32)`

SetRequests sets Requests field to given value.


### GetSessions

`func (o *ReceiptDetail) GetSessions() []ReceiptSession`

GetSessions returns the Sessions field if non-nil, zero value otherwise.

### GetSessionsOk

`func (o *ReceiptDetail) GetSessionsOk() (*[]ReceiptSession, bool)`

GetSessionsOk returns a tuple with the Sessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessions

`func (o *ReceiptDetail) SetSessions(v []ReceiptSession)`

SetSessions sets Sessions field to given value.


### GetTokens

`func (o *ReceiptDetail) GetTokens() int32`

GetTokens returns the Tokens field if non-nil, zero value otherwise.

### GetTokensOk

`func (o *ReceiptDetail) GetTokensOk() (*int32, bool)`

GetTokensOk returns a tuple with the Tokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokens

`func (o *ReceiptDetail) SetTokens(v int32)`

SetTokens sets Tokens field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


