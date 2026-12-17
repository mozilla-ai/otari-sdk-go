# TaskBudgetState

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** |  | 
**HistoryTasks** | **int32** | How many other branches &#x60;suggested_usd&#x60; was read from. | 
**LimitUsd** | **NullableFloat32** | The budget in force, or null when there is none. | 
**Repo** | **string** |  | 
**Source** | **NullableString** | &#x60;set&#x60; when the user chose the budget, &#x60;history&#x60; when it is &#x60;suggested_usd&#x60;, null with no budget. | 
**SpentUsd** | **float32** | What the user&#39;s sessions on the branch cost, as far back as reports are kept. | 
**SuggestedUsd** | **NullableFloat32** | What three of four of the user&#39;s other branches in the repository cost at most; null below five. | 

## Methods

### NewTaskBudgetState

`func NewTaskBudgetState(branch string, historyTasks int32, limitUsd NullableFloat32, repo string, source NullableString, spentUsd float32, suggestedUsd NullableFloat32, ) *TaskBudgetState`

NewTaskBudgetState instantiates a new TaskBudgetState object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTaskBudgetStateWithDefaults

`func NewTaskBudgetStateWithDefaults() *TaskBudgetState`

NewTaskBudgetStateWithDefaults instantiates a new TaskBudgetState object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBranch

`func (o *TaskBudgetState) GetBranch() string`

GetBranch returns the Branch field if non-nil, zero value otherwise.

### GetBranchOk

`func (o *TaskBudgetState) GetBranchOk() (*string, bool)`

GetBranchOk returns a tuple with the Branch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranch

`func (o *TaskBudgetState) SetBranch(v string)`

SetBranch sets Branch field to given value.


### GetHistoryTasks

`func (o *TaskBudgetState) GetHistoryTasks() int32`

GetHistoryTasks returns the HistoryTasks field if non-nil, zero value otherwise.

### GetHistoryTasksOk

`func (o *TaskBudgetState) GetHistoryTasksOk() (*int32, bool)`

GetHistoryTasksOk returns a tuple with the HistoryTasks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistoryTasks

`func (o *TaskBudgetState) SetHistoryTasks(v int32)`

SetHistoryTasks sets HistoryTasks field to given value.


### GetLimitUsd

`func (o *TaskBudgetState) GetLimitUsd() float32`

GetLimitUsd returns the LimitUsd field if non-nil, zero value otherwise.

### GetLimitUsdOk

`func (o *TaskBudgetState) GetLimitUsdOk() (*float32, bool)`

GetLimitUsdOk returns a tuple with the LimitUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitUsd

`func (o *TaskBudgetState) SetLimitUsd(v float32)`

SetLimitUsd sets LimitUsd field to given value.


### SetLimitUsdNil

`func (o *TaskBudgetState) SetLimitUsdNil(b bool)`

 SetLimitUsdNil sets the value for LimitUsd to be an explicit nil

### UnsetLimitUsd
`func (o *TaskBudgetState) UnsetLimitUsd()`

UnsetLimitUsd ensures that no value is present for LimitUsd, not even an explicit nil
### GetRepo

`func (o *TaskBudgetState) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *TaskBudgetState) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *TaskBudgetState) SetRepo(v string)`

SetRepo sets Repo field to given value.


### GetSource

`func (o *TaskBudgetState) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *TaskBudgetState) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *TaskBudgetState) SetSource(v string)`

SetSource sets Source field to given value.


### SetSourceNil

`func (o *TaskBudgetState) SetSourceNil(b bool)`

 SetSourceNil sets the value for Source to be an explicit nil

### UnsetSource
`func (o *TaskBudgetState) UnsetSource()`

UnsetSource ensures that no value is present for Source, not even an explicit nil
### GetSpentUsd

`func (o *TaskBudgetState) GetSpentUsd() float32`

GetSpentUsd returns the SpentUsd field if non-nil, zero value otherwise.

### GetSpentUsdOk

`func (o *TaskBudgetState) GetSpentUsdOk() (*float32, bool)`

GetSpentUsdOk returns a tuple with the SpentUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpentUsd

`func (o *TaskBudgetState) SetSpentUsd(v float32)`

SetSpentUsd sets SpentUsd field to given value.


### GetSuggestedUsd

`func (o *TaskBudgetState) GetSuggestedUsd() float32`

GetSuggestedUsd returns the SuggestedUsd field if non-nil, zero value otherwise.

### GetSuggestedUsdOk

`func (o *TaskBudgetState) GetSuggestedUsdOk() (*float32, bool)`

GetSuggestedUsdOk returns a tuple with the SuggestedUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuggestedUsd

`func (o *TaskBudgetState) SetSuggestedUsd(v float32)`

SetSuggestedUsd sets SuggestedUsd field to given value.


### SetSuggestedUsdNil

`func (o *TaskBudgetState) SetSuggestedUsdNil(b bool)`

 SetSuggestedUsdNil sets the value for SuggestedUsd to be an explicit nil

### UnsetSuggestedUsd
`func (o *TaskBudgetState) UnsetSuggestedUsd()`

UnsetSuggestedUsd ensures that no value is present for SuggestedUsd, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


