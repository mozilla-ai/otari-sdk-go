# ToolSettingsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Fields** | [**[]ToolSettingField**](ToolSettingField.md) |  | 
**SandboxCredential** | Pointer to [**NullableSandboxCredentialPublic**](SandboxCredentialPublic.md) | The key a hosted sandbox_provider leases with. Null for the protocol provider, which takes none, and for a reader who does not operate the deployment. | [optional] 
**SandboxProvider** | Pointer to [**NullableSandboxProvider**](SandboxProvider.md) | What runs generated code: &#39;protocol&#39; (a sandbox at sandbox_url), &#39;e2b&#39; or &#39;boxd&#39;. Set at startup, not editable here. Null for a reader who does not operate the deployment. | [optional] 

## Methods

### NewToolSettingsResponse

`func NewToolSettingsResponse(fields []ToolSettingField, ) *ToolSettingsResponse`

NewToolSettingsResponse instantiates a new ToolSettingsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewToolSettingsResponseWithDefaults

`func NewToolSettingsResponseWithDefaults() *ToolSettingsResponse`

NewToolSettingsResponseWithDefaults instantiates a new ToolSettingsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFields

`func (o *ToolSettingsResponse) GetFields() []ToolSettingField`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ToolSettingsResponse) GetFieldsOk() (*[]ToolSettingField, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ToolSettingsResponse) SetFields(v []ToolSettingField)`

SetFields sets Fields field to given value.


### GetSandboxCredential

`func (o *ToolSettingsResponse) GetSandboxCredential() SandboxCredentialPublic`

GetSandboxCredential returns the SandboxCredential field if non-nil, zero value otherwise.

### GetSandboxCredentialOk

`func (o *ToolSettingsResponse) GetSandboxCredentialOk() (*SandboxCredentialPublic, bool)`

GetSandboxCredentialOk returns a tuple with the SandboxCredential field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSandboxCredential

`func (o *ToolSettingsResponse) SetSandboxCredential(v SandboxCredentialPublic)`

SetSandboxCredential sets SandboxCredential field to given value.

### HasSandboxCredential

`func (o *ToolSettingsResponse) HasSandboxCredential() bool`

HasSandboxCredential returns a boolean if a field has been set.

### SetSandboxCredentialNil

`func (o *ToolSettingsResponse) SetSandboxCredentialNil(b bool)`

 SetSandboxCredentialNil sets the value for SandboxCredential to be an explicit nil

### UnsetSandboxCredential
`func (o *ToolSettingsResponse) UnsetSandboxCredential()`

UnsetSandboxCredential ensures that no value is present for SandboxCredential, not even an explicit nil
### GetSandboxProvider

`func (o *ToolSettingsResponse) GetSandboxProvider() SandboxProvider`

GetSandboxProvider returns the SandboxProvider field if non-nil, zero value otherwise.

### GetSandboxProviderOk

`func (o *ToolSettingsResponse) GetSandboxProviderOk() (*SandboxProvider, bool)`

GetSandboxProviderOk returns a tuple with the SandboxProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSandboxProvider

`func (o *ToolSettingsResponse) SetSandboxProvider(v SandboxProvider)`

SetSandboxProvider sets SandboxProvider field to given value.

### HasSandboxProvider

`func (o *ToolSettingsResponse) HasSandboxProvider() bool`

HasSandboxProvider returns a boolean if a field has been set.

### SetSandboxProviderNil

`func (o *ToolSettingsResponse) SetSandboxProviderNil(b bool)`

 SetSandboxProviderNil sets the value for SandboxProvider to be an explicit nil

### UnsetSandboxProvider
`func (o *ToolSettingsResponse) UnsetSandboxProvider()`

UnsetSandboxProvider ensures that no value is present for SandboxProvider, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


