# ComparisonFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | **string** | The file attribute to compare. | 
**Type** | Pointer to **string** | Only eq and in are supported; the others are refused with 400. | [optional] [default to "eq"]
**Value** | [**Value**](Value.md) |  | 

## Methods

### NewComparisonFilter

`func NewComparisonFilter(key string, value Value, ) *ComparisonFilter`

NewComparisonFilter instantiates a new ComparisonFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewComparisonFilterWithDefaults

`func NewComparisonFilterWithDefaults() *ComparisonFilter`

NewComparisonFilterWithDefaults instantiates a new ComparisonFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *ComparisonFilter) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ComparisonFilter) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ComparisonFilter) SetKey(v string)`

SetKey sets Key field to given value.


### GetType

`func (o *ComparisonFilter) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ComparisonFilter) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ComparisonFilter) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ComparisonFilter) HasType() bool`

HasType returns a boolean if a field has been set.

### GetValue

`func (o *ComparisonFilter) GetValue() Value`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ComparisonFilter) GetValueOk() (*Value, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ComparisonFilter) SetValue(v Value)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


