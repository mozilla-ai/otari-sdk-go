# PrivateInference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Model** | **string** | The model as the provider names it, which the relay request carries. | 
**Protocol** | **string** | How the client verifies the enclave and encrypts each request: &#x60;ehbp&#x60; for Tinfoil. | 
**Provider** | **string** | The private provider, such as &#x60;tinfoil&#x60;. | 
**Relay** | **string** | Where the client sends the encrypted request, such as &#x60;/api/v1/tinfoil/&#x60;. | 

## Methods

### NewPrivateInference

`func NewPrivateInference(model string, protocol string, provider string, relay string, ) *PrivateInference`

NewPrivateInference instantiates a new PrivateInference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPrivateInferenceWithDefaults

`func NewPrivateInferenceWithDefaults() *PrivateInference`

NewPrivateInferenceWithDefaults instantiates a new PrivateInference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModel

`func (o *PrivateInference) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *PrivateInference) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *PrivateInference) SetModel(v string)`

SetModel sets Model field to given value.


### GetProtocol

`func (o *PrivateInference) GetProtocol() string`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *PrivateInference) GetProtocolOk() (*string, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *PrivateInference) SetProtocol(v string)`

SetProtocol sets Protocol field to given value.


### GetProvider

`func (o *PrivateInference) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *PrivateInference) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *PrivateInference) SetProvider(v string)`

SetProvider sets Provider field to given value.


### GetRelay

`func (o *PrivateInference) GetRelay() string`

GetRelay returns the Relay field if non-nil, zero value otherwise.

### GetRelayOk

`func (o *PrivateInference) GetRelayOk() (*string, bool)`

GetRelayOk returns a tuple with the Relay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelay

`func (o *PrivateInference) SetRelay(v string)`

SetRelay sets Relay field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


