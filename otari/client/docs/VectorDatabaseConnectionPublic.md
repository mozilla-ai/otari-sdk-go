# VectorDatabaseConnectionPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiBase** | **string** |  | 
**CreatedAt** | **time.Time** |  | 
**DefaultEmbeddingDimension** | **NullableInt32** |  | 
**DefaultEmbeddingModel** | **NullableString** |  | 
**HasApiKey** | **bool** |  | 
**HasCaCertificate** | **bool** |  | 
**Id** | **string** |  | 
**Last4** | **NullableString** |  | 
**LastProbe** | [**ConnectionProbe**](ConnectionProbe.md) |  | 
**Notice** | Pointer to **NullableString** | What still depends on the settings a change just replaced. Null anywhere else. | [optional] 
**Provider** | **string** |  | 
**Region** | **NullableString** |  | 
**UpdatedAt** | **time.Time** |  | 
**WorkspaceId** | **string** |  | 

## Methods

### NewVectorDatabaseConnectionPublic

`func NewVectorDatabaseConnectionPublic(apiBase string, createdAt time.Time, defaultEmbeddingDimension NullableInt32, defaultEmbeddingModel NullableString, hasApiKey bool, hasCaCertificate bool, id string, last4 NullableString, lastProbe ConnectionProbe, provider string, region NullableString, updatedAt time.Time, workspaceId string, ) *VectorDatabaseConnectionPublic`

NewVectorDatabaseConnectionPublic instantiates a new VectorDatabaseConnectionPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorDatabaseConnectionPublicWithDefaults

`func NewVectorDatabaseConnectionPublicWithDefaults() *VectorDatabaseConnectionPublic`

NewVectorDatabaseConnectionPublicWithDefaults instantiates a new VectorDatabaseConnectionPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiBase

`func (o *VectorDatabaseConnectionPublic) GetApiBase() string`

GetApiBase returns the ApiBase field if non-nil, zero value otherwise.

### GetApiBaseOk

`func (o *VectorDatabaseConnectionPublic) GetApiBaseOk() (*string, bool)`

GetApiBaseOk returns a tuple with the ApiBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiBase

`func (o *VectorDatabaseConnectionPublic) SetApiBase(v string)`

SetApiBase sets ApiBase field to given value.


### GetCreatedAt

`func (o *VectorDatabaseConnectionPublic) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *VectorDatabaseConnectionPublic) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *VectorDatabaseConnectionPublic) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionPublic) GetDefaultEmbeddingDimension() int32`

GetDefaultEmbeddingDimension returns the DefaultEmbeddingDimension field if non-nil, zero value otherwise.

### GetDefaultEmbeddingDimensionOk

`func (o *VectorDatabaseConnectionPublic) GetDefaultEmbeddingDimensionOk() (*int32, bool)`

GetDefaultEmbeddingDimensionOk returns a tuple with the DefaultEmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionPublic) SetDefaultEmbeddingDimension(v int32)`

SetDefaultEmbeddingDimension sets DefaultEmbeddingDimension field to given value.


### SetDefaultEmbeddingDimensionNil

`func (o *VectorDatabaseConnectionPublic) SetDefaultEmbeddingDimensionNil(b bool)`

 SetDefaultEmbeddingDimensionNil sets the value for DefaultEmbeddingDimension to be an explicit nil

### UnsetDefaultEmbeddingDimension
`func (o *VectorDatabaseConnectionPublic) UnsetDefaultEmbeddingDimension()`

UnsetDefaultEmbeddingDimension ensures that no value is present for DefaultEmbeddingDimension, not even an explicit nil
### GetDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionPublic) GetDefaultEmbeddingModel() string`

GetDefaultEmbeddingModel returns the DefaultEmbeddingModel field if non-nil, zero value otherwise.

### GetDefaultEmbeddingModelOk

`func (o *VectorDatabaseConnectionPublic) GetDefaultEmbeddingModelOk() (*string, bool)`

