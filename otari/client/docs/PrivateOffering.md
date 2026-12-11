# PrivateOffering

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Model** | **string** | The model as the provider names it, which the relay request carries. | 
**Pricing** | Pointer to [**NullableModelPricingInfo**](ModelPricingInfo.md) |  | [optional] 
**Protocol** | **string** | How the client verifies the enclave and encrypts each request: &#x60;ehbp&#x60; for Tinfoil. | 
**Provider** | **string** | The private provider, such as &#x60;tinfoil&#x60;. | 
**Relay** | **string** | Where the client sends the encrypted request, such as &#x60;/api/v1/tinfoil/&#x60;. | 
**Selector** | **string** | The offering&#39;s &#x60;instance:model&#x60; selector. | 

## Methods

### NewPrivateOffering

`func NewPrivateOffering(model string, protocol string, provider string, relay string, selector string, ) *PrivateOffering`

NewPrivateOffering instantiates a new PrivateOffering object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrivateOfferingWithDefaults

`func NewPrivateOfferingWithDefaults() *PrivateOffering`

NewPrivateOfferingWithDefaults instantiates a new PrivateOffering object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModel

`func (o *PrivateOffering) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *PrivateOffering) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *PrivateOffering) SetModel(v string)`

SetModel sets Model field to given value.


### GetPricing

`func (o *PrivateOffering) GetPricing() ModelPricingInfo`

GetPricing returns the Pricing field if non-nil, zero value otherwise.

### GetPricingOk

`func (o *PrivateOffering) GetPricingOk() (*ModelPricingInfo, bool)`

GetPricingOk returns a tuple with the Pricing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricing

`func (o *PrivateOffering) SetPricing(v ModelPricingInfo)`

SetPricing sets Pricing field to given value.

### HasPricing

`func (o *PrivateOffering) HasPricing() bool`

HasPricing returns a boolean if a field has been set.

### SetPricingNil

`func (o *PrivateOffering) SetPricingNil(b bool)`

 SetPricingNil sets the value for Pricing to be an explicit nil

### UnsetPricing
`func (o *PrivateOffering) UnsetPricing()`

UnsetPricing ensures that no value is present for Pricing, not even an explicit nil
### GetProtocol

`func (o *PrivateOffering) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *PrivateOffering) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *PrivateOffering) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.


### GetProvider

`func (o *PrivateOffering) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *PrivateOffering) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *PrivateOffering) SetProvider(v string)`

SetProvider sets Provider field to given value.


### GetRelay

`func (o *PrivateOffering) GetRelay() string`

GetRelay returns the Relay field if non-nil, zero value otherwise.

### GetRelayOk

`func (o *PrivateOffering) GetRelayOk() (*string, bool)`

GetRelayOk returns a tuple with the Relay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelay

`func (o *PrivateOffering) SetRelay(v string)`

SetRelay sets Relay field to given value.


### GetSelector

`func (o *PrivateOffering) GetSelector() string`

GetSelector returns the Selector field if non-nil, zero value otherwise.

### GetSelectorOk

`func (o *PrivateOffering) GetSelectorOk() (*string, bool)`

GetSelectorOk returns a tuple with the Selector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelector

`func (o *PrivateOffering) SetSelector(v string)`

SetSelector sets Selector field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


