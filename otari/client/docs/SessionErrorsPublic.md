# SessionErrorsPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | **int32** | How many failures of this kind, each request counted once. | 
**ErrorClass** | **NullableString** |  | 
**ErrorCode** | **NullableString** | The &#x60;Otari-Error-Code&#x60; the failures carried, where recorded. | 
**ErrorReason** | **NullableString** | The &#x60;Otari-Error-Reason&#x60; narrowing &#x60;error_code&#x60;, where recorded. | 
**Kind** | **string** | The kind of span that failed, such as &#x60;llm&#x60;, &#x60;guardrail&#x60; or &#x60;tool&#x60;. | 
**Recovered** | **bool** | Whether a fallback answered and the gateway recorded successful request completion. | 

## Methods

### NewSessionErrorsPublic

`func NewSessionErrorsPublic(count int32, errorClass NullableString, errorCode NullableString, errorReason NullableString, kind string, recovered bool, ) *SessionErrorsPublic`

NewSessionErrorsPublic instantiates a new SessionErrorsPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSessionErrorsPublicWithDefaults

`func NewSessionErrorsPublicWithDefaults() *SessionErrorsPublic`

NewSessionErrorsPublicWithDefaults instantiates a new SessionErrorsPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *SessionErrorsPublic) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *SessionErrorsPublic) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *SessionErrorsPublic) SetCount(v int32)`

SetCount sets Count field to given value.


### GetErrorClass

`func (o *SessionErrorsPublic) GetErrorClass() string`

GetErrorClass returns the ErrorClass field if non-nil, zero value otherwise.

### GetErrorClassOk

`func (o *SessionErrorsPublic) GetErrorClassOk() (*string, bool)`

GetErrorClassOk returns a tuple with the ErrorClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorClass

`func (o *SessionErrorsPublic) SetErrorClass(v string)`

SetErrorClass sets ErrorClass field to given value.


### SetErrorClassNil

`func (o *SessionErrorsPublic) SetErrorClassNil(b bool)`

 SetErrorClassNil sets the value for ErrorClass to be an explicit nil

### UnsetErrorClass
`func (o *SessionErrorsPublic) UnsetErrorClass()`

UnsetErrorClass ensures that no value is present for ErrorClass, not even an explicit nil
### GetErrorCode

`func (o *SessionErrorsPublic) GetErrorCode() string`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *SessionErrorsPublic) GetErrorCodeOk() (*string, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *SessionErrorsPublic) SetErrorCode(v string)`

SetErrorCode sets ErrorCode field to given value.


### SetErrorCodeNil

`func (o *SessionErrorsPublic) SetErrorCodeNil(b bool)`

 SetErrorCodeNil sets the value for ErrorCode to be an explicit nil

### UnsetErrorCode
`func (o *SessionErrorsPublic) UnsetErrorCode()`

UnsetErrorCode ensures that no value is present for ErrorCode, not even an explicit nil
### GetErrorReason

`func (o *SessionErrorsPublic) GetErrorReason() string`

GetErrorReason returns the ErrorReason field if non-nil, zero value otherwise.

### GetErrorReasonOk

`func (o *SessionErrorsPublic) GetErrorReasonOk() (*string, bool)`

GetErrorReasonOk returns a tuple with the ErrorReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorReason

`func (o *SessionErrorsPublic) SetErrorReason(v string)`

SetErrorReason sets ErrorReason field to given value.


### SetErrorReasonNil

`func (o *SessionErrorsPublic) SetErrorReasonNil(b bool)`

 SetErrorReasonNil sets the value for ErrorReason to be an explicit nil

### UnsetErrorReason
`func (o *SessionErrorsPublic) UnsetErrorReason()`

UnsetErrorReason ensures that no value is present for ErrorReason, not even an explicit nil
### GetKind

`func (o *SessionErrorsPublic) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *SessionErrorsPublic) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *SessionErrorsPublic) SetKind(v string)`

SetKind sets Kind field to given value.


### GetRecovered

`func (o *SessionErrorsPublic) GetRecovered() bool`

GetRecovered returns the Recovered field if non-nil, zero value otherwise.

### GetRecoveredOk

`func (o *SessionErrorsPublic) GetRecoveredOk() (*bool, bool)`

GetRecoveredOk returns a tuple with the Recovered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecovered

`func (o *SessionErrorsPublic) SetRecovered(v bool)`

SetRecovered sets Recovered field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


