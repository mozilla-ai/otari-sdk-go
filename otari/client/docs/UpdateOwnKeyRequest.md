# UpdateOwnKeyRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowedModels** | Pointer to **[]string** |  | [optional] 
**AllowedTools** | Pointer to **[]string** |  | [optional] 
**CaptureAgentTelemetry** | Pointer to **NullableBool** |  | [optional] 
**EndUserBudgetId** | Pointer to **NullableString** |  | [optional] 
**EndUserBudgetIds** | Pointer to **[]string** |  | [optional] 
**ExpiresAt** | Pointer to **NullableTime** | New expiration timestamp, or null to clear it. Where the deployment sets max_api_key_lifetime_days, the latest expiry allowed is the key&#39;s creation plus that many days, or the expiry it holds where that is later, and a key that has an expiry cannot have it cleared. A key with no expiry may keep none, or be given one at most that many days from now. Anything else is refused with 400. The stored expiry sent back is always accepted. | [optional] 
**IsActive** | Pointer to **NullableBool** |  | [optional] 
**IsServiceKey** | Pointer to **NullableBool** |  | [optional] 
**KeyName** | Pointer to **NullableString** |  | [optional] 
**MaxEndUsers** | Pointer to **NullableInt32** |  | [optional] 
**Metadata** | Pointer to **map[string]interface{}** |  | [optional] 
**RejectUserMismatch** | Pointer to **NullableBool** |  | [optional] 
**Scopes** | Pointer to [**[]KeyScope**](KeyScope.md) | The endpoint groups the key may reach, replacing the ones it holds; omitted or null leaves them unchanged. Takes effect on the key&#39;s next request. The end-users scopes are a service key&#39;s alone. | [optional] 

## Methods

### NewUpdateOwnKeyRequest

`func NewUpdateOwnKeyRequest() *UpdateOwnKeyRequest`

NewUpdateOwnKeyRequest instantiates a new UpdateOwnKeyRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateOwnKeyRequestWithDefaults

`func NewUpdateOwnKeyRequestWithDefaults() *UpdateOwnKeyRequest`

NewUpdateOwnKeyRequestWithDefaults instantiates a new UpdateOwnKeyRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowedModels

`func (o *UpdateOwnKeyRequest) GetAllowedModels() []string`

GetAllowedModels returns the AllowedModels field if non-nil, zero value otherwise.

### GetAllowedModelsOk

`func (o *UpdateOwnKeyRequest) GetAllowedModelsOk() (*[]string, bool)`

GetAllowedModelsOk returns a tuple with the AllowedModels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedModels

`func (o *UpdateOwnKeyRequest) SetAllowedModels(v []string)`

SetAllowedModels sets AllowedModels field to given value.

### HasAllowedModels

`func (o *UpdateOwnKeyRequest) HasAllowedModels() bool`

HasAllowedModels returns a boolean if a field has been set.

### SetAllowedModelsNil

`func (o *UpdateOwnKeyRequest) SetAllowedModelsNil(b bool)`

 SetAllowedModelsNil sets the value for AllowedModels to be an explicit nil

### UnsetAllowedModels
`func (o *UpdateOwnKeyRequest) UnsetAllowedModels()`

UnsetAllowedModels ensures that no value is present for AllowedModels, not even an explicit nil
### GetAllowedTools

`func (o *UpdateOwnKeyRequest) GetAllowedTools() []string`

GetAllowedTools returns the AllowedTools field if non-nil, zero value otherwise.

### GetAllowedToolsOk

`func (o *UpdateOwnKeyRequest) GetAllowedToolsOk() (*[]string, bool)`

GetAllowedToolsOk returns a tuple with the AllowedTools field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowedTools

`func (o *UpdateOwnKeyRequest) SetAllowedTools(v []string)`

SetAllowedTools sets AllowedTools field to given value.

### HasAllowedTools

`func (o *UpdateOwnKeyRequest) HasAllowedTools() bool`

