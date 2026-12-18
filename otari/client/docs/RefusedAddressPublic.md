# RefusedAddressPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **NullableString** | The refusal&#39;s stable code, where it has one, to map instead of the text. | 
**Detail** | **string** | Why this address was refused. | 
**Email** | **string** | The address as it was submitted. | 

## Methods

### NewRefusedAddressPublic

`func NewRefusedAddressPublic(code NullableString, detail string, email string, ) *RefusedAddressPublic`

NewRefusedAddressPublic instantiates a new RefusedAddressPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRefusedAddressPublicWithDefaults

`func NewRefusedAddressPublicWithDefaults() *RefusedAddressPublic`

NewRefusedAddressPublicWithDefaults instantiates a new RefusedAddressPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *RefusedAddressPublic) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *RefusedAddressPublic) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *RefusedAddressPublic) SetCode(v string)`

SetCode sets Code field to given value.


### SetCodeNil

`func (o *RefusedAddressPublic) SetCodeNil(b bool)`

 SetCodeNil sets the value for Code to be an explicit nil

### UnsetCode
`func (o *RefusedAddressPublic) UnsetCode()`

UnsetCode ensures that no value is present for Code, not even an explicit nil
### GetDetail

`func (o *RefusedAddressPublic) GetDetail() string`

GetDetail returns the Detail field if non-nil, zero value otherwise.

### GetDetailOk

`func (o *RefusedAddressPublic) GetDetailOk() (*string, bool)`

GetDetailOk returns a tuple with the Detail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetail

`func (o *RefusedAddressPublic) SetDetail(v string)`

SetDetail sets Detail field to given value.


### GetEmail

`func (o *RefusedAddressPublic) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *RefusedAddressPublic) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *RefusedAddressPublic) SetEmail(v string)`

SetEmail sets Email field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


