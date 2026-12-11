# ActivationApiKeyPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExpiresAt** | Pointer to **NullableString** | When the key stops working, in UTC ISO-8601, or null for never. Where the deployment sets max_api_key_lifetime_days, a new key expires at that limit, the latest it allows. | [optional] 
**Key** | **string** |  | 
**KeyId** | **string** |  | 
**KeyName** | **NullableString** |  | 
**KeyPrefix** | **NullableString** |  | 
**KeySuffix** | **NullableString** |  | 

## Methods

### NewActivationApiKeyPublic

`func NewActivationApiKeyPublic(key string, keyId string, keyName NullableString, keyPrefix NullableString, keySuffix NullableString, ) *ActivationApiKeyPublic`

NewActivationApiKeyPublic instantiates a new ActivationApiKeyPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivationApiKeyPublicWithDefaults

`func NewActivationApiKeyPublicWithDefaults() *ActivationApiKeyPublic`

NewActivationApiKeyPublicWithDefaults instantiates a new ActivationApiKeyPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExpiresAt

`func (o *ActivationApiKeyPublic) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ActivationApiKeyPublic) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ActivationApiKeyPublic) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.

### HasExpiresAt

`func (o *ActivationApiKeyPublic) HasExpiresAt() bool`

HasExpiresAt returns a boolean if a field has been set.

### SetExpiresAtNil

`func (o *ActivationApiKeyPublic) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ActivationApiKeyPublic) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetKey

`func (o *ActivationApiKeyPublic) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ActivationApiKeyPublic) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ActivationApiKeyPublic) SetKey(v string)`

SetKey sets Key field to given value.


### GetKeyId

`func (o *ActivationApiKeyPublic) GetKeyId() string`

GetKeyId returns the KeyId field if non-nil, zero value otherwise.

### GetKeyIdOk

`func (o *ActivationApiKeyPublic) GetKeyIdOk() (*string, bool)`

GetKeyIdOk returns a tuple with the KeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyId

`func (o *ActivationApiKeyPublic) SetKeyId(v string)`

SetKeyId sets KeyId field to given value.


### GetKeyName

`func (o *ActivationApiKeyPublic) GetKeyName() string`

GetKeyName returns the KeyName field if non-nil, zero value otherwise.

### GetKeyNameOk

`func (o *ActivationApiKeyPublic) GetKeyNameOk() (*string, bool)`

GetKeyNameOk returns a tuple with the KeyName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyName

`func (o *ActivationApiKeyPublic) SetKeyName(v string)`

SetKeyName sets KeyName field to given value.


### SetKeyNameNil

`func (o *ActivationApiKeyPublic) SetKeyNameNil(b bool)`

 SetKeyNameNil sets the value for KeyName to be an explicit nil

### UnsetKeyName
`func (o *ActivationApiKeyPublic) UnsetKeyName()`

UnsetKeyName ensures that no value is present for KeyName, not even an explicit nil
### GetKeyPrefix

`func (o *ActivationApiKeyPublic) GetKeyPrefix() string`

GetKeyPrefix returns the KeyPrefix field if non-nil, zero value otherwise.

### GetKeyPrefixOk

`func (o *ActivationApiKeyPublic) GetKeyPrefixOk() (*string, bool)`

GetKeyPrefixOk returns a tuple with the KeyPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyPrefix

`func (o *ActivationApiKeyPublic) SetKeyPrefix(v string)`

SetKeyPrefix sets KeyPrefix field to given value.


### SetKeyPrefixNil

`func (o *ActivationApiKeyPublic) SetKeyPrefixNil(b bool)`

 SetKeyPrefixNil sets the value for KeyPrefix to be an explicit nil

### UnsetKeyPrefix
`func (o *ActivationApiKeyPublic) UnsetKeyPrefix()`

UnsetKeyPrefix ensures that no value is present for KeyPrefix, not even an explicit nil
### GetKeySuffix

`func (o *ActivationApiKeyPublic) GetKeySuffix() string`

GetKeySuffix returns the KeySuffix field if non-nil, zero value otherwise.

### GetKeySuffixOk

`func (o *ActivationApiKeyPublic) GetKeySuffixOk() (*string, bool)`

GetKeySuffixOk returns a tuple with the KeySuffix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeySuffix

`func (o *ActivationApiKeyPublic) SetKeySuffix(v string)`

SetKeySuffix sets KeySuffix field to given value.


### SetKeySuffixNil

`func (o *ActivationApiKeyPublic) SetKeySuffixNil(b bool)`

 SetKeySuffixNil sets the value for KeySuffix to be an explicit nil

### UnsetKeySuffix
`func (o *ActivationApiKeyPublic) UnsetKeySuffix()`

UnsetKeySuffix ensures that no value is present for KeySuffix, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


