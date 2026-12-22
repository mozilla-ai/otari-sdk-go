# PlanAttemptRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rates** | Pointer to [**NullableOfferingRatesRecord**](OfferingRatesRecord.md) | Null where no price is on file. | [optional] 
**Reason** | Pointer to **NullableString** | Why it sits where it does: &#x60;first_choice&#x60;, &#x60;pinned&#x60;, &#x60;behind_pin&#x60;, &#x60;behind_own_key&#x60;, &#x60;cooling&#x60;, &#x60;refused&#x60;, &#x60;unpriced&#x60;, &#x60;own_key&#x60;, &#x60;region&#x60; or &#x60;ranked&#x60;. An open set; null on a policy plan. | [optional] 
**Selector** | **string** | The offering, as &#x60;instance:model&#x60;. | 

## Methods

### NewPlanAttemptRecord

`func NewPlanAttemptRecord(selector string, ) *PlanAttemptRecord`

NewPlanAttemptRecord instantiates a new PlanAttemptRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPlanAttemptRecordWithDefaults

`func NewPlanAttemptRecordWithDefaults() *PlanAttemptRecord`

NewPlanAttemptRecordWithDefaults instantiates a new PlanAttemptRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRates

`func (o *PlanAttemptRecord) GetRates() OfferingRatesRecord`

GetRates returns the Rates field if non-nil, zero value otherwise.

### GetRatesOk

`func (o *PlanAttemptRecord) GetRatesOk() (*OfferingRatesRecord, bool)`

GetRatesOk returns a tuple with the Rates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRates

`func (o *PlanAttemptRecord) SetRates(v OfferingRatesRecord)`

SetRates sets Rates field to given value.

### HasRates

`func (o *PlanAttemptRecord) HasRates() bool`

HasRates returns a boolean if a field has been set.

### SetRatesNil

`func (o *PlanAttemptRecord) SetRatesNil(b bool)`

 SetRatesNil sets the value for Rates to be an explicit nil

### UnsetRates
`func (o *PlanAttemptRecord) UnsetRates()`

UnsetRates ensures that no value is present for Rates, not even an explicit nil
### GetReason

`func (o *PlanAttemptRecord) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *PlanAttemptRecord) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *PlanAttemptRecord) SetReason(v string)`

SetReason sets Reason field to given value.

### HasReason

`func (o *PlanAttemptRecord) HasReason() bool`

HasReason returns a boolean if a field has been set.

### SetReasonNil

`func (o *PlanAttemptRecord) SetReasonNil(b bool)`

 SetReasonNil sets the value for Reason to be an explicit nil

### UnsetReason
`func (o *PlanAttemptRecord) UnsetReason()`

UnsetReason ensures that no value is present for Reason, not even an explicit nil
### GetSelector

`func (o *PlanAttemptRecord) GetSelector() string`

GetSelector returns the Selector field if non-nil, zero value otherwise.

### GetSelectorOk

`func (o *PlanAttemptRecord) GetSelectorOk() (*string, bool)`

GetSelectorOk returns a tuple with the Selector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelector

`func (o *PlanAttemptRecord) SetSelector(v string)`

SetSelector sets Selector field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


