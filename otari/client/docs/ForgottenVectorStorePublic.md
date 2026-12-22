# ForgottenVectorStorePublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiBase** | **NullableString** |  | 
**CollectionNames** | **[]string** |  | 
**ConnectionId** | **NullableString** |  | 
**CreatedBy** | **NullableString** |  | 
**FileId** | Pointer to **NullableString** |  | [optional] 
**ForgottenAt** | **time.Time** |  | 
**ForgottenBy** | **string** |  | 
**Generations** | Pointer to **[]string** |  | [optional] 
**Id** | **string** |  | 
**Provider** | **string** |  | 
**Reason** | Pointer to [**NullableRemovalGivenUp**](RemovalGivenUp.md) |  | [optional] 
**VectorStoreId** | **string** |  | 
**VectorStoreName** | **NullableString** |  | 
**Visibility** | **string** |  | 
**WorkspaceId** | **string** |  | 

## Methods

### NewForgottenVectorStorePublic

`func NewForgottenVectorStorePublic(apiBase NullableString, collectionNames []string, connectionId NullableString, createdBy NullableString, forgottenAt time.Time, forgottenBy string, id string, provider string, vectorStoreId string, vectorStoreName NullableString, visibility string, workspaceId string, ) *ForgottenVectorStorePublic`

NewForgottenVectorStorePublic instantiates a new ForgottenVectorStorePublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewForgottenVectorStorePublicWithDefaults

`func NewForgottenVectorStorePublicWithDefaults() *ForgottenVectorStorePublic`

NewForgottenVectorStorePublicWithDefaults instantiates a new ForgottenVectorStorePublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiBase

`func (o *ForgottenVectorStorePublic) GetApiBase() string`

GetApiBase returns the ApiBase field if non-nil, zero value otherwise.

### GetApiBaseOk

`func (o *ForgottenVectorStorePublic) GetApiBaseOk() (*string, bool)`

GetApiBaseOk returns a tuple with the ApiBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiBase

`func (o *ForgottenVectorStorePublic) SetApiBase(v string)`

SetApiBase sets ApiBase field to given value.


### SetApiBaseNil

`func (o *ForgottenVectorStorePublic) SetApiBaseNil(b bool)`

 SetApiBaseNil sets the value for ApiBase to be an explicit nil

### UnsetApiBase
`func (o *ForgottenVectorStorePublic) UnsetApiBase()`

UnsetApiBase ensures that no value is present for ApiBase, not even an explicit nil
### GetCollectionNames

`func (o *ForgottenVectorStorePublic) GetCollectionNames() []string`

GetCollectionNames returns the CollectionNames field if non-nil, zero value otherwise.

### GetCollectionNamesOk

`func (o *ForgottenVectorStorePublic) GetCollectionNamesOk() (*[]string, bool)`

GetCollectionNamesOk returns a tuple with the CollectionNames field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectionNames

`func (o *ForgottenVectorStorePublic) SetCollectionNames(v []string)`

SetCollectionNames sets CollectionNames field to given value.


### GetConnectionId

`func (o *ForgottenVectorStorePublic) GetConnectionId() string`

GetConnectionId returns the ConnectionId field if non-nil, zero value otherwise.

### GetConnectionIdOk

`func (o *ForgottenVectorStorePublic) GetConnectionIdOk() (*string, bool)`

GetConnectionIdOk returns a tuple with the ConnectionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionId

`func (o *ForgottenVectorStorePublic) SetConnectionId(v string)`

SetConnectionId sets ConnectionId field to given value.


### SetConnectionIdNil

`func (o *ForgottenVectorStorePublic) SetConnectionIdNil(b bool)`

 SetConnectionIdNil sets the value for ConnectionId to be an explicit nil

### UnsetConnectionId
`func (o *ForgottenVectorStorePublic) UnsetConnectionId()`

UnsetConnectionId ensures that no value is present for ConnectionId, not even an explicit nil
### GetCreatedBy

