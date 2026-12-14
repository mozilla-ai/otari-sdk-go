# ReceiptSession

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cost** | **float32** |  | 
**FirstActivity** | **string** |  | 
**LastActivity** | **string** |  | 
**Requests** | **int32** |  | 
**Tokens** | **int32** |  | 
**TraceId** | **string** | The session&#39;s trace id, as the traces API names it. | 
**UserAlias** | Pointer to **NullableString** |  | [optional] 
**UserId** | **NullableString** |  | 

## Methods

### NewReceiptSession

`func NewReceiptSession(cost float32, firstActivity string, lastActivity string, requests int32, tokens int32, traceId string, userId NullableString, ) *ReceiptSession`

NewReceiptSession instantiates a new ReceiptSession object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReceiptSessionWithDefaults

`func NewReceiptSessionWithDefaults() *ReceiptSession`

NewReceiptSessionWithDefaults instantiates a new ReceiptSession object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCost

`func (o *ReceiptSession) GetCost() float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *ReceiptSession) GetCostOk() (*float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *ReceiptSession) SetCost(v float32)`

SetCost sets Cost field to given value.


### GetFirstActivity

`func (o *ReceiptSession) GetFirstActivity() string`

GetFirstActivity returns the FirstActivity field if non-nil, zero value otherwise.

### GetFirstActivityOk

`func (o *ReceiptSession) GetFirstActivityOk() (*string, bool)`

GetFirstActivityOk returns a tuple with the FirstActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstActivity

`func (o *ReceiptSession) SetFirstActivity(v string)`

SetFirstActivity sets FirstActivity field to given value.


### GetLastActivity

`func (o *ReceiptSession) GetLastActivity() string`

GetLastActivity returns the LastActivity field if non-nil, zero value otherwise.

### GetLastActivityOk

`func (o *ReceiptSession) GetLastActivityOk() (*string, bool)`

GetLastActivityOk returns a tuple with the LastActivity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastActivity

`func (o *ReceiptSession) SetLastActivity(v string)`

SetLastActivity sets LastActivity field to given value.


### GetRequests

`func (o *ReceiptSession) GetRequests() int32`

GetRequests returns the Requests field if non-nil, zero value otherwise.

### GetRequestsOk

`func (o *ReceiptSession) GetRequestsOk() (*int32, bool)`

GetRequestsOk returns a tuple with the Requests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequests

`func (o *ReceiptSession) SetRequests(v int32)`

SetRequests sets Requests field to given value.


### GetTokens

`func (o *ReceiptSession) GetTokens() int32`

GetTokens returns the Tokens field if non-nil, zero value otherwise.

### GetTokensOk

`func (o *ReceiptSession) GetTokensOk() (*int32, bool)`

GetTokensOk returns a tuple with the Tokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokens

`func (o *ReceiptSession) SetTokens(v int32)`

SetTokens sets Tokens field to given value.


### GetTraceId

`func (o *ReceiptSession) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *ReceiptSession) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *ReceiptSession) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.


### GetUserAlias

`func (o *ReceiptSession) GetUserAlias() string`

GetUserAlias returns the UserAlias field if non-nil, zero value otherwise.

### GetUserAliasOk

`func (o *ReceiptSession) GetUserAliasOk() (*string, bool)`

GetUserAliasOk returns a tuple with the UserAlias field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserAlias

`func (o *ReceiptSession) SetUserAlias(v string)`

SetUserAlias sets UserAlias field to given value.

### HasUserAlias

`func (o *ReceiptSession) HasUserAlias() bool`

HasUserAlias returns a boolean if a field has been set.

### SetUserAliasNil

`func (o *ReceiptSession) SetUserAliasNil(b bool)`

 SetUserAliasNil sets the value for UserAlias to be an explicit nil

### UnsetUserAlias
`func (o *ReceiptSession) UnsetUserAlias()`

UnsetUserAlias ensures that no value is present for UserAlias, not even an explicit nil
### GetUserId

`func (o *ReceiptSession) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *ReceiptSession) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *ReceiptSession) SetUserId(v string)`

SetUserId sets UserId field to given value.


### SetUserIdNil

`func (o *ReceiptSession) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *ReceiptSession) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


