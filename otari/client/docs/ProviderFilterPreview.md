# ProviderFilterPreview

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KeptModels** | **int32** | Of those, the ones at least one offering the filters admit serves. | 
**Providers** | [**[]ProviderFilterOption**](ProviderFilterOption.md) |  | 
**TotalModels** | **int32** | Catalog models the organization reaches before any provider filter. | 
**Vendors** | [**[]VendorFilterOption**](VendorFilterOption.md) |  | 

## Methods

### NewProviderFilterPreview

`func NewProviderFilterPreview(keptModels int32, providers []ProviderFilterOption, totalModels int32, vendors []VendorFilterOption, ) *ProviderFilterPreview`

NewProviderFilterPreview instantiates a new ProviderFilterPreview object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderFilterPreviewWithDefaults

`func NewProviderFilterPreviewWithDefaults() *ProviderFilterPreview`

NewProviderFilterPreviewWithDefaults instantiates a new ProviderFilterPreview object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeptModels

`func (o *ProviderFilterPreview) GetKeptModels() int32`

GetKeptModels returns the KeptModels field if non-nil, zero value otherwise.

### GetKeptModelsOk

`func (o *ProviderFilterPreview) GetKeptModelsOk() (*int32, bool)`

GetKeptModelsOk returns a tuple with the KeptModels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeptModels

`func (o *ProviderFilterPreview) SetKeptModels(v int32)`

SetKeptModels sets KeptModels field to given value.


### GetProviders

`func (o *ProviderFilterPreview) GetProviders() []ProviderFilterOption`

GetProviders returns the Providers field if non-nil, zero value otherwise.

### GetProvidersOk

`func (o *ProviderFilterPreview) GetProvidersOk() (*[]ProviderFilterOption, bool)`

GetProvidersOk returns a tuple with the Providers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviders

`func (o *ProviderFilterPreview) SetProviders(v []ProviderFilterOption)`

SetProviders sets Providers field to given value.


### GetTotalModels

`func (o *ProviderFilterPreview) GetTotalModels() int32`

GetTotalModels returns the TotalModels field if non-nil, zero value otherwise.

### GetTotalModelsOk

`func (o *ProviderFilterPreview) GetTotalModelsOk() (*int32, bool)`

GetTotalModelsOk returns a tuple with the TotalModels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalModels

`func (o *ProviderFilterPreview) SetTotalModels(v int32)`

SetTotalModels sets TotalModels field to given value.


### GetVendors

`func (o *ProviderFilterPreview) GetVendors() []VendorFilterOption`

GetVendors returns the Vendors field if non-nil, zero value otherwise.

### GetVendorsOk

`func (o *ProviderFilterPreview) GetVendorsOk() (*[]VendorFilterOption, bool)`

GetVendorsOk returns a tuple with the Vendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendors

`func (o *ProviderFilterPreview) SetVendors(v []VendorFilterOption)`

SetVendors sets Vendors field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


