# HostedModelPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CacheReadPricePerMillion** | Pointer to **NullableFloat32** |  | [optional] 
**CacheWritePricePerMillion** | Pointer to **NullableFloat32** |  | [optional] 
**CreatedAt** | **time.Time** |  | 
**DefaultRates** | Pointer to [**NullableHostedModelRates**](HostedModelRates.md) |  | [optional] 
**DelistedSince** | Pointer to **NullableTime** |  | [optional] 
**DisabledReason** | Pointer to **NullableString** |  | [optional] 
**Enabled** | **bool** |  | 
**Id** | **string** |  | 
**InputPricePerMillion** | Pointer to **NullableFloat32** |  | [optional] 
**Model** | **string** |  | 
**OutputPricePerMillion** | Pointer to **NullableFloat32** |  | [optional] 
**PriceSource** | Pointer to **NullableString** |  | [optional] 
**Provider** | **string** |  | 
**RegionRates** | Pointer to [**map[string]HostedModelRates**](HostedModelRates.md) |  | [optional] 
**Type** | Pointer to **NullableString** |  | [optional] 
**Unit** | Pointer to **NullableString** |  | [optional] 
**UpdatedAt** | Pointer to **NullableTime** |  | [optional] 
**Vendor** | Pointer to **NullableString** |  | [optional] 

## Methods

### NewHostedModelPublic

`func NewHostedModelPublic(createdAt time.Time, enabled bool, id string, model string, provider string, ) *HostedModelPublic`

NewHostedModelPublic instantiates a new HostedModelPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHostedModelPublicWithDefaults

`func NewHostedModelPublicWithDefaults() *HostedModelPublic`

NewHostedModelPublicWithDefaults instantiates a new HostedModelPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCacheReadPricePerMillion

`func (o *HostedModelPublic) GetCacheReadPricePerMillion() float32`

GetCacheReadPricePerMillion returns the CacheReadPricePerMillion field if non-nil, zero value otherwise.

### GetCacheReadPricePerMillionOk

`func (o *HostedModelPublic) GetCacheReadPricePerMillionOk() (*float32, bool)`

GetCacheReadPricePerMillionOk returns a tuple with the CacheReadPricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheReadPricePerMillion

`func (o *HostedModelPublic) SetCacheReadPricePerMillion(v float32)`

SetCacheReadPricePerMillion sets CacheReadPricePerMillion field to given value.

### HasCacheReadPricePerMillion

`func (o *HostedModelPublic) HasCacheReadPricePerMillion() bool`

HasCacheReadPricePerMillion returns a boolean if a field has been set.

### SetCacheReadPricePerMillionNil

`func (o *HostedModelPublic) SetCacheReadPricePerMillionNil(b bool)`

 SetCacheReadPricePerMillionNil sets the value for CacheReadPricePerMillion to be an explicit nil

### UnsetCacheReadPricePerMillion
`func (o *HostedModelPublic) UnsetCacheReadPricePerMillion()`

UnsetCacheReadPricePerMillion ensures that no value is present for CacheReadPricePerMillion, not even an explicit nil
### GetCacheWritePricePerMillion

`func (o *HostedModelPublic) GetCacheWritePricePerMillion() float32`

GetCacheWritePricePerMillion returns the CacheWritePricePerMillion field if non-nil, zero value otherwise.

### GetCacheWritePricePerMillionOk

`func (o *HostedModelPublic) GetCacheWritePricePerMillionOk() (*float32, bool)`

GetCacheWritePricePerMillionOk returns a tuple with the CacheWritePricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheWritePricePerMillion

`func (o *HostedModelPublic) SetCacheWritePricePerMillion(v float32)`

SetCacheWritePricePerMillion sets CacheWritePricePerMillion field to given value.

### HasCacheWritePricePerMillion

`func (o *HostedModelPublic) HasCacheWritePricePerMillion() bool`

HasCacheWritePricePerMillion returns a boolean if a field has been set.

### SetCacheWritePricePerMillionNil

`func (o *HostedModelPublic) SetCacheWritePricePerMillionNil(b bool)`

 SetCacheWritePricePerMillionNil sets the value for CacheWritePricePerMillion to be an explicit nil

### UnsetCacheWritePricePerMillion
`func (o *HostedModelPublic) UnsetCacheWritePricePerMillion()`

UnsetCacheWritePricePerMillion ensures that no value is present for CacheWritePricePerMillion, not even an explicit nil
### GetCreatedAt

