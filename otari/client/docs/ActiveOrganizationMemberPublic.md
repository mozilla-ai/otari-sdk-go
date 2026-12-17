# ActiveOrganizationMemberPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attribution** | Pointer to [**NullableMemberAttributionPublic**](MemberAttributionPublic.md) |  | [optional] 
**AttributionUserId** | Pointer to **NullableString** |  | [optional] 
**AvatarFace** | Pointer to **NullableInt32** | The preset avatar face this member picked, or null when they have picked none. | [optional] 
**CreatedAt** | **time.Time** |  | 
**Email** | Pointer to **NullableString** |  | [optional] 
**EndedReason** | Pointer to **NullableString** | Why this membership grants nothing, for a caller who manages the organization. Null for a membership that has not ended, and for every caller who does not manage it. | [optional] 
**FullName** | Pointer to **NullableString** |  | [optional] 
**InvitationExpiresAt** | Pointer to **NullableTime** | When the invitation in invitation_id expires, or expired. Null when there is none. | [optional] 
**InvitationId** | Pointer to **NullableString** |  | [optional] 
**IsSsoAccount** | Pointer to **bool** | Whether an organization&#39;s own OIDC connection provisioned this member&#39;s account. Such an account is created with no sign-in address, so email is null until one is set. | [optional] [default to false]
**OrganizationMemberId** | Pointer to **NullableString** |  | [optional] 
**PendingWorkspaces** | Pointer to [**[]MemberPendingWorkspacePublic**](MemberPendingWorkspacePublic.md) | The workspaces the invitation in invitation_id grants on acceptance, with the role in each. Empty when there is no invitation. | [optional] 
**Role** | **string** |  | 
**Status** | **string** |  | 
**UpdatedAt** | Pointer to **NullableTime** |  | [optional] 
**UserId** | Pointer to **NullableString** |  | [optional] 
**Workspaces** | Pointer to [**[]MemberWorkspacePlacementPublic**](MemberWorkspacePlacementPublic.md) |  | [optional] 

## Methods

### NewActiveOrganizationMemberPublic

`func NewActiveOrganizationMemberPublic(createdAt time.Time, role string, status string, ) *ActiveOrganizationMemberPublic`

NewActiveOrganizationMemberPublic instantiates a new ActiveOrganizationMemberPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActiveOrganizationMemberPublicWithDefaults

`func NewActiveOrganizationMemberPublicWithDefaults() *ActiveOrganizationMemberPublic`

NewActiveOrganizationMemberPublicWithDefaults instantiates a new ActiveOrganizationMemberPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttribution

`func (o *ActiveOrganizationMemberPublic) GetAttribution() MemberAttributionPublic`

GetAttribution returns the Attribution field if non-nil, zero value otherwise.

### GetAttributionOk

`func (o *ActiveOrganizationMemberPublic) GetAttributionOk() (*MemberAttributionPublic, bool)`

GetAttributionOk returns a tuple with the Attribution field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttribution

`func (o *ActiveOrganizationMemberPublic) SetAttribution(v MemberAttributionPublic)`

SetAttribution sets Attribution field to given value.

### HasAttribution

`func (o *ActiveOrganizationMemberPublic) HasAttribution() bool`

HasAttribution returns a boolean if a field has been set.

### SetAttributionNil

`func (o *ActiveOrganizationMemberPublic) SetAttributionNil(b bool)`

 SetAttributionNil sets the value for Attribution to be an explicit nil

### UnsetAttribution
`func (o *ActiveOrganizationMemberPublic) UnsetAttribution()`

UnsetAttribution ensures that no value is present for Attribution, not even an explicit nil
### GetAttributionUserId

`func (o *ActiveOrganizationMemberPublic) GetAttributionUserId() string`

GetAttributionUserId returns the AttributionUserId field if non-nil, zero value otherwise.

### GetAttributionUserIdOk

`func (o *ActiveOrganizationMemberPublic) GetAttributionUserIdOk() (*string, bool)`