HasAllowedTools returns a boolean if a field has been set.

### SetAllowedToolsNil

`func (o *UpdateOwnKeyRequest) SetAllowedToolsNil(b bool)`

 SetAllowedToolsNil sets the value for AllowedTools to be an explicit nil

### UnsetAllowedTools
`func (o *UpdateOwnKeyRequest) UnsetAllowedTools()`

UnsetAllowedTools ensures that no value is present for AllowedTools, not even an explicit nil
### GetCaptureAgentTelemetry

`func (o *UpdateOwnKeyRequest) GetCaptureAgentTelemetry() bool`

GetCaptureAgentTelemetry returns the CaptureAgentTelemetry field if non-nil, zero value otherwise.

### GetCaptureAgentTelemetryOk

`func (o *UpdateOwnKeyRequest) GetCaptureAgentTelemetryOk() (*bool, bool)`

GetCaptureAgentTelemetryOk returns a tuple with the CaptureAgentTelemetry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaptureAgentTelemetry

`func (o *UpdateOwnKeyRequest) SetCaptureAgentTelemetry(v bool)`

SetCaptureAgentTelemetry sets CaptureAgentTelemetry field to given value.

### HasCaptureAgentTelemetry

`func (o *UpdateOwnKeyRequest) HasCaptureAgentTelemetry() bool`

HasCaptureAgentTelemetry returns a boolean if a field has been set.

### SetCaptureAgentTelemetryNil

`func (o *UpdateOwnKeyRequest) SetCaptureAgentTelemetryNil(b bool)`

 SetCaptureAgentTelemetryNil sets the value for CaptureAgentTelemetry to be an explicit nil

### UnsetCaptureAgentTelemetry
`func (o *UpdateOwnKeyRequest) UnsetCaptureAgentTelemetry()`

UnsetCaptureAgentTelemetry ensures that no value is present for CaptureAgentTelemetry, not even an explicit nil
### GetEndUserBudgetId

`func (o *UpdateOwnKeyRequest) GetEndUserBudgetId() string`

GetEndUserBudgetId returns the EndUserBudgetId field if non-nil, zero value otherwise.

### GetEndUserBudgetIdOk

`func (o *UpdateOwnKeyRequest) GetEndUserBudgetIdOk() (*string, bool)`

GetEndUserBudgetIdOk returns a tuple with the EndUserBudgetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndUserBudgetId

`func (o *UpdateOwnKeyRequest) SetEndUserBudgetId(v string)`

SetEndUserBudgetId sets EndUserBudgetId field to given value.

### HasEndUserBudgetId

`func (o *UpdateOwnKeyRequest) HasEndUserBudgetId() bool`

HasEndUserBudgetId returns a boolean if a field has been set.

### SetEndUserBudgetIdNil

`func (o *UpdateOwnKeyRequest) SetEndUserBudgetIdNil(b bool)`

 SetEndUserBudgetIdNil sets the value for EndUserBudgetId to be an explicit nil

### UnsetEndUserBudgetId
`func (o *UpdateOwnKeyRequest) UnsetEndUserBudgetId()`

UnsetEndUserBudgetId ensures that no value is present for EndUserBudgetId, not even an explicit nil
### GetEndUserBudgetIds

`func (o *UpdateOwnKeyRequest) GetEndUserBudgetIds() []string`

GetEndUserBudgetIds returns the EndUserBudgetIds field if non-nil, zero value otherwise.

### GetEndUserBudgetIdsOk

`func (o *UpdateOwnKeyRequest) GetEndUserBudgetIdsOk() (*[]string, bool)`

GetEndUserBudgetIdsOk returns a tuple with the EndUserBudgetIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndUserBudgetIds

`func (o *UpdateOwnKeyRequest) SetEndUserBudgetIds(v []string)`

SetEndUserBudgetIds sets EndUserBudgetIds field to given value.

### HasEndUserBudgetIds

