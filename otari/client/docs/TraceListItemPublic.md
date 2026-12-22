# TraceListItemPublic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiKeyId** | **NullableString** |  | 
**ClientLanguage** | Pointer to **NullableString** | The language the client was written in, from its SDK&#39;s headers or its HTTP library&#39;s User-Agent. &#x60;javascript&#x60; covers TypeScript. | [optional] 
**ClientVersion** | Pointer to **NullableString** | The client&#39;s version, from its own User-Agent. | [optional] 
**Cost** | **float32** | USD, a snapshot of the usage rows&#39; cost. Usage stays the billing record. | 
**ErrorCount** | **int32** | Spans that ended in an error no fallback recovered, including tools&#39; errors, which do not fail the session. | 
**Errors** | Pointer to [**[]SessionErrorsPublic**](SessionErrorsPublic.md) | The session&#39;s failures by kind, at most twelve: those that fail the session first, then those another attempt recovered, each the most frequent first. A failed request counts once, by the span inside it that failed. | [optional] 
**FallbackCount** | Pointer to **int32** | Requests a later choice served, after the first choice failed, at a higher or uncomparable price. | [optional] [default to 0]
**Harness** | **NullableString** | The agent or client that sent the requests, from its User-Agent. | 
**InputTokens** | **int32** |  | 
**LastActivityAt** | **time.Time** |  | 
**Models** | [**[]SessionModelPublic**](SessionModelPublic.md) | Every model the session&#39;s spans name, a failed attempt&#39;s included, one per model however many ids it was requested as: the most tokens first, then the first used. | 
**Name** | **NullableString** |  | 
**OutputTokens** | **int32** |  | 
**PinnedCount** | Pointer to **int32** | Requests the session&#39;s earlier provider served instead of the first choice, at a higher or uncomparable price. | [optional] [default to 0]
**Private** | Pointer to **bool** | Whether any of its model requests was served inside an attested enclave, encrypted by the client. | [optional] [default to false]
**RoutedCount** | Pointer to **int32** | Requests the ranker sent past the first choice with no failure, at a higher or uncomparable price. | [optional] [default to 0]
**RoutingExtraCost** | Pointer to **float32** | USD those requests cost over the first choice&#39;s rates for the same model, where both are priced. | [optional] [default to 0.0]
**SessionSource** | **string** | What grouped the session&#39;s requests: the client&#39;s own id, its agent harness&#39;s id, an OTLP conversation id, or nothing (a single request). | 
**SpanCount** | **int32** |  | 
**StartedAt** | **time.Time** |  | 
**StepCount** | **int32** | Requests the gateway served in the session. | 
**TraceId** | **string** |  | 
**UnpricedCount** | Pointer to **int32** | Served gateway model requests omitted from cost for lack of a price. | [optional] [default to 0]
**UserId** | **NullableString** |  | 
**WorkspaceId** | **string** |  | 

## Methods

### NewTraceListItemPublic

`func NewTraceListItemPublic(apiKeyId NullableString, cost float32, errorCount int32, harness NullableString, inputTokens int32, lastActivityAt time.Time, models []SessionModelPublic, name NullableString, outputTokens int32, sessionSource string, spanCount int32, startedAt time.Time, stepCount int32, traceId string, userId NullableString, workspaceId string, ) *TraceListItemPublic`

NewTraceListItemPublic instantiates a new TraceListItemPublic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTraceListItemPublicWithDefaults

`func NewTraceListItemPublicWithDefaults() *TraceListItemPublic`

NewTraceListItemPublicWithDefaults instantiates a new TraceListItemPublic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiKeyId

`func (o *TraceListItemPublic) GetApiKeyId() string`

GetApiKeyId returns the ApiKeyId field if non-nil, zero value otherwise.

### GetApiKeyIdOk

`func (o *TraceListItemPublic) GetApiKeyIdOk() (*string, bool)`

GetApiKeyIdOk returns a tuple with the ApiKeyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKeyId

`func (o *TraceListItemPublic) SetApiKeyId(v string)`

SetApiKeyId sets ApiKeyId field to given value.


### SetApiKeyIdNil

`func (o *TraceListItemPublic) SetApiKeyIdNil(b bool)`

 SetApiKeyIdNil sets the value for ApiKeyId to be an explicit nil

### UnsetApiKeyId
`func (o *TraceListItemPublic) UnsetApiKeyId()`

