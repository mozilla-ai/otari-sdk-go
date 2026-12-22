# AuditEventListPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]AuditEventPublic**](AuditEventPublic.md) |  | 
**NextCursor** | **NullableInt32** | Pass as &#x60;&#x60;cursor&#x60;&#x60; for the next, older page; null on the last. | 

## Methods

### NewAuditEventListPublic

`func NewAuditEventListPublic(data []AuditEventPublic, nextCursor NullableInt32, ) *AuditEventListPublic`

NewAuditEventListPublic instantiates a new AuditEventListPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAuditEventListPublicWithDefaults

`func NewAuditEventListPublicWithDefaults() *AuditEventListPublic`

NewAuditEventListPublicWithDefaults instantiates a new AuditEventListPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *AuditEventListPublic) GetData() []AuditEventPublic`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AuditEventListPublic) GetDataOk() (*[]AuditEventPublic, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AuditEventListPublic) SetData(v []AuditEventPublic)`

SetData sets Data field to given value.


### GetNextCursor

`func (o *AuditEventListPublic) GetNextCursor() int32`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *AuditEventListPublic) GetNextCursorOk() (*int32, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *AuditEventListPublic) SetNextCursor(v int32)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *AuditEventListPublic) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *AuditEventListPublic) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


