# TraceActivityPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **int32** |  | 
**Models** | [**[]ActivityModelPublic**](ActivityModelPublic.md) |  | 
**OrganizationId** | **NullableString** | The organization this answers for, or null where it is the whole deployment. | 
**Sessions** | [**ActivitySessionsPublic**](ActivitySessionsPublic.md) |  | 
**Start** | **int32** | The window served, in epoch milliseconds. | 
**Tasks** | [**[]ActivityTaskPublic**](ActivityTaskPublic.md) |  | 
**Work** | [**ActivityWorkPublic**](ActivityWorkPublic.md) |  | 

## Methods

### NewTraceActivityPublic

`func NewTraceActivityPublic(end int32, models []ActivityModelPublic, organizationId NullableString, sessions ActivitySessionsPublic, start int32, tasks []ActivityTaskPublic, work ActivityWorkPublic, ) *TraceActivityPublic`

NewTraceActivityPublic instantiates a new TraceActivityPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTraceActivityPublicWithDefaults

`func NewTraceActivityPublicWithDefaults() *TraceActivityPublic`

NewTraceActivityPublicWithDefaults instantiates a new TraceActivityPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *TraceActivityPublic) GetEnd() int32`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *TraceActivityPublic) GetEndOk() (*int32, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *TraceActivityPublic) SetEnd(v int32)`

SetEnd sets End field to given value.


### GetModels

`func (o *TraceActivityPublic) GetModels() []ActivityModelPublic`

GetModels returns the Models field if non-nil, zero value otherwise.

### GetModelsOk

`func (o *TraceActivityPublic) GetModelsOk() (*[]ActivityModelPublic, bool)`

GetModelsOk returns a tuple with the Models field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModels

`func (o *TraceActivityPublic) SetModels(v []ActivityModelPublic)`

SetModels sets Models field to given value.


### GetOrganizationId

`func (o *TraceActivityPublic) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *TraceActivityPublic) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *TraceActivityPublic) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.


### SetOrganizationIdNil

`func (o *TraceActivityPublic) SetOrganizationIdNil(b bool)`

 SetOrganizationIdNil sets the value for OrganizationId to be an explicit nil

### UnsetOrganizationId
`func (o *TraceActivityPublic) UnsetOrganizationId()`

UnsetOrganizationId ensures that no value is present for OrganizationId, not even an explicit nil
### GetSessions

`func (o *TraceActivityPublic) GetSessions() ActivitySessionsPublic`

GetSessions returns the Sessions field if non-nil, zero value otherwise.

### GetSessionsOk

`func (o *TraceActivityPublic) GetSessionsOk() (*ActivitySessionsPublic, bool)`

GetSessionsOk returns a tuple with the Sessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessions

`func (o *TraceActivityPublic) SetSessions(v ActivitySessionsPublic)`

SetSessions sets Sessions field to given value.


### GetStart

`func (o *TraceActivityPublic) GetStart() int32`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *TraceActivityPublic) GetStartOk() (*int32, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *TraceActivityPublic) SetStart(v int32)`

SetStart sets Start field to given value.


### GetTasks

`func (o *TraceActivityPublic) GetTasks() []ActivityTaskPublic`

GetTasks returns the Tasks field if non-nil, zero value otherwise.

### GetTasksOk

`func (o *TraceActivityPublic) GetTasksOk() (*[]ActivityTaskPublic, bool)`

GetTasksOk returns a tuple with the Tasks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTasks

`func (o *TraceActivityPublic) SetTasks(v []ActivityTaskPublic)`

SetTasks sets Tasks field to given value.


### GetWork

`func (o *TraceActivityPublic) GetWork() ActivityWorkPublic`

GetWork returns the Work field if non-nil, zero value otherwise.

### GetWorkOk

`func (o *TraceActivityPublic) GetWorkOk() (*ActivityWorkPublic, bool)`

GetWorkOk returns a tuple with the Work field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWork

`func (o *TraceActivityPublic) SetWork(v ActivityWorkPublic)`

SetWork sets Work field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