UnsetApiKeyId ensures that no value is present for ApiKeyId, not even an explicit nil
### GetClientLanguage

`func (o *TraceListItemPublic) GetClientLanguage() string`

GetClientLanguage returns the ClientLanguage field if non-nil, zero value otherwise.

### GetClientLanguageOk

`func (o *TraceListItemPublic) GetClientLanguageOk() (*string, bool)`

GetClientLanguageOk returns a tuple with the ClientLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientLanguage

`func (o *TraceListItemPublic) SetClientLanguage(v string)`

SetClientLanguage sets ClientLanguage field to given value.

### HasClientLanguage

`func (o *TraceListItemPublic) HasClientLanguage() bool`

HasClientLanguage returns a boolean if a field has been set.

### SetClientLanguageNil

`func (o *TraceListItemPublic) SetClientLanguageNil(b bool)`

 SetClientLanguageNil sets the value for ClientLanguage to be an explicit nil

### UnsetClientLanguage
`func (o *TraceListItemPublic) UnsetClientLanguage()`

UnsetClientLanguage ensures that no value is present for ClientLanguage, not even an explicit nil
### GetClientVersion

`func (o *TraceListItemPublic) GetClientVersion() string`

GetClientVersion returns the ClientVersion field if non-nil, zero value otherwise.

### GetClientVersionOk

`func (o *TraceListItemPublic) GetClientVersionOk() (*string, bool)`

GetClientVersionOk returns a tuple with the ClientVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientVersion

`func (o *TraceListItemPublic) SetClientVersion(v string)`

SetClientVersion sets ClientVersion field to given value.

### HasClientVersion

`func (o *TraceListItemPublic) HasClientVersion() bool`

HasClientVersion returns a boolean if a field has been set.

### SetClientVersionNil

`func (o *TraceListItemPublic) SetClientVersionNil(b bool)`

 SetClientVersionNil sets the value for ClientVersion to be an explicit nil

### UnsetClientVersion
`func (o *TraceListItemPublic) UnsetClientVersion()`

UnsetClientVersion ensures that no value is present for ClientVersion, not even an explicit nil
### GetCost

`func (o *TraceListItemPublic) GetCost() float32`

GetCost returns the Cost field if non-nil, zero value otherwise.

### GetCostOk

`func (o *TraceListItemPublic) GetCostOk() (*float32, bool)`

GetCostOk returns a tuple with the Cost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCost

`func (o *TraceListItemPublic) SetCost(v float32)`

SetCost sets Cost field to given value.


### GetErrorCount

`func (o *TraceListItemPublic) GetErrorCount() int32`

GetErrorCount returns the ErrorCount field if non-nil, zero value otherwise.

### GetErrorCountOk

`func (o *TraceListItemPublic) GetErrorCountOk() (*int32, bool)`

GetErrorCountOk returns a tuple with the ErrorCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCount

`func (o *TraceListItemPublic) SetErrorCount(v int32)`

SetErrorCount sets ErrorCount field to given value.


### GetErrors

