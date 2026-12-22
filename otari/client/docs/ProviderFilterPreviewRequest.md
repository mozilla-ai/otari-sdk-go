# ProviderFilterPreviewRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedProviders** | Pointer to **[]string** |  | [optional] 
**AllowedVendors** | Pointer to **[]string** |  | [optional] 
**BlockedProviders** | Pointer to **[]string** |  | [optional] 
**BlockedVendors** | Pointer to **[]string** |  | [optional] 
**WorkspaceId** | Pointer to **NullableString** | Try the lists on this workspace, counting from what the organization&#39;s saved filters leave it. Omitted, they are tried on the organization. | [optional] 

## Methods

### NewProviderFilterPreviewRequest

`func NewProviderFilterPreviewRequest() *ProviderFilterPreviewRequest`

NewProviderFilterPreviewRequest instantiates a new ProviderFilterPreviewRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderFilterPreviewRequestWithDefaults

`func NewProviderFilterPreviewRequestWithDefaults() *ProviderFilterPreviewRequest`

NewProviderFilterPreviewRequestWithDefaults instantiates a new ProviderFilterPreviewRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedProviders

`func (o *ProviderFilterPreviewRequest) GetAllowedProviders() []string`

GetAllowedProviders returns the AllowedProviders field if non-nil, zero value otherwise.

### GetAllowedProvidersOk

`func (o *ProviderFilterPreviewRequest) GetAllowedProvidersOk() (*[]string, bool)`

GetAllowedProvidersOk returns a tuple with the AllowedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedProviders

`func (o *ProviderFilterPreviewRequest) SetAllowedProviders(v []string)`

SetAllowedProviders sets AllowedProviders field to given value.

### HasAllowedProviders

`func (o *ProviderFilterPreviewRequest) HasAllowedProviders() bool`

HasAllowedProviders returns a boolean if a field has been set.

### SetAllowedProvidersNil

`func (o *ProviderFilterPreviewRequest) SetAllowedProvidersNil(b bool)`

 SetAllowedProvidersNil sets the value for AllowedProviders to be an explicit nil

### UnsetAllowedProviders
`func (o *ProviderFilterPreviewRequest) UnsetAllowedProviders()`

UnsetAllowedProviders ensures that no value is present for AllowedProviders, not even an explicit nil
### GetAllowedVendors

`func (o *ProviderFilterPreviewRequest) GetAllowedVendors() []string`

GetAllowedVendors returns the AllowedVendors field if non-nil, zero value otherwise.

### GetAllowedVendorsOk

`func (o *ProviderFilterPreviewRequest) GetAllowedVendorsOk() (*[]string, bool)`

GetAllowedVendorsOk returns a tuple with the AllowedVendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedVendors

`func (o *ProviderFilterPreviewRequest) SetAllowedVendors(v []string)`

SetAllowedVendors sets AllowedVendors field to given value.

### HasAllowedVendors

`func (o *ProviderFilterPreviewRequest) HasAllowedVendors() bool`

HasAllowedVendors returns a boolean if a field has been set.

### SetAllowedVendorsNil

`func (o *ProviderFilterPreviewRequest) SetAllowedVendorsNil(b bool)`

 SetAllowedVendorsNil sets the value for AllowedVendors to be an explicit nil

### UnsetAllowedVendors
`func (o *ProviderFilterPreviewRequest) UnsetAllowedVendors()`

UnsetAllowedVendors ensures that no value is present for AllowedVendors, not even an explicit nil
### GetBlockedProviders

`func (o *ProviderFilterPreviewRequest) GetBlockedProviders() []string`

GetBlockedProviders returns the BlockedProviders field if non-nil, zero value otherwise.

### GetBlockedProvidersOk

`func (o *ProviderFilterPreviewRequest) GetBlockedProvidersOk() (*[]string, bool)`

GetBlockedProvidersOk returns a tuple with the BlockedProviders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedProviders

`func (o *ProviderFilterPreviewRequest) SetBlockedProviders(v []string)`

SetBlockedProviders sets BlockedProviders field to given value.

### HasBlockedProviders

`func (o *ProviderFilterPreviewRequest) HasBlockedProviders() bool`

HasBlockedProviders returns a boolean if a field has been set.

### SetBlockedProvidersNil

`func (o *ProviderFilterPreviewRequest) SetBlockedProvidersNil(b bool)`

 SetBlockedProvidersNil sets the value for BlockedProviders to be an explicit nil

### UnsetBlockedProviders
`func (o *ProviderFilterPreviewRequest) UnsetBlockedProviders()`

UnsetBlockedProviders ensures that no value is present for BlockedProviders, not even an explicit nil
### GetBlockedVendors

`func (o *ProviderFilterPreviewRequest) GetBlockedVendors() []string`

GetBlockedVendors returns the BlockedVendors field if non-nil, zero value otherwise.

### GetBlockedVendorsOk

`func (o *ProviderFilterPreviewRequest) GetBlockedVendorsOk() (*[]string, bool)`

GetBlockedVendorsOk returns a tuple with the BlockedVendors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedVendors

`func (o *ProviderFilterPreviewRequest) SetBlockedVendors(v []string)`

SetBlockedVendors sets BlockedVendors field to given value.

### HasBlockedVendors

`func (o *ProviderFilterPreviewRequest) HasBlockedVendors() bool`

HasBlockedVendors returns a boolean if a field has been set.

### SetBlockedVendorsNil

`func (o *ProviderFilterPreviewRequest) SetBlockedVendorsNil(b bool)`

 SetBlockedVendorsNil sets the value for BlockedVendors to be an explicit nil

### UnsetBlockedVendors
`func (o *ProviderFilterPreviewRequest) UnsetBlockedVendors()`

UnsetBlockedVendors ensures that no value is present for BlockedVendors, not even an explicit nil
### GetWorkspaceId

`func (o *ProviderFilterPreviewRequest) GetWorkspaceId() string`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *ProviderFilterPreviewRequest) GetWorkspaceIdOk() (*string, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *ProviderFilterPreviewRequest) SetWorkspaceId(v string)`

SetWorkspaceId sets WorkspaceId field to given value.

### HasWorkspaceId

`func (o *ProviderFilterPreviewRequest) HasWorkspaceId() bool`

HasWorkspaceId returns a boolean if a field has been set.

### SetWorkspaceIdNil

`func (o *ProviderFilterPreviewRequest) SetWorkspaceIdNil(b bool)`

 SetWorkspaceIdNil sets the value for WorkspaceId to be an explicit nil

### UnsetWorkspaceId
`func (o *ProviderFilterPreviewRequest) UnsetWorkspaceId()`

UnsetWorkspaceId ensures that no value is present for WorkspaceId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


