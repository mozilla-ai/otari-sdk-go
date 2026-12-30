# StoreStandings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Moving** | **int32** | Being re-indexed to this model, paused included. | 
**MovingElsewhere** | **int32** | Being re-indexed to another model or dimension. A start leaves these alone. | 
**OnModel** | **int32** | Already on this model and dimension. | 
**ToMove** | **int32** | On another model or dimension, with no re-index under way. | 
**Total** | **int32** |  | 

## Methods

### NewStoreStandings

`func NewStoreStandings(moving int32, movingElsewhere int32, onModel int32, toMove int32, total int32, ) *StoreStandings`

NewStoreStandings instantiates a new StoreStandings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewStoreStandingsWithDefaults

`func NewStoreStandingsWithDefaults() *StoreStandings`

NewStoreStandingsWithDefaults instantiates a new StoreStandings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMoving

`func (o *StoreStandings) GetMoving() int32`

GetMoving returns the Moving field if non-nil, zero value otherwise.

### GetMovingOk

`func (o *StoreStandings) GetMovingOk() (*int32, bool)`

GetMovingOk returns a tuple with the Moving field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMoving

`func (o *StoreStandings) SetMoving(v int32)`

SetMoving sets Moving field to given value.


### GetMovingElsewhere

`func (o *StoreStandings) GetMovingElsewhere() int32`

GetMovingElsewhere returns the MovingElsewhere field if non-nil, zero value otherwise.

### GetMovingElsewhereOk

`func (o *StoreStandings) GetMovingElsewhereOk() (*int32, bool)`

GetMovingElsewhereOk returns a tuple with the MovingElsewhere field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMovingElsewhere

`func (o *StoreStandings) SetMovingElsewhere(v int32)`

SetMovingElsewhere sets MovingElsewhere field to given value.


### GetOnModel

`func (o *StoreStandings) GetOnModel() int32`

GetOnModel returns the OnModel field if non-nil, zero value otherwise.

### GetOnModelOk

`func (o *StoreStandings) GetOnModelOk() (*int32, bool)`

GetOnModelOk returns a tuple with the OnModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnModel

`func (o *StoreStandings) SetOnModel(v int32)`

SetOnModel sets OnModel field to given value.


### GetToMove

`func (o *StoreStandings) GetToMove() int32`

GetToMove returns the ToMove field if non-nil, zero value otherwise.

### GetToMoveOk

`func (o *StoreStandings) GetToMoveOk() (*int32, bool)`

GetToMoveOk returns a tuple with the ToMove field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToMove

`func (o *StoreStandings) SetToMove(v int32)`

SetToMove sets ToMove field to given value.


### GetTotal

`func (o *StoreStandings) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *StoreStandings) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *StoreStandings) SetTotal(v int32)`

SetTotal sets Total field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


