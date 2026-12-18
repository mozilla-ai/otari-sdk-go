# InvitationResendPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvailableAt** | **NullableTime** | When a resend becomes available. Carried only alongside a refusal of &#39;too_soon&#39;. | 
**Refusal** | [**NullableResendRefusal**](ResendRefusal.md) | Why a resend is unavailable to this caller, or null where it is offered. | 

## Methods

### NewInvitationResendPublic

`func NewInvitationResendPublic(availableAt NullableTime, refusal NullableResendRefusal, ) *InvitationResendPublic`

NewInvitationResendPublic instantiates a new InvitationResendPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInvitationResendPublicWithDefaults

`func NewInvitationResendPublicWithDefaults() *InvitationResendPublic`

NewInvitationResendPublicWithDefaults instantiates a new InvitationResendPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailableAt

`func (o *InvitationResendPublic) GetAvailableAt() time.Time`

GetAvailableAt returns the AvailableAt field if non-nil, zero value otherwise.

### GetAvailableAtOk

`func (o *InvitationResendPublic) GetAvailableAtOk() (*time.Time, bool)`

GetAvailableAtOk returns a tuple with the AvailableAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableAt

`func (o *InvitationResendPublic) SetAvailableAt(v time.Time)`

SetAvailableAt sets AvailableAt field to given value.


### SetAvailableAtNil

`func (o *InvitationResendPublic) SetAvailableAtNil(b bool)`

 SetAvailableAtNil sets the value for AvailableAt to be an explicit nil

### UnsetAvailableAt
`func (o *InvitationResendPublic) UnsetAvailableAt()`

UnsetAvailableAt ensures that no value is present for AvailableAt, not even an explicit nil
### GetRefusal

`func (o *InvitationResendPublic) GetRefusal() ResendRefusal`

GetRefusal returns the Refusal field if non-nil, zero value otherwise.

### GetRefusalOk

`func (o *InvitationResendPublic) GetRefusalOk() (*ResendRefusal, bool)`

GetRefusalOk returns a tuple with the Refusal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefusal

`func (o *InvitationResendPublic) SetRefusal(v ResendRefusal)`

SetRefusal sets Refusal field to given value.


### SetRefusalNil

`func (o *InvitationResendPublic) SetRefusalNil(b bool)`

 SetRefusalNil sets the value for Refusal to be an explicit nil

### UnsetRefusal
`func (o *InvitationResendPublic) UnsetRefusal()`

UnsetRefusal ensures that no value is present for Refusal, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