`func (o *TraceListItemPublic) GetErrors() []SessionErrorsPublic`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *TraceListItemPublic) GetErrorsOk() (*[]SessionErrorsPublic, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *TraceListItemPublic) SetErrors(v []SessionErrorsPublic)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *TraceListItemPublic) HasErrors() bool`

HasErrors returns a boolean if a field has been set.

### GetFallbackCount

`func (o *TraceListItemPublic) GetFallbackCount() int32`

GetFallbackCount returns the FallbackCount field if non-nil, zero value otherwise.

### GetFallbackCountOk

`func (o *TraceListItemPublic) GetFallbackCountOk() (*int32, bool)`

GetFallbackCountOk returns a tuple with the FallbackCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFallbackCount

`func (o *TraceListItemPublic) SetFallbackCount(v int32)`

SetFallbackCount sets FallbackCount field to given value.

### HasFallbackCount

`func (o *TraceListItemPublic) HasFallbackCount() bool`

HasFallbackCount returns a boolean if a field has been set.

### GetHarness

`func (o *TraceListItemPublic) GetHarness() string`

GetHarness returns the Harness field if non-nil, zero value otherwise.

### GetHarnessOk

`func (o *TraceListItemPublic) GetHarnessOk() (*string, bool)`

GetHarnessOk returns a tuple with the Harness field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHarness

`func (o *TraceListItemPublic) SetHarness(v string)`

SetHarness sets Harness field to given value.


### SetHarnessNil

`func (o *TraceListItemPublic) SetHarnessNil(b bool)`

 SetHarnessNil sets the value for Harness to be an explicit nil

### UnsetHarness
`func (o *TraceListItemPublic) UnsetHarness()`

UnsetHarness ensures that no value is present for Harness, not even an explicit nil
### GetInputTokens

`func (o *TraceListItemPublic) GetInputTokens() int32`

GetInputTokens returns the InputTokens field if non-nil, zero value otherwise.

### GetInputTokensOk

`func (o *TraceListItemPublic) GetInputTokensOk() (*int32, bool)`

GetInputTokensOk returns a tuple with the InputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputTokens

`func (o *TraceListItemPublic) SetInputTokens(v int32)`

SetInputTokens sets InputTokens field to given value.


### GetLastActivityAt

`func (o *TraceListItemPublic) GetLastActivityAt() time.Time`

GetLastActivityAt returns the LastActivityAt field if non-nil, zero value otherwise.

### GetLastActivityAtOk

`func (o *TraceListItemPublic) GetLastActivityAtOk() (*time.Time, bool)`

GetLastActivityAtOk returns a tuple with the LastActivityAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastActivityAt

`func (o *TraceListItemPublic) SetLastActivityAt(v time.Time)`

SetLastActivityAt sets LastActivityAt field to given value.


### GetModels

`func (o *TraceListItemPublic) GetModels() []SessionModelPublic`

GetModels returns the Models field if non-nil, zero value otherwise.

### GetModelsOk

`func (o *TraceListItemPublic) GetModelsOk() (*[]SessionModelPublic, bool)`

GetModelsOk returns a tuple with the Models field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModels

`func (o *TraceListItemPublic) SetModels(v []SessionModelPublic)`

SetModels sets Models field to given value.


### GetName

`func (o *TraceListItemPublic) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TraceListItemPublic) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TraceListItemPublic) SetName(v string)`

SetName sets Name field to given value.


### SetNameNil

`func (o *TraceListItemPublic) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *TraceListItemPublic) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetOutputTokens

`func (o *TraceListItemPublic) GetOutputTokens() int32`

GetOutputTokens returns the OutputTokens field if non-nil, zero value otherwise.

### GetOutputTokensOk

`func (o *TraceListItemPublic) GetOutputTokensOk() (*int32, bool)`

GetOutputTokensOk returns a tuple with the OutputTokens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputTokens

`func (o *TraceListItemPublic) SetOutputTokens(v int32)`

SetOutputTokens sets OutputTokens field to given value.


### GetPinnedCount

`func (o *TraceListItemPublic) GetPinnedCount() int32`

GetPinnedCount returns the PinnedCount field if non-nil, zero value otherwise.

### GetPinnedCountOk

`func (o *TraceListItemPublic) GetPinnedCountOk() (*int32, bool)`

GetPinnedCountOk returns a tuple with the PinnedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPinnedCount

`func (o *TraceListItemPublic) SetPinnedCount(v int32)`

SetPinnedCount sets PinnedCount field to given value.

### HasPinnedCount

`func (o *TraceListItemPublic) HasPinnedCount() bool`

HasPinnedCount returns a boolean if a field has been set.

### GetPrivate

`func (o *TraceListItemPublic) GetPrivate() bool`

GetPrivate returns the Private field if non-nil, zero value otherwise.

### GetPrivateOk

`func (o *TraceListItemPublic) GetPrivateOk() (*bool, bool)`

GetPrivateOk returns a tuple with the Private field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrivate

`func (o *TraceListItemPublic) SetPrivate(v bool)`

SetPrivate sets Private field to given value.

### HasPrivate

`func (o *TraceListItemPublic) HasPrivate() bool`

HasPrivate returns a boolean if a field has been set.

### GetRoutedCount

`func (o *TraceListItemPublic) GetRoutedCount() int32`

GetRoutedCount returns the RoutedCount field if non-nil, zero value otherwise.

### GetRoutedCountOk

`func (o *TraceListItemPublic) GetRoutedCountOk() (*int32, bool)`

GetRoutedCountOk returns a tuple with the RoutedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutedCount

`func (o *TraceListItemPublic) SetRoutedCount(v int32)`

SetRoutedCount sets RoutedCount field to given value.

### HasRoutedCount

`func (o *TraceListItemPublic) HasRoutedCount() bool`

HasRoutedCount returns a boolean if a field has been set.

