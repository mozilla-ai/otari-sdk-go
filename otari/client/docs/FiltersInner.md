# FiltersInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | **string** | The file attribute to compare. | 
**Type** | **string** | Only eq and in are supported; the others are refused with 400. | [default to "eq"]
**Value** | [**Value**](Value.md) |  | 
**Filters** | [**[]FiltersInner**](FiltersInner.md) |  | 

## Methods

### NewFiltersInner

`func NewFiltersInner(key string, type_ string, value Value, filters []FiltersInner, ) *FiltersInner`

NewFiltersInner instantiates a new FiltersInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFiltersInnerWithDefaults

`func NewFiltersInnerWithDefaults() *FiltersInner`

NewFiltersInnerWithDefaults instantiates a new FiltersInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *FiltersInner) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *FiltersInner) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *FiltersInner) SetKey(v string)`

SetKey sets Key field to given value.


### GetType

`func (o *FiltersInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FiltersInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FiltersInner) SetType(v string)`

SetType sets Type field to given value.


### GetValue

`func (o *FiltersInner) GetValue() Value`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *FiltersInner) GetValueOk() (*Value, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *FiltersInner) SetValue(v Value)`

SetValue sets Value field to given value.


### GetFilters

`func (o *FiltersInner) GetFilters() []FiltersInner`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *FiltersInner) GetFiltersOk() (*[]FiltersInner, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *FiltersInner) SetFilters(v []FiltersInner)`

SetFilters sets Filters field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


