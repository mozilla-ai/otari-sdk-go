# InvitationFactsPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InvitedEmail** | **string** | The address this invitation was sent to. | 
**InviterEmail** | **NullableString** | The address of whoever invited them, where that account is active and has proven it. | 
**InviterName** | **NullableString** | The name of whoever invited them, where their account has one. | 
**OrganizationName** | **string** | The organization they are invited to join. | 
**ProvenDomains** | **[]string** | The email domains this organization has proven. | 
**Role** | **string** | The role they hold in the organization once they join. | 
**WorkspaceNames** | **[]string** | The workspaces they join, A to Z. | 

## Methods

### NewInvitationFactsPublic

`func NewInvitationFactsPublic(invitedEmail string, inviterEmail NullableString, inviterName NullableString, organizationName string, provenDomains []string, role string, workspaceNames []string, ) *InvitationFactsPublic`

NewInvitationFactsPublic instantiates a new InvitationFactsPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvitationFactsPublicWithDefaults

`func NewInvitationFactsPublicWithDefaults() *InvitationFactsPublic`

NewInvitationFactsPublicWithDefaults instantiates a new InvitationFactsPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInvitedEmail

`func (o *InvitationFactsPublic) GetInvitedEmail() string`

GetInvitedEmail returns the InvitedEmail field if non-nil, zero value otherwise.

### GetInvitedEmailOk

`func (o *InvitationFactsPublic) GetInvitedEmailOk() (*string, bool)`

GetInvitedEmailOk returns a tuple with the InvitedEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvitedEmail

`func (o *InvitationFactsPublic) SetInvitedEmail(v string)`

SetInvitedEmail sets InvitedEmail field to given value.


### GetInviterEmail

`func (o *InvitationFactsPublic) GetInviterEmail() string`

GetInviterEmail returns the InviterEmail field if non-nil, zero value otherwise.

### GetInviterEmailOk

`func (o *InvitationFactsPublic) GetInviterEmailOk() (*string, bool)`

GetInviterEmailOk returns a tuple with the InviterEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviterEmail

`func (o *InvitationFactsPublic) SetInviterEmail(v string)`

SetInviterEmail sets InviterEmail field to given value.


### SetInviterEmailNil

`func (o *InvitationFactsPublic) SetInviterEmailNil(b bool)`

 SetInviterEmailNil sets the value for InviterEmail to be an explicit nil

### UnsetInviterEmail
`func (o *InvitationFactsPublic) UnsetInviterEmail()`

UnsetInviterEmail ensures that no value is present for InviterEmail, not even an explicit nil
### GetInviterName

`func (o *InvitationFactsPublic) GetInviterName() string`

GetInviterName returns the InviterName field if non-nil, zero value otherwise.

### GetInviterNameOk

`func (o *InvitationFactsPublic) GetInviterNameOk() (*string, bool)`

GetInviterNameOk returns a tuple with the InviterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviterName

`func (o *InvitationFactsPublic) SetInviterName(v string)`

SetInviterName sets InviterName field to given value.


### SetInviterNameNil

`func (o *InvitationFactsPublic) SetInviterNameNil(b bool)`

 SetInviterNameNil sets the value for InviterName to be an explicit nil

### UnsetInviterName
`func (o *InvitationFactsPublic) UnsetInviterName()`

UnsetInviterName ensures that no value is present for InviterName, not even an explicit nil
### GetOrganizationName

`func (o *InvitationFactsPublic) GetOrganizationName() string`

GetOrganizationName returns the OrganizationName field if non-nil, zero value otherwise.

### GetOrganizationNameOk

`func (o *InvitationFactsPublic) GetOrganizationNameOk() (*string, bool)`

GetOrganizationNameOk returns a tuple with the OrganizationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationName

`func (o *InvitationFactsPublic) SetOrganizationName(v string)`

SetOrganizationName sets OrganizationName field to given value.


### GetProvenDomains

`func (o *InvitationFactsPublic) GetProvenDomains() []string`

GetProvenDomains returns the ProvenDomains field if non-nil, zero value otherwise.

### GetProvenDomainsOk

`func (o *InvitationFactsPublic) GetProvenDomainsOk() (*[]string, bool)`

GetProvenDomainsOk returns a tuple with the ProvenDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvenDomains

`func (o *InvitationFactsPublic) SetProvenDomains(v []string)`

SetProvenDomains sets ProvenDomains field to given value.


### GetRole

`func (o *InvitationFactsPublic) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *InvitationFactsPublic) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *InvitationFactsPublic) SetRole(v string)`

SetRole sets Role field to given value.


### GetWorkspaceNames

`func (o *InvitationFactsPublic) GetWorkspaceNames() []string`

GetWorkspaceNames returns the WorkspaceNames field if non-nil, zero value otherwise.

### GetWorkspaceNamesOk

`func (o *InvitationFactsPublic) GetWorkspaceNamesOk() (*[]string, bool)`

GetWorkspaceNamesOk returns a tuple with the WorkspaceNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceNames

`func (o *InvitationFactsPublic) SetWorkspaceNames(v []string)`

SetWorkspaceNames sets WorkspaceNames field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


