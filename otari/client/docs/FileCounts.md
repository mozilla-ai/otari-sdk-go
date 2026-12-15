# FileCounts

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cancelled** | Pointer to **int32** |  | [optional] [default to 0]
**Completed** | Pointer to **int32** |  | [optional] [default to 0]
**Failed** | Pointer to **int32** |  | [optional] [default to 0]
**InProgress** | Pointer to **int32** |  | [optional] [default to 0]
**Total** | Pointer to **int32** |  | [optional] [default to 0]

## Methods

### NewFileCounts

`func NewFileCounts() *FileCounts`

NewFileCounts instantiates a new FileCounts object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFileCountsWithDefaults

`func NewFileCountsWithDefaults() *FileCounts`

NewFileCountsWithDefaults instantiates a new FileCounts object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCancelled

`func (o *FileCounts) GetCancelled() int32`

GetCancelled returns the Cancelled field if non-nil, zero value otherwise.

### GetCancelledOk

`func (o *FileCounts) GetCancelledOk() (*int32, bool)`

GetCancelledOk returns a tuple with the Cancelled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelled

`func (o *FileCounts) SetCancelled(v int32)`

SetCancelled sets Cancelled field to given value.

### HasCancelled

`func (o *FileCounts) HasCancelled() bool`

HasCancelled returns a boolean if a field has been set.

### GetCompleted

`func (o *FileCounts) GetCompleted() int32`

GetCompleted returns the Completed field if non-nil, zero value otherwise.

### GetCompletedOk

`func (o *FileCounts) GetCompletedOk() (*int32, bool)`

GetCompletedOk returns a tuple with the Completed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompleted

`func (o *FileCounts) SetCompleted(v int32)`

SetCompleted sets Completed field to given value.

### HasCompleted

`func (o *FileCounts) HasCompleted() bool`

HasCompleted returns a boolean if a field has been set.

### GetFailed

`func (o *FileCounts) GetFailed() int32`

GetFailed returns the Failed field if non-nil, zero value otherwise.

### GetFailedOk

`func (o *FileCounts) GetFailedOk() (*int32, bool)`

GetFailedOk returns a tuple with the Failed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailed

`func (o *FileCounts) SetFailed(v int32)`

SetFailed sets Failed field to given value.

### HasFailed

`func (o *FileCounts) HasFailed() bool`

HasFailed returns a boolean if a field has been set.

### GetInProgress

`func (o *FileCounts) GetInProgress() int32`

GetInProgress returns the InProgress field if non-nil, zero value otherwise.

### GetInProgressOk

`func (o *FileCounts) GetInProgressOk() (*int32, bool)`

GetInProgressOk returns a tuple with the InProgress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInProgress

`func (o *FileCounts) SetInProgress(v int32)`

SetInProgress sets InProgress field to given value.

### HasInProgress

`func (o *FileCounts) HasInProgress() bool`

HasInProgress returns a boolean if a field has been set.

### GetTotal

`func (o *FileCounts) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *FileCounts) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *FileCounts) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *FileCounts) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


