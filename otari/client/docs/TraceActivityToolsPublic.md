# TraceActivityToolsPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **int32** |  | 
**OrganizationId** | **NullableString** | The organization this answers for, or null where it is the whole deployment. | 
**Runs** | [**ActivityToolRunsPublic**](ActivityToolRunsPublic.md) |  | 
**Sessions** | [**ActivityToolSessionsPublic**](ActivityToolSessionsPublic.md) |  | 
**Start** | **int32** | The window served, in epoch milliseconds. | 
**Tools** | [**[]ActivityToolPublic**](ActivityToolPublic.md) |  | 

## Methods

### NewTraceActivityToolsPublic

`func NewTraceActivityToolsPublic(end int32, organizationId NullableString, runs ActivityToolRunsPublic, sessions ActivityToolSessionsPublic, start int32, tools []ActivityToolPublic, ) *TraceActivityToolsPublic`

NewTraceActivityToolsPublic instantiates a new TraceActivityToolsPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTraceActivityToolsPublicWithDefaults

`func NewTraceActivityToolsPublicWithDefaults() *TraceActivityToolsPublic`

NewTraceActivityToolsPublicWithDefaults instantiates a new TraceActivityToolsPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *TraceActivityToolsPublic) GetEnd() int32`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *TraceActivityToolsPublic) GetEndOk() (*int32, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *TraceActivityToolsPublic) SetEnd(v int32)`

SetEnd sets End field to given value.


### GetOrganizationId

`func (o *TraceActivityToolsPublic) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *TraceActivityToolsPublic) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *TraceActivityToolsPublic) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.


### SetOrganizationIdNil

`func (o *TraceActivityToolsPublic) SetOrganizationIdNil(b bool)`

 SetOrganizationIdNil sets the value for OrganizationId to be an explicit nil

### UnsetOrganizationId
`func (o *TraceActivityToolsPublic) UnsetOrganizationId()`

UnsetOrganizationId ensures that no value is present for OrganizationId, not even an explicit nil
### GetRuns

`func (o *TraceActivityToolsPublic) GetRuns() ActivityToolRunsPublic`

GetRuns returns the Runs field if non-nil, zero value otherwise.

### GetRunsOk

`func (o *TraceActivityToolsPublic) GetRunsOk() (*ActivityToolRunsPublic, bool)`

GetRunsOk returns a tuple with the Runs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuns

`func (o *TraceActivityToolsPublic) SetRuns(v ActivityToolRunsPublic)`

SetRuns sets Runs field to given value.


### GetSessions

`func (o *TraceActivityToolsPublic) GetSessions() ActivityToolSessionsPublic`

GetSessions returns the Sessions field if non-nil, zero value otherwise.

### GetSessionsOk

`func (o *TraceActivityToolsPublic) GetSessionsOk() (*ActivityToolSessionsPublic, bool)`

GetSessionsOk returns a tuple with the Sessions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessions

`func (o *TraceActivityToolsPublic) SetSessions(v ActivityToolSessionsPublic)`

SetSessions sets Sessions field to given value.


### GetStart

`func (o *TraceActivityToolsPublic) GetStart() int32`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *TraceActivityToolsPublic) GetStartOk() (*int32, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *TraceActivityToolsPublic) SetStart(v int32)`

SetStart sets Start field to given value.


### GetTools

`func (o *TraceActivityToolsPublic) GetTools() []ActivityToolPublic`

GetTools returns the Tools field if non-nil, zero value otherwise.

### GetToolsOk

`func (o *TraceActivityToolsPublic) GetToolsOk() (*[]ActivityToolPublic, bool)`

GetToolsOk returns a tuple with the Tools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTools

`func (o *TraceActivityToolsPublic) SetTools(v []ActivityToolPublic)`

SetTools sets Tools field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


