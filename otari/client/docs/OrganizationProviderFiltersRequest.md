# OrganizationProviderFiltersRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedProviders** | Pointer to **[]string** | Only these providers serve requests here, whichever source pays: a hosted provider by its name, with a region folded to its provider, and an organization key by its provider type. A provider added later stays off until it is listed. Null or empty allows every provider; omitting the field keeps the stored list. | [optional] 
**AllowedVendors** | Pointer to **[]string** | Only models these makers built are served here, on any provider: the catalog&#39;s &#x60;vendor&#x60;. Null or empty allows every maker; omitting the field keeps the stored list. | [optional] 
**BlockedProviders** | Pointer to **[]string** | These providers never serve requests here, including through the organization&#39;s own keys. Null or empty blocks none; omitting the field keeps the stored list. A name may not be on both lists. | [optional] 
**BlockedVendors** | Pointer to **[]string** | Models these makers built are never served here, on any provider. Null or empty blocks none; omitting the field keeps the stored list. | [optional] 
**ExpectedVersion** | Pointer to **NullableString** | Version of the owner and lists being edited. A stale version returns 409. | [optional] 

## Methods

### NewOrganizationProviderFiltersRequest

`func NewOrganizationProviderFiltersRequest() *OrganizationProviderFiltersRequest`

NewOrganizationProviderFiltersRequest instantiates a new OrganizationProviderFiltersRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationProviderFiltersRequestWithDefaults

`func NewOrganizationProviderFiltersRequestWithDefaults() *OrganizationProviderFiltersRequest`

NewOrganizationProviderFiltersRequestWithDefaults instantiates a new OrganizationProviderFiltersRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedProviders

`func (o *OrganizationProviderFiltersRequest) GetAllowedProviders() []string`

GetAllowedProviders returns the AllowedProviders field if non-nil, zero value otherwise.

### GetAllowedProvidersOk

`func (o *OrganizationProviderFiltersRequest) GetAllowedProvidersOk() (*[]string, bool)`

GetAllowedProvidersOk returns a tuple with the AllowedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedProviders

`func (o *OrganizationProviderFiltersRequest) SetAllowedProviders(v []string)`

SetAllowedProviders sets AllowedProviders field to given value.

### HasAllowedProviders

`func (o *OrganizationProviderFiltersRequest) HasAllowedProviders() bool`

HasAllowedProviders returns a boolean if a field has been set.

### SetAllowedProvidersNil

`func (o *OrganizationProviderFiltersRequest) SetAllowedProvidersNil(b bool)`

 SetAllowedProvidersNil sets the value for AllowedProviders to be an explicit nil

### UnsetAllowedProviders
`func (o *OrganizationProviderFiltersRequest) UnsetAllowedProviders()`

UnsetAllowedProviders ensures that no value is present for AllowedProviders, not even an explicit nil
### GetAllowedVendors

`func (o *OrganizationProviderFiltersRequest) GetAllowedVendors() []string`

GetAllowedVendors returns the AllowedVendors field if non-nil, zero value otherwise.

### GetAllowedVendorsOk

`func (o *OrganizationProviderFiltersRequest) GetAllowedVendorsOk() (*[]string, bool)`

GetAllowedVendorsOk returns a tuple with the AllowedVendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedVendors

`func (o *OrganizationProviderFiltersRequest) SetAllowedVendors(v []string)`

SetAllowedVendors sets AllowedVendors field to given value.

### HasAllowedVendors

`func (o *OrganizationProviderFiltersRequest) HasAllowedVendors() bool`

HasAllowedVendors returns a boolean if a field has been set.

### SetAllowedVendorsNil

`func (o *OrganizationProviderFiltersRequest) SetAllowedVendorsNil(b bool)`

 SetAllowedVendorsNil sets the value for AllowedVendors to be an explicit nil

### UnsetAllowedVendors
`func (o *OrganizationProviderFiltersRequest) UnsetAllowedVendors()`

UnsetAllowedVendors ensures that no value is present for AllowedVendors, not even an explicit nil
### GetBlockedProviders

`func (o *OrganizationProviderFiltersRequest) GetBlockedProviders() []string`

GetBlockedProviders returns the BlockedProviders field if non-nil, zero value otherwise.

### GetBlockedProvidersOk

`func (o *OrganizationProviderFiltersRequest) GetBlockedProvidersOk() (*[]string, bool)`

GetBlockedProvidersOk returns a tuple with the BlockedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedProviders

`func (o *OrganizationProviderFiltersRequest) SetBlockedProviders(v []string)`

SetBlockedProviders sets BlockedProviders field to given value.

### HasBlockedProviders

`func (o *OrganizationProviderFiltersRequest) HasBlockedProviders() bool`

HasBlockedProviders returns a boolean if a field has been set.

### SetBlockedProvidersNil

`func (o *OrganizationProviderFiltersRequest) SetBlockedProvidersNil(b bool)`

 SetBlockedProvidersNil sets the value for BlockedProviders to be an explicit nil

### UnsetBlockedProviders
`func (o *OrganizationProviderFiltersRequest) UnsetBlockedProviders()`

UnsetBlockedProviders ensures that no value is present for BlockedProviders, not even an explicit nil
### GetBlockedVendors

`func (o *OrganizationProviderFiltersRequest) GetBlockedVendors() []string`

GetBlockedVendors returns the BlockedVendors field if non-nil, zero value otherwise.

### GetBlockedVendorsOk

`func (o *OrganizationProviderFiltersRequest) GetBlockedVendorsOk() (*[]string, bool)`

GetBlockedVendorsOk returns a tuple with the BlockedVendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedVendors

`func (o *OrganizationProviderFiltersRequest) SetBlockedVendors(v []string)`

SetBlockedVendors sets BlockedVendors field to given value.

### HasBlockedVendors

`func (o *OrganizationProviderFiltersRequest) HasBlockedVendors() bool`

HasBlockedVendors returns a boolean if a field has been set.

### SetBlockedVendorsNil

`func (o *OrganizationProviderFiltersRequest) SetBlockedVendorsNil(b bool)`

 SetBlockedVendorsNil sets the value for BlockedVendors to be an explicit nil

### UnsetBlockedVendors
`func (o *OrganizationProviderFiltersRequest) UnsetBlockedVendors()`

UnsetBlockedVendors ensures that no value is present for BlockedVendors, not even an explicit nil
### GetExpectedVersion

`func (o *OrganizationProviderFiltersRequest) GetExpectedVersion() string`

GetExpectedVersion returns the ExpectedVersion field if non-nil, zero value otherwise.

### GetExpectedVersionOk

`func (o *OrganizationProviderFiltersRequest) GetExpectedVersionOk() (*string, bool)`

GetExpectedVersionOk returns a tuple with the ExpectedVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedVersion

`func (o *OrganizationProviderFiltersRequest) SetExpectedVersion(v string)`

SetExpectedVersion sets ExpectedVersion field to given value.

### HasExpectedVersion

`func (o *OrganizationProviderFiltersRequest) HasExpectedVersion() bool`

HasExpectedVersion returns a boolean if a field has been set.

### SetExpectedVersionNil

`func (o *OrganizationProviderFiltersRequest) SetExpectedVersionNil(b bool)`

 SetExpectedVersionNil sets the value for ExpectedVersion to be an explicit nil

### UnsetExpectedVersion
`func (o *OrganizationProviderFiltersRequest) UnsetExpectedVersion()`

UnsetExpectedVersion ensures that no value is present for ExpectedVersion, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