GetAttributionUserIdOk returns a tuple with the AttributionUserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionUserId

`func (o *ActiveOrganizationMemberPublic) SetAttributionUserId(v string)`

SetAttributionUserId sets AttributionUserId field to given value.

### HasAttributionUserId

`func (o *ActiveOrganizationMemberPublic) HasAttributionUserId() bool`

HasAttributionUserId returns a boolean if a field has been set.

### SetAttributionUserIdNil

`func (o *ActiveOrganizationMemberPublic) SetAttributionUserIdNil(b bool)`

 SetAttributionUserIdNil sets the value for AttributionUserId to be an explicit nil

### UnsetAttributionUserId
`func (o *ActiveOrganizationMemberPublic) UnsetAttributionUserId()`

UnsetAttributionUserId ensures that no value is present for AttributionUserId, not even an explicit nil
### GetAvatarFace

`func (o *ActiveOrganizationMemberPublic) GetAvatarFace() int32`

GetAvatarFace returns the AvatarFace field if non-nil, zero value otherwise.

### GetAvatarFaceOk

`func (o *ActiveOrganizationMemberPublic) GetAvatarFaceOk() (*int32, bool)`

GetAvatarFaceOk returns a tuple with the AvatarFace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvatarFace

`func (o *ActiveOrganizationMemberPublic) SetAvatarFace(v int32)`

SetAvatarFace sets AvatarFace field to given value.

### HasAvatarFace

`func (o *ActiveOrganizationMemberPublic) HasAvatarFace() bool`

HasAvatarFace returns a boolean if a field has been set.

### SetAvatarFaceNil

`func (o *ActiveOrganizationMemberPublic) SetAvatarFaceNil(b bool)`

 SetAvatarFaceNil sets the value for AvatarFace to be an explicit nil

### UnsetAvatarFace
`func (o *ActiveOrganizationMemberPublic) UnsetAvatarFace()`

UnsetAvatarFace ensures that no value is present for AvatarFace, not even an explicit nil
### GetCreatedAt

`func (o *ActiveOrganizationMemberPublic) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ActiveOrganizationMemberPublic) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ActiveOrganizationMemberPublic) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetEmail

`func (o *ActiveOrganizationMemberPublic) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ActiveOrganizationMemberPublic) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ActiveOrganizationMemberPublic) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *ActiveOrganizationMemberPublic) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### SetEmailNil

`func (o *ActiveOrganizationMemberPublic) SetEmailNil(b bool)`

 SetEmailNil sets the value for Email to be an explicit nil

### UnsetEmail
`func (o *ActiveOrganizationMemberPublic) UnsetEmail()`

UnsetEmail ensures that no value is present for Email, not even an explicit nil
### GetEndedReason

`func (o *ActiveOrganizationMemberPublic) GetEndedReason() string`

GetEndedReason returns the EndedReason field if non-nil, zero value otherwise.

### GetEndedReasonOk

`func (o *ActiveOrganizationMemberPublic) GetEndedReasonOk() (*string, bool)`

GetEndedReasonOk returns a tuple with the EndedReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndedReason

`func (o *ActiveOrganizationMemberPublic) SetEndedReason(v string)`

SetEndedReason sets EndedReason field to given value.

### HasEndedReason

`func (o *ActiveOrganizationMemberPublic) HasEndedReason() bool`

HasEndedReason returns a boolean if a field has been set.

### SetEndedReasonNil

`func (o *ActiveOrganizationMemberPublic) SetEndedReasonNil(b bool)`

 SetEndedReasonNil sets the value for EndedReason to be an explicit nil

### UnsetEndedReason
`func (o *ActiveOrganizationMemberPublic) UnsetEndedReason()`

UnsetEndedReason ensures that no value is present for EndedReason, not even an explicit nil
### GetFullName

`func (o *ActiveOrganizationMemberPublic) GetFullName() string`

GetFullName returns the FullName field if non-nil, zero value otherwise.

### GetFullNameOk

`func (o *ActiveOrganizationMemberPublic) GetFullNameOk() (*string, bool)`

