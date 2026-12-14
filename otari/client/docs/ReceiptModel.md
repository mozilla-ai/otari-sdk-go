# ReceiptModel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cost** | **float32** |  | 
**Model** | **string** |  | 
**Requests** | **int32** |  | 
**Tokens** | **int32** |  | 

## Methods

### NewReceiptModel

`func NewReceiptModel(cost float32, model string, requests int32, tokens int32, ) *ReceiptModel`

NewReceiptModel instantiates a new ReceiptModel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReceiptModelWithDefaults

`func NewReceiptModelWithDefaults() *ReceiptModel`

NewReceiptModelWithDefaults instantiates a new ReceiptModel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCost

`func (o *ReceiptModel) GetCost() float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *ReceiptModel) GetCostOk() (*float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *ReceiptModel) SetCost(v float32)`

SetCost sets Cost field to given value.


### GetModel

`func (o *ReceiptModel) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *ReceiptModel) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *ReceiptModel) SetModel(v string)`

SetModel sets Model field to given value.


### GetRequests

`func (o *ReceiptModel) GetRequests() int32`

GetRequests returns the Requests field if non-nil, zero value otherwise.

### GetRequestsOk

`func (o *ReceiptModel) GetRequestsOk() (*int32, bool)`

GetRequestsOk returns a tuple with the Requests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequests

`func (o *ReceiptModel) SetRequests(v int32)`

SetRequests sets Requests field to given value.


### GetTokens

`func (o *ReceiptModel) GetTokens() int32`

GetTokens returns the Tokens field if non-nil, zero value otherwise.

### GetTokensOk

`func (o *ReceiptModel) GetTokensOk() (*int32, bool)`

GetTokensOk returns a tuple with the Tokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokens

`func (o *ReceiptModel) SetTokens(v int32)`

SetTokens sets Tokens field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