`func (o *UpdateOwnKeyRequest) HasEndUserBudgetIds() bool`

HasEndUserBudgetIds returns a boolean if a field has been set.

### SetEndUserBudgetIdsNil

`func (o *UpdateOwnKeyRequest) SetEndUserBudgetIdsNil(b bool)`

 SetEndUserBudgetIdsNil sets the value for EndUserBudgetIds to be an explicit nil

### UnsetEndUserBudgetIds
`func (o *UpdateOwnKeyRequest) UnsetEndUserBudgetIds()`

UnsetEndUserBudgetIds ensures that no value is present for EndUserBudgetIds, not even an explicit nil
### GetExpiresAt

`func (o *UpdateOwnKeyRequest) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *UpdateOwnKeyRequest) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *UpdateOwnKeyRequest) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *UpdateOwnKeyRequest) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *UpdateOwnKeyRequest) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *UpdateOwnKeyRequest) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetIsActive

`func (o *UpdateOwnKeyRequest) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *UpdateOwnKeyRequest) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *UpdateOwnKeyRequest) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *UpdateOwnKeyRequest) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.

### SetIsActiveNil

`func (o *UpdateOwnKeyRequest) SetIsActiveNil(b bool)`

 SetIsActiveNil sets the value for IsActive to be an explicit nil

### UnsetIsActive
`func (o *UpdateOwnKeyRequest) UnsetIsActive()`

UnsetIsActive ensures that no value is present for IsActive, not even an explicit nil
### GetIsServiceKey

`func (o *UpdateOwnKeyRequest) GetIsServiceKey() bool`

GetIsServiceKey returns the IsServiceKey field if non-nil, zero value otherwise.

### GetIsServiceKeyOk

`func (o *UpdateOwnKeyRequest) GetIsServiceKeyOk() (*bool, bool)`

GetIsServiceKeyOk returns a tuple with the IsServiceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsServiceKey

`func (o *UpdateOwnKeyRequest) SetIsServiceKey(v bool)`

SetIsServiceKey sets IsServiceKey field to given value.

### HasIsServiceKey

`func (o *UpdateOwnKeyRequest) HasIsServiceKey() bool`

HasIsServiceKey returns a boolean if a field has been set.

### SetIsServiceKeyNil

`func (o *UpdateOwnKeyRequest) SetIsServiceKeyNil(b bool)`

 SetIsServiceKeyNil sets the value for IsServiceKey to be an explicit nil

### UnsetIsServiceKey
`func (o *UpdateOwnKeyRequest) UnsetIsServiceKey()`

UnsetIsServiceKey ensures that no value is present for IsServiceKey, not even an explicit nil
### GetKeyName

`func (o *UpdateOwnKeyRequest) GetKeyName() string`

GetKeyName returns the KeyName field if non-nil, zero value otherwise.

### GetKeyNameOk

`func (o *UpdateOwnKeyRequest) GetKeyNameOk() (*string, bool)`

GetKeyNameOk returns a tuple with the KeyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyName

`func (o *UpdateOwnKeyRequest) SetKeyName(v string)`

SetKeyName sets KeyName field to given value.

### HasKeyName

`func (o *UpdateOwnKeyRequest) HasKeyName() bool`

HasKeyName returns a boolean if a field has been set.

### SetKeyNameNil

`func (o *UpdateOwnKeyRequest) SetKeyNameNil(b bool)`

 SetKeyNameNil sets the value for KeyName to be an explicit nil

### UnsetKeyName
`func (o *UpdateOwnKeyRequest) UnsetKeyName()`

UnsetKeyName ensures that no value is present for KeyName, not even an explicit nil
### GetMaxEndUsers

`func (o *UpdateOwnKeyRequest) GetMaxEndUsers() int32`

GetMaxEndUsers returns the MaxEndUsers field if non-nil, zero value otherwise.

### GetMaxEndUsersOk

`func (o *UpdateOwnKeyRequest) GetMaxEndUsersOk() (*int32, bool)`

