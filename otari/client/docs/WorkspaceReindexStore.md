# WorkspaceReindexStore

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Estimate** | [**NullableStoreMoveSize**](StoreMoveSize.md) | What moving it would take. Only in an estimate, and only for a store still to move. | 
**From** | [**EmbeddingSettings**](EmbeddingSettings.md) | What the store uses now. | 
**Name** | **NullableString** |  | 
**Reindex** | [**NullableLastReindex**](LastReindex.md) |  | 
**Standing** | **string** |  | 
**VectorStoreId** | **string** |  | 

## Methods

### NewWorkspaceReindexStore

`func NewWorkspaceReindexStore(estimate NullableStoreMoveSize, from EmbeddingSettings, name NullableString, reindex NullableLastReindex, standing string, vectorStoreId string, ) *WorkspaceReindexStore`

NewWorkspaceReindexStore instantiates a new WorkspaceReindexStore object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkspaceReindexStoreWithDefaults

`func NewWorkspaceReindexStoreWithDefaults() *WorkspaceReindexStore`

NewWorkspaceReindexStoreWithDefaults instantiates a new WorkspaceReindexStore object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEstimate

`func (o *WorkspaceReindexStore) GetEstimate() StoreMoveSize`

GetEstimate returns the Estimate field if non-nil, zero value otherwise.

### GetEstimateOk

`func (o *WorkspaceReindexStore) GetEstimateOk() (*StoreMoveSize, bool)`

GetEstimateOk returns a tuple with the Estimate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimate

`func (o *WorkspaceReindexStore) SetEstimate(v StoreMoveSize)`

SetEstimate sets Estimate field to given value.


### SetEstimateNil

`func (o *WorkspaceReindexStore) SetEstimateNil(b bool)`

 SetEstimateNil sets the value for Estimate to be an explicit nil

### UnsetEstimate
`func (o *WorkspaceReindexStore) UnsetEstimate()`

UnsetEstimate ensures that no value is present for Estimate, not even an explicit nil
### GetFrom

`func (o *WorkspaceReindexStore) GetFrom() EmbeddingSettings`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *WorkspaceReindexStore) GetFromOk() (*EmbeddingSettings, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *WorkspaceReindexStore) SetFrom(v EmbeddingSettings)`

SetFrom sets From field to given value.


### GetName

`func (o *WorkspaceReindexStore) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WorkspaceReindexStore) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WorkspaceReindexStore) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *WorkspaceReindexStore) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *WorkspaceReindexStore) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetReindex

`func (o *WorkspaceReindexStore) GetReindex() LastReindex`

GetReindex returns the Reindex field if non-nil, zero value otherwise.

### GetReindexOk

`func (o *WorkspaceReindexStore) GetReindexOk() (*LastReindex, bool)`

GetReindexOk returns a tuple with the Reindex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReindex

`func (o *WorkspaceReindexStore) SetReindex(v LastReindex)`

SetReindex sets Reindex field to given value.


### SetReindexNil

`func (o *WorkspaceReindexStore) SetReindexNil(b bool)`

 SetReindexNil sets the value for Reindex to be an explicit nil

### UnsetReindex
`func (o *WorkspaceReindexStore) UnsetReindex()`

UnsetReindex ensures that no value is present for Reindex, not even an explicit nil
### GetStanding

`func (o *WorkspaceReindexStore) GetStanding() string`

GetStanding returns the Standing field if non-nil, zero value otherwise.

### GetStandingOk

`func (o *WorkspaceReindexStore) GetStandingOk() (*string, bool)`

GetStandingOk returns a tuple with the Standing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStanding

`func (o *WorkspaceReindexStore) SetStanding(v string)`

SetStanding sets Standing field to given value.


### GetVectorStoreId

`func (o *WorkspaceReindexStore) GetVectorStoreId() string`

GetVectorStoreId returns the VectorStoreId field if non-nil, zero value otherwise.

### GetVectorStoreIdOk

`func (o *WorkspaceReindexStore) GetVectorStoreIdOk() (*string, bool)`

GetVectorStoreIdOk returns a tuple with the VectorStoreId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVectorStoreId

`func (o *WorkspaceReindexStore) SetVectorStoreId(v string)`

SetVectorStoreId sets VectorStoreId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


