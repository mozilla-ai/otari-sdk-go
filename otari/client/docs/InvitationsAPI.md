# \InvitationsAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**InvitationsAcceptInvitation**](InvitationsAPI.md#InvitationsAcceptInvitation) | **Post** /api/v1/invitations/accept | Accept Invitation
[**InvitationsDeclineInvitation**](InvitationsAPI.md#InvitationsDeclineInvitation) | **Post** /api/v1/invitations/decline | Decline Invitation
[**InvitationsValidateInvitation**](InvitationsAPI.md#InvitationsValidateInvitation) | **Post** /api/v1/invitations/validate | Validate Invitation



## InvitationsAcceptInvitation

> AcceptedInvitationPublic InvitationsAcceptInvitation(ctx).InvitationTokenRequest(invitationTokenRequest).Execute()

Accept Invitation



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
	invitationTokenRequest := *openapiclient.NewInvitationTokenRequest("Token_example") // InvitationTokenRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InvitationsAPI.InvitationsAcceptInvitation(context.Background()).InvitationTokenRequest(invitationTokenRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InvitationsAPI.InvitationsAcceptInvitation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InvitationsAcceptInvitation`: AcceptedInvitationPublic
	fmt.Fprintf(os.Stdout, "Response from `InvitationsAPI.InvitationsAcceptInvitation`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInvitationsAcceptInvitationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **invitationTokenRequest** | [**InvitationTokenRequest**](InvitationTokenRequest.md) |  | 

### Return type

[**AcceptedInvitationPublic**](AcceptedInvitationPublic.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InvitationsDeclineInvitation

> InvitationsDeclineInvitation(ctx).InvitationTokenRequest(invitationTokenRequest).Execute()

Decline Invitation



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
	invitationTokenRequest := *openapiclient.NewInvitationTokenRequest("Token_example") // InvitationTokenRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.InvitationsAPI.InvitationsDeclineInvitation(context.Background()).InvitationTokenRequest(invitationTokenRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InvitationsAPI.InvitationsDeclineInvitation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInvitationsDeclineInvitationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **invitationTokenRequest** | [**InvitationTokenRequest**](InvitationTokenRequest.md) |  | 

### Return type

 (empty response body)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## InvitationsValidateInvitation

> InvitationFactsPublic InvitationsValidateInvitation(ctx).InvitationTokenRequest(invitationTokenRequest).Execute()

Validate Invitation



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
	invitationTokenRequest := *openapiclient.NewInvitationTokenRequest("Token_example") // InvitationTokenRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.InvitationsAPI.InvitationsValidateInvitation(context.Background()).InvitationTokenRequest(invitationTokenRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `InvitationsAPI.InvitationsValidateInvitation``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `InvitationsValidateInvitation`: InvitationFactsPublic
	fmt.Fprintf(os.Stdout, "Response from `InvitationsAPI.InvitationsValidateInvitation`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiInvitationsValidateInvitationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **invitationTokenRequest** | [**InvitationTokenRequest**](InvitationTokenRequest.md) |  | 

### Return type

[**InvitationFactsPublic**](InvitationFactsPublic.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

