# RoutingPlanRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attempts** | Pointer to [**[]PlanAttemptRecord**](PlanAttemptRecord.md) |  | [optional] 
**Declined** | Pointer to **NullableString** | The router&#39;s own reason for not choosing, when it was asked and declined. | [optional] 
**Dropped** | Pointer to [**[]DroppedCandidateRecord**](DroppedCandidateRecord.md) | The candidates that never became attempts, each with the reason it was left out. | [optional] 
**FirstChoice** | Pointer to **NullableString** | The offering the request would have gone to before health or a session pin reordered the plan, as &#x60;instance:model&#x60;: the catalog&#39;s own first offering, or a policy&#39;s first target. | [optional] 
**FirstChoiceRates** | Pointer to [**NullableOfferingRatesRecord**](OfferingRatesRecord.md) |  | [optional] 
**Pinned** | Pointer to **bool** | The session&#39;s pin put the head ahead of the first choice. | [optional] [default to false]
**SameModel** | Pointer to **bool** | Every offering serves the same model, so served tokens can be priced at the first choice&#39;s rates. | [optional] [default to false]

## Methods

### NewRoutingPlanRecord

`func NewRoutingPlanRecord() *RoutingPlanRecord`

NewRoutingPlanRecord instantiates a new RoutingPlanRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRoutingPlanRecordWithDefaults

`func NewRoutingPlanRecordWithDefaults() *RoutingPlanRecord`

NewRoutingPlanRecordWithDefaults instantiates a new RoutingPlanRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttempts

`func (o *RoutingPlanRecord) GetAttempts() []PlanAttemptRecord`

GetAttempts returns the Attempts field if non-nil, zero value otherwise.

### GetAttemptsOk

`func (o *RoutingPlanRecord) GetAttemptsOk() (*[]PlanAttemptRecord, bool)`

GetAttemptsOk returns a tuple with the Attempts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttempts

`func (o *RoutingPlanRecord) SetAttempts(v []PlanAttemptRecord)`

SetAttempts sets Attempts field to given value.

### HasAttempts

`func (o *RoutingPlanRecord) HasAttempts() bool`

HasAttempts returns a boolean if a field has been set.

### GetDeclined

`func (o *RoutingPlanRecord) GetDeclined() string`

GetDeclined returns the Declined field if non-nil, zero value otherwise.

### GetDeclinedOk

`func (o *RoutingPlanRecord) GetDeclinedOk() (*string, bool)`

GetDeclinedOk returns a tuple with the Declined field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeclined

`func (o *RoutingPlanRecord) SetDeclined(v string)`

SetDeclined sets Declined field to given value.

### HasDeclined

`func (o *RoutingPlanRecord) HasDeclined() bool`

HasDeclined returns a boolean if a field has been set.

### SetDeclinedNil

`func (o *RoutingPlanRecord) SetDeclinedNil(b bool)`

 SetDeclinedNil sets the value for Declined to be an explicit nil

### UnsetDeclined
`func (o *RoutingPlanRecord) UnsetDeclined()`

UnsetDeclined ensures that no value is present for Declined, not even an explicit nil
### GetDropped

`func (o *RoutingPlanRecord) GetDropped() []DroppedCandidateRecord`

GetDropped returns the Dropped field if non-nil, zero value otherwise.

### GetDroppedOk

`func (o *RoutingPlanRecord) GetDroppedOk() (*[]DroppedCandidateRecord, bool)`

GetDroppedOk returns a tuple with the Dropped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDropped

`func (o *RoutingPlanRecord) SetDropped(v []DroppedCandidateRecord)`

SetDropped sets Dropped field to given value.

### HasDropped

`func (o *RoutingPlanRecord) HasDropped() bool`

HasDropped returns a boolean if a field has been set.

### GetFirstChoice

`func (o *RoutingPlanRecord) GetFirstChoice() string`

GetFirstChoice returns the FirstChoice field if non-nil, zero value otherwise.

### GetFirstChoiceOk

`func (o *RoutingPlanRecord) GetFirstChoiceOk() (*string, bool)`

GetFirstChoiceOk returns a tuple with the FirstChoice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstChoice

`func (o *RoutingPlanRecord) SetFirstChoice(v string)`

SetFirstChoice sets FirstChoice field to given value.

### HasFirstChoice

`func (o *RoutingPlanRecord) HasFirstChoice() bool`

HasFirstChoice returns a boolean if a field has been set.

### SetFirstChoiceNil

`func (o *RoutingPlanRecord) SetFirstChoiceNil(b bool)`

 SetFirstChoiceNil sets the value for FirstChoice to be an explicit nil

### UnsetFirstChoice
`func (o *RoutingPlanRecord) UnsetFirstChoice()`

UnsetFirstChoice ensures that no value is present for FirstChoice, not even an explicit nil
### GetFirstChoiceRates

`func (o *RoutingPlanRecord) GetFirstChoiceRates() OfferingRatesRecord`

GetFirstChoiceRates returns the FirstChoiceRates field if non-nil, zero value otherwise.

### GetFirstChoiceRatesOk

`func (o *RoutingPlanRecord) GetFirstChoiceRatesOk() (*OfferingRatesRecord, bool)`

GetFirstChoiceRatesOk returns a tuple with the FirstChoiceRates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstChoiceRates

`func (o *RoutingPlanRecord) SetFirstChoiceRates(v OfferingRatesRecord)`

SetFirstChoiceRates sets FirstChoiceRates field to given value.

### HasFirstChoiceRates

`func (o *RoutingPlanRecord) HasFirstChoiceRates() bool`

HasFirstChoiceRates returns a boolean if a field has been set.

### SetFirstChoiceRatesNil

`func (o *RoutingPlanRecord) SetFirstChoiceRatesNil(b bool)`

 SetFirstChoiceRatesNil sets the value for FirstChoiceRates to be an explicit nil

### UnsetFirstChoiceRates
`func (o *RoutingPlanRecord) UnsetFirstChoiceRates()`

UnsetFirstChoiceRates ensures that no value is present for FirstChoiceRates, not even an explicit nil
### GetPinned

`func (o *RoutingPlanRecord) GetPinned() bool`

GetPinned returns the Pinned field if non-nil, zero value otherwise.

### GetPinnedOk

`func (o *RoutingPlanRecord) GetPinnedOk() (*bool, bool)`

GetPinnedOk returns a tuple with the Pinned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinned

`func (o *RoutingPlanRecord) SetPinned(v bool)`

SetPinned sets Pinned field to given value.

### HasPinned

`func (o *RoutingPlanRecord) HasPinned() bool`

HasPinned returns a boolean if a field has been set.

### GetSameModel

`func (o *RoutingPlanRecord) GetSameModel() bool`

GetSameModel returns the SameModel field if non-nil, zero value otherwise.

### GetSameModelOk

`func (o *RoutingPlanRecord) GetSameModelOk() (*bool, bool)`

GetSameModelOk returns a tuple with the SameModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSameModel

`func (o *RoutingPlanRecord) SetSameModel(v bool)`

SetSameModel sets SameModel field to given value.

### HasSameModel

`func (o *RoutingPlanRecord) HasSameModel() bool`

HasSameModel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


