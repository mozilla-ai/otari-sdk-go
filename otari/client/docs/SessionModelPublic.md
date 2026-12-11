# SessionModelPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Maker** | **NullableString** | The maker&#39;s vendor slug, the prefix of a catalog id (&#x60;deepseek&#x60;, &#x60;moonshotai&#x60;); null where nobody can say who made it. | 
**Model** | **string** | The id its spans named it by; of several spellings, the one with the most tokens. | 
**Name** | **string** | The catalog&#39;s name for the model, or, for a model the catalog does not list, its id without the maker&#39;s prefix. | 

## Methods

### NewSessionModelPublic

`func NewSessionModelPublic(maker NullableString, model string, name string, ) *SessionModelPublic`

NewSessionModelPublic instantiates a new SessionModelPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSessionModelPublicWithDefaults

`func NewSessionModelPublicWithDefaults() *SessionModelPublic`

NewSessionModelPublicWithDefaults instantiates a new SessionModelPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMaker

`func (o *SessionModelPublic) GetMaker() string`

GetMaker returns the Maker field if non-nil, zero value otherwise.

### GetMakerOk

`func (o *SessionModelPublic) GetMakerOk() (*string, bool)`

GetMakerOk returns a tuple with the Maker field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaker

`func (o *SessionModelPublic) SetMaker(v string)`

SetMaker sets Maker field to given value.


### SetMakerNil

`func (o *SessionModelPublic) SetMakerNil(b bool)`

 SetMakerNil sets the value for Maker to be an explicit nil

### UnsetMaker
`func (o *SessionModelPublic) UnsetMaker()`

UnsetMaker ensures that no value is present for Maker, not even an explicit nil
### GetModel

`func (o *SessionModelPublic) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *SessionModelPublic) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *SessionModelPublic) SetModel(v string)`

SetModel sets Model field to given value.


### GetName

`func (o *SessionModelPublic) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SessionModelPublic) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SessionModelPublic) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


