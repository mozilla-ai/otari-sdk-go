# ProviderFilterOption

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | **string** |  | 
**ModelCount** | **int32** | Catalog models it offers this organization, before any filter. | 
**Name** | **string** | What a filter list stores: a hosted provider&#39;s name, or a key&#39;s slug. A key&#39;s provider type also matches it, so a list may hold one key or every key of a type. | 
**ProviderType** | Pointer to **NullableString** | Provider type that also matches an organization key by slug. | [optional] 
**Sources** | [**[]ProviderFilterSource**](ProviderFilterSource.md) | Who pays for it here, sorted. | 

## Methods

### NewProviderFilterOption

`func NewProviderFilterOption(displayName string, modelCount int32, name string, sources []ProviderFilterSource, ) *ProviderFilterOption`

NewProviderFilterOption instantiates a new ProviderFilterOption object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderFilterOptionWithDefaults

`func NewProviderFilterOptionWithDefaults() *ProviderFilterOption`

NewProviderFilterOptionWithDefaults instantiates a new ProviderFilterOption object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *ProviderFilterOption) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ProviderFilterOption) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ProviderFilterOption) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetModelCount

`func (o *ProviderFilterOption) GetModelCount() int32`

GetModelCount returns the ModelCount field if non-nil, zero value otherwise.

### GetModelCountOk

`func (o *ProviderFilterOption) GetModelCountOk() (*int32, bool)`

GetModelCountOk returns a tuple with the ModelCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModelCount

`func (o *ProviderFilterOption) SetModelCount(v int32)`

SetModelCount sets ModelCount field to given value.


### GetName

`func (o *ProviderFilterOption) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProviderFilterOption) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProviderFilterOption) SetName(v string)`

SetName sets Name field to given value.


### GetProviderType

`func (o *ProviderFilterOption) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ProviderFilterOption) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ProviderFilterOption) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ProviderFilterOption) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.

### SetProviderTypeNil

`func (o *ProviderFilterOption) SetProviderTypeNil(b bool)`

 SetProviderTypeNil sets the value for ProviderType to be an explicit nil

### UnsetProviderType
`func (o *ProviderFilterOption) UnsetProviderType()`

UnsetProviderType ensures that no value is present for ProviderType, not even an explicit nil
### GetSources

`func (o *ProviderFilterOption) GetSources() []ProviderFilterSource`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *ProviderFilterOption) GetSourcesOk() (*[]ProviderFilterSource, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *ProviderFilterOption) SetSources(v []ProviderFilterSource)`

SetSources sets Sources field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