`func (o *ForgottenVectorStorePublic) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ForgottenVectorStorePublic) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ForgottenVectorStorePublic) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### SetCreatedByNil

`func (o *ForgottenVectorStorePublic) SetCreatedByNil(b bool)`

 SetCreatedByNil sets the value for CreatedBy to be an explicit nil

### UnsetCreatedBy
`func (o *ForgottenVectorStorePublic) UnsetCreatedBy()`

UnsetCreatedBy ensures that no value is present for CreatedBy, not even an explicit nil
### GetFileId

`func (o *ForgottenVectorStorePublic) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *ForgottenVectorStorePublic) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *ForgottenVectorStorePublic) SetFileId(v string)`

SetFileId sets FileId field to given value.

### HasFileId

`func (o *ForgottenVectorStorePublic) HasFileId() bool`

HasFileId returns a boolean if a field has been set.

### SetFileIdNil

`func (o *ForgottenVectorStorePublic) SetFileIdNil(b bool)`

 SetFileIdNil sets the value for FileId to be an explicit nil

### UnsetFileId
`func (o *ForgottenVectorStorePublic) UnsetFileId()`

UnsetFileId ensures that no value is present for FileId, not even an explicit nil
### GetForgottenAt

`func (o *ForgottenVectorStorePublic) GetForgottenAt() time.Time`

GetForgottenAt returns the ForgottenAt field if non-nil, zero value otherwise.

### GetForgottenAtOk

`func (o *ForgottenVectorStorePublic) GetForgottenAtOk() (*time.Time, bool)`

GetForgottenAtOk returns a tuple with the ForgottenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgottenAt

`func (o *ForgottenVectorStorePublic) SetForgottenAt(v time.Time)`

SetForgottenAt sets ForgottenAt field to given value.


### GetForgottenBy

`func (o *ForgottenVectorStorePublic) GetForgottenBy() string`

GetForgottenBy returns the ForgottenBy field if non-nil, zero value otherwise.

### GetForgottenByOk

`func (o *ForgottenVectorStorePublic) GetForgottenByOk() (*string, bool)`

GetForgottenByOk returns a tuple with the ForgottenBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgottenBy

`func (o *ForgottenVectorStorePublic) SetForgottenBy(v string)`

SetForgottenBy sets ForgottenBy field to given value.


### GetGenerations

`func (o *ForgottenVectorStorePublic) GetGenerations() []string`

GetGenerations returns the Generations field if non-nil, zero value otherwise.

### GetGenerationsOk

`func (o *ForgottenVectorStorePublic) GetGenerationsOk() (*[]string, bool)`

GetGenerationsOk returns a tuple with the Generations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGenerations

`func (o *ForgottenVectorStorePublic) SetGenerations(v []string)`

SetGenerations sets Generations field to given value.

### HasGenerations

`func (o *ForgottenVectorStorePublic) HasGenerations() bool`

HasGenerations returns a boolean if a field has been set.

### SetGenerationsNil

`func (o *ForgottenVectorStorePublic) SetGenerationsNil(b bool)`

 SetGenerationsNil sets the value for Generations to be an explicit nil

### UnsetGenerations
`func (o *ForgottenVectorStorePublic) UnsetGenerations()`

UnsetGenerations ensures that no value is present for Generations, not even an explicit nil
### GetId

`func (o *ForgottenVectorStorePublic) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ForgottenVectorStorePublic) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ForgottenVectorStorePublic) SetId(v string)`

SetId sets Id field to given value.


### GetProvider

`func (o *ForgottenVectorStorePublic) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *ForgottenVectorStorePublic) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *ForgottenVectorStorePublic) SetProvider(v string)`

SetProvider sets Provider field to given value.


### GetReason

`func (o *ForgottenVectorStorePublic) GetReason() RemovalGivenUp`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *ForgottenVectorStorePublic) GetReasonOk() (*RemovalGivenUp, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *ForgottenVectorStorePublic) SetReason(v RemovalGivenUp)`

SetReason sets Reason field to given value.

### HasReason

`func (o *ForgottenVectorStorePublic) HasReason() bool`

HasReason returns a boolean if a field has been set.

### SetReasonNil

`func (o *ForgottenVectorStorePublic) SetReasonNil(b bool)`

 SetReasonNil sets the value for Reason to be an explicit nil

### UnsetReason
`func (o *ForgottenVectorStorePublic) UnsetReason()`

UnsetReason ensures that no value is present for Reason, not even an explicit nil
### GetVectorStoreId

`func (o *ForgottenVectorStorePublic) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *ForgottenVectorStorePublic) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *ForgottenVectorStorePublic) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.


### GetVectorStoreName

`func (o *ForgottenVectorStorePublic) GetVectorStoreName() string`

GetVectorStoreName returns the VectorStoreName field if non-nil, zero value otherwise.

### GetVectorStoreNameOk

`func (o *ForgottenVectorStorePublic) GetVectorStoreNameOk() (*string, bool)`

GetVectorStoreNameOk returns a tuple with the VectorStoreName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreName

`func (o *ForgottenVectorStorePublic) SetVectorStoreName(v string)`

SetVectorStoreName sets VectorStoreName field to given value.


### SetVectorStoreNameNil

`func (o *ForgottenVectorStorePublic) SetVectorStoreNameNil(b bool)`

 SetVectorStoreNameNil sets the value for VectorStoreName to be an explicit nil

### UnsetVectorStoreName
`func (o *ForgottenVectorStorePublic) UnsetVectorStoreName()`

UnsetVectorStoreName ensures that no value is present for VectorStoreName, not even an explicit nil
### GetVisibility

`func (o *ForgottenVectorStorePublic) GetVisibility() string`

GetVisibility returns the Visibility field if non-nil, zero value otherwise.

### GetVisibilityOk

`func (o *ForgottenVectorStorePublic) GetVisibilityOk() (*string, bool)`

GetVisibilityOk returns a tuple with the Visibility field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisibility

`func (o *ForgottenVectorStorePublic) SetVisibility(v string)`

SetVisibility sets Visibility field to given value.


### GetWorkspaceId

`func (o *ForgottenVectorStorePublic) GetWorkspaceId() string`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *ForgottenVectorStorePublic) GetWorkspaceIdOk() (*string, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *ForgottenVectorStorePublic) SetWorkspaceId(v string)`

SetWorkspaceId sets WorkspaceId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


