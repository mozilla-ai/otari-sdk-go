# HostedModelsRefreshPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Added** | **[]string** |  | 
**Count** | **int32** |  | 
**Delisted** | Pointer to **[]string** |  | [optional] 
**DiscoveryUnsupported** | Pointer to **bool** |  | [optional] [default to false]
**Error** | Pointer to **NullableString** |  | [optional] 
**Repriced** | **[]string** |  | 
**SwitchedOff** | Pointer to **[]string** |  | [optional] 

## Methods

### NewHostedModelsRefreshPublic

`func NewHostedModelsRefreshPublic(added []string, count int32, repriced []string, ) *HostedModelsRefreshPublic`

NewHostedModelsRefreshPublic instantiates a new HostedModelsRefreshPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostedModelsRefreshPublicWithDefaults

`func NewHostedModelsRefreshPublicWithDefaults() *HostedModelsRefreshPublic`

NewHostedModelsRefreshPublicWithDefaults instantiates a new HostedModelsRefreshPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAdded

`func (o *HostedModelsRefreshPublic) GetAdded() []string`

GetAdded returns the Added field if non-nil, zero value otherwise.

### GetAddedOk

`func (o *HostedModelsRefreshPublic) GetAddedOk() (*[]string, bool)`

GetAddedOk returns a tuple with the Added field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdded

`func (o *HostedModelsRefreshPublic) SetAdded(v []string)`

SetAdded sets Added field to given value.


### GetCount

`func (o *HostedModelsRefreshPublic) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *HostedModelsRefreshPublic) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *HostedModelsRefreshPublic) SetCount(v int32)`

SetCount sets Count field to given value.


### GetDelisted

`func (o *HostedModelsRefreshPublic) GetDelisted() []string`

GetDelisted returns the Delisted field if non-nil, zero value otherwise.

### GetDelistedOk

`func (o *HostedModelsRefreshPublic) GetDelistedOk() (*[]string, bool)`

GetDelistedOk returns a tuple with the Delisted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelisted

`func (o *HostedModelsRefreshPublic) SetDelisted(v []string)`

SetDelisted sets Delisted field to given value.

### HasDelisted

`func (o *HostedModelsRefreshPublic) HasDelisted() bool`

HasDelisted returns a boolean if a field has been set.

### GetDiscoveryUnsupported

`func (o *HostedModelsRefreshPublic) GetDiscoveryUnsupported() bool`

GetDiscoveryUnsupported returns the DiscoveryUnsupported field if non-nil, zero value otherwise.

### GetDiscoveryUnsupportedOk

`func (o *HostedModelsRefreshPublic) GetDiscoveryUnsupportedOk() (*bool, bool)`

GetDiscoveryUnsupportedOk returns a tuple with the DiscoveryUnsupported field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscoveryUnsupported

`func (o *HostedModelsRefreshPublic) SetDiscoveryUnsupported(v bool)`

SetDiscoveryUnsupported sets DiscoveryUnsupported field to given value.

### HasDiscoveryUnsupported

`func (o *HostedModelsRefreshPublic) HasDiscoveryUnsupported() bool`

HasDiscoveryUnsupported returns a boolean if a field has been set.

### GetError

`func (o *HostedModelsRefreshPublic) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *HostedModelsRefreshPublic) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *HostedModelsRefreshPublic) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *HostedModelsRefreshPublic) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *HostedModelsRefreshPublic) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *HostedModelsRefreshPublic) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetRepriced

`func (o *HostedModelsRefreshPublic) GetRepriced() []string`

GetRepriced returns the Repriced field if non-nil, zero value otherwise.

### GetRepricedOk

`func (o *HostedModelsRefreshPublic) GetRepricedOk() (*[]string, bool)`

GetRepricedOk returns a tuple with the Repriced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepriced

`func (o *HostedModelsRefreshPublic) SetRepriced(v []string)`

SetRepriced sets Repriced field to given value.


### GetSwitchedOff

`func (o *HostedModelsRefreshPublic) GetSwitchedOff() []string`

GetSwitchedOff returns the SwitchedOff field if non-nil, zero value otherwise.

### GetSwitchedOffOk

`func (o *HostedModelsRefreshPublic) GetSwitchedOffOk() (*[]string, bool)`

GetSwitchedOffOk returns a tuple with the SwitchedOff field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSwitchedOff

`func (o *HostedModelsRefreshPublic) SetSwitchedOff(v []string)`

SetSwitchedOff sets SwitchedOff field to given value.

### HasSwitchedOff

`func (o *HostedModelsRefreshPublic) HasSwitchedOff() bool`

HasSwitchedOff returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


