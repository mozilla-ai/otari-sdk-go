# OwnSpendCeilingPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BudgetDurationSec** | **NullableInt32** |  | 
**BudgetId** | **string** |  | 
**CurrentRequests** | **int32** |  | 
**CurrentSpend** | **float32** |  | 
**CurrentTokens** | **int32** |  | 
**Id** | **string** |  | 
**MaxBudget** | **NullableFloat32** |  | 
**PeriodEnd** | **NullableString** |  | 
**PeriodStart** | **NullableString** |  | 
**ProviderKeyId** | **NullableString** |  | 
**RequestLimit** | **NullableInt32** |  | 
**ReservedRequests** | **int32** |  | 
**ReservedSpend** | **float32** |  | 
**ReservedTokens** | **int32** |  | 
**ResetAlignment** | **NullableString** |  | 
**ScopeId** | **string** |  | 
**ScopeType** | **string** |  | 
**TokenLimit** | **NullableInt32** |  | 

## Methods

### NewOwnSpendCeilingPublic

`func NewOwnSpendCeilingPublic(budgetDurationSec NullableInt32, budgetId string, currentRequests int32, currentSpend float32, currentTokens int32, id string, maxBudget NullableFloat32, periodEnd NullableString, periodStart NullableString, providerKeyId NullableString, requestLimit NullableInt32, reservedRequests int32, reservedSpend float32, reservedTokens int32, resetAlignment NullableString, scopeId string, scopeType string, tokenLimit NullableInt32, ) *OwnSpendCeilingPublic`

NewOwnSpendCeilingPublic instantiates a new OwnSpendCeilingPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOwnSpendCeilingPublicWithDefaults

`func NewOwnSpendCeilingPublicWithDefaults() *OwnSpendCeilingPublic`

NewOwnSpendCeilingPublicWithDefaults instantiates a new OwnSpendCeilingPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBudgetDurationSec

`func (o *OwnSpendCeilingPublic) GetBudgetDurationSec() int32`

GetBudgetDurationSec returns the BudgetDurationSec field if non-nil, zero value otherwise.

### GetBudgetDurationSecOk

`func (o *OwnSpendCeilingPublic) GetBudgetDurationSecOk() (*int32, bool)`

GetBudgetDurationSecOk returns a tuple with the BudgetDurationSec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBudgetDurationSec

`func (o *OwnSpendCeilingPublic) SetBudgetDurationSec(v int32)`

SetBudgetDurationSec sets BudgetDurationSec field to given value.


### SetBudgetDurationSecNil

`func (o *OwnSpendCeilingPublic) SetBudgetDurationSecNil(b bool)`

 SetBudgetDurationSecNil sets the value for BudgetDurationSec to be an explicit nil

### UnsetBudgetDurationSec
`func (o *OwnSpendCeilingPublic) UnsetBudgetDurationSec()`

UnsetBudgetDurationSec ensures that no value is present for BudgetDurationSec, not even an explicit nil
### GetBudgetId

`func (o *OwnSpendCeilingPublic) GetBudgetId() string`

GetBudgetId returns the BudgetId field if non-nil, zero value otherwise.

### GetBudgetIdOk

`func (o *OwnSpendCeilingPublic) GetBudgetIdOk() (*string, bool)`

GetBudgetIdOk returns a tuple with the BudgetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBudgetId

`func (o *OwnSpendCeilingPublic) SetBudgetId(v string)`

SetBudgetId sets BudgetId field to given value.


### GetCurrentRequests

`func (o *OwnSpendCeilingPublic) GetCurrentRequests() int32`

GetCurrentRequests returns the CurrentRequests field if non-nil, zero value otherwise.

### GetCurrentRequestsOk

`func (o *OwnSpendCeilingPublic) GetCurrentRequestsOk() (*int32, bool)`

GetCurrentRequestsOk returns a tuple with the CurrentRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentRequests

`func (o *OwnSpendCeilingPublic) SetCurrentRequests(v int32)`

SetCurrentRequests sets CurrentRequests field to given value.


### GetCurrentSpend

`func (o *OwnSpendCeilingPublic) GetCurrentSpend() float32`

GetCurrentSpend returns the CurrentSpend field if non-nil, zero value otherwise.

### GetCurrentSpendOk

`func (o *OwnSpendCeilingPublic) GetCurrentSpendOk() (*float32, bool)`

GetCurrentSpendOk returns a tuple with the CurrentSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSpend

`func (o *OwnSpendCeilingPublic) SetCurrentSpend(v float32)`

SetCurrentSpend sets CurrentSpend field to given value.


### GetCurrentTokens

`func (o *OwnSpendCeilingPublic) GetCurrentTokens() int32`

GetCurrentTokens returns the CurrentTokens field if non-nil, zero value otherwise.

### GetCurrentTokensOk

`func (o *OwnSpendCeilingPublic) GetCurrentTokensOk() (*int32, bool)`

