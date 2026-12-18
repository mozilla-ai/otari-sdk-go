# InvitationSenderPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | **NullableString** | The sender&#39;s address. | 
**FullName** | **NullableString** | The sender&#39;s name, where they gave one. | 
**UserId** | **string** | The sender&#39;s account. | 

## Methods

### NewInvitationSenderPublic

`func NewInvitationSenderPublic(email NullableString, fullName NullableString, userId string, ) *InvitationSenderPublic`

NewInvitationSenderPublic instantiates a new InvitationSenderPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvitationSenderPublicWithDefaults

`func NewInvitationSenderPublicWithDefaults() *InvitationSenderPublic`

NewInvitationSenderPublicWithDefaults instantiates a new InvitationSenderPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *InvitationSenderPublic) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *InvitationSenderPublic) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *InvitationSenderPublic) SetEmail(v string)`

SetEmail sets Email field to given value.


### SetEmailNil

`func (o *InvitationSenderPublic) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *InvitationSenderPublic) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetFullName

`func (o *InvitationSenderPublic) GetFullName() string`

GetFullName returns the FullName field if non-nil, zero value otherwise.

### GetFullNameOk

`func (o *InvitationSenderPublic) GetFullNameOk() (*string, bool)`

GetFullNameOk returns a tuple with the FullName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFullName

`func (o *InvitationSenderPublic) SetFullName(v string)`

SetFullName sets FullName field to given value.


### SetFullNameNil

`func (o *InvitationSenderPublic) SetFullNameNil(b bool)`

 SetFullNameNil sets the value for FullName to be an explicit nil

### UnsetFullName
`func (o *InvitationSenderPublic) UnsetFullName()`

UnsetFullName ensures that no value is present for FullName, not even an explicit nil
### GetUserId

`func (o *InvitationSenderPublic) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *InvitationSenderPublic) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *InvitationSenderPublic) SetUserId(v string)`

SetUserId sets UserId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


