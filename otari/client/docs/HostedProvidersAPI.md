# \HostedProvidersAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**HostedProvidersAddHostedModel**](HostedProvidersAPI.md#HostedProvidersAddHostedModel) | **Post** /api/v1/hosted-providers/{provider}/models | Add Hosted Model
[**HostedProvidersAddHostedProviderRegion**](HostedProvidersAPI.md#HostedProvidersAddHostedProviderRegion) | **Post** /api/v1/hosted-providers/{provider}/regions | Add Hosted Provider Region
[**HostedProvidersApplyDeploymentProviderMigration**](HostedProvidersAPI.md#HostedProvidersApplyDeploymentProviderMigration) | **Post** /api/v1/hosted-providers/migration | Apply Deployment Provider Migration
[**HostedProvidersCreateHostedProvider**](HostedProvidersAPI.md#HostedProvidersCreateHostedProvider) | **Post** /api/v1/hosted-providers | Create Hosted Provider
[**HostedProvidersDeleteHostedProvider**](HostedProvidersAPI.md#HostedProvidersDeleteHostedProvider) | **Delete** /api/v1/hosted-providers/{provider} | Delete Hosted Provider
[**HostedProvidersDiscardDeploymentProvider**](HostedProvidersAPI.md#HostedProvidersDiscardDeploymentProvider) | **Delete** /api/v1/hosted-providers/migration/{instance} | Discard Deployment Provider
[**HostedProvidersListAvailableModels**](HostedProvidersAPI.md#HostedProvidersListAvailableModels) | **Get** /api/v1/hosted-providers/{provider}/available-models | List Available Models
[**HostedProvidersListHostedModels**](HostedProvidersAPI.md#HostedProvidersListHostedModels) | **Get** /api/v1/hosted-providers/{provider}/models | List Hosted Models
[**HostedProvidersListHostedProviders**](HostedProvidersAPI.md#HostedProvidersListHostedProviders) | **Get** /api/v1/hosted-providers | List Hosted Providers
[**HostedProvidersPreviewCatalogUpdate**](HostedProvidersAPI.md#HostedProvidersPreviewCatalogUpdate) | **Post** /api/v1/hosted-providers/catalog-update/preview | Preview Catalog Update
[**HostedProvidersPreviewDeploymentProviderMigration**](HostedProvidersAPI.md#HostedProvidersPreviewDeploymentProviderMigration) | **Get** /api/v1/hosted-providers/migration | Preview Deployment Provider Migration
[**HostedProvidersReencryptHostedProviders**](HostedProvidersAPI.md#HostedProvidersReencryptHostedProviders) | **Post** /api/v1/hosted-providers/reencrypt | Reencrypt Hosted Providers
[**HostedProvidersRefreshHostedModels**](HostedProvidersAPI.md#HostedProvidersRefreshHostedModels) | **Post** /api/v1/hosted-providers/{provider}/models/refresh | Refresh Hosted Models
[**HostedProvidersRemoveDelistedHostedModels**](HostedProvidersAPI.md#HostedProvidersRemoveDelistedHostedModels) | **Post** /api/v1/hosted-providers/{provider}/models/remove-delisted | Remove Delisted Hosted Models
[**HostedProvidersRemoveHostedModel**](HostedProvidersAPI.md#HostedProvidersRemoveHostedModel) | **Delete** /api/v1/hosted-providers/{provider}/models/{model_id} | Remove Hosted Model
[**HostedProvidersRemoveHostedProviderRegion**](HostedProvidersAPI.md#HostedProvidersRemoveHostedProviderRegion) | **Delete** /api/v1/hosted-providers/{provider}/regions/{slug} | Remove Hosted Provider Region
[**HostedProvidersResetHostedModelPrices**](HostedProvidersAPI.md#HostedProvidersResetHostedModelPrices) | **Post** /api/v1/hosted-providers/{provider}/models/reset-prices | Reset Hosted Model Prices
[**HostedProvidersSwitchHostedVendorModels**](HostedProvidersAPI.md#HostedProvidersSwitchHostedVendorModels) | **Post** /api/v1/hosted-providers/{provider}/models/switch | Switch Hosted Vendor Models
[**HostedProvidersTestHostedProvider**](HostedProvidersAPI.md#HostedProvidersTestHostedProvider) | **Post** /api/v1/hosted-providers/test | Test Hosted Provider
[**HostedProvidersUpdateCatalog**](HostedProvidersAPI.md#HostedProvidersUpdateCatalog) | **Post** /api/v1/hosted-providers/catalog-update | Update Catalog
[**HostedProvidersUpdateHostedModel**](HostedProvidersAPI.md#HostedProvidersUpdateHostedModel) | **Patch** /api/v1/hosted-providers/{provider}/models/{model_id} | Update Hosted Model
[**HostedProvidersUpdateHostedProvider**](HostedProvidersAPI.md#HostedProvidersUpdateHostedProvider) | **Patch** /api/v1/hosted-providers/{provider} | Update Hosted Provider
[**HostedProvidersUpdateHostedProviderRegion**](HostedProvidersAPI.md#HostedProvidersUpdateHostedProviderRegion) | **Patch** /api/v1/hosted-providers/{provider}/regions/{slug} | Update Hosted Provider Region
[**HostedProvidersUpdateHostedVendor**](HostedProvidersAPI.md#HostedProvidersUpdateHostedVendor) | **Patch** /api/v1/hosted-providers/{provider}/vendors | Update Hosted Vendor



## HostedProvidersAddHostedModel

> HostedModelPublic HostedProvidersAddHostedModel(ctx, provider).HostedModelCreateRequest(hostedModelCreateRequest).Execute()

Add Hosted Model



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
	provider := "provider_example" // string | 
	hostedModelCreateRequest := *openapiclient.NewHostedModelCreateRequest("Model_example") // HostedModelCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersAddHostedModel(context.Background(), provider).HostedModelCreateRequest(hostedModelCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersAddHostedModel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersAddHostedModel`: HostedModelPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersAddHostedModel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersAddHostedModelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedModelCreateRequest** | [**HostedModelCreateRequest**](HostedModelCreateRequest.md) |  | 

### Return type

[**HostedModelPublic**](HostedModelPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersAddHostedProviderRegion

> HostedProviderPublic HostedProvidersAddHostedProviderRegion(ctx, provider).HostedProviderRegionCreateRequest(hostedProviderRegionCreateRequest).Execute()

Add Hosted Provider Region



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
	provider := "provider_example" // string | 
	hostedProviderRegionCreateRequest := *openapiclient.NewHostedProviderRegionCreateRequest("Label_example", "Slug_example") // HostedProviderRegionCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersAddHostedProviderRegion(context.Background(), provider).HostedProviderRegionCreateRequest(hostedProviderRegionCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersAddHostedProviderRegion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersAddHostedProviderRegion`: HostedProviderPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersAddHostedProviderRegion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersAddHostedProviderRegionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedProviderRegionCreateRequest** | [**HostedProviderRegionCreateRequest**](HostedProviderRegionCreateRequest.md) |  | 

### Return type

[**HostedProviderPublic**](HostedProviderPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersApplyDeploymentProviderMigration

> DeploymentProviderMigrationPublic HostedProvidersApplyDeploymentProviderMigration(ctx).DeploymentProviderMigrationRequest(deploymentProviderMigrationRequest).Execute()

Apply Deployment Provider Migration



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
	deploymentProviderMigrationRequest := *openapiclient.NewDeploymentProviderMigrationRequest() // DeploymentProviderMigrationRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersApplyDeploymentProviderMigration(context.Background()).DeploymentProviderMigrationRequest(deploymentProviderMigrationRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersApplyDeploymentProviderMigration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersApplyDeploymentProviderMigration`: DeploymentProviderMigrationPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersApplyDeploymentProviderMigration`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersApplyDeploymentProviderMigrationRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **deploymentProviderMigrationRequest** | [**DeploymentProviderMigrationRequest**](DeploymentProviderMigrationRequest.md) |  | 

### Return type

[**DeploymentProviderMigrationPublic**](DeploymentProviderMigrationPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersCreateHostedProvider

> HostedProviderPublic HostedProvidersCreateHostedProvider(ctx).HostedProviderCreateRequest(hostedProviderCreateRequest).Execute()

Create Hosted Provider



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
	hostedProviderCreateRequest := *openapiclient.NewHostedProviderCreateRequest("Provider_example") // HostedProviderCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersCreateHostedProvider(context.Background()).HostedProviderCreateRequest(hostedProviderCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersCreateHostedProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersCreateHostedProvider`: HostedProviderPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersCreateHostedProvider`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersCreateHostedProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostedProviderCreateRequest** | [**HostedProviderCreateRequest**](HostedProviderCreateRequest.md) |  | 

### Return type

[**HostedProviderPublic**](HostedProviderPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersDeleteHostedProvider

> Message HostedProvidersDeleteHostedProvider(ctx, provider).Execute()

Delete Hosted Provider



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
	provider := "provider_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersDeleteHostedProvider(context.Background(), provider).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersDeleteHostedProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersDeleteHostedProvider`: Message
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersDeleteHostedProvider`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersDeleteHostedProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**Message**](Message.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersDiscardDeploymentProvider

> HostedProvidersDiscardDeploymentProvider(ctx, instance).Execute()

Discard Deployment Provider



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
	instance := "instance_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.HostedProvidersAPI.HostedProvidersDiscardDeploymentProvider(context.Background(), instance).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersDiscardDeploymentProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**instance** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersDiscardDeploymentProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

 (empty response body)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersListAvailableModels

> HostedAvailableModelsPublic HostedProvidersListAvailableModels(ctx, provider).Execute()

List Available Models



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
	provider := "provider_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersListAvailableModels(context.Background(), provider).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersListAvailableModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersListAvailableModels`: HostedAvailableModelsPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersListAvailableModels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersListAvailableModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HostedAvailableModelsPublic**](HostedAvailableModelsPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersListHostedModels

> HostedModelsPublic HostedProvidersListHostedModels(ctx, provider).Skip(skip).Limit(limit).Type_(type_).Search(search).Enabled(enabled).Vendor(vendor).Delisted(delisted).Execute()

List Hosted Models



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
	provider := "provider_example" // string | 
	skip := int32(56) // int32 |  (optional) (default to 0)
	limit := int32(56) // int32 |  (optional) (default to 500)
	type_ := "type__example" // string | Only models of this kind; `unknown` for those no source names a kind for (optional)
	search := "search_example" // string | Only models whose name contains this text, case-insensitively (optional)
	enabled := true // bool | Only models served (`true`) or only models withheld (`false`), a model of a vendor switched off counting as withheld (optional)
	vendor := "vendor_example" // string | Only models made by this vendor, `Other` for those nothing names one for (optional)
	delisted := true // bool | Only models the provider no longer lists (`true`) or only models it still lists (`false`) (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersListHostedModels(context.Background(), provider).Skip(skip).Limit(limit).Type_(type_).Search(search).Enabled(enabled).Vendor(vendor).Delisted(delisted).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersListHostedModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersListHostedModels`: HostedModelsPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersListHostedModels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersListHostedModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **skip** | **int32** |  | [default to 0]
 **limit** | **int32** |  | [default to 500]
 **type_** | **string** | Only models of this kind; &#x60;unknown&#x60; for those no source names a kind for | 
 **search** | **string** | Only models whose name contains this text, case-insensitively | 
 **enabled** | **bool** | Only models served (&#x60;true&#x60;) or only models withheld (&#x60;false&#x60;), a model of a vendor switched off counting as withheld | 
 **vendor** | **string** | Only models made by this vendor, &#x60;Other&#x60; for those nothing names one for | 
 **delisted** | **bool** | Only models the provider no longer lists (&#x60;true&#x60;) or only models it still lists (&#x60;false&#x60;) | 

### Return type

[**HostedModelsPublic**](HostedModelsPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersListHostedProviders

> HostedProvidersPublic HostedProvidersListHostedProviders(ctx).Skip(skip).Limit(limit).Execute()

List Hosted Providers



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
	skip := int32(56) // int32 |  (optional) (default to 0)
	limit := int32(56) // int32 |  (optional) (default to 100)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersListHostedProviders(context.Background()).Skip(skip).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersListHostedProviders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersListHostedProviders`: HostedProvidersPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersListHostedProviders`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersListHostedProvidersRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **skip** | **int32** |  | [default to 0]
 **limit** | **int32** |  | [default to 100]

### Return type

[**HostedProvidersPublic**](HostedProvidersPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersPreviewCatalogUpdate

> HostedCatalogUpdatePreviewPublic HostedProvidersPreviewCatalogUpdate(ctx).HostedCatalogUpdatePreviewRequest(hostedCatalogUpdatePreviewRequest).Execute()

Preview Catalog Update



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
	hostedCatalogUpdatePreviewRequest := *openapiclient.NewHostedCatalogUpdatePreviewRequest() // HostedCatalogUpdatePreviewRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersPreviewCatalogUpdate(context.Background()).HostedCatalogUpdatePreviewRequest(hostedCatalogUpdatePreviewRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersPreviewCatalogUpdate``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersPreviewCatalogUpdate`: HostedCatalogUpdatePreviewPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersPreviewCatalogUpdate`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersPreviewCatalogUpdateRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostedCatalogUpdatePreviewRequest** | [**HostedCatalogUpdatePreviewRequest**](HostedCatalogUpdatePreviewRequest.md) |  | 

### Return type

[**HostedCatalogUpdatePreviewPublic**](HostedCatalogUpdatePreviewPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersPreviewDeploymentProviderMigration

> DeploymentProviderMigrationPublic HostedProvidersPreviewDeploymentProviderMigration(ctx).Execute()

Preview Deployment Provider Migration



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
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersPreviewDeploymentProviderMigration(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersPreviewDeploymentProviderMigration``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersPreviewDeploymentProviderMigration`: DeploymentProviderMigrationPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersPreviewDeploymentProviderMigration`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersPreviewDeploymentProviderMigrationRequest struct via the builder pattern


### Return type

[**DeploymentProviderMigrationPublic**](DeploymentProviderMigrationPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersReencryptHostedProviders

> HostedProvidersReencryptPublic HostedProvidersReencryptHostedProviders(ctx).Execute()

Reencrypt Hosted Providers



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
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersReencryptHostedProviders(context.Background()).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersReencryptHostedProviders``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersReencryptHostedProviders`: HostedProvidersReencryptPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersReencryptHostedProviders`: %v\n", resp)
}
```

### Path Parameters

This endpoint does not need any parameter.

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersReencryptHostedProvidersRequest struct via the builder pattern


### Return type

[**HostedProvidersReencryptPublic**](HostedProvidersReencryptPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersRefreshHostedModels

> HostedModelsRefreshPublic HostedProvidersRefreshHostedModels(ctx, provider).Execute()

Refresh Hosted Models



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
	provider := "provider_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersRefreshHostedModels(context.Background(), provider).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersRefreshHostedModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersRefreshHostedModels`: HostedModelsRefreshPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersRefreshHostedModels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersRefreshHostedModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**HostedModelsRefreshPublic**](HostedModelsRefreshPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersRemoveDelistedHostedModels

> HostedDelistedRemovePublic HostedProvidersRemoveDelistedHostedModels(ctx, provider).HostedDelistedRemoveRequest(hostedDelistedRemoveRequest).Execute()

Remove Delisted Hosted Models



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
	provider := "provider_example" // string | 
	hostedDelistedRemoveRequest := *openapiclient.NewHostedDelistedRemoveRequest() // HostedDelistedRemoveRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersRemoveDelistedHostedModels(context.Background(), provider).HostedDelistedRemoveRequest(hostedDelistedRemoveRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersRemoveDelistedHostedModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersRemoveDelistedHostedModels`: HostedDelistedRemovePublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersRemoveDelistedHostedModels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersRemoveDelistedHostedModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedDelistedRemoveRequest** | [**HostedDelistedRemoveRequest**](HostedDelistedRemoveRequest.md) |  | 

### Return type

[**HostedDelistedRemovePublic**](HostedDelistedRemovePublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersRemoveHostedModel

> Message HostedProvidersRemoveHostedModel(ctx, provider, modelId).Execute()

Remove Hosted Model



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
	provider := "provider_example" // string | 
	modelId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersRemoveHostedModel(context.Background(), provider, modelId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersRemoveHostedModel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersRemoveHostedModel`: Message
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersRemoveHostedModel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 
**modelId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersRemoveHostedModelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**Message**](Message.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersRemoveHostedProviderRegion

> HostedProviderPublic HostedProvidersRemoveHostedProviderRegion(ctx, provider, slug).Execute()

Remove Hosted Provider Region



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
	provider := "provider_example" // string | 
	slug := "slug_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersRemoveHostedProviderRegion(context.Background(), provider, slug).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersRemoveHostedProviderRegion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersRemoveHostedProviderRegion`: HostedProviderPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersRemoveHostedProviderRegion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 
**slug** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersRemoveHostedProviderRegionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**HostedProviderPublic**](HostedProviderPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersResetHostedModelPrices

> HostedPriceResetPublic HostedProvidersResetHostedModelPrices(ctx, provider).HostedPriceResetRequest(hostedPriceResetRequest).Execute()

Reset Hosted Model Prices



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
	provider := "provider_example" // string | 
	hostedPriceResetRequest := *openapiclient.NewHostedPriceResetRequest() // HostedPriceResetRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersResetHostedModelPrices(context.Background(), provider).HostedPriceResetRequest(hostedPriceResetRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersResetHostedModelPrices``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersResetHostedModelPrices`: HostedPriceResetPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersResetHostedModelPrices`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersResetHostedModelPricesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedPriceResetRequest** | [**HostedPriceResetRequest**](HostedPriceResetRequest.md) |  | 

### Return type

[**HostedPriceResetPublic**](HostedPriceResetPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersSwitchHostedVendorModels

> HostedVendorModelsSwitchPublic HostedProvidersSwitchHostedVendorModels(ctx, provider).HostedVendorModelsSwitchRequest(hostedVendorModelsSwitchRequest).Execute()

Switch Hosted Vendor Models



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
	provider := "provider_example" // string | 
	hostedVendorModelsSwitchRequest := *openapiclient.NewHostedVendorModelsSwitchRequest(false, "Vendor_example") // HostedVendorModelsSwitchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersSwitchHostedVendorModels(context.Background(), provider).HostedVendorModelsSwitchRequest(hostedVendorModelsSwitchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersSwitchHostedVendorModels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersSwitchHostedVendorModels`: HostedVendorModelsSwitchPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersSwitchHostedVendorModels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersSwitchHostedVendorModelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedVendorModelsSwitchRequest** | [**HostedVendorModelsSwitchRequest**](HostedVendorModelsSwitchRequest.md) |  | 

### Return type

[**HostedVendorModelsSwitchPublic**](HostedVendorModelsSwitchPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersTestHostedProvider

> HostedProviderTestPublic HostedProvidersTestHostedProvider(ctx).HostedProviderTestRequest(hostedProviderTestRequest).Execute()

Test Hosted Provider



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
	hostedProviderTestRequest := *openapiclient.NewHostedProviderTestRequest("Provider_example") // HostedProviderTestRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersTestHostedProvider(context.Background()).HostedProviderTestRequest(hostedProviderTestRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersTestHostedProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersTestHostedProvider`: HostedProviderTestPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersTestHostedProvider`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersTestHostedProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostedProviderTestRequest** | [**HostedProviderTestRequest**](HostedProviderTestRequest.md) |  | 

### Return type

[**HostedProviderTestPublic**](HostedProviderTestPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersUpdateCatalog

> HostedCatalogUpdatePublic HostedProvidersUpdateCatalog(ctx).HostedCatalogUpdateRequest(hostedCatalogUpdateRequest).Execute()

Update Catalog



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
	hostedCatalogUpdateRequest := *openapiclient.NewHostedCatalogUpdateRequest() // HostedCatalogUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersUpdateCatalog(context.Background()).HostedCatalogUpdateRequest(hostedCatalogUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersUpdateCatalog``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersUpdateCatalog`: HostedCatalogUpdatePublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersUpdateCatalog`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersUpdateCatalogRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **hostedCatalogUpdateRequest** | [**HostedCatalogUpdateRequest**](HostedCatalogUpdateRequest.md) |  | 

### Return type

[**HostedCatalogUpdatePublic**](HostedCatalogUpdatePublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersUpdateHostedModel

> HostedModelPublic HostedProvidersUpdateHostedModel(ctx, provider, modelId).HostedModelUpdateRequest(hostedModelUpdateRequest).Execute()

Update Hosted Model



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
	provider := "provider_example" // string | 
	modelId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	hostedModelUpdateRequest := *openapiclient.NewHostedModelUpdateRequest() // HostedModelUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersUpdateHostedModel(context.Background(), provider, modelId).HostedModelUpdateRequest(hostedModelUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersUpdateHostedModel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersUpdateHostedModel`: HostedModelPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersUpdateHostedModel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 
**modelId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersUpdateHostedModelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **hostedModelUpdateRequest** | [**HostedModelUpdateRequest**](HostedModelUpdateRequest.md) |  | 

### Return type

[**HostedModelPublic**](HostedModelPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersUpdateHostedProvider

> HostedProviderPublic HostedProvidersUpdateHostedProvider(ctx, provider).HostedProviderUpdateRequest(hostedProviderUpdateRequest).Execute()

Update Hosted Provider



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
	provider := "provider_example" // string | 
	hostedProviderUpdateRequest := *openapiclient.NewHostedProviderUpdateRequest() // HostedProviderUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersUpdateHostedProvider(context.Background(), provider).HostedProviderUpdateRequest(hostedProviderUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersUpdateHostedProvider``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersUpdateHostedProvider`: HostedProviderPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersUpdateHostedProvider`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersUpdateHostedProviderRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedProviderUpdateRequest** | [**HostedProviderUpdateRequest**](HostedProviderUpdateRequest.md) |  | 

### Return type

[**HostedProviderPublic**](HostedProviderPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersUpdateHostedProviderRegion

> HostedProviderPublic HostedProvidersUpdateHostedProviderRegion(ctx, provider, slug).HostedProviderRegionUpdateRequest(hostedProviderRegionUpdateRequest).Execute()

Update Hosted Provider Region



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
	provider := "provider_example" // string | 
	slug := "slug_example" // string | 
	hostedProviderRegionUpdateRequest := *openapiclient.NewHostedProviderRegionUpdateRequest() // HostedProviderRegionUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersUpdateHostedProviderRegion(context.Background(), provider, slug).HostedProviderRegionUpdateRequest(hostedProviderRegionUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersUpdateHostedProviderRegion``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersUpdateHostedProviderRegion`: HostedProviderPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersUpdateHostedProviderRegion`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 
**slug** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersUpdateHostedProviderRegionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **hostedProviderRegionUpdateRequest** | [**HostedProviderRegionUpdateRequest**](HostedProviderRegionUpdateRequest.md) |  | 

### Return type

[**HostedProviderPublic**](HostedProviderPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## HostedProvidersUpdateHostedVendor

> HostedVendorPublic HostedProvidersUpdateHostedVendor(ctx, provider).HostedVendorUpdateRequest(hostedVendorUpdateRequest).Execute()

Update Hosted Vendor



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
	provider := "provider_example" // string | 
	hostedVendorUpdateRequest := *openapiclient.NewHostedVendorUpdateRequest(false, "Vendor_example") // HostedVendorUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.HostedProvidersAPI.HostedProvidersUpdateHostedVendor(context.Background(), provider).HostedVendorUpdateRequest(hostedVendorUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `HostedProvidersAPI.HostedProvidersUpdateHostedVendor``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `HostedProvidersUpdateHostedVendor`: HostedVendorPublic
	fmt.Fprintf(os.Stdout, "Response from `HostedProvidersAPI.HostedProvidersUpdateHostedVendor`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**provider** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiHostedProvidersUpdateHostedVendorRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **hostedVendorUpdateRequest** | [**HostedVendorUpdateRequest**](HostedVendorUpdateRequest.md) |  | 

### Return type

[**HostedVendorPublic**](HostedVendorPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

