# WorkspaceProviderFiltersPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedProviders** | Pointer to **[]string** | Null allows every provider. | [optional] 
**AllowedVendors** | Pointer to **[]string** | Null allows every model maker. | [optional] 
**BlockedHostedProviders** | **map[string]string** | Hosted providers the provider lists keep from the workspace, by name, with the level that does: the organization&#39;s wherever both do. | 
**BlockedKeys** | **map[string]string** | Organization provider keys the provider lists keep from the workspace, by key id, as above. | 
**BlockedProviders** | Pointer to **[]string** |  | [optional] 
**BlockedVendors** | Pointer to **[]string** |  | [optional] 
**Organization** | [**ProviderFilterLists**](ProviderFilterLists.md) | The organization&#39;s lists, which apply to the workspace and cannot be changed here. | 
**Version** | **string** | Identifies the workspace and its saved list values. | 

## Methods

### NewWorkspaceProviderFiltersPublic

`func NewWorkspaceProviderFiltersPublic(blockedHostedProviders map[string]string, blockedKeys map[string]string, organization ProviderFilterLists, version string, ) *WorkspaceProviderFiltersPublic`

NewWorkspaceProviderFiltersPublic instantiates a new WorkspaceProviderFiltersPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkspaceProviderFiltersPublicWithDefaults

`func NewWorkspaceProviderFiltersPublicWithDefaults() *WorkspaceProviderFiltersPublic`

NewWorkspaceProviderFiltersPublicWithDefaults instantiates a new WorkspaceProviderFiltersPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedProviders

`func (o *WorkspaceProviderFiltersPublic) GetAllowedProviders() []string`

GetAllowedProviders returns the AllowedProviders field if non-nil, zero value otherwise.

### GetAllowedProvidersOk

`func (o *WorkspaceProviderFiltersPublic) GetAllowedProvidersOk() (*[]string, bool)`

GetAllowedProvidersOk returns a tuple with the AllowedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedProviders

`func (o *WorkspaceProviderFiltersPublic) SetAllowedProviders(v []string)`

SetAllowedProviders sets AllowedProviders field to given value.

### HasAllowedProviders

`func (o *WorkspaceProviderFiltersPublic) HasAllowedProviders() bool`

HasAllowedProviders returns a boolean if a field has been set.

### SetAllowedProvidersNil

`func (o *WorkspaceProviderFiltersPublic) SetAllowedProvidersNil(b bool)`

 SetAllowedProvidersNil sets the value for AllowedProviders to be an explicit nil

### UnsetAllowedProviders
`func (o *WorkspaceProviderFiltersPublic) UnsetAllowedProviders()`

UnsetAllowedProviders ensures that no value is present for AllowedProviders, not even an explicit nil
### GetAllowedVendors

`func (o *WorkspaceProviderFiltersPublic) GetAllowedVendors() []string`

GetAllowedVendors returns the AllowedVendors field if non-nil, zero value otherwise.

### GetAllowedVendorsOk

`func (o *WorkspaceProviderFiltersPublic) GetAllowedVendorsOk() (*[]string, bool)`

GetAllowedVendorsOk returns a tuple with the AllowedVendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedVendors

`func (o *WorkspaceProviderFiltersPublic) SetAllowedVendors(v []string)`

SetAllowedVendors sets AllowedVendors field to given value.

### HasAllowedVendors

`func (o *WorkspaceProviderFiltersPublic) HasAllowedVendors() bool`

HasAllowedVendors returns a boolean if a field has been set.

### SetAllowedVendorsNil

`func (o *WorkspaceProviderFiltersPublic) SetAllowedVendorsNil(b bool)`

 SetAllowedVendorsNil sets the value for AllowedVendors to be an explicit nil

### UnsetAllowedVendors
`func (o *WorkspaceProviderFiltersPublic) UnsetAllowedVendors()`

UnsetAllowedVendors ensures that no value is present for AllowedVendors, not even an explicit nil
### GetBlockedHostedProviders

`func (o *WorkspaceProviderFiltersPublic) GetBlockedHostedProviders() map[string]string`

GetBlockedHostedProviders returns the BlockedHostedProviders field if non-nil, zero value otherwise.

### GetBlockedHostedProvidersOk

`func (o *WorkspaceProviderFiltersPublic) GetBlockedHostedProvidersOk() (*map[string]string, bool)`

GetBlockedHostedProvidersOk returns a tuple with the BlockedHostedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedHostedProviders

`func (o *WorkspaceProviderFiltersPublic) SetBlockedHostedProviders(v map[string]string)`

SetBlockedHostedProviders sets BlockedHostedProviders field to given value.


### GetBlockedKeys

`func (o *WorkspaceProviderFiltersPublic) GetBlockedKeys() map[string]string`

GetBlockedKeys returns the BlockedKeys field if non-nil, zero value otherwise.

### GetBlockedKeysOk

`func (o *WorkspaceProviderFiltersPublic) GetBlockedKeysOk() (*map[string]string, bool)`

GetBlockedKeysOk returns a tuple with the BlockedKeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedKeys

`func (o *WorkspaceProviderFiltersPublic) SetBlockedKeys(v map[string]string)`

SetBlockedKeys sets BlockedKeys field to given value.


### GetBlockedProviders

`func (o *WorkspaceProviderFiltersPublic) GetBlockedProviders() []string`

GetBlockedProviders returns the BlockedProviders field if non-nil, zero value otherwise.

### GetBlockedProvidersOk

`func (o *WorkspaceProviderFiltersPublic) GetBlockedProvidersOk() (*[]string, bool)`

GetBlockedProvidersOk returns a tuple with the BlockedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedProviders

`func (o *WorkspaceProviderFiltersPublic) SetBlockedProviders(v []string)`

SetBlockedProviders sets BlockedProviders field to given value.

### HasBlockedProviders

`func (o *WorkspaceProviderFiltersPublic) HasBlockedProviders() bool`

HasBlockedProviders returns a boolean if a field has been set.

### GetBlockedVendors

`func (o *WorkspaceProviderFiltersPublic) GetBlockedVendors() []string`

GetBlockedVendors returns the BlockedVendors field if non-nil, zero value otherwise.

### GetBlockedVendorsOk

`func (o *WorkspaceProviderFiltersPublic) GetBlockedVendorsOk() (*[]string, bool)`

GetBlockedVendorsOk returns a tuple with the BlockedVendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedVendors

`func (o *WorkspaceProviderFiltersPublic) SetBlockedVendors(v []string)`

SetBlockedVendors sets BlockedVendors field to given value.

### HasBlockedVendors

`func (o *WorkspaceProviderFiltersPublic) HasBlockedVendors() bool`

HasBlockedVendors returns a boolean if a field has been set.

### GetOrganization

`func (o *WorkspaceProviderFiltersPublic) GetOrganization() ProviderFilterLists`

GetOrganization returns the Organization field if non-nil, zero value otherwise.

### GetOrganizationOk

`func (o *WorkspaceProviderFiltersPublic) GetOrganizationOk() (*ProviderFilterLists, bool)`

GetOrganizationOk returns a tuple with the Organization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganization

`func (o *WorkspaceProviderFiltersPublic) SetOrganization(v ProviderFilterLists)`

SetOrganization sets Organization field to given value.


### GetVersion

`func (o *WorkspaceProviderFiltersPublic) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *WorkspaceProviderFiltersPublic) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *WorkspaceProviderFiltersPublic) SetVersion(v string)`

SetVersion sets Version field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


