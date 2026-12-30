# VectorDatabaseConnectionWrite

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiBase** | Pointer to **NullableString** | The database&#39;s URL, such as &#x60;https://host:6333&#x60; for Qdrant or &#x60;postgresql://user@host:5432/database&#x60; for PostgreSQL. It must reach public addresses only. The password in a PostgreSQL address is stored as &#x60;api_key&#x60; is, encrypted, and never shown again. Leave it out for pinecone, which has one address; every other provider needs it. | [optional] 
**ApiKey** | Pointer to **NullableString** | The database&#39;s key, if it takes one. For PostgreSQL, the user&#39;s password, which it requires. | [optional] 
**CaCertificate** | Pointer to **NullableString** | PostgreSQL only: the PEM certificates of the authority that signed the database server&#39;s certificate, for one that public authorities do not vouch for, as Amazon RDS and Supabase use. Certificates only, never a private key. They replace the public authorities for this connection. | [optional] 
**DefaultEmbeddingDimension** | Pointer to **NullableInt32** |  | [optional] 
**DefaultEmbeddingModel** | Pointer to **NullableString** |  | [optional] 
**Provider** | **string** | The any-vector provider: qdrant, pinecone, or pgvector where the deployment sets &#x60;vector_store_workspace_postgres_enabled&#x60;. | 
**Region** | Pointer to **NullableString** | Where Otari creates indexes, as cloud/region, for a provider that has regions. Left out, pinecone uses aws/us-east-1. | [optional] 

## Methods

### NewVectorDatabaseConnectionWrite

`func NewVectorDatabaseConnectionWrite(provider string, ) *VectorDatabaseConnectionWrite`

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

### HasApiBase

`func (o *VectorDatabaseConnectionWrite) HasApiBase() bool`

HasApiBase returns a boolean if a field has been set.

### SetApiBaseNil

`func (o *VectorDatabaseConnectionWrite) SetApiBaseNil(b bool)`

 SetApiBaseNil sets the value for ApiBase to be an explicit nil

### UnsetApiBase
`func (o *VectorDatabaseConnectionWrite) UnsetApiBase()`

UnsetApiBase ensures that no value is present for ApiBase, not even an explicit nil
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
### GetCaCertificate

`func (o *VectorDatabaseConnectionWrite) GetCaCertificate() string`

GetCaCertificate returns the CaCertificate field if non-nil, zero value otherwise.

### GetCaCertificateOk

`func (o *VectorDatabaseConnectionWrite) GetCaCertificateOk() (*string, bool)`

GetCaCertificateOk returns a tuple with the CaCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaCertificate

`func (o *VectorDatabaseConnectionWrite) SetCaCertificate(v string)`

SetCaCertificate sets CaCertificate field to given value.

### HasCaCertificate

`func (o *VectorDatabaseConnectionWrite) HasCaCertificate() bool`

HasCaCertificate returns a boolean if a field has been set.

### SetCaCertificateNil

`func (o *VectorDatabaseConnectionWrite) SetCaCertificateNil(b bool)`

 SetCaCertificateNil sets the value for CaCertificate to be an explicit nil

### UnsetCaCertificate
`func (o *VectorDatabaseConnectionWrite) UnsetCaCertificate()`

UnsetCaCertificate ensures that no value is present for CaCertificate, not even an explicit nil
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


### GetRegion

`func (o *VectorDatabaseConnectionWrite) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *VectorDatabaseConnectionWrite) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *VectorDatabaseConnectionWrite) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *VectorDatabaseConnectionWrite) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### SetRegionNil

`func (o *VectorDatabaseConnectionWrite) SetRegionNil(b bool)`

 SetRegionNil sets the value for Region to be an explicit nil

### UnsetRegion
`func (o *VectorDatabaseConnectionWrite) UnsetRegion()`

UnsetRegion ensures that no value is present for Region, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


