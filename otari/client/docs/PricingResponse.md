# PricingResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CacheReadPricePerMillion** | **NullableFloat32** |  | 
**CacheWritePricePerMillion** | **NullableFloat32** |  | 
**CreatedAt** | **string** |  | 
**EffectiveAt** | **string** |  | 
**InputPricePerMillion** | **float32** |  | 
**Kind** | **string** | What the row prices: &#39;model&#39; (the default), or &#39;search&#39; or &#39;fetch&#39; for a search or fetch instance, keyed by the instance&#39;s name and priced per call. Only the deployment operator sets a search or fetch rate. | 
**ModelKey** | **string** |  | 
**Origin** | **NullableString** | Which writer set this row: config, api, seed or migration. Null before origins were recorded. | 
**OutputPricePerMillion** | **float32** |  | 
**PricePerRequest** | Pointer to **NullableFloat32** | USD for each request, for a rate per request; null for any other unit. | [optional] 
**PricingTiers** | [**[]StoredPricingTier**](StoredPricingTier.md) |  | 
**Rates** | **map[string]interface{}** | Every price of the row as a models.dev cost block: each modality&#39;s input and output price with its unit, cache and overrides, web_search beside the modalities, and multipliers. A price is per its unit as published (one image, one million tokens, one thousand searches). Given instead of the per-million fields, which are then read out of it; a row always reads back with both. | 
**Unit** | **string** | What the rates are per: token for a model, request, image or character for a non-token endpoint. | 
**UpdatedAt** | **string** |  | 

## Methods

### NewPricingResponse

`func NewPricingResponse(cacheReadPricePerMillion NullableFloat32, cacheWritePricePerMillion NullableFloat32, createdAt string, effectiveAt string, inputPricePerMillion float32, kind string, modelKey string, origin NullableString, outputPricePerMillion float32, pricingTiers []StoredPricingTier, rates map[string]interface{}, unit string, updatedAt string, ) *PricingResponse`

NewPricingResponse instantiates a new PricingResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPricingResponseWithDefaults

`func NewPricingResponseWithDefaults() *PricingResponse`

NewPricingResponseWithDefaults instantiates a new PricingResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCacheReadPricePerMillion

`func (o *PricingResponse) GetCacheReadPricePerMillion() float32`

GetCacheReadPricePerMillion returns the CacheReadPricePerMillion field if non-nil, zero value otherwise.

### GetCacheReadPricePerMillionOk

`func (o *PricingResponse) GetCacheReadPricePerMillionOk() (*float32, bool)`

GetCacheReadPricePerMillionOk returns a tuple with the CacheReadPricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheReadPricePerMillion

`func (o *PricingResponse) SetCacheReadPricePerMillion(v float32)`

SetCacheReadPricePerMillion sets CacheReadPricePerMillion field to given value.


### SetCacheReadPricePerMillionNil

`func (o *PricingResponse) SetCacheReadPricePerMillionNil(b bool)`

 SetCacheReadPricePerMillionNil sets the value for CacheReadPricePerMillion to be an explicit nil

### UnsetCacheReadPricePerMillion
`func (o *PricingResponse) UnsetCacheReadPricePerMillion()`

UnsetCacheReadPricePerMillion ensures that no value is present for CacheReadPricePerMillion, not even an explicit nil
### GetCacheWritePricePerMillion

`func (o *PricingResponse) GetCacheWritePricePerMillion() float32`

GetCacheWritePricePerMillion returns the CacheWritePricePerMillion field if non-nil, zero value otherwise.

### GetCacheWritePricePerMillionOk

`func (o *PricingResponse) GetCacheWritePricePerMillionOk() (*float32, bool)`

GetCacheWritePricePerMillionOk returns a tuple with the CacheWritePricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacheWritePricePerMillion

`func (o *PricingResponse) SetCacheWritePricePerMillion(v float32)`

SetCacheWritePricePerMillion sets CacheWritePricePerMillion field to given value.


### SetCacheWritePricePerMillionNil

`func (o *PricingResponse) SetCacheWritePricePerMillionNil(b bool)`

 SetCacheWritePricePerMillionNil sets the value for CacheWritePricePerMillion to be an explicit nil

### UnsetCacheWritePricePerMillion
`func (o *PricingResponse) UnsetCacheWritePricePerMillion()`

UnsetCacheWritePricePerMillion ensures that no value is present for CacheWritePricePerMillion, not even an explicit nil
### GetCreatedAt