GetCurrentTokensOk returns a tuple with the CurrentTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentTokens

`func (o *OwnSpendCeilingPublic) SetCurrentTokens(v int32)`

SetCurrentTokens sets CurrentTokens field to given value.


### GetId

`func (o *OwnSpendCeilingPublic) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OwnSpendCeilingPublic) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OwnSpendCeilingPublic) SetId(v string)`

SetId sets Id field to given value.


### GetMaxBudget

`func (o *OwnSpendCeilingPublic) GetMaxBudget() float32`

GetMaxBudget returns the MaxBudget field if non-nil, zero value otherwise.

### GetMaxBudgetOk

`func (o *OwnSpendCeilingPublic) GetMaxBudgetOk() (*float32, bool)`

GetMaxBudgetOk returns a tuple with the MaxBudget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxBudget

`func (o *OwnSpendCeilingPublic) SetMaxBudget(v float32)`

SetMaxBudget sets MaxBudget field to given value.


### SetMaxBudgetNil

`func (o *OwnSpendCeilingPublic) SetMaxBudgetNil(b bool)`

 SetMaxBudgetNil sets the value for MaxBudget to be an explicit nil

### UnsetMaxBudget
`func (o *OwnSpendCeilingPublic) UnsetMaxBudget()`

UnsetMaxBudget ensures that no value is present for MaxBudget, not even an explicit nil
### GetPeriodEnd

`func (o *OwnSpendCeilingPublic) GetPeriodEnd() string`

GetPeriodEnd returns the PeriodEnd field if non-nil, zero value otherwise.

### GetPeriodEndOk

`func (o *OwnSpendCeilingPublic) GetPeriodEndOk() (*string, bool)`

GetPeriodEndOk returns a tuple with the PeriodEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeriodEnd

`func (o *OwnSpendCeilingPublic) SetPeriodEnd(v string)`

SetPeriodEnd sets PeriodEnd field to given value.


### SetPeriodEndNil

`func (o *OwnSpendCeilingPublic) SetPeriodEndNil(b bool)`

 SetPeriodEndNil sets the value for PeriodEnd to be an explicit nil

### UnsetPeriodEnd
`func (o *OwnSpendCeilingPublic) UnsetPeriodEnd()`

UnsetPeriodEnd ensures that no value is present for PeriodEnd, not even an explicit nil
### GetPeriodStart

`func (o *OwnSpendCeilingPublic) GetPeriodStart() string`

GetPeriodStart returns the PeriodStart field if non-nil, zero value otherwise.

### GetPeriodStartOk

`func (o *OwnSpendCeilingPublic) GetPeriodStartOk() (*string, bool)`

GetPeriodStartOk returns a tuple with the PeriodStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeriodStart

`func (o *OwnSpendCeilingPublic) SetPeriodStart(v string)`

SetPeriodStart sets PeriodStart field to given value.


### SetPeriodStartNil

`func (o *OwnSpendCeilingPublic) SetPeriodStartNil(b bool)`

 SetPeriodStartNil sets the value for PeriodStart to be an explicit nil

### UnsetPeriodStart
`func (o *OwnSpendCeilingPublic) UnsetPeriodStart()`

UnsetPeriodStart ensures that no value is present for PeriodStart, not even an explicit nil
### GetProviderKeyId

`func (o *OwnSpendCeilingPublic) GetProviderKeyId() string`

GetProviderKeyId returns the ProviderKeyId field if non-nil, zero value otherwise.

### GetProviderKeyIdOk

`func (o *OwnSpendCeilingPublic) GetProviderKeyIdOk() (*string, bool)`

GetProviderKeyIdOk returns a tuple with the ProviderKeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderKeyId

`func (o *OwnSpendCeilingPublic) SetProviderKeyId(v string)`

SetProviderKeyId sets ProviderKeyId field to given value.


### SetProviderKeyIdNil

`func (o *OwnSpendCeilingPublic) SetProviderKeyIdNil(b bool)`

 SetProviderKeyIdNil sets the value for ProviderKeyId to be an explicit nil

### UnsetProviderKeyId
`func (o *OwnSpendCeilingPublic) UnsetProviderKeyId()`

UnsetProviderKeyId ensures that no value is present for ProviderKeyId, not even an explicit nil
### GetRequestLimit

`func (o *OwnSpendCeilingPublic) GetRequestLimit() int32`

GetRequestLimit returns the RequestLimit field if non-nil, zero value otherwise.

### GetRequestLimitOk

`func (o *OwnSpendCeilingPublic) GetRequestLimitOk() (*int32, bool)`

GetRequestLimitOk returns a tuple with the RequestLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestLimit

`func (o *OwnSpendCeilingPublic) SetRequestLimit(v int32)`

SetRequestLimit sets RequestLimit field to given value.


### SetRequestLimitNil