GetFullNameOk returns a tuple with the FullName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFullName

`func (o *ActiveOrganizationMemberPublic) SetFullName(v string)`

SetFullName sets FullName field to given value.

### HasFullName

`func (o *ActiveOrganizationMemberPublic) HasFullName() bool`

HasFullName returns a boolean if a field has been set.

### SetFullNameNil

`func (o *ActiveOrganizationMemberPublic) SetFullNameNil(b bool)`

 SetFullNameNil sets the value for FullName to be an explicit nil

### UnsetFullName
`func (o *ActiveOrganizationMemberPublic) UnsetFullName()`

UnsetFullName ensures that no value is present for FullName, not even an explicit nil
### GetInvitationExpiresAt

`func (o *ActiveOrganizationMemberPublic) GetInvitationExpiresAt() time.Time`

GetInvitationExpiresAt returns the InvitationExpiresAt field if non-nil, zero value otherwise.

### GetInvitationExpiresAtOk

`func (o *ActiveOrganizationMemberPublic) GetInvitationExpiresAtOk() (*time.Time, bool)`

GetInvitationExpiresAtOk returns a tuple with the InvitationExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationExpiresAt

`func (o *ActiveOrganizationMemberPublic) SetInvitationExpiresAt(v time.Time)`

SetInvitationExpiresAt sets InvitationExpiresAt field to given value.

### HasInvitationExpiresAt

`func (o *ActiveOrganizationMemberPublic) HasInvitationExpiresAt() bool`

HasInvitationExpiresAt returns a boolean if a field has been set.

### SetInvitationExpiresAtNil

`func (o *ActiveOrganizationMemberPublic) SetInvitationExpiresAtNil(b bool)`

 SetInvitationExpiresAtNil sets the value for InvitationExpiresAt to be an explicit nil

### UnsetInvitationExpiresAt
`func (o *ActiveOrganizationMemberPublic) UnsetInvitationExpiresAt()`

UnsetInvitationExpiresAt ensures that no value is present for InvitationExpiresAt, not even an explicit nil
### GetInvitationId

`func (o *ActiveOrganizationMemberPublic) GetInvitationId() string`

GetInvitationId returns the InvitationId field if non-nil, zero value otherwise.

### GetInvitationIdOk

`func (o *ActiveOrganizationMemberPublic) GetInvitationIdOk() (*string, bool)`

GetInvitationIdOk returns a tuple with the InvitationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitationId

`func (o *ActiveOrganizationMemberPublic) SetInvitationId(v string)`

SetInvitationId sets InvitationId field to given value.

### HasInvitationId

`func (o *ActiveOrganizationMemberPublic) HasInvitationId() bool`

HasInvitationId returns a boolean if a field has been set.

### SetInvitationIdNil

`func (o *ActiveOrganizationMemberPublic) SetInvitationIdNil(b bool)`

 SetInvitationIdNil sets the value for InvitationId to be an explicit nil

### UnsetInvitationId
`func (o *ActiveOrganizationMemberPublic) UnsetInvitationId()`

UnsetInvitationId ensures that no value is present for InvitationId, not even an explicit nil
### GetIsSsoAccount

`func (o *ActiveOrganizationMemberPublic) GetIsSsoAccount() bool`

GetIsSsoAccount returns the IsSsoAccount field if non-nil, zero value otherwise.

### GetIsSsoAccountOk

`func (o *ActiveOrganizationMemberPublic) GetIsSsoAccountOk() (*bool, bool)`

GetIsSsoAccountOk returns a tuple with the IsSsoAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSsoAccount

`func (o *ActiveOrganizationMemberPublic) SetIsSsoAccount(v bool)`

SetIsSsoAccount sets IsSsoAccount field to given value.

### HasIsSsoAccount

`func (o *ActiveOrganizationMemberPublic) HasIsSsoAccount() bool`

HasIsSsoAccount returns a boolean if a field has been set.

### GetOrganizationMemberId