`func (o *HostedModelPublic) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *HostedModelPublic) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *HostedModelPublic) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetDefaultRates

`func (o *HostedModelPublic) GetDefaultRates() HostedModelRates`

GetDefaultRates returns the DefaultRates field if non-nil, zero value otherwise.

### GetDefaultRatesOk

`func (o *HostedModelPublic) GetDefaultRatesOk() (*HostedModelRates, bool)`

GetDefaultRatesOk returns a tuple with the DefaultRates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultRates

`func (o *HostedModelPublic) SetDefaultRates(v HostedModelRates)`

SetDefaultRates sets DefaultRates field to given value.

### HasDefaultRates

`func (o *HostedModelPublic) HasDefaultRates() bool`

HasDefaultRates returns a boolean if a field has been set.

### SetDefaultRatesNil

`func (o *HostedModelPublic) SetDefaultRatesNil(b bool)`

 SetDefaultRatesNil sets the value for DefaultRates to be an explicit nil

### UnsetDefaultRates
`func (o *HostedModelPublic) UnsetDefaultRates()`

UnsetDefaultRates ensures that no value is present for DefaultRates, not even an explicit nil
### GetDelistedSince

`func (o *HostedModelPublic) GetDelistedSince() time.Time`

GetDelistedSince returns the DelistedSince field if non-nil, zero value otherwise.

### GetDelistedSinceOk

`func (o *HostedModelPublic) GetDelistedSinceOk() (*time.Time, bool)`

GetDelistedSinceOk returns a tuple with the DelistedSince field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelistedSince

`func (o *HostedModelPublic) SetDelistedSince(v time.Time)`

SetDelistedSince sets DelistedSince field to given value.

### HasDelistedSince

`func (o *HostedModelPublic) HasDelistedSince() bool`

HasDelistedSince returns a boolean if a field has been set.

### SetDelistedSinceNil

`func (o *HostedModelPublic) SetDelistedSinceNil(b bool)`

 SetDelistedSinceNil sets the value for DelistedSince to be an explicit nil

### UnsetDelistedSince
`func (o *HostedModelPublic) UnsetDelistedSince()`

UnsetDelistedSince ensures that no value is present for DelistedSince, not even an explicit nil
### GetDisabledReason

`func (o *HostedModelPublic) GetDisabledReason() string`

GetDisabledReason returns the DisabledReason field if non-nil, zero value otherwise.

### GetDisabledReasonOk

`func (o *HostedModelPublic) GetDisabledReasonOk() (*string, bool)`

GetDisabledReasonOk returns a tuple with the DisabledReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisabledReason

`func (o *HostedModelPublic) SetDisabledReason(v string)`

SetDisabledReason sets DisabledReason field to given value.

### HasDisabledReason

`func (o *HostedModelPublic) HasDisabledReason() bool`

HasDisabledReason returns a boolean if a field has been set.

### SetDisabledReasonNil

`func (o *HostedModelPublic) SetDisabledReasonNil(b bool)`

 SetDisabledReasonNil sets the value for DisabledReason to be an explicit nil

### UnsetDisabledReason
`func (o *HostedModelPublic) UnsetDisabledReason()`

UnsetDisabledReason ensures that no value is present for DisabledReason, not even an explicit nil
### GetEnabled

`func (o *HostedModelPublic) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *HostedModelPublic) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *HostedModelPublic) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetId

`func (o *HostedModelPublic) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HostedModelPublic) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HostedModelPublic) SetId(v string)`

SetId sets Id field to given value.


### GetInputPricePerMillion

`func (o *HostedModelPublic) GetInputPricePerMillion() float32`

GetInputPricePerMillion returns the InputPricePerMillion field if non-nil, zero value otherwise.

### GetInputPricePerMillionOk

`func (o *HostedModelPublic) GetInputPricePerMillionOk() (*float32, bool)`

GetInputPricePerMillionOk returns a tuple with the InputPricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputPricePerMillion

`func (o *HostedModelPublic) SetInputPricePerMillion(v float32)`

SetInputPricePerMillion sets InputPricePerMillion field to given value.

### HasInputPricePerMillion

`func (o *HostedModelPublic) HasInputPricePerMillion() bool`

HasInputPricePerMillion returns a boolean if a field has been set.

### SetInputPricePerMillionNil

`func (o *HostedModelPublic) SetInputPricePerMillionNil(b bool)`

 SetInputPricePerMillionNil sets the value for InputPricePerMillion to be an explicit nil

### UnsetInputPricePerMillion
`func (o *HostedModelPublic) UnsetInputPricePerMillion()`

UnsetInputPricePerMillion ensures that no value is present for InputPricePerMillion, not even an explicit nil
### GetModel

`func (o *HostedModelPublic) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *HostedModelPublic) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *HostedModelPublic) SetModel(v string)`

SetModel sets Model field to given value.


### GetOutputPricePerMillion

