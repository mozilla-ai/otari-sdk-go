# CompoundFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | [**[]FiltersInner**](FiltersInner.md) |  | 
**Type** | **string** |  | 

## Methods

### NewCompoundFilter

`func NewCompoundFilter(filters []FiltersInner, type_ string, ) *CompoundFilter`

NewCompoundFilter instantiates a new CompoundFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompoundFilterWithDefaults

`func NewCompoundFilterWithDefaults() *CompoundFilter`

NewCompoundFilterWithDefaults instantiates a new CompoundFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *CompoundFilter) GetFilters() []FiltersInner`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *CompoundFilter) GetFiltersOk() (*[]FiltersInner, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *CompoundFilter) SetFilters(v []FiltersInner)`

SetFilters sets Filters field to given value.


### GetType

`func (o *CompoundFilter) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CompoundFilter) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CompoundFilter) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


