# BulkInvitationsPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Issued** | [**[]IssuedInvitationPublic**](IssuedInvitationPublic.md) | The addresses that were invited. | 
**Refused** | [**[]RefusedAddressPublic**](RefusedAddressPublic.md) | The addresses that were not, each with its reason. | 

## Methods

### NewBulkInvitationsPublic

`func NewBulkInvitationsPublic(issued []IssuedInvitationPublic, refused []RefusedAddressPublic, ) *BulkInvitationsPublic`

NewBulkInvitationsPublic instantiates a new BulkInvitationsPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkInvitationsPublicWithDefaults

`func NewBulkInvitationsPublicWithDefaults() *BulkInvitationsPublic`

NewBulkInvitationsPublicWithDefaults instantiates a new BulkInvitationsPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIssued

`func (o *BulkInvitationsPublic) GetIssued() []IssuedInvitationPublic`

GetIssued returns the Issued field if non-nil, zero value otherwise.

### GetIssuedOk

`func (o *BulkInvitationsPublic) GetIssuedOk() (*[]IssuedInvitationPublic, bool)`

GetIssuedOk returns a tuple with the Issued field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssued

`func (o *BulkInvitationsPublic) SetIssued(v []IssuedInvitationPublic)`

SetIssued sets Issued field to given value.


### GetRefused

`func (o *BulkInvitationsPublic) GetRefused() []RefusedAddressPublic`

GetRefused returns the Refused field if non-nil, zero value otherwise.

### GetRefusedOk

`func (o *BulkInvitationsPublic) GetRefusedOk() (*[]RefusedAddressPublic, bool)`

GetRefusedOk returns a tuple with the Refused field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefused

`func (o *BulkInvitationsPublic) SetRefused(v []RefusedAddressPublic)`

SetRefused sets Refused field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


