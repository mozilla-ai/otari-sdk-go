# AuditEventPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Action** | **string** | &#39;create&#39;, &#39;update&#39; or &#39;delete&#39;. | 
**Actor** | [**AuditActorPublic**](AuditActorPublic.md) |  | 
**Changes** | [**map[string]AuditChangePublic**](AuditChangePublic.md) | Each audited column the change touched. | 
**Id** | **int32** |  | 
**OccurredAt** | **time.Time** |  | 
**OrganizationId** | **NullableString** | Null for a deployment-wide row. | 
**ResourceId** | **string** | The changed row&#39;s primary key; a composite key is joined with commas. | 
**ResourceType** | **string** | The table the changed row is in, such as &#39;api_keys&#39; or &#39;budgets&#39;. | 
**TraceId** | **NullableString** | The trace of the request that made the change, when traced. | 
**WorkspaceId** | **NullableString** |  | 

## Methods

### NewAuditEventPublic

`func NewAuditEventPublic(action string, actor AuditActorPublic, changes map[string]AuditChangePublic, id int32, occurredAt time.Time, organizationId NullableString, resourceId string, resourceType string, traceId NullableString, workspaceId NullableString, ) *AuditEventPublic`

NewAuditEventPublic instantiates a new AuditEventPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuditEventPublicWithDefaults

`func NewAuditEventPublicWithDefaults() *AuditEventPublic`

NewAuditEventPublicWithDefaults instantiates a new AuditEventPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAction

`func (o *AuditEventPublic) GetAction() string`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *AuditEventPublic) GetActionOk() (*string, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *AuditEventPublic) SetAction(v string)`

SetAction sets Action field to given value.


### GetActor

`func (o *AuditEventPublic) GetActor() AuditActorPublic`

GetActor returns the Actor field if non-nil, zero value otherwise.

### GetActorOk

`func (o *AuditEventPublic) GetActorOk() (*AuditActorPublic, bool)`

GetActorOk returns a tuple with the Actor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActor

`func (o *AuditEventPublic) SetActor(v AuditActorPublic)`

SetActor sets Actor field to given value.


### GetChanges

`func (o *AuditEventPublic) GetChanges() map[string]AuditChangePublic`

GetChanges returns the Changes field if non-nil, zero value otherwise.

### GetChangesOk

`func (o *AuditEventPublic) GetChangesOk() (*map[string]AuditChangePublic, bool)`

GetChangesOk returns a tuple with the Changes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChanges

`func (o *AuditEventPublic) SetChanges(v map[string]AuditChangePublic)`

SetChanges sets Changes field to given value.


### GetId

`func (o *AuditEventPublic) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AuditEventPublic) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AuditEventPublic) SetId(v int32)`

SetId sets Id field to given value.


### GetOccurredAt

`func (o *AuditEventPublic) GetOccurredAt() time.Time`

GetOccurredAt returns the OccurredAt field if non-nil, zero value otherwise.

### GetOccurredAtOk

`func (o *AuditEventPublic) GetOccurredAtOk() (*time.Time, bool)`

GetOccurredAtOk returns a tuple with the OccurredAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOccurredAt

`func (o *AuditEventPublic) SetOccurredAt(v time.Time)`

SetOccurredAt sets OccurredAt field to given value.


### GetOrganizationId

`func (o *AuditEventPublic) GetOrganizationId() string`

GetOrganizationId returns the OrganizationId field if non-nil, zero value otherwise.

### GetOrganizationIdOk

`func (o *AuditEventPublic) GetOrganizationIdOk() (*string, bool)`

GetOrganizationIdOk returns a tuple with the OrganizationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationId

`func (o *AuditEventPublic) SetOrganizationId(v string)`

SetOrganizationId sets OrganizationId field to given value.


### SetOrganizationIdNil

`func (o *AuditEventPublic) SetOrganizationIdNil(b bool)`

 SetOrganizationIdNil sets the value for OrganizationId to be an explicit nil

### UnsetOrganizationId
`func (o *AuditEventPublic) UnsetOrganizationId()`

UnsetOrganizationId ensures that no value is present for OrganizationId, not even an explicit nil
### GetResourceId

`func (o *AuditEventPublic) GetResourceId() string`

GetResourceId returns the ResourceId field if non-nil, zero value otherwise.

### GetResourceIdOk

`func (o *AuditEventPublic) GetResourceIdOk() (*string, bool)`

GetResourceIdOk returns a tuple with the ResourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceId

`func (o *AuditEventPublic) SetResourceId(v string)`

SetResourceId sets ResourceId field to given value.


### GetResourceType

`func (o *AuditEventPublic) GetResourceType() string`

GetResourceType returns the ResourceType field if non-nil, zero value otherwise.

### GetResourceTypeOk

`func (o *AuditEventPublic) GetResourceTypeOk() (*string, bool)`

GetResourceTypeOk returns a tuple with the ResourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResourceType

`func (o *AuditEventPublic) SetResourceType(v string)`

SetResourceType sets ResourceType field to given value.


### GetTraceId

`func (o *AuditEventPublic) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *AuditEventPublic) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *AuditEventPublic) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.


### SetTraceIdNil

`func (o *AuditEventPublic) SetTraceIdNil(b bool)`

 SetTraceIdNil sets the value for TraceId to be an explicit nil

### UnsetTraceId
`func (o *AuditEventPublic) UnsetTraceId()`

UnsetTraceId ensures that no value is present for TraceId, not even an explicit nil
### GetWorkspaceId

`func (o *AuditEventPublic) GetWorkspaceId() string`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *AuditEventPublic) GetWorkspaceIdOk() (*string, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *AuditEventPublic) SetWorkspaceId(v string)`

SetWorkspaceId sets WorkspaceId field to given value.


### SetWorkspaceIdNil

`func (o *AuditEventPublic) SetWorkspaceIdNil(b bool)`

 SetWorkspaceIdNil sets the value for WorkspaceId to be an explicit nil

### UnsetWorkspaceId
`func (o *AuditEventPublic) UnsetWorkspaceId()`

UnsetWorkspaceId ensures that no value is present for WorkspaceId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