`func (o *OwnSpendCeilingPublic) SetRequestLimitNil(b bool)`

 SetRequestLimitNil sets the value for RequestLimit to be an explicit nil

### UnsetRequestLimit
`func (o *OwnSpendCeilingPublic) UnsetRequestLimit()`

UnsetRequestLimit ensures that no value is present for RequestLimit, not even an explicit nil
### GetReservedRequests

`func (o *OwnSpendCeilingPublic) GetReservedRequests() int32`

GetReservedRequests returns the ReservedRequests field if non-nil, zero value otherwise.

### GetReservedRequestsOk

`func (o *OwnSpendCeilingPublic) GetReservedRequestsOk() (*int32, bool)`

GetReservedRequestsOk returns a tuple with the ReservedRequests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReservedRequests

`func (o *OwnSpendCeilingPublic) SetReservedRequests(v int32)`

SetReservedRequests sets ReservedRequests field to given value.


### GetReservedSpend

`func (o *OwnSpendCeilingPublic) GetReservedSpend() float32`

GetReservedSpend returns the ReservedSpend field if non-nil, zero value otherwise.

### GetReservedSpendOk

`func (o *OwnSpendCeilingPublic) GetReservedSpendOk() (*float32, bool)`

GetReservedSpendOk returns a tuple with the ReservedSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReservedSpend

`func (o *OwnSpendCeilingPublic) SetReservedSpend(v float32)`

SetReservedSpend sets ReservedSpend field to given value.


### GetReservedTokens

`func (o *OwnSpendCeilingPublic) GetReservedTokens() int32`

GetReservedTokens returns the ReservedTokens field if non-nil, zero value otherwise.

### GetReservedTokensOk

`func (o *OwnSpendCeilingPublic) GetReservedTokensOk() (*int32, bool)`

GetReservedTokensOk returns a tuple with the ReservedTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReservedTokens

`func (o *OwnSpendCeilingPublic) SetReservedTokens(v int32)`

SetReservedTokens sets ReservedTokens field to given value.


### GetResetAlignment

`func (o *OwnSpendCeilingPublic) GetResetAlignment() string`

GetResetAlignment returns the ResetAlignment field if non-nil, zero value otherwise.

### GetResetAlignmentOk

`func (o *OwnSpendCeilingPublic) GetResetAlignmentOk() (*string, bool)`

GetResetAlignmentOk returns a tuple with the ResetAlignment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResetAlignment

`func (o *OwnSpendCeilingPublic) SetResetAlignment(v string)`

SetResetAlignment sets ResetAlignment field to given value.


### SetResetAlignmentNil

`func (o *OwnSpendCeilingPublic) SetResetAlignmentNil(b bool)`

 SetResetAlignmentNil sets the value for ResetAlignment to be an explicit nil

### UnsetResetAlignment
`func (o *OwnSpendCeilingPublic) UnsetResetAlignment()`

UnsetResetAlignment ensures that no value is present for ResetAlignment, not even an explicit nil
### GetScopeId

`func (o *OwnSpendCeilingPublic) GetScopeId() string`

GetScopeId returns the ScopeId field if non-nil, zero value otherwise.

### GetScopeIdOk

`func (o *OwnSpendCeilingPublic) GetScopeIdOk() (*string, bool)`

GetScopeIdOk returns a tuple with the ScopeId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeId

`func (o *OwnSpendCeilingPublic) SetScopeId(v string)`

SetScopeId sets ScopeId field to given value.


### GetScopeType

`func (o *OwnSpendCeilingPublic) GetScopeType() string`

GetScopeType returns the ScopeType field if non-nil, zero value otherwise.

### GetScopeTypeOk

`func (o *OwnSpendCeilingPublic) GetScopeTypeOk() (*string, bool)`

GetScopeTypeOk returns a tuple with the ScopeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopeType

`func (o *OwnSpendCeilingPublic) SetScopeType(v string)`

SetScopeType sets ScopeType field to given value.


### GetTokenLimit

`func (o *OwnSpendCeilingPublic) GetTokenLimit() int32`

GetTokenLimit returns the TokenLimit field if non-nil, zero value otherwise.

### GetTokenLimitOk

`func (o *OwnSpendCeilingPublic) GetTokenLimitOk() (*int32, bool)`

GetTokenLimitOk returns a tuple with the TokenLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLimit

`func (o *OwnSpendCeilingPublic) SetTokenLimit(v int32)`

SetTokenLimit sets TokenLimit field to given value.


### SetTokenLimitNil

`func (o *OwnSpendCeilingPublic) SetTokenLimitNil(b bool)`

 SetTokenLimitNil sets the value for TokenLimit to be an explicit nil

### UnsetTokenLimit
`func (o *OwnSpendCeilingPublic) UnsetTokenLimit()`

UnsetTokenLimit ensures that no value is present for TokenLimit, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


