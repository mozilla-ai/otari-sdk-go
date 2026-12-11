# MRBetaWebSearchResultBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EncryptedContent** | **string** |  | 
**PageAge** | Pointer to **NullableString** | Filter to a single event type or metric name (e.g. &#39;tool_result&#39;, &#39;claude_code.commit.count&#39;) | [optional] 
**Title** | **string** |  | 
**Type** | **string** |  | 
**Url** | **string** |  | 

## Methods

### NewMRBetaWebSearchResultBlock

`func NewMRBetaWebSearchResultBlock(encryptedContent string, title string, type_ string, url string, ) *MRBetaWebSearchResultBlock`

NewMRBetaWebSearchResultBlock instantiates a new MRBetaWebSearchResultBlock object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMRBetaWebSearchResultBlockWithDefaults

`func NewMRBetaWebSearchResultBlockWithDefaults() *MRBetaWebSearchResultBlock`

NewMRBetaWebSearchResultBlockWithDefaults instantiates a new MRBetaWebSearchResultBlock object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEncryptedContent

`func (o *MRBetaWebSearchResultBlock) GetEncryptedContent() string`

GetEncryptedContent returns the EncryptedContent field if non-nil, zero value otherwise.

### GetEncryptedContentOk

`func (o *MRBetaWebSearchResultBlock) GetEncryptedContentOk() (*string, bool)`

GetEncryptedContentOk returns a tuple with the EncryptedContent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncryptedContent

`func (o *MRBetaWebSearchResultBlock) SetEncryptedContent(v string)`

SetEncryptedContent sets EncryptedContent field to given value.


### GetPageAge

`func (o *MRBetaWebSearchResultBlock) GetPageAge() string`

GetPageAge returns the PageAge field if non-nil, zero value otherwise.

### GetPageAgeOk

`func (o *MRBetaWebSearchResultBlock) GetPageAgeOk() (*string, bool)`

GetPageAgeOk returns a tuple with the PageAge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageAge

`func (o *MRBetaWebSearchResultBlock) SetPageAge(v string)`

SetPageAge sets PageAge field to given value.

### HasPageAge

`func (o *MRBetaWebSearchResultBlock) HasPageAge() bool`

HasPageAge returns a boolean if a field has been set.

### SetPageAgeNil

`func (o *MRBetaWebSearchResultBlock) SetPageAgeNil(b bool)`

 SetPageAgeNil sets the value for PageAge to be an explicit nil

### UnsetPageAge
`func (o *MRBetaWebSearchResultBlock) UnsetPageAge()`

UnsetPageAge ensures that no value is present for PageAge, not even an explicit nil
### GetTitle

`func (o *MRBetaWebSearchResultBlock) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MRBetaWebSearchResultBlock) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MRBetaWebSearchResultBlock) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetType

`func (o *MRBetaWebSearchResultBlock) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MRBetaWebSearchResultBlock) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MRBetaWebSearchResultBlock) SetType(v string)`

SetType sets Type field to given value.


### GetUrl

`func (o *MRBetaWebSearchResultBlock) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *MRBetaWebSearchResultBlock) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *MRBetaWebSearchResultBlock) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


