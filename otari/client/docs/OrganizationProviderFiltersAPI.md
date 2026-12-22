# \OrganizationProviderFiltersAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**OrganizationProviderFiltersGetOrganizationProviderFilters**](OrganizationProviderFiltersAPI.md#OrganizationProviderFiltersGetOrganizationProviderFilters) | **Get** /api/v1/organizations/me/provider-filters | Get Organization Provider Filters
[**OrganizationProviderFiltersSetOrganizationProviderFilters**](OrganizationProviderFiltersAPI.md#OrganizationProviderFiltersSetOrganizationProviderFilters) | **Put** /api/v1/organizations/me/provider-filters | Set Organization Provider Filters



## OrganizationProviderFiltersGetOrganizationProviderFilters

> OrganizationProviderFiltersPublic OrganizationProviderFiltersGetOrganizationProviderFilters(ctx).Execute()

Get Organization Provider Filters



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
	resp, r, err := apiClient.OrganizationProviderFiltersAPI.OrganizationProviderFiltersGetOrganizationProviderFilters(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrganizationProviderFiltersAPI.OrganizationProviderFiltersGetOrganizationProviderFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OrganizationProviderFiltersGetOrganizationProviderFilters`: OrganizationProviderFiltersPublic
	fmt.Fprintf(os.Stdout, "Response from `OrganizationProviderFiltersAPI.OrganizationProviderFiltersGetOrganizationProviderFilters`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiOrganizationProviderFiltersGetOrganizationProviderFiltersRequest struct via the builder pattern


### Return type

[**OrganizationProviderFiltersPublic**](OrganizationProviderFiltersPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## OrganizationProviderFiltersSetOrganizationProviderFilters

> OrganizationProviderFiltersPublic OrganizationProviderFiltersSetOrganizationProviderFilters(ctx).OrganizationProviderFiltersRequest(organizationProviderFiltersRequest).Execute()

Set Organization Provider Filters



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
	organizationProviderFiltersRequest := *openapiclient.NewOrganizationProviderFiltersRequest() // OrganizationProviderFiltersRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.OrganizationProviderFiltersAPI.OrganizationProviderFiltersSetOrganizationProviderFilters(context.Background()).OrganizationProviderFiltersRequest(organizationProviderFiltersRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OrganizationProviderFiltersAPI.OrganizationProviderFiltersSetOrganizationProviderFilters``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `OrganizationProviderFiltersSetOrganizationProviderFilters`: OrganizationProviderFiltersPublic
	fmt.Fprintf(os.Stdout, "Response from `OrganizationProviderFiltersAPI.OrganizationProviderFiltersSetOrganizationProviderFilters`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiOrganizationProviderFiltersSetOrganizationProviderFiltersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **organizationProviderFiltersRequest** | [**OrganizationProviderFiltersRequest**](OrganizationProviderFiltersRequest.md) |  | 

### Return type

[**OrganizationProviderFiltersPublic**](OrganizationProviderFiltersPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

