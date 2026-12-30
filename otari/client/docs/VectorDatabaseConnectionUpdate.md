# VectorDatabaseConnectionUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiBase** | Pointer to **NullableString** |  | [optional] 
**ApiKey** | Pointer to **NullableString** |  | [optional] 
**CaCertificate** | Pointer to **NullableString** | PostgreSQL only: the PEM certificates of the authority that signed the database server&#39;s certificate, for one that public authorities do not vouch for, as Amazon RDS and Supabase use. Certificates only, never a private key. They replace the public authorities for this connection. | [optional] 
**DefaultEmbeddingDimension** | Pointer to **NullableInt32** |  | [optional] 
**DefaultEmbeddingModel** | Pointer to **NullableString** |  | [optional] 
**Provider** | Pointer to **NullableString** |  | [optional] 
**Region** | Pointer to **NullableString** | Applies to indexes created from now on. | [optional] 

## Methods

### NewVectorDatabaseConnectionUpdate

`func NewVectorDatabaseConnectionUpdate() *VectorDatabaseConnectionUpdate`

NewVectorDatabaseConnectionUpdate instantiates a new VectorDatabaseConnectionUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorDatabaseConnectionUpdateWithDefaults

`func NewVectorDatabaseConnectionUpdateWithDefaults() *VectorDatabaseConnectionUpdate`

NewVectorDatabaseConnectionUpdateWithDefaults instantiates a new VectorDatabaseConnectionUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiBase

`func (o *VectorDatabaseConnectionUpdate) GetApiBase() string`

GetApiBase returns the ApiBase field if non-nil, zero value otherwise.

### GetApiBaseOk

`func (o *VectorDatabaseConnectionUpdate) GetApiBaseOk() (*string, bool)`

GetApiBaseOk returns a tuple with the ApiBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiBase

`func (o *VectorDatabaseConnectionUpdate) SetApiBase(v string)`

SetApiBase sets ApiBase field to given value.

### HasApiBase

`func (o *VectorDatabaseConnectionUpdate) HasApiBase() bool`

HasApiBase returns a boolean if a field has been set.

### SetApiBaseNil

`func (o *VectorDatabaseConnectionUpdate) SetApiBaseNil(b bool)`

 SetApiBaseNil sets the value for ApiBase to be an explicit nil

### UnsetApiBase
`func (o *VectorDatabaseConnectionUpdate) UnsetApiBase()`

UnsetApiBase ensures that no value is present for ApiBase, not even an explicit nil
### GetApiKey

`func (o *VectorDatabaseConnectionUpdate) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *VectorDatabaseConnectionUpdate) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *VectorDatabaseConnectionUpdate) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.

### HasApiKey

`func (o *VectorDatabaseConnectionUpdate) HasApiKey() bool`

HasApiKey returns a boolean if a field has been set.

### SetApiKeyNil

`func (o *VectorDatabaseConnectionUpdate) SetApiKeyNil(b bool)`

 SetApiKeyNil sets the value for ApiKey to be an explicit nil

### UnsetApiKey
`func (o *VectorDatabaseConnectionUpdate) UnsetApiKey()`

UnsetApiKey ensures that no value is present for ApiKey, not even an explicit nil
### GetCaCertificate

`func (o *VectorDatabaseConnectionUpdate) GetCaCertificate() string`

GetCaCertificate returns the CaCertificate field if non-nil, zero value otherwise.

### GetCaCertificateOk

`func (o *VectorDatabaseConnectionUpdate) GetCaCertificateOk() (*string, bool)`

GetCaCertificateOk returns a tuple with the CaCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaCertificate

`func (o *VectorDatabaseConnectionUpdate) SetCaCertificate(v string)`

SetCaCertificate sets CaCertificate field to given value.

### HasCaCertificate

`func (o *VectorDatabaseConnectionUpdate) HasCaCertificate() bool`

HasCaCertificate returns a boolean if a field has been set.

### SetCaCertificateNil

`func (o *VectorDatabaseConnectionUpdate) SetCaCertificateNil(b bool)`

 SetCaCertificateNil sets the value for CaCertificate to be an explicit nil

### UnsetCaCertificate
`func (o *VectorDatabaseConnectionUpdate) UnsetCaCertificate()`

UnsetCaCertificate ensures that no value is present for CaCertificate, not even an explicit nil
### GetDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionUpdate) GetDefaultEmbeddingDimension() int32`

