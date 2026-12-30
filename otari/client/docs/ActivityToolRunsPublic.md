# ActivityToolRunsPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**At** | **[]int32** | When the quarter began, in epoch milliseconds. | 
**Count** | **[]int32** | How many times it ran. A call that was blocked or refused is none. | 
**Session** | **[]int32** | Index into &#x60;sessions&#x60;. | 
**Tool** | **[]int32** | Index into &#x60;tools&#x60;. | 

## Methods

### NewActivityToolRunsPublic

`func NewActivityToolRunsPublic(at []int32, count []int32, session []int32, tool []int32, ) *ActivityToolRunsPublic`

NewActivityToolRunsPublic instantiates a new ActivityToolRunsPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivityToolRunsPublicWithDefaults

`func NewActivityToolRunsPublicWithDefaults() *ActivityToolRunsPublic`

NewActivityToolRunsPublicWithDefaults instantiates a new ActivityToolRunsPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAt

`func (o *ActivityToolRunsPublic) GetAt() []int32`

GetAt returns the At field if non-nil, zero value otherwise.

### GetAtOk

`func (o *ActivityToolRunsPublic) GetAtOk() (*[]int32, bool)`

GetAtOk returns a tuple with the At field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAt

`func (o *ActivityToolRunsPublic) SetAt(v []int32)`

SetAt sets At field to given value.


### GetCount

`func (o *ActivityToolRunsPublic) GetCount() []int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *ActivityToolRunsPublic) GetCountOk() (*[]int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *ActivityToolRunsPublic) SetCount(v []int32)`

SetCount sets Count field to given value.


### GetSession

`func (o *ActivityToolRunsPublic) GetSession() []int32`

GetSession returns the Session field if non-nil, zero value otherwise.

### GetSessionOk

`func (o *ActivityToolRunsPublic) GetSessionOk() (*[]int32, bool)`

GetSessionOk returns a tuple with the Session field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSession

`func (o *ActivityToolRunsPublic) SetSession(v []int32)`

SetSession sets Session field to given value.


### GetTool

`func (o *ActivityToolRunsPublic) GetTool() []int32`

GetTool returns the Tool field if non-nil, zero value otherwise.

### GetToolOk

`func (o *ActivityToolRunsPublic) GetToolOk() (*[]int32, bool)`

GetToolOk returns a tuple with the Tool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTool

`func (o *ActivityToolRunsPublic) SetTool(v []int32)`

SetTool sets Tool field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


