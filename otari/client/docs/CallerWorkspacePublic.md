# CallerWorkspacePublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Inherited** | **bool** | True when the caller was not added to this workspace and is a member of it as an owner or admin of the organization. The workspace&#39;s default limit for each person does not apply to them there. | 
**Name** | **string** |  | 
**Role** | **string** | The caller&#39;s role in this workspace. An owner or admin of the organization is at least an admin in every workspace, whatever role they were added with. | 
**WorkspaceId** | **string** |  | 

## Methods

### NewCallerWorkspacePublic

`func NewCallerWorkspacePublic(inherited bool, name string, role string, workspaceId string, ) *CallerWorkspacePublic`

NewCallerWorkspacePublic instantiates a new CallerWorkspacePublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCallerWorkspacePublicWithDefaults

`func NewCallerWorkspacePublicWithDefaults() *CallerWorkspacePublic`

NewCallerWorkspacePublicWithDefaults instantiates a new CallerWorkspacePublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInherited

`func (o *CallerWorkspacePublic) GetInherited() bool`

GetInherited returns the Inherited field if non-nil, zero value otherwise.

### GetInheritedOk

`func (o *CallerWorkspacePublic) GetInheritedOk() (*bool, bool)`

GetInheritedOk returns a tuple with the Inherited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInherited

`func (o *CallerWorkspacePublic) SetInherited(v bool)`

SetInherited sets Inherited field to given value.


### GetName

`func (o *CallerWorkspacePublic) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CallerWorkspacePublic) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CallerWorkspacePublic) SetName(v string)`

SetName sets Name field to given value.


### GetRole

`func (o *CallerWorkspacePublic) GetRole() string`

GetRole returns the Role field if non-nil, zero value otherwise.

### GetRoleOk

`func (o *CallerWorkspacePublic) GetRoleOk() (*string, bool)`

GetRoleOk returns a tuple with the Role field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRole

`func (o *CallerWorkspacePublic) SetRole(v string)`

SetRole sets Role field to given value.


### GetWorkspaceId

`func (o *CallerWorkspacePublic) GetWorkspaceId() string`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *CallerWorkspacePublic) GetWorkspaceIdOk() (*string, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *CallerWorkspacePublic) SetWorkspaceId(v string)`

SetWorkspaceId sets WorkspaceId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