GetDefaultEmbeddingModelOk returns a tuple with the DefaultEmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionPublic) SetDefaultEmbeddingModel(v string)`

SetDefaultEmbeddingModel sets DefaultEmbeddingModel field to given value.


### SetDefaultEmbeddingModelNil

`func (o *VectorDatabaseConnectionPublic) SetDefaultEmbeddingModelNil(b bool)`

 SetDefaultEmbeddingModelNil sets the value for DefaultEmbeddingModel to be an explicit nil

### UnsetDefaultEmbeddingModel
`func (o *VectorDatabaseConnectionPublic) UnsetDefaultEmbeddingModel()`

UnsetDefaultEmbeddingModel ensures that no value is present for DefaultEmbeddingModel, not even an explicit nil
### GetHasApiKey

`func (o *VectorDatabaseConnectionPublic) GetHasApiKey() bool`

GetHasApiKey returns the HasApiKey field if non-nil, zero value otherwise.

### GetHasApiKeyOk

`func (o *VectorDatabaseConnectionPublic) GetHasApiKeyOk() (*bool, bool)`

GetHasApiKeyOk returns a tuple with the HasApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasApiKey

`func (o *VectorDatabaseConnectionPublic) SetHasApiKey(v bool)`

SetHasApiKey sets HasApiKey field to given value.


### GetHasCaCertificate

`func (o *VectorDatabaseConnectionPublic) GetHasCaCertificate() bool`

GetHasCaCertificate returns the HasCaCertificate field if non-nil, zero value otherwise.

### GetHasCaCertificateOk

`func (o *VectorDatabaseConnectionPublic) GetHasCaCertificateOk() (*bool, bool)`

GetHasCaCertificateOk returns a tuple with the HasCaCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasCaCertificate

`func (o *VectorDatabaseConnectionPublic) SetHasCaCertificate(v bool)`

SetHasCaCertificate sets HasCaCertificate field to given value.


### GetId

`func (o *VectorDatabaseConnectionPublic) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VectorDatabaseConnectionPublic) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VectorDatabaseConnectionPublic) SetId(v string)`

SetId sets Id field to given value.


### GetLast4

`func (o *VectorDatabaseConnectionPublic) GetLast4() string`

GetLast4 returns the Last4 field if non-nil, zero value otherwise.

### GetLast4Ok

`func (o *VectorDatabaseConnectionPublic) GetLast4Ok() (*string, bool)`

GetLast4Ok returns a tuple with the Last4 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLast4

`func (o *VectorDatabaseConnectionPublic) SetLast4(v string)`

SetLast4 sets Last4 field to given value.


### SetLast4Nil

`func (o *VectorDatabaseConnectionPublic) SetLast4Nil(b bool)`

 SetLast4Nil sets the value for Last4 to be an explicit nil

### UnsetLast4
`func (o *VectorDatabaseConnectionPublic) UnsetLast4()`

UnsetLast4 ensures that no value is present for Last4, not even an explicit nil
### GetLastProbe

`func (o *VectorDatabaseConnectionPublic) GetLastProbe() ConnectionProbe`

GetLastProbe returns the LastProbe field if non-nil, zero value otherwise.

### GetLastProbeOk

`func (o *VectorDatabaseConnectionPublic) GetLastProbeOk() (*ConnectionProbe, bool)`

GetLastProbeOk returns a tuple with the LastProbe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastProbe

`func (o *VectorDatabaseConnectionPublic) SetLastProbe(v ConnectionProbe)`

SetLastProbe sets LastProbe field to given value.


### GetNotice

`func (o *VectorDatabaseConnectionPublic) GetNotice() string`

GetNotice returns the Notice field if non-nil, zero value otherwise.

### GetNoticeOk

`func (o *VectorDatabaseConnectionPublic) GetNoticeOk() (*string, bool)`

GetNoticeOk returns a tuple with the Notice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotice

`func (o *VectorDatabaseConnectionPublic) SetNotice(v string)`

SetNotice sets Notice field to given value.

### HasNotice

`func (o *VectorDatabaseConnectionPublic) HasNotice() bool`

HasNotice returns a boolean if a field has been set.

### SetNoticeNil

`func (o *VectorDatabaseConnectionPublic) SetNoticeNil(b bool)`

 SetNoticeNil sets the value for Notice to be an explicit nil

### UnsetNotice
`func (o *VectorDatabaseConnectionPublic) UnsetNotice()`

UnsetNotice ensures that no value is present for Notice, not even an explicit nil
### GetProvider

`func (o *VectorDatabaseConnectionPublic) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *VectorDatabaseConnectionPublic) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *VectorDatabaseConnectionPublic) SetProvider(v string)`

SetProvider sets Provider field to given value.


### GetRegion

`func (o *VectorDatabaseConnectionPublic) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *VectorDatabaseConnectionPublic) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *VectorDatabaseConnectionPublic) SetRegion(v string)`

SetRegion sets Region field to given value.


### SetRegionNil

`func (o *VectorDatabaseConnectionPublic) SetRegionNil(b bool)`

 SetRegionNil sets the value for Region to be an explicit nil

### UnsetRegion
`func (o *VectorDatabaseConnectionPublic) UnsetRegion()`

UnsetRegion ensures that no value is present for Region, not even an explicit nil
### GetUpdatedAt

`func (o *VectorDatabaseConnectionPublic) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *VectorDatabaseConnectionPublic) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *VectorDatabaseConnectionPublic) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetWorkspaceId

`func (o *VectorDatabaseConnectionPublic) GetWorkspaceId() string`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *VectorDatabaseConnectionPublic) GetWorkspaceIdOk() (*string, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *VectorDatabaseConnectionPublic) SetWorkspaceId(v string)`

SetWorkspaceId sets WorkspaceId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


