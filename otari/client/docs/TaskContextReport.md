# TaskContextReport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** | The branch checked out. | 
**Harness** | **string** | The coding agent that ran the hook. | 
**ObservedAt** | **time.Time** | When the hook read it. A time in the future is read as now. | 
**Repo** | **string** | The repository&#39;s name: &#x60;owner/name&#x60; from its origin remote, else its directory&#39;s name. | 
**SessionId** | **string** | The harness&#39;s own id for the session, the one its requests carry. | 

## Methods

### NewTaskContextReport

`func NewTaskContextReport(branch string, harness string, observedAt time.Time, repo string, sessionId string, ) *TaskContextReport`

NewTaskContextReport instantiates a new TaskContextReport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTaskContextReportWithDefaults

`func NewTaskContextReportWithDefaults() *TaskContextReport`

NewTaskContextReportWithDefaults instantiates a new TaskContextReport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBranch

`func (o *TaskContextReport) GetBranch() string`

GetBranch returns the Branch field if non-nil, zero value otherwise.

### GetBranchOk

`func (o *TaskContextReport) GetBranchOk() (*string, bool)`

GetBranchOk returns a tuple with the Branch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBranch

`func (o *TaskContextReport) SetBranch(v string)`

SetBranch sets Branch field to given value.


### GetHarness

`func (o *TaskContextReport) GetHarness() string`

GetHarness returns the Harness field if non-nil, zero value otherwise.

### GetHarnessOk

`func (o *TaskContextReport) GetHarnessOk() (*string, bool)`

GetHarnessOk returns a tuple with the Harness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHarness

`func (o *TaskContextReport) SetHarness(v string)`

SetHarness sets Harness field to given value.


### GetObservedAt

`func (o *TaskContextReport) GetObservedAt() time.Time`

GetObservedAt returns the ObservedAt field if non-nil, zero value otherwise.

### GetObservedAtOk

`func (o *TaskContextReport) GetObservedAtOk() (*time.Time, bool)`

GetObservedAtOk returns a tuple with the ObservedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedAt

`func (o *TaskContextReport) SetObservedAt(v time.Time)`

SetObservedAt sets ObservedAt field to given value.


### GetRepo

`func (o *TaskContextReport) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *TaskContextReport) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *TaskContextReport) SetRepo(v string)`

SetRepo sets Repo field to given value.


### GetSessionId

`func (o *TaskContextReport) GetSessionId() string`

GetSessionId returns the SessionId field if non-nil, zero value otherwise.

### GetSessionIdOk

`func (o *TaskContextReport) GetSessionIdOk() (*string, bool)`

GetSessionIdOk returns a tuple with the SessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionId

`func (o *TaskContextReport) SetSessionId(v string)`

SetSessionId sets SessionId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


