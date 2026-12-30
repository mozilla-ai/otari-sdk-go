# VectorStoreReindexResumeRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RetrySkippedFiles** | Pointer to **bool** | Try the files an earlier resume skipped again. By default they stay skipped. | [optional] [default to false]
**SkipFailedFiles** | Pointer to **bool** | Go on without the files that failed before this pause. By default they are tried again. One that fails later pauses the re-index again, unless it was started with &#x60;skip_failed_files&#x60;: that allowance holds throughout, and no resume changes it. | [optional] [default to false]

## Methods

### NewVectorStoreReindexResumeRequest

`func NewVectorStoreReindexResumeRequest() *VectorStoreReindexResumeRequest`

NewVectorStoreReindexResumeRequest instantiates a new VectorStoreReindexResumeRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVectorStoreReindexResumeRequestWithDefaults

`func NewVectorStoreReindexResumeRequestWithDefaults() *VectorStoreReindexResumeRequest`

NewVectorStoreReindexResumeRequestWithDefaults instantiates a new VectorStoreReindexResumeRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRetrySkippedFiles

`func (o *VectorStoreReindexResumeRequest) GetRetrySkippedFiles() bool`

GetRetrySkippedFiles returns the RetrySkippedFiles field if non-nil, zero value otherwise.

### GetRetrySkippedFilesOk

`func (o *VectorStoreReindexResumeRequest) GetRetrySkippedFilesOk() (*bool, bool)`

GetRetrySkippedFilesOk returns a tuple with the RetrySkippedFiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetrySkippedFiles

`func (o *VectorStoreReindexResumeRequest) SetRetrySkippedFiles(v bool)`

SetRetrySkippedFiles sets RetrySkippedFiles field to given value.

### HasRetrySkippedFiles

`func (o *VectorStoreReindexResumeRequest) HasRetrySkippedFiles() bool`

HasRetrySkippedFiles returns a boolean if a field has been set.

### GetSkipFailedFiles

`func (o *VectorStoreReindexResumeRequest) GetSkipFailedFiles() bool`

GetSkipFailedFiles returns the SkipFailedFiles field if non-nil, zero value otherwise.

### GetSkipFailedFilesOk

`func (o *VectorStoreReindexResumeRequest) GetSkipFailedFilesOk() (*bool, bool)`

GetSkipFailedFilesOk returns a tuple with the SkipFailedFiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipFailedFiles

`func (o *VectorStoreReindexResumeRequest) SetSkipFailedFiles(v bool)`

SetSkipFailedFiles sets SkipFailedFiles field to given value.

### HasSkipFailedFiles

`func (o *VectorStoreReindexResumeRequest) HasSkipFailedFiles() bool`

HasSkipFailedFiles returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


