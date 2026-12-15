# SearchChargeLinePublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cost** | **float32** | USD the line charged. | 
**Label** | **string** |  | 
**Per** | **NullableString** | Whether the provider bills each search or once per request. Null on a row settled before lines said. | 
**Units** | **int32** | Searches the line bills, which may differ from the search nodes observed. | 

## Methods

### NewSearchChargeLinePublic

`func NewSearchChargeLinePublic(cost float32, label string, per NullableString, units int32, ) *SearchChargeLinePublic`

NewSearchChargeLinePublic instantiates a new SearchChargeLinePublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchChargeLinePublicWithDefaults

`func NewSearchChargeLinePublicWithDefaults() *SearchChargeLinePublic`

NewSearchChargeLinePublicWithDefaults instantiates a new SearchChargeLinePublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCost

`func (o *SearchChargeLinePublic) GetCost() float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *SearchChargeLinePublic) GetCostOk() (*float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *SearchChargeLinePublic) SetCost(v float32)`

SetCost sets Cost field to given value.


### GetLabel

`func (o *SearchChargeLinePublic) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *SearchChargeLinePublic) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *SearchChargeLinePublic) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetPer

`func (o *SearchChargeLinePublic) GetPer() string`

GetPer returns the Per field if non-nil, zero value otherwise.

### GetPerOk

`func (o *SearchChargeLinePublic) GetPerOk() (*string, bool)`

GetPerOk returns a tuple with the Per field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPer

`func (o *SearchChargeLinePublic) SetPer(v string)`

SetPer sets Per field to given value.


### SetPerNil

`func (o *SearchChargeLinePublic) SetPerNil(b bool)`

 SetPerNil sets the value for Per to be an explicit nil

### UnsetPer
`func (o *SearchChargeLinePublic) UnsetPer()`

UnsetPer ensures that no value is present for Per, not even an explicit nil
### GetUnits

`func (o *SearchChargeLinePublic) GetUnits() int32`

GetUnits returns the Units field if non-nil, zero value otherwise.

### GetUnitsOk

`func (o *SearchChargeLinePublic) GetUnitsOk() (*int32, bool)`

GetUnitsOk returns a tuple with the Units field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnits

`func (o *SearchChargeLinePublic) SetUnits(v int32)`

SetUnits sets Units field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


