# Receipt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** |  | 
**Budget** | Pointer to [**NullableTaskBudget**](TaskBudget.md) | The caller&#39;s own budget for the branch, when &#x60;with_budget&#x60; asked and it is theirs. | [optional] 
**Cost** | **float32** |  | 
**FirstActivity** | **string** |  | 
**LastActivity** | **string** |  | 
**Repo** | **string** |  | 
**Requests** | **int32** |  | 
**Sessions** | **int32** | How many agent sessions spent on this branch. | 
**Tokens** | **int32** | Billed tokens: input including both cache buckets, plus output. | 

## Methods

### NewReceipt

`func NewReceipt(branch string, cost float32, firstActivity string, lastActivity string, repo string, requests int32, sessions int32, tokens int32, ) *Receipt`

NewReceipt instantiates a new Receipt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReceiptWithDefaults

`func NewReceiptWithDefaults() *Receipt`

NewReceiptWithDefaults instantiates a new Receipt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBranch

`func (o *Receipt) GetBranch() string`

GetBranch returns the Branch field if non-nil, zero value otherwise.

### GetBranchOk

`func (o *Receipt) GetBranchOk() (*string, bool)`

GetBranchOk returns a tuple with the Branch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranch

`func (o *Receipt) SetBranch(v string)`

SetBranch sets Branch field to given value.


### GetBudget

`func (o *Receipt) GetBudget() TaskBudget`

GetBudget returns the Budget field if non-nil, zero value otherwise.

### GetBudgetOk

`func (o *Receipt) GetBudgetOk() (*TaskBudget, bool)`

GetBudgetOk returns a tuple with the Budget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBudget

`func (o *Receipt) SetBudget(v TaskBudget)`

SetBudget sets Budget field to given value.

### HasBudget

`func (o *Receipt) HasBudget() bool`

HasBudget returns a boolean if a field has been set.

### SetBudgetNil

`func (o *Receipt) SetBudgetNil(b bool)`

 SetBudgetNil sets the value for Budget to be an explicit nil

### UnsetBudget
`func (o *Receipt) UnsetBudget()`

UnsetBudget ensures that no value is present for Budget, not even an explicit nil
### GetCost

`func (o *Receipt) GetCost() float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *Receipt) GetCostOk() (*float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *Receipt) SetCost(v float32)`

SetCost sets Cost field to given value.


### GetFirstActivity

`func (o *Receipt) GetFirstActivity() string`

GetFirstActivity returns the FirstActivity field if non-nil, zero value otherwise.

### GetFirstActivityOk

`func (o *Receipt) GetFirstActivityOk() (*string, bool)`

GetFirstActivityOk returns a tuple with the FirstActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstActivity

`func (o *Receipt) SetFirstActivity(v string)`

SetFirstActivity sets FirstActivity field to given value.


### GetLastActivity

`func (o *Receipt) GetLastActivity() string`

GetLastActivity returns the LastActivity field if non-nil, zero value otherwise.

### GetLastActivityOk

`func (o *Receipt) GetLastActivityOk() (*string, bool)`

GetLastActivityOk returns a tuple with the LastActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastActivity

`func (o *Receipt) SetLastActivity(v string)`

SetLastActivity sets LastActivity field to given value.


### GetRepo

`func (o *Receipt) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *Receipt) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *Receipt) SetRepo(v string)`

SetRepo sets Repo field to given value.


### GetRequests

`func (o *Receipt) GetRequests() int32`

GetRequests returns the Requests field if non-nil, zero value otherwise.

### GetRequestsOk

`func (o *Receipt) GetRequestsOk() (*int32, bool)`

GetRequestsOk returns a tuple with the Requests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequests

`func (o *Receipt) SetRequests(v int32)`

SetRequests sets Requests field to given value.


### GetSessions

`func (o *Receipt) GetSessions() int32`

GetSessions returns the Sessions field if non-nil, zero value otherwise.

### GetSessionsOk

`func (o *Receipt) GetSessionsOk() (*int32, bool)`

GetSessionsOk returns a tuple with the Sessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessions

`func (o *Receipt) SetSessions(v int32)`

SetSessions sets Sessions field to given value.


### GetTokens

`func (o *Receipt) GetTokens() int32`

GetTokens returns the Tokens field if non-nil, zero value otherwise.

### GetTokensOk

`func (o *Receipt) GetTokensOk() (*int32, bool)`

GetTokensOk returns a tuple with the Tokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokens

`func (o *Receipt) SetTokens(v int32)`

SetTokens sets Tokens field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


