# VectorStoreSearchResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**map[string]AttributesValue**](AttributesValue.md) |  | 
**Content** | [**[]VectorStoreSearchContent**](VectorStoreSearchContent.md) |  | 
**FileId** | **string** |  | 
**Filename** | **string** |  | 
**Score** | **float32** | Higher is better, between 0 and 1. Hybrid scores are a rank fusion&#39;s. | 

## Methods

### NewVectorStoreSearchResult

`func NewVectorStoreSearchResult(attributes map[string]AttributesValue, content []VectorStoreSearchContent, fileId string, filename string, score float32, ) *VectorStoreSearchResult`

NewVectorStoreSearchResult instantiates a new VectorStoreSearchResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreSearchResultWithDefaults

`func NewVectorStoreSearchResultWithDefaults() *VectorStoreSearchResult`

NewVectorStoreSearchResultWithDefaults instantiates a new VectorStoreSearchResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *VectorStoreSearchResult) GetAttributes() map[string]AttributesValue`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *VectorStoreSearchResult) GetAttributesOk() (*map[string]AttributesValue, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *VectorStoreSearchResult) SetAttributes(v map[string]AttributesValue)`

SetAttributes sets Attributes field to given value.


### SetAttributesNil

`func (o *VectorStoreSearchResult) SetAttributesNil(b bool)`

 SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes
`func (o *VectorStoreSearchResult) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil
### GetContent

`func (o *VectorStoreSearchResult) GetContent() []VectorStoreSearchContent`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *VectorStoreSearchResult) GetContentOk() (*[]VectorStoreSearchContent, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *VectorStoreSearchResult) SetContent(v []VectorStoreSearchContent)`

SetContent sets Content field to given value.


### GetFileId

`func (o *VectorStoreSearchResult) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *VectorStoreSearchResult) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *VectorStoreSearchResult) SetFileId(v string)`

SetFileId sets FileId field to given value.


### GetFilename

`func (o *VectorStoreSearchResult) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *VectorStoreSearchResult) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *VectorStoreSearchResult) SetFilename(v string)`

SetFilename sets Filename field to given value.


### GetScore

`func (o *VectorStoreSearchResult) GetScore() float32`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *VectorStoreSearchResult) GetScoreOk() (*float32, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *VectorStoreSearchResult) SetScore(v float32)`

SetScore sets Score field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


