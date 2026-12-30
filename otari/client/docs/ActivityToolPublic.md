# ActivityToolPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | As its client names it, empty where it said none. | 
**Server** | **NullableString** | The MCP server it belongs to. | 

## Methods

### NewActivityToolPublic

`func NewActivityToolPublic(name string, server NullableString, ) *ActivityToolPublic`

NewActivityToolPublic instantiates a new ActivityToolPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActivityToolPublicWithDefaults

`func NewActivityToolPublicWithDefaults() *ActivityToolPublic`

NewActivityToolPublicWithDefaults instantiates a new ActivityToolPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ActivityToolPublic) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ActivityToolPublic) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ActivityToolPublic) SetName(v string)`

SetName sets Name field to given value.


### GetServer

`func (o *ActivityToolPublic) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *ActivityToolPublic) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *ActivityToolPublic) SetServer(v string)`

SetServer sets Server field to given value.


### SetServerNil

`func (o *ActivityToolPublic) SetServerNil(b bool)`

 SetServerNil sets the value for Server to be an explicit nil

### UnsetServer
`func (o *ActivityToolPublic) UnsetServer()`

UnsetServer ensures that no value is present for Server, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


