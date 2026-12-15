# ConnectionProbe

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Capabilities** | **[]string** |  | 
**Error** | **NullableString** |  | 
**Ok** | **NullableBool** |  | 
**TestedAt** | **NullableTime** |  | 

## Methods

### NewConnectionProbe

`func NewConnectionProbe(capabilities []string, error_ NullableString, ok NullableBool, testedAt NullableTime, ) *ConnectionProbe`

NewConnectionProbe instantiates a new ConnectionProbe object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConnectionProbeWithDefaults

`func NewConnectionProbeWithDefaults() *ConnectionProbe`

NewConnectionProbeWithDefaults instantiates a new ConnectionProbe object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCapabilities

`func (o *ConnectionProbe) GetCapabilities() []string`

GetCapabilities returns the Capabilities field if non-nil, zero value otherwise.

### GetCapabilitiesOk

`func (o *ConnectionProbe) GetCapabilitiesOk() (*[]string, bool)`

GetCapabilitiesOk returns a tuple with the Capabilities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapabilities

`func (o *ConnectionProbe) SetCapabilities(v []string)`

SetCapabilities sets Capabilities field to given value.


### SetCapabilitiesNil

`func (o *ConnectionProbe) SetCapabilitiesNil(b bool)`

 SetCapabilitiesNil sets the value for Capabilities to be an explicit nil

### UnsetCapabilities
`func (o *ConnectionProbe) UnsetCapabilities()`

UnsetCapabilities ensures that no value is present for Capabilities, not even an explicit nil
### GetError

`func (o *ConnectionProbe) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *ConnectionProbe) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *ConnectionProbe) SetError(v string)`

SetError sets Error field to given value.


### SetErrorNil

`func (o *ConnectionProbe) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *ConnectionProbe) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetOk

`func (o *ConnectionProbe) GetOk() bool`

GetOk returns the Ok field if non-nil, zero value otherwise.

### GetOkOk

`func (o *ConnectionProbe) GetOkOk() (*bool, bool)`

GetOkOk returns a tuple with the Ok field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOk

`func (o *ConnectionProbe) SetOk(v bool)`

SetOk sets Ok field to given value.


### SetOkNil

`func (o *ConnectionProbe) SetOkNil(b bool)`

 SetOkNil sets the value for Ok to be an explicit nil

### UnsetOk
`func (o *ConnectionProbe) UnsetOk()`

UnsetOk ensures that no value is present for Ok, not even an explicit nil
### GetTestedAt

`func (o *ConnectionProbe) GetTestedAt() time.Time`

GetTestedAt returns the TestedAt field if non-nil, zero value otherwise.

### GetTestedAtOk

`func (o *ConnectionProbe) GetTestedAtOk() (*time.Time, bool)`

GetTestedAtOk returns a tuple with the TestedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestedAt

`func (o *ConnectionProbe) SetTestedAt(v time.Time)`

SetTestedAt sets TestedAt field to given value.


### SetTestedAtNil

`func (o *ConnectionProbe) SetTestedAtNil(b bool)`

 SetTestedAtNil sets the value for TestedAt to be an explicit nil

### UnsetTestedAt
`func (o *ConnectionProbe) UnsetTestedAt()`

UnsetTestedAt ensures that no value is present for TestedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


