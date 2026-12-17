# UpdateIpConsentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Consent** | **bool** | True stores the IP address and country of this request as the caller&#39;s consent, replacing any stored before. False withdraws the consent and erases the stored address and country. | 

## Methods

### NewUpdateIpConsentRequest

`func NewUpdateIpConsentRequest(consent bool, ) *UpdateIpConsentRequest`

NewUpdateIpConsentRequest instantiates a new UpdateIpConsentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateIpConsentRequestWithDefaults

`func NewUpdateIpConsentRequestWithDefaults() *UpdateIpConsentRequest`

NewUpdateIpConsentRequestWithDefaults instantiates a new UpdateIpConsentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConsent

`func (o *UpdateIpConsentRequest) GetConsent() bool`

GetConsent returns the Consent field if non-nil, zero value otherwise.

### GetConsentOk

`func (o *UpdateIpConsentRequest) GetConsentOk() (*bool, bool)`

GetConsentOk returns a tuple with the Consent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsent

`func (o *UpdateIpConsentRequest) SetConsent(v bool)`

SetConsent sets Consent field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


