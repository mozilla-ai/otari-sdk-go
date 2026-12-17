# TaskBudgetUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** |  | 
**LimitUsd** | **NullableFloat32** | The budget in USD. Null removes the one set, so history decides again. | 
**Repo** | **string** |  | 

## Methods

### NewTaskBudgetUpdate

`func NewTaskBudgetUpdate(branch string, limitUsd NullableFloat32, repo string, ) *TaskBudgetUpdate`

NewTaskBudgetUpdate instantiates a new TaskBudgetUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTaskBudgetUpdateWithDefaults

`func NewTaskBudgetUpdateWithDefaults() *TaskBudgetUpdate`

NewTaskBudgetUpdateWithDefaults instantiates a new TaskBudgetUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBranch

`func (o *TaskBudgetUpdate) GetBranch() string`

GetBranch returns the Branch field if non-nil, zero value otherwise.

### GetBranchOk

`func (o *TaskBudgetUpdate) GetBranchOk() (*string, bool)`

GetBranchOk returns a tuple with the Branch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranch

`func (o *TaskBudgetUpdate) SetBranch(v string)`

SetBranch sets Branch field to given value.


### GetLimitUsd

`func (o *TaskBudgetUpdate) GetLimitUsd() float32`

GetLimitUsd returns the LimitUsd field if non-nil, zero value otherwise.

### GetLimitUsdOk

`func (o *TaskBudgetUpdate) GetLimitUsdOk() (*float32, bool)`

GetLimitUsdOk returns a tuple with the LimitUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitUsd

`func (o *TaskBudgetUpdate) SetLimitUsd(v float32)`

SetLimitUsd sets LimitUsd field to given value.


### SetLimitUsdNil

`func (o *TaskBudgetUpdate) SetLimitUsdNil(b bool)`

 SetLimitUsdNil sets the value for LimitUsd to be an explicit nil

### UnsetLimitUsd
`func (o *TaskBudgetUpdate) UnsetLimitUsd()`

UnsetLimitUsd ensures that no value is present for LimitUsd, not even an explicit nil
### GetRepo

`func (o *TaskBudgetUpdate) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *TaskBudgetUpdate) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *TaskBudgetUpdate) SetRepo(v string)`

SetRepo sets Repo field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


