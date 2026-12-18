# SignupRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ChallengeToken** | Pointer to **NullableString** | Proof from the deployment&#39;s signup challenge, such as a CAPTCHA token. Ignored where the deployment asks for none. At most 4096 characters: a longer value is refused with 422 whatever the deployment asks for. | [optional] 
**Email** | **string** | The address to sign in with. Where this deployment keeps signup closed, an address an organization still wants: an active member, or an invitee with a pending invitation. Any address where the bootstrap reports open_signup. | 
**FullName** | Pointer to **NullableString** | Filled in only if not already set. | [optional] 
**Invite** | Pointer to **NullableString** | An invitation token from a link this deployment sent to this address, and to no other. Where it names the same address, the account is verified at once and no verification email is sent. A link an admin handed over was sent to no mailbox, so it claims nothing here. | [optional] 
**IpConsent** | Pointer to **bool** | Whether the person agreed that the deployment stores the IP address and country of this request, which the providers in ip_consent_providers need to serve this person. Optional: false stores neither. | [optional] [default to false]
**Password** | **string** | The password to sign in with once verified. At least 8 characters, at most 72 bytes. | 
**TermsAccepted** | Pointer to **bool** | Whether the caller accepted this deployment&#39;s terms. Required where the bootstrap reports a terms_url. | [optional] [default to false]

## Methods

### NewSignupRequest

`func NewSignupRequest(email string, password string, ) *SignupRequest`

NewSignupRequest instantiates a new SignupRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSignupRequestWithDefaults

`func NewSignupRequestWithDefaults() *SignupRequest`

NewSignupRequestWithDefaults instantiates a new SignupRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChallengeToken

`func (o *SignupRequest) GetChallengeToken() string`

GetChallengeToken returns the ChallengeToken field if non-nil, zero value otherwise.

### GetChallengeTokenOk

`func (o *SignupRequest) GetChallengeTokenOk() (*string, bool)`

GetChallengeTokenOk returns a tuple with the ChallengeToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChallengeToken

`func (o *SignupRequest) SetChallengeToken(v string)`

SetChallengeToken sets ChallengeToken field to given value.

### HasChallengeToken

`func (o *SignupRequest) HasChallengeToken() bool`

HasChallengeToken returns a boolean if a field has been set.

### SetChallengeTokenNil

`func (o *SignupRequest) SetChallengeTokenNil(b bool)`

 SetChallengeTokenNil sets the value for ChallengeToken to be an explicit nil

### UnsetChallengeToken
`func (o *SignupRequest) UnsetChallengeToken()`

UnsetChallengeToken ensures that no value is present for ChallengeToken, not even an explicit nil
### GetEmail

`func (o *SignupRequest) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SignupRequest) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SignupRequest) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetFullName

`func (o *SignupRequest) GetFullName() string`

GetFullName returns the FullName field if non-nil, zero value otherwise.

### GetFullNameOk

`func (o *SignupRequest) GetFullNameOk() (*string, bool)`

GetFullNameOk returns a tuple with the FullName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFullName

`func (o *SignupRequest) SetFullName(v string)`

SetFullName sets FullName field to given value.

### HasFullName

`func (o *SignupRequest) HasFullName() bool`

HasFullName returns a boolean if a field has been set.

### SetFullNameNil

`func (o *SignupRequest) SetFullNameNil(b bool)`

 SetFullNameNil sets the value for FullName to be an explicit nil

### UnsetFullName
`func (o *SignupRequest) UnsetFullName()`

UnsetFullName ensures that no value is present for FullName, not even an explicit nil
### GetInvite

`func (o *SignupRequest) GetInvite() string`

GetInvite returns the Invite field if non-nil, zero value otherwise.

### GetInviteOk

`func (o *SignupRequest) GetInviteOk() (*string, bool)`

GetInviteOk returns a tuple with the Invite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvite

`func (o *SignupRequest) SetInvite(v string)`

SetInvite sets Invite field to given value.

### HasInvite

`func (o *SignupRequest) HasInvite() bool`

HasInvite returns a boolean if a field has been set.

### SetInviteNil

`func (o *SignupRequest) SetInviteNil(b bool)`

 SetInviteNil sets the value for Invite to be an explicit nil

### UnsetInvite
`func (o *SignupRequest) UnsetInvite()`

UnsetInvite ensures that no value is present for Invite, not even an explicit nil
### GetIpConsent

`func (o *SignupRequest) GetIpConsent() bool`

GetIpConsent returns the IpConsent field if non-nil, zero value otherwise.

### GetIpConsentOk

`func (o *SignupRequest) GetIpConsentOk() (*bool, bool)`

GetIpConsentOk returns a tuple with the IpConsent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpConsent

`func (o *SignupRequest) SetIpConsent(v bool)`

SetIpConsent sets IpConsent field to given value.

### HasIpConsent

`func (o *SignupRequest) HasIpConsent() bool`

HasIpConsent returns a boolean if a field has been set.

### GetPassword

`func (o *SignupRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *SignupRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *SignupRequest) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetTermsAccepted

`func (o *SignupRequest) GetTermsAccepted() bool`

GetTermsAccepted returns the TermsAccepted field if non-nil, zero value otherwise.

### GetTermsAcceptedOk

`func (o *SignupRequest) GetTermsAcceptedOk() (*bool, bool)`

GetTermsAcceptedOk returns a tuple with the TermsAccepted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTermsAccepted

`func (o *SignupRequest) SetTermsAccepted(v bool)`

SetTermsAccepted sets TermsAccepted field to given value.

### HasTermsAccepted

`func (o *SignupRequest) HasTermsAccepted() bool`

HasTermsAccepted returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


