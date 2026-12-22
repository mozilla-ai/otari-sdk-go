# AuditActorPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **NullableString** | That person&#39;s current email address; null once the account is gone. | 
**KeyId** | **NullableString** | The API key that made the change, when one did. | 
**Kind** | **string** | How the change was authenticated: &#39;session&#39; (dashboard sign-in), &#39;master_key&#39;, &#39;api_key&#39;, or &#39;system&#39; (a worker or the config.yml sync at startup). | 
**UserId** | **NullableString** | The person who made the change; null for an API key or &#39;system&#39;. | 

## Methods

### NewAuditActorPublic

`func NewAuditActorPublic(email NullableString, keyId NullableString, kind string, userId NullableString, ) *AuditActorPublic`

NewAuditActorPublic instantiates a new AuditActorPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuditActorPublicWithDefaults

`func NewAuditActorPublicWithDefaults() *AuditActorPublic`

NewAuditActorPublicWithDefaults instantiates a new AuditActorPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *AuditActorPublic) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *AuditActorPublic) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *AuditActorPublic) SetEmail(v string)`

SetEmail sets Email field to given value.


### SetEmailNil

`func (o *AuditActorPublic) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *AuditActorPublic) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetKeyId

`func (o *AuditActorPublic) GetKeyId() string`

GetKeyId returns the KeyId field if non-nil, zero value otherwise.

### GetKeyIdOk

`func (o *AuditActorPublic) GetKeyIdOk() (*string, bool)`

GetKeyIdOk returns a tuple with the KeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyId

`func (o *AuditActorPublic) SetKeyId(v string)`

SetKeyId sets KeyId field to given value.


### SetKeyIdNil

`func (o *AuditActorPublic) SetKeyIdNil(b bool)`

 SetKeyIdNil sets the value for KeyId to be an explicit nil

### UnsetKeyId
`func (o *AuditActorPublic) UnsetKeyId()`

UnsetKeyId ensures that no value is present for KeyId, not even an explicit nil
### GetKind

`func (o *AuditActorPublic) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *AuditActorPublic) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *AuditActorPublic) SetKind(v string)`

SetKind sets Kind field to given value.


### GetUserId

`func (o *AuditActorPublic) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *AuditActorPublic) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *AuditActorPublic) SetUserId(v string)`

SetUserId sets UserId field to given value.


### SetUserIdNil

`func (o *AuditActorPublic) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *AuditActorPublic) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


