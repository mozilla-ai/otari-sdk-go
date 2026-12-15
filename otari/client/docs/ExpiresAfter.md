# ExpiresAfter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Anchor** | Pointer to **string** |  | [optional] [default to "last_active_at"]
**Days** | **int32** |  | 

## Methods

### NewExpiresAfter

`func NewExpiresAfter(days int32, ) *ExpiresAfter`

NewExpiresAfter instantiates a new ExpiresAfter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExpiresAfterWithDefaults

`func NewExpiresAfterWithDefaults() *ExpiresAfter`

NewExpiresAfterWithDefaults instantiates a new ExpiresAfter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAnchor

`func (o *ExpiresAfter) GetAnchor() string`

GetAnchor returns the Anchor field if non-nil, zero value otherwise.

### GetAnchorOk

`func (o *ExpiresAfter) GetAnchorOk() (*string, bool)`

GetAnchorOk returns a tuple with the Anchor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnchor

`func (o *ExpiresAfter) SetAnchor(v string)`

SetAnchor sets Anchor field to given value.

### HasAnchor

`func (o *ExpiresAfter) HasAnchor() bool`

HasAnchor returns a boolean if a field has been set.

### GetDays

`func (o *ExpiresAfter) GetDays() int32`

GetDays returns the Days field if non-nil, zero value otherwise.

### GetDaysOk

`func (o *ExpiresAfter) GetDaysOk() (*int32, bool)`

GetDaysOk returns a tuple with the Days field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDays

`func (o *ExpiresAfter) SetDays(v int32)`

SetDays sets Days field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