`func (o *ActiveOrganizationMemberPublic) GetOrganizationMemberId() string`

GetOrganizationMemberId returns the OrganizationMemberId field if non-nil, zero value otherwise.

### GetOrganizationMemberIdOk

`func (o *ActiveOrganizationMemberPublic) GetOrganizationMemberIdOk() (*string, bool)`

GetOrganizationMemberIdOk returns a tuple with the OrganizationMemberId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationMemberId

`func (o *ActiveOrganizationMemberPublic) SetOrganizationMemberId(v string)`

SetOrganizationMemberId sets OrganizationMemberId field to given value.

### HasOrganizationMemberId

`func (o *ActiveOrganizationMemberPublic) HasOrganizationMemberId() bool`

HasOrganizationMemberId returns a boolean if a field has been set.

### SetOrganizationMemberIdNil

`func (o *ActiveOrganizationMemberPublic) SetOrganizationMemberIdNil(b bool)`

 SetOrganizationMemberIdNil sets the value for OrganizationMemberId to be an explicit nil

### UnsetOrganizationMemberId
`func (o *ActiveOrganizationMemberPublic) UnsetOrganizationMemberId()`

UnsetOrganizationMemberId ensures that no value is present for OrganizationMemberId, not even an explicit nil
### GetPendingWorkspaces

`func (o *ActiveOrganizationMemberPublic) GetPendingWorkspaces() []MemberPendingWorkspacePublic`

GetPendingWorkspaces returns the PendingWorkspaces field if non-nil, zero value otherwise.

### GetPendingWorkspacesOk

`func (o *ActiveOrganizationMemberPublic) GetPendingWorkspacesOk() (*[]MemberPendingWorkspacePublic, bool)`

GetPendingWorkspacesOk returns a tuple with the PendingWorkspaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingWorkspaces

`func (o *ActiveOrganizationMemberPublic) SetPendingWorkspaces(v []MemberPendingWorkspacePublic)`

SetPendingWorkspaces sets PendingWorkspaces field to given value.

### HasPendingWorkspaces

`func (o *ActiveOrganizationMemberPublic) HasPendingWorkspaces() bool`

HasPendingWorkspaces returns a boolean if a field has been set.

### GetRole

`func (o *ActiveOrganizationMemberPublic) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *ActiveOrganizationMemberPublic) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *ActiveOrganizationMemberPublic) SetRole(v string)`

SetRole sets Role field to given value.


### GetStatus

`func (o *ActiveOrganizationMemberPublic) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ActiveOrganizationMemberPublic) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ActiveOrganizationMemberPublic) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetUpdatedAt

`func (o *ActiveOrganizationMemberPublic) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ActiveOrganizationMemberPublic) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ActiveOrganizationMemberPublic) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *ActiveOrganizationMemberPublic) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### SetUpdatedAtNil

`func (o *ActiveOrganizationMemberPublic) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *ActiveOrganizationMemberPublic) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil
### GetUserId

`func (o *ActiveOrganizationMemberPublic) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *ActiveOrganizationMemberPublic) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *ActiveOrganizationMemberPublic) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *ActiveOrganizationMemberPublic) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### SetUserIdNil

`func (o *ActiveOrganizationMemberPublic) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *ActiveOrganizationMemberPublic) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetWorkspaces

`func (o *ActiveOrganizationMemberPublic) GetWorkspaces() []MemberWorkspacePlacementPublic`

GetWorkspaces returns the Workspaces field if non-nil, zero value otherwise.

### GetWorkspacesOk

`func (o *ActiveOrganizationMemberPublic) GetWorkspacesOk() (*[]MemberWorkspacePlacementPublic, bool)`

GetWorkspacesOk returns a tuple with the Workspaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaces

`func (o *ActiveOrganizationMemberPublic) SetWorkspaces(v []MemberWorkspacePlacementPublic)`

SetWorkspaces sets Workspaces field to given value.

### HasWorkspaces

`func (o *ActiveOrganizationMemberPublic) HasWorkspaces() bool`

HasWorkspaces returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


