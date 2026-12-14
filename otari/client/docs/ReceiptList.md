# ReceiptList

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **string** |  | 
**HasMore** | **bool** | Whether the window holds branches past this page. | 
**Items** | [**[]Receipt**](Receipt.md) |  | 
**Start** | **string** |  | 

## Methods

### NewReceiptList

`func NewReceiptList(end string, hasMore bool, items []Receipt, start string, ) *ReceiptList`

NewReceiptList instantiates a new ReceiptList object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReceiptListWithDefaults

`func NewReceiptListWithDefaults() *ReceiptList`

NewReceiptListWithDefaults instantiates a new ReceiptList object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *ReceiptList) GetEnd() string`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *ReceiptList) GetEndOk() (*string, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *ReceiptList) SetEnd(v string)`

SetEnd sets End field to given value.


### GetHasMore

`func (o *ReceiptList) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *ReceiptList) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *ReceiptList) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetItems

`func (o *ReceiptList) GetItems() []Receipt`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *ReceiptList) GetItemsOk() (*[]Receipt, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *ReceiptList) SetItems(v []Receipt)`

SetItems sets Items field to given value.


### GetStart

`func (o *ReceiptList) GetStart() string`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ReceiptList) GetStartOk() (*string, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ReceiptList) SetStart(v string)`

SetStart sets Start field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


