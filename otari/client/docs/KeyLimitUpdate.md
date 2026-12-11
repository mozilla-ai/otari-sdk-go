# KeyLimitUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LimitUsd** | **NullableFloat32** | The key&#39;s lifetime spending limit in USD. Null asks to remove it, which is refused: only lowering a limit, or setting one where there is none, needs no approval in the browser | 

## Methods

### NewKeyLimitUpdate

`func NewKeyLimitUpdate(limitUsd NullableFloat32, ) *KeyLimitUpdate`

NewKeyLimitUpdate instantiates a new KeyLimitUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewKeyLimitUpdateWithDefaults

`func NewKeyLimitUpdateWithDefaults() *KeyLimitUpdate`

NewKeyLimitUpdateWithDefaults instantiates a new KeyLimitUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimitUsd

`func (o *KeyLimitUpdate) GetLimitUsd() float32`

GetLimitUsd returns the LimitUsd field if non-nil, zero value otherwise.

### GetLimitUsdOk

`func (o *KeyLimitUpdate) GetLimitUsdOk() (*float32, bool)`

GetLimitUsdOk returns a tuple with the LimitUsd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitUsd

`func (o *KeyLimitUpdate) SetLimitUsd(v float32)`

SetLimitUsd sets LimitUsd field to given value.


### SetLimitUsdNil

`func (o *KeyLimitUpdate) SetLimitUsdNil(b bool)`

 SetLimitUsdNil sets the value for LimitUsd to be an explicit nil

### UnsetLimitUsd
`func (o *KeyLimitUpdate) UnsetLimitUsd()`

UnsetLimitUsd ensures that no value is present for LimitUsd, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