`func (o *HostedModelPublic) GetOutputPricePerMillion() float32`

GetOutputPricePerMillion returns the OutputPricePerMillion field if non-nil, zero value otherwise.

### GetOutputPricePerMillionOk

`func (o *HostedModelPublic) GetOutputPricePerMillionOk() (*float32, bool)`

GetOutputPricePerMillionOk returns a tuple with the OutputPricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputPricePerMillion

`func (o *HostedModelPublic) SetOutputPricePerMillion(v float32)`

SetOutputPricePerMillion sets OutputPricePerMillion field to given value.

### HasOutputPricePerMillion

`func (o *HostedModelPublic) HasOutputPricePerMillion() bool`

HasOutputPricePerMillion returns a boolean if a field has been set.

### SetOutputPricePerMillionNil

`func (o *HostedModelPublic) SetOutputPricePerMillionNil(b bool)`

 SetOutputPricePerMillionNil sets the value for OutputPricePerMillion to be an explicit nil

### UnsetOutputPricePerMillion
`func (o *HostedModelPublic) UnsetOutputPricePerMillion()`

UnsetOutputPricePerMillion ensures that no value is present for OutputPricePerMillion, not even an explicit nil
### GetPriceSource

`func (o *HostedModelPublic) GetPriceSource() string`

GetPriceSource returns the PriceSource field if non-nil, zero value otherwise.

### GetPriceSourceOk

`func (o *HostedModelPublic) GetPriceSourceOk() (*string, bool)`

GetPriceSourceOk returns a tuple with the PriceSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriceSource

`func (o *HostedModelPublic) SetPriceSource(v string)`

SetPriceSource sets PriceSource field to given value.

### HasPriceSource

`func (o *HostedModelPublic) HasPriceSource() bool`

HasPriceSource returns a boolean if a field has been set.

### SetPriceSourceNil

`func (o *HostedModelPublic) SetPriceSourceNil(b bool)`

 SetPriceSourceNil sets the value for PriceSource to be an explicit nil

### UnsetPriceSource
`func (o *HostedModelPublic) UnsetPriceSource()`

UnsetPriceSource ensures that no value is present for PriceSource, not even an explicit nil
### GetProvider

`func (o *HostedModelPublic) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *HostedModelPublic) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *HostedModelPublic) SetProvider(v string)`

SetProvider sets Provider field to given value.


### GetRegionRates

`func (o *HostedModelPublic) GetRegionRates() map[string]HostedModelRates`

GetRegionRates returns the RegionRates field if non-nil, zero value otherwise.

### GetRegionRatesOk

`func (o *HostedModelPublic) GetRegionRatesOk() (*map[string]HostedModelRates, bool)`

GetRegionRatesOk returns a tuple with the RegionRates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegionRates

`func (o *HostedModelPublic) SetRegionRates(v map[string]HostedModelRates)`

SetRegionRates sets RegionRates field to given value.

### HasRegionRates

`func (o *HostedModelPublic) HasRegionRates() bool`

HasRegionRates returns a boolean if a field has been set.

### GetType

`func (o *HostedModelPublic) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HostedModelPublic) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HostedModelPublic) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *HostedModelPublic) HasType() bool`

HasType returns a boolean if a field has been set.

### SetTypeNil

`func (o *HostedModelPublic) SetTypeNil(b bool)`

 SetTypeNil sets the value for Type to be an explicit nil

### UnsetType
`func (o *HostedModelPublic) UnsetType()`

UnsetType ensures that no value is present for Type, not even an explicit nil
### GetUnit

`func (o *HostedModelPublic) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *HostedModelPublic) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *HostedModelPublic) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *HostedModelPublic) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### SetUnitNil

`func (o *HostedModelPublic) SetUnitNil(b bool)`

 SetUnitNil sets the value for Unit to be an explicit nil

### UnsetUnit
`func (o *HostedModelPublic) UnsetUnit()`

UnsetUnit ensures that no value is present for Unit, not even an explicit nil
### GetUpdatedAt

`func (o *HostedModelPublic) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *HostedModelPublic) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *HostedModelPublic) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *HostedModelPublic) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### SetUpdatedAtNil

`func (o *HostedModelPublic) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *HostedModelPublic) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil
### GetVendor

`func (o *HostedModelPublic) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *HostedModelPublic) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *HostedModelPublic) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *HostedModelPublic) HasVendor() bool`

HasVendor returns a boolean if a field has been set.

### SetVendorNil

`func (o *HostedModelPublic) SetVendorNil(b bool)`

 SetVendorNil sets the value for Vendor to be an explicit nil

### UnsetVendor
`func (o *HostedModelPublic) UnsetVendor()`

UnsetVendor ensures that no value is present for Vendor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


