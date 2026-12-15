# VectorDatabaseConnectionWrite

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiBase** | **string** | The database&#39;s URL. It must reach public addresses only. | 
**ApiKey** | Pointer to **NullableString** | The database&#39;s key, if it takes one. | [optional] 
**DefaultEmbeddingDimension** | Pointer to **NullableInt32** |  | [optional] 
**DefaultEmbeddingModel** | Pointer to **NullableString** |  | [optional] 
**Provider** | **string** | The any-vector provider, such as qdrant. | 

## Methods

### NewVectorDatabaseConnectionWrite

`func NewVectorDatabaseConnectionWrite(apiBase string, provider string, ) *VectorDatabaseConnectionWrite`

NewVectorDatabaseConnectionWrite instantiates a new VectorDatabaseConnectionWrite object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorDatabaseConnectionWriteWithDefaults

`func NewVectorDatabaseConnectionWriteWithDefaults() *VectorDatabaseConnectionWrite`

NewVectorDatabaseConnectionWriteWithDefaults instantiates a new VectorDatabaseConnectionWrite object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiBase

`func (o *VectorDatabaseConnectionWrite) GetApiBase() string`

GetApiBase returns the ApiBase field if non-nil, zero value otherwise.

### GetApiBaseOk

`func (o *VectorDatabaseConnectionWrite) GetApiBaseOk() (*string, bool)`

GetApiBaseOk returns a tuple with the ApiBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiBase

`func (o *VectorDatabaseConnectionWrite) SetApiBase(v string)`

SetApiBase sets ApiBase field to given value.


### GetApiKey

`func (o *VectorDatabaseConnectionWrite) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *VectorDatabaseConnectionWrite) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *VectorDatabaseConnectionWrite) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *VectorDatabaseConnectionWrite) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### SetApiKeyNil

`func (o *VectorDatabaseConnectionWrite) SetApiKeyNil(b bool)`

 SetApiKeyNil sets the value for ApiKey to be an explicit nil

### UnsetApiKey
`func (o *VectorDatabaseConnectionWrite) UnsetApiKey()`

UnsetApiKey ensures that no value is present for ApiKey, not even an explicit nil
### GetDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionWrite) GetDefaultEmbeddingDimension() int32`

GetDefaultEmbeddingDimension returns the DefaultEmbeddingDimension field if non-nil, zero value otherwise.

### GetDefaultEmbeddingDimensionOk

`func (o *VectorDatabaseConnectionWrite) GetDefaultEmbeddingDimensionOk() (*int32, bool)`

GetDefaultEmbeddingDimensionOk returns a tuple with the DefaultEmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionWrite) SetDefaultEmbeddingDimension(v int32)`

SetDefaultEmbeddingDimension sets DefaultEmbeddingDimension field to given value.

### HasDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionWrite) HasDefaultEmbeddingDimension() bool`

HasDefaultEmbeddingDimension returns a boolean if a field has been set.

### SetDefaultEmbeddingDimensionNil

`func (o *VectorDatabaseConnectionWrite) SetDefaultEmbeddingDimensionNil(b bool)`

 SetDefaultEmbeddingDimensionNil sets the value for DefaultEmbeddingDimension to be an explicit nil

### UnsetDefaultEmbeddingDimension
`func (o *VectorDatabaseConnectionWrite) UnsetDefaultEmbeddingDimension()`

UnsetDefaultEmbeddingDimension ensures that no value is present for DefaultEmbeddingDimension, not even an explicit nil
### GetDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionWrite) GetDefaultEmbeddingModel() string`

GetDefaultEmbeddingModel returns the DefaultEmbeddingModel field if non-nil, zero value otherwise.

### GetDefaultEmbeddingModelOk

`func (o *VectorDatabaseConnectionWrite) GetDefaultEmbeddingModelOk() (*string, bool)`

GetDefaultEmbeddingModelOk returns a tuple with the DefaultEmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionWrite) SetDefaultEmbeddingModel(v string)`

SetDefaultEmbeddingModel sets DefaultEmbeddingModel field to given value.

### HasDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionWrite) HasDefaultEmbeddingModel() bool`

HasDefaultEmbeddingModel returns a boolean if a field has been set.

### SetDefaultEmbeddingModelNil

`func (o *VectorDatabaseConnectionWrite) SetDefaultEmbeddingModelNil(b bool)`

 SetDefaultEmbeddingModelNil sets the value for DefaultEmbeddingModel to be an explicit nil

### UnsetDefaultEmbeddingModel
`func (o *VectorDatabaseConnectionWrite) UnsetDefaultEmbeddingModel()`

UnsetDefaultEmbeddingModel ensures that no value is present for DefaultEmbeddingModel, not even an explicit nil
### GetProvider

`func (o *VectorDatabaseConnectionWrite) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *VectorDatabaseConnectionWrite) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *VectorDatabaseConnectionWrite) SetProvider(v string)`

SetProvider sets Provider field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


