# SearchChargePublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | **float32** | USD charged for this one search, at the settled per-search rate. | 
**Basis** | **string** | Always &#x60;settled_rate&#x60;: the line&#39;s per-search rate, never a share of a total. | 
**Label** | **string** | The charge line&#39;s label, which names what ran the search. | 

## Methods

### NewSearchChargePublic

`func NewSearchChargePublic(amount float32, basis string, label string, ) *SearchChargePublic`

NewSearchChargePublic instantiates a new SearchChargePublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSearchChargePublicWithDefaults

`func NewSearchChargePublicWithDefaults() *SearchChargePublic`

NewSearchChargePublicWithDefaults instantiates a new SearchChargePublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *SearchChargePublic) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *SearchChargePublic) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *SearchChargePublic) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### GetBasis

`func (o *SearchChargePublic) GetBasis() string`

GetBasis returns the Basis field if non-nil, zero value otherwise.

### GetBasisOk

`func (o *SearchChargePublic) GetBasisOk() (*string, bool)`

GetBasisOk returns a tuple with the Basis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasis

`func (o *SearchChargePublic) SetBasis(v string)`

SetBasis sets Basis field to given value.


### GetLabel

`func (o *SearchChargePublic) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *SearchChargePublic) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *SearchChargePublic) SetLabel(v string)`

SetLabel sets Label field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