GetDefaultEmbeddingDimension returns the DefaultEmbeddingDimension field if non-nil, zero value otherwise.

### GetDefaultEmbeddingDimensionOk

`func (o *VectorDatabaseConnectionUpdate) GetDefaultEmbeddingDimensionOk() (*int32, bool)`

GetDefaultEmbeddingDimensionOk returns a tuple with the DefaultEmbeddingDimension field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionUpdate) SetDefaultEmbeddingDimension(v int32)`

SetDefaultEmbeddingDimension sets DefaultEmbeddingDimension field to given value.

### HasDefaultEmbeddingDimension

`func (o *VectorDatabaseConnectionUpdate) HasDefaultEmbeddingDimension() bool`

HasDefaultEmbeddingDimension returns a boolean if a field has been set.

### SetDefaultEmbeddingDimensionNil

`func (o *VectorDatabaseConnectionUpdate) SetDefaultEmbeddingDimensionNil(b bool)`

 SetDefaultEmbeddingDimensionNil sets the value for DefaultEmbeddingDimension to be an explicit nil

### UnsetDefaultEmbeddingDimension
`func (o *VectorDatabaseConnectionUpdate) UnsetDefaultEmbeddingDimension()`

UnsetDefaultEmbeddingDimension ensures that no value is present for DefaultEmbeddingDimension, not even an explicit nil
### GetDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionUpdate) GetDefaultEmbeddingModel() string`

GetDefaultEmbeddingModel returns the DefaultEmbeddingModel field if non-nil, zero value otherwise.

### GetDefaultEmbeddingModelOk

`func (o *VectorDatabaseConnectionUpdate) GetDefaultEmbeddingModelOk() (*string, bool)`

GetDefaultEmbeddingModelOk returns a tuple with the DefaultEmbeddingModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionUpdate) SetDefaultEmbeddingModel(v string)`

SetDefaultEmbeddingModel sets DefaultEmbeddingModel field to given value.

### HasDefaultEmbeddingModel

`func (o *VectorDatabaseConnectionUpdate) HasDefaultEmbeddingModel() bool`

HasDefaultEmbeddingModel returns a boolean if a field has been set.

### SetDefaultEmbeddingModelNil

`func (o *VectorDatabaseConnectionUpdate) SetDefaultEmbeddingModelNil(b bool)`

 SetDefaultEmbeddingModelNil sets the value for DefaultEmbeddingModel to be an explicit nil

### UnsetDefaultEmbeddingModel
`func (o *VectorDatabaseConnectionUpdate) UnsetDefaultEmbeddingModel()`

UnsetDefaultEmbeddingModel ensures that no value is present for DefaultEmbeddingModel, not even an explicit nil
### GetProvider

`func (o *VectorDatabaseConnectionUpdate) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *VectorDatabaseConnectionUpdate) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *VectorDatabaseConnectionUpdate) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *VectorDatabaseConnectionUpdate) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### SetProviderNil

`func (o *VectorDatabaseConnectionUpdate) SetProviderNil(b bool)`

 SetProviderNil sets the value for Provider to be an explicit nil

### UnsetProvider
`func (o *VectorDatabaseConnectionUpdate) UnsetProvider()`

UnsetProvider ensures that no value is present for Provider, not even an explicit nil
### GetRegion

`func (o *VectorDatabaseConnectionUpdate) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *VectorDatabaseConnectionUpdate) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *VectorDatabaseConnectionUpdate) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *VectorDatabaseConnectionUpdate) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *VectorDatabaseConnectionUpdate) SetRegionNil(b bool)`

 SetRegionNil sets the value for Region to be an explicit nil

### UnsetRegion
`func (o *VectorDatabaseConnectionUpdate) UnsetRegion()`

UnsetRegion ensures that no value is present for Region, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


