# \TinfoilAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**TinfoilTinfoilAttestation**](TinfoilAPI.md#TinfoilTinfoilAttestation) | **Get** /api/v1/tinfoil/attestation | Tinfoil Attestation
[**TinfoilTinfoilEnclaveAttestation**](TinfoilAPI.md#TinfoilTinfoilEnclaveAttestation) | **Post** /api/v1/tinfoil/attestation | Tinfoil Enclave Attestation
[**TinfoilTinfoilRelay**](TinfoilAPI.md#TinfoilTinfoilRelay) | **Post** /api/v1/tinfoil/{path} | Tinfoil Relay



## TinfoilTinfoilAttestation

> interface{} TinfoilTinfoilAttestation(ctx).Execute()

Tinfoil Attestation



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TinfoilAPI.TinfoilTinfoilAttestation(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TinfoilAPI.TinfoilTinfoilAttestation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TinfoilTinfoilAttestation`: interface{}
	fmt.Fprintf(os.Stdout, "Response from `TinfoilAPI.TinfoilTinfoilAttestation`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTinfoilTinfoilAttestationRequest struct via the builder pattern


### Return type

**interface{}**

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TinfoilTinfoilEnclaveAttestation

> interface{} TinfoilTinfoilEnclaveAttestation(ctx).Execute()

Tinfoil Enclave Attestation



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TinfoilAPI.TinfoilTinfoilEnclaveAttestation(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TinfoilAPI.TinfoilTinfoilEnclaveAttestation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TinfoilTinfoilEnclaveAttestation`: interface{}
	fmt.Fprintf(os.Stdout, "Response from `TinfoilAPI.TinfoilTinfoilEnclaveAttestation`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiTinfoilTinfoilEnclaveAttestationRequest struct via the builder pattern


### Return type

**interface{}**

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## TinfoilTinfoilRelay

> interface{} TinfoilTinfoilRelay(ctx, path).Execute()

Tinfoil Relay



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	path := "path_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.TinfoilAPI.TinfoilTinfoilRelay(context.Background(), path).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `TinfoilAPI.TinfoilTinfoilRelay``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `TinfoilTinfoilRelay`: interface{}
	fmt.Fprintf(os.Stdout, "Response from `TinfoilAPI.TinfoilTinfoilRelay`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**path** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiTinfoilTinfoilRelayRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

**interface{}**

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