`func (o *PricingResponse) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *PricingResponse) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *PricingResponse) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetEffectiveAt

`func (o *PricingResponse) GetEffectiveAt() string`

GetEffectiveAt returns the EffectiveAt field if non-nil, zero value otherwise.

### GetEffectiveAtOk

`func (o *PricingResponse) GetEffectiveAtOk() (*string, bool)`

GetEffectiveAtOk returns a tuple with the EffectiveAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveAt

`func (o *PricingResponse) SetEffectiveAt(v string)`

SetEffectiveAt sets EffectiveAt field to given value.


### GetInputPricePerMillion

`func (o *PricingResponse) GetInputPricePerMillion() float32`

GetInputPricePerMillion returns the InputPricePerMillion field if non-nil, zero value otherwise.

### GetInputPricePerMillionOk

`func (o *PricingResponse) GetInputPricePerMillionOk() (*float32, bool)`

GetInputPricePerMillionOk returns a tuple with the InputPricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputPricePerMillion

`func (o *PricingResponse) SetInputPricePerMillion(v float32)`

SetInputPricePerMillion sets InputPricePerMillion field to given value.


### GetKind

`func (o *PricingResponse) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *PricingResponse) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *PricingResponse) SetKind(v string)`

SetKind sets Kind field to given value.


### GetModelKey

`func (o *PricingResponse) GetModelKey() string`

GetModelKey returns the ModelKey field if non-nil, zero value otherwise.

### GetModelKeyOk

`func (o *PricingResponse) GetModelKeyOk() (*string, bool)`

GetModelKeyOk returns a tuple with the ModelKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelKey

`func (o *PricingResponse) SetModelKey(v string)`

SetModelKey sets ModelKey field to given value.


### GetOrigin

`func (o *PricingResponse) GetOrigin() string`

GetOrigin returns the Origin field if non-nil, zero value otherwise.

### GetOriginOk

`func (o *PricingResponse) GetOriginOk() (*string, bool)`

GetOriginOk returns a tuple with the Origin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrigin

`func (o *PricingResponse) SetOrigin(v string)`

SetOrigin sets Origin field to given value.


### SetOriginNil

`func (o *PricingResponse) SetOriginNil(b bool)`

 SetOriginNil sets the value for Origin to be an explicit nil

### UnsetOrigin
`func (o *PricingResponse) UnsetOrigin()`

UnsetOrigin ensures that no value is present for Origin, not even an explicit nil
### GetOutputPricePerMillion

`func (o *PricingResponse) GetOutputPricePerMillion() float32`

GetOutputPricePerMillion returns the OutputPricePerMillion field if non-nil, zero value otherwise.

### GetOutputPricePerMillionOk

`func (o *PricingResponse) GetOutputPricePerMillionOk() (*float32, bool)`

GetOutputPricePerMillionOk returns a tuple with the OutputPricePerMillion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputPricePerMillion

`func (o *PricingResponse) SetOutputPricePerMillion(v float32)`

SetOutputPricePerMillion sets OutputPricePerMillion field to given value.


### GetPricePerRequest

`func (o *PricingResponse) GetPricePerRequest() float32`

GetPricePerRequest returns the PricePerRequest field if non-nil, zero value otherwise.

### GetPricePerRequestOk

`func (o *PricingResponse) GetPricePerRequestOk() (*float32, bool)`

GetPricePerRequestOk returns a tuple with the PricePerRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricePerRequest

`func (o *PricingResponse) SetPricePerRequest(v float32)`

SetPricePerRequest sets PricePerRequest field to given value.

### HasPricePerRequest

`func (o *PricingResponse) HasPricePerRequest() bool`

HasPricePerRequest returns a boolean if a field has been set.

### SetPricePerRequestNil

`func (o *PricingResponse) SetPricePerRequestNil(b bool)`

 SetPricePerRequestNil sets the value for PricePerRequest to be an explicit nil

### UnsetPricePerRequest
`func (o *PricingResponse) UnsetPricePerRequest()`

UnsetPricePerRequest ensures that no value is present for PricePerRequest, not even an explicit nil
### GetPricingTiers

`func (o *PricingResponse) GetPricingTiers() []StoredPricingTier`

GetPricingTiers returns the PricingTiers field if non-nil, zero value otherwise.

### GetPricingTiersOk

`func (o *PricingResponse) GetPricingTiersOk() (*[]StoredPricingTier, bool)`

GetPricingTiersOk returns a tuple with the PricingTiers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPricingTiers

`func (o *PricingResponse) SetPricingTiers(v []StoredPricingTier)`

SetPricingTiers sets PricingTiers field to given value.


### GetRates

`func (o *PricingResponse) GetRates() map[string]interface{}`

GetRates returns the Rates field if non-nil, zero value otherwise.

### GetRatesOk

`func (o *PricingResponse) GetRatesOk() (*map[string]interface{}, bool)`

GetRatesOk returns a tuple with the Rates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRates

`func (o *PricingResponse) SetRates(v map[string]interface{})`

SetRates sets Rates field to given value.


### GetUnit

`func (o *PricingResponse) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *PricingResponse) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *PricingResponse) SetUnit(v string)`

SetUnit sets Unit field to given value.


### GetUpdatedAt

`func (o *PricingResponse) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *PricingResponse) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *PricingResponse) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


