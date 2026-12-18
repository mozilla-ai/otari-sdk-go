# OrganizationInvitationPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | **time.Time** | When the invitation was first issued. | 
**Email** | **string** | The address the invitation was sent to. | 
**ExpiresAt** | **time.Time** | When the invitation stops being acceptable. | 
**Id** | **string** | The invitation, for canceling or resending it. | 
**InvitedBy** | [**NullableInvitationSenderPublic**](InvitationSenderPublic.md) | Who last sent the invitation, or null once their account no longer exists. | 
**Resend** | [**InvitationResendPublic**](InvitationResendPublic.md) | Whether this caller may resend this invitation. | 
**Role** | **string** | The role the invitee holds in the organization once they join. | 
**State** | [**InvitationState**](InvitationState.md) | Whether the invitation is still within its deadline. | 
**Workspaces** | [**[]InvitationWorkspacePublic**](InvitationWorkspacePublic.md) | The workspaces the invitation offers. A caller reading as a manager of one workspace sees that workspace&#39;s placement alone. | 

## Methods

### NewOrganizationInvitationPublic

`func NewOrganizationInvitationPublic(createdAt time.Time, email string, expiresAt time.Time, id string, invitedBy NullableInvitationSenderPublic, resend InvitationResendPublic, role string, state InvitationState, workspaces []InvitationWorkspacePublic, ) *OrganizationInvitationPublic`

NewOrganizationInvitationPublic instantiates a new OrganizationInvitationPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationInvitationPublicWithDefaults

`func NewOrganizationInvitationPublicWithDefaults() *OrganizationInvitationPublic`

NewOrganizationInvitationPublicWithDefaults instantiates a new OrganizationInvitationPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *OrganizationInvitationPublic) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *OrganizationInvitationPublic) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *OrganizationInvitationPublic) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetEmail

`func (o *OrganizationInvitationPublic) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *OrganizationInvitationPublic) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *OrganizationInvitationPublic) SetEmail(v string)`

SetEmail sets Email field to given value.


### GetExpiresAt

`func (o *OrganizationInvitationPublic) GetExpiresAt() time.Time`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *OrganizationInvitationPublic) GetExpiresAtOk() (*time.Time, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *OrganizationInvitationPublic) SetExpiresAt(v time.Time)`

SetExpiresAt sets ExpiresAt field to given value.


### GetId

`func (o *OrganizationInvitationPublic) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OrganizationInvitationPublic) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OrganizationInvitationPublic) SetId(v string)`

SetId sets Id field to given value.


### GetInvitedBy

`func (o *OrganizationInvitationPublic) GetInvitedBy() InvitationSenderPublic`

GetInvitedBy returns the InvitedBy field if non-nil, zero value otherwise.

### GetInvitedByOk

`func (o *OrganizationInvitationPublic) GetInvitedByOk() (*InvitationSenderPublic, bool)`

GetInvitedByOk returns a tuple with the InvitedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitedBy

`func (o *OrganizationInvitationPublic) SetInvitedBy(v InvitationSenderPublic)`

SetInvitedBy sets InvitedBy field to given value.


### SetInvitedByNil

`func (o *OrganizationInvitationPublic) SetInvitedByNil(b bool)`

 SetInvitedByNil sets the value for InvitedBy to be an explicit nil

### UnsetInvitedBy
`func (o *OrganizationInvitationPublic) UnsetInvitedBy()`

UnsetInvitedBy ensures that no value is present for InvitedBy, not even an explicit nil
### GetResend

`func (o *OrganizationInvitationPublic) GetResend() InvitationResendPublic`

GetResend returns the Resend field if non-nil, zero value otherwise.

### GetResendOk

`func (o *OrganizationInvitationPublic) GetResendOk() (*InvitationResendPublic, bool)`

GetResendOk returns a tuple with the Resend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResend

`func (o *OrganizationInvitationPublic) SetResend(v InvitationResendPublic)`

SetResend sets Resend field to given value.


### GetRole

`func (o *OrganizationInvitationPublic) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *OrganizationInvitationPublic) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *OrganizationInvitationPublic) SetRole(v string)`

SetRole sets Role field to given value.


### GetState

`func (o *OrganizationInvitationPublic) GetState() InvitationState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *OrganizationInvitationPublic) GetStateOk() (*InvitationState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *OrganizationInvitationPublic) SetState(v InvitationState)`

SetState sets State field to given value.


### GetWorkspaces

`func (o *OrganizationInvitationPublic) GetWorkspaces() []InvitationWorkspacePublic`

GetWorkspaces returns the Workspaces field if non-nil, zero value otherwise.

### GetWorkspacesOk

`func (o *OrganizationInvitationPublic) GetWorkspacesOk() (*[]InvitationWorkspacePublic, bool)`

GetWorkspacesOk returns a tuple with the Workspaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaces

`func (o *OrganizationInvitationPublic) SetWorkspaces(v []InvitationWorkspacePublic)`

SetWorkspaces sets Workspaces field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