### GetRoutingExtraCost

`func (o *TraceListItemPublic) GetRoutingExtraCost() float32`

GetRoutingExtraCost returns the RoutingExtraCost field if non-nil, zero value otherwise.

### GetRoutingExtraCostOk

`func (o *TraceListItemPublic) GetRoutingExtraCostOk() (*float32, bool)`

GetRoutingExtraCostOk returns a tuple with the RoutingExtraCost field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutingExtraCost

`func (o *TraceListItemPublic) SetRoutingExtraCost(v float32)`

SetRoutingExtraCost sets RoutingExtraCost field to given value.

### HasRoutingExtraCost

`func (o *TraceListItemPublic) HasRoutingExtraCost() bool`

HasRoutingExtraCost returns a boolean if a field has been set.

### GetSessionSource

`func (o *TraceListItemPublic) GetSessionSource() string`

GetSessionSource returns the SessionSource field if non-nil, zero value otherwise.

### GetSessionSourceOk

`func (o *TraceListItemPublic) GetSessionSourceOk() (*string, bool)`

GetSessionSourceOk returns a tuple with the SessionSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionSource

`func (o *TraceListItemPublic) SetSessionSource(v string)`

SetSessionSource sets SessionSource field to given value.


### GetSpanCount

`func (o *TraceListItemPublic) GetSpanCount() int32`

GetSpanCount returns the SpanCount field if non-nil, zero value otherwise.

### GetSpanCountOk

`func (o *TraceListItemPublic) GetSpanCountOk() (*int32, bool)`

GetSpanCountOk returns a tuple with the SpanCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpanCount

`func (o *TraceListItemPublic) SetSpanCount(v int32)`

SetSpanCount sets SpanCount field to given value.


### GetStartedAt

`func (o *TraceListItemPublic) GetStartedAt() time.Time`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *TraceListItemPublic) GetStartedAtOk() (*time.Time, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *TraceListItemPublic) SetStartedAt(v time.Time)`

SetStartedAt sets StartedAt field to given value.


### GetStepCount

`func (o *TraceListItemPublic) GetStepCount() int32`

GetStepCount returns the StepCount field if non-nil, zero value otherwise.

### GetStepCountOk

`func (o *TraceListItemPublic) GetStepCountOk() (*int32, bool)`

GetStepCountOk returns a tuple with the StepCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepCount

`func (o *TraceListItemPublic) SetStepCount(v int32)`

SetStepCount sets StepCount field to given value.


### GetTraceId

`func (o *TraceListItemPublic) GetTraceId() string`

GetTraceId returns the TraceId field if non-nil, zero value otherwise.

### GetTraceIdOk

`func (o *TraceListItemPublic) GetTraceIdOk() (*string, bool)`

GetTraceIdOk returns a tuple with the TraceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceId

`func (o *TraceListItemPublic) SetTraceId(v string)`

SetTraceId sets TraceId field to given value.


### GetUnpricedCount

`func (o *TraceListItemPublic) GetUnpricedCount() int32`

GetUnpricedCount returns the UnpricedCount field if non-nil, zero value otherwise.

### GetUnpricedCountOk

`func (o *TraceListItemPublic) GetUnpricedCountOk() (*int32, bool)`

GetUnpricedCountOk returns a tuple with the UnpricedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnpricedCount

`func (o *TraceListItemPublic) SetUnpricedCount(v int32)`

SetUnpricedCount sets UnpricedCount field to given value.

### HasUnpricedCount

`func (o *TraceListItemPublic) HasUnpricedCount() bool`

HasUnpricedCount returns a boolean if a field has been set.

### GetUserId

`func (o *TraceListItemPublic) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *TraceListItemPublic) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *TraceListItemPublic) SetUserId(v string)`

SetUserId sets UserId field to given value.


### SetUserIdNil

`func (o *TraceListItemPublic) SetUserIdNil(b bool)`

 SetUserIdNil sets the value for UserId to be an explicit nil

### UnsetUserId
`func (o *TraceListItemPublic) UnsetUserId()`

UnsetUserId ensures that no value is present for UserId, not even an explicit nil
### GetWorkspaceId

`func (o *TraceListItemPublic) GetWorkspaceId() string`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *TraceListItemPublic) GetWorkspaceIdOk() (*string, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *TraceListItemPublic) SetWorkspaceId(v string)`

SetWorkspaceId sets WorkspaceId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


