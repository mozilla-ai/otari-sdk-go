# IssuedInvitationPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AcceptLink** | **NullableString** | The link to hand the invitee, carried only where this deployment cannot send it to them. Null otherwise, and never an answer to whether a message arrived. | 
**Email** | **string** | The address the invitation is for. | 
**Invitation** | [**OrganizationInvitationPublic**](OrganizationInvitationPublic.md) | The invitation itself, as the list carries it. | 

## Methods

### NewIssuedInvitationPublic

`func NewIssuedInvitationPublic(acceptLink NullableString, email string, invitation OrganizationInvitationPublic, ) *IssuedInvitationPublic`

NewIssuedInvitationPublic instantiates a new IssuedInvitationPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIssuedInvitationPublicWithDefaults

`func NewIssuedInvitationPublicWithDefaults() *IssuedInvitationPublic`

NewIssuedInvitationPublicWithDefaults instantiates a new IssuedInvitationPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAcceptLink

`func (o *IssuedInvitationPublic) GetAcceptLink() string`

GetAcceptLink returns the AcceptLink field if non-nil, zero value otherwise.

### GetAcceptLinkOk

`func (o *IssuedInvitationPublic) GetAcceptLinkOk() (*string, bool)`

GetAcceptLinkOk returns a tuple with the AcceptLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptLink

`func (o *IssuedInvitationPublic) SetAcceptLink(v string)`

SetAcceptLink sets AcceptLink field to given value.


### SetAcceptLinkNil

`func (o *IssuedInvitationPublic) SetAcceptLinkNil(b bool)`

 SetAcceptLinkNil sets the value for AcceptLink to be an explicit nil

### UnsetAcceptLink
`func (o *IssuedInvitationPublic) UnsetAcceptLink()`

UnsetAcceptLink ensures that no value is present for AcceptLink, not even an explicit nil
### GetEmail

`func (o *IssuedInvitationPublic) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *IssuedInvitationPublic) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *IssuedInvitationPublic) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetInvitation

`func (o *IssuedInvitationPublic) GetInvitation() OrganizationInvitationPublic`

GetInvitation returns the Invitation field if non-nil, zero value otherwise.

### GetInvitationOk

`func (o *IssuedInvitationPublic) GetInvitationOk() (*OrganizationInvitationPublic, bool)`

GetInvitationOk returns a tuple with the Invitation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitation

`func (o *IssuedInvitationPublic) SetInvitation(v OrganizationInvitationPublic)`

SetInvitation sets Invitation field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