GetMaxEndUsersOk returns a tuple with the MaxEndUsers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxEndUsers

`func (o *UpdateOwnKeyRequest) SetMaxEndUsers(v int32)`

SetMaxEndUsers sets MaxEndUsers field to given value.

### HasMaxEndUsers

`func (o *UpdateOwnKeyRequest) HasMaxEndUsers() bool`

HasMaxEndUsers returns a boolean if a field has been set.

### SetMaxEndUsersNil

`func (o *UpdateOwnKeyRequest) SetMaxEndUsersNil(b bool)`

 SetMaxEndUsersNil sets the value for MaxEndUsers to be an explicit nil

### UnsetMaxEndUsers
`func (o *UpdateOwnKeyRequest) UnsetMaxEndUsers()`

UnsetMaxEndUsers ensures that no value is present for MaxEndUsers, not even an explicit nil
### GetMetadata

`func (o *UpdateOwnKeyRequest) GetMetadata() map[string]interface{}`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *UpdateOwnKeyRequest) GetMetadataOk() (*map[string]interface{}, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *UpdateOwnKeyRequest) SetMetadata(v map[string]interface{})`

SetMetadata sets Metadata field to given value.

### HasMetadata

`func (o *UpdateOwnKeyRequest) HasMetadata() bool`

HasMetadata returns a boolean if a field has been set.

### SetMetadataNil

`func (o *UpdateOwnKeyRequest) SetMetadataNil(b bool)`

 SetMetadataNil sets the value for Metadata to be an explicit nil

### UnsetMetadata
`func (o *UpdateOwnKeyRequest) UnsetMetadata()`

UnsetMetadata ensures that no value is present for Metadata, not even an explicit nil
### GetRejectUserMismatch

`func (o *UpdateOwnKeyRequest) GetRejectUserMismatch() bool`

GetRejectUserMismatch returns the RejectUserMismatch field if non-nil, zero value otherwise.

### GetRejectUserMismatchOk

`func (o *UpdateOwnKeyRequest) GetRejectUserMismatchOk() (*bool, bool)`

GetRejectUserMismatchOk returns a tuple with the RejectUserMismatch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRejectUserMismatch

`func (o *UpdateOwnKeyRequest) SetRejectUserMismatch(v bool)`

SetRejectUserMismatch sets RejectUserMismatch field to given value.

### HasRejectUserMismatch

`func (o *UpdateOwnKeyRequest) HasRejectUserMismatch() bool`

HasRejectUserMismatch returns a boolean if a field has been set.

### SetRejectUserMismatchNil

`func (o *UpdateOwnKeyRequest) SetRejectUserMismatchNil(b bool)`

 SetRejectUserMismatchNil sets the value for RejectUserMismatch to be an explicit nil

### UnsetRejectUserMismatch
`func (o *UpdateOwnKeyRequest) UnsetRejectUserMismatch()`

UnsetRejectUserMismatch ensures that no value is present for RejectUserMismatch, not even an explicit nil
### GetScopes

`func (o *UpdateOwnKeyRequest) GetScopes() []KeyScope`

GetScopes returns the Scopes field if non-nil, zero value otherwise.

### GetScopesOk

`func (o *UpdateOwnKeyRequest) GetScopesOk() (*[]KeyScope, bool)`

GetScopesOk returns a tuple with the Scopes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScopes

`func (o *UpdateOwnKeyRequest) SetScopes(v []KeyScope)`

SetScopes sets Scopes field to given value.

### HasScopes

`func (o *UpdateOwnKeyRequest) HasScopes() bool`

HasScopes returns a boolean if a field has been set.

### SetScopesNil

`func (o *UpdateOwnKeyRequest) SetScopesNil(b bool)`

 SetScopesNil sets the value for Scopes to be an explicit nil

### UnsetScopes
`func (o *UpdateOwnKeyRequest) UnsetScopes()`

UnsetScopes ensures that no value is present for Scopes, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


