# \VectorStoresAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**VectorStoresCreateVectorStore**](VectorStoresAPI.md#VectorStoresCreateVectorStore) | **Post** /api/v1/vector_stores | Create Vector Store
[**VectorStoresCreateVectorStoreFile**](VectorStoresAPI.md#VectorStoresCreateVectorStoreFile) | **Post** /api/v1/vector_stores/{vector_store_id}/files | Create Vector Store File
[**VectorStoresDeleteManagedVectorStore**](VectorStoresAPI.md#VectorStoresDeleteManagedVectorStore) | **Delete** /api/v1/workspaces/{workspace_id}/vector-stores/{vector_store_id} | Delete Managed Vector Store
[**VectorStoresDeleteVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresDeleteVectorDatabaseConnection) | **Delete** /api/v1/workspaces/{workspace_id}/vector-database | Delete Vector Database Connection
[**VectorStoresDeleteVectorStore**](VectorStoresAPI.md#VectorStoresDeleteVectorStore) | **Delete** /api/v1/vector_stores/{vector_store_id} | Delete Vector Store
[**VectorStoresDeleteVectorStoreFile**](VectorStoresAPI.md#VectorStoresDeleteVectorStoreFile) | **Delete** /api/v1/vector_stores/{vector_store_id}/files/{file_id} | Delete Vector Store File
[**VectorStoresForgetVectorStore**](VectorStoresAPI.md#VectorStoresForgetVectorStore) | **Post** /api/v1/workspaces/{workspace_id}/vector-stores/{vector_store_id}/forget | Forget Vector Store
[**VectorStoresGetVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresGetVectorDatabaseConnection) | **Get** /api/v1/workspaces/{workspace_id}/vector-database | Get Vector Database Connection
[**VectorStoresGetVectorStore**](VectorStoresAPI.md#VectorStoresGetVectorStore) | **Get** /api/v1/vector_stores/{vector_store_id} | Get Vector Store
[**VectorStoresGetVectorStoreFile**](VectorStoresAPI.md#VectorStoresGetVectorStoreFile) | **Get** /api/v1/vector_stores/{vector_store_id}/files/{file_id} | Get Vector Store File
[**VectorStoresListAllForgottenVectorStores**](VectorStoresAPI.md#VectorStoresListAllForgottenVectorStores) | **Get** /api/v1/forgotten-vector-stores | List All Forgotten Vector Stores
[**VectorStoresListForgottenVectorStores**](VectorStoresAPI.md#VectorStoresListForgottenVectorStores) | **Get** /api/v1/workspaces/{workspace_id}/vector-stores/forgotten | List Forgotten Vector Stores
[**VectorStoresListManagedVectorStores**](VectorStoresAPI.md#VectorStoresListManagedVectorStores) | **Get** /api/v1/workspaces/{workspace_id}/vector-stores | List Managed Vector Stores
[**VectorStoresListVectorStoreFiles**](VectorStoresAPI.md#VectorStoresListVectorStoreFiles) | **Get** /api/v1/vector_stores/{vector_store_id}/files | List Vector Store Files
[**VectorStoresListVectorStores**](VectorStoresAPI.md#VectorStoresListVectorStores) | **Get** /api/v1/vector_stores | List Vector Stores
[**VectorStoresModifyVectorStore**](VectorStoresAPI.md#VectorStoresModifyVectorStore) | **Post** /api/v1/vector_stores/{vector_store_id} | Modify Vector Store
[**VectorStoresPutVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresPutVectorDatabaseConnection) | **Put** /api/v1/workspaces/{workspace_id}/vector-database | Put Vector Database Connection
[**VectorStoresSearchVectorStore**](VectorStoresAPI.md#VectorStoresSearchVectorStore) | **Post** /api/v1/vector_stores/{vector_store_id}/search | Search Vector Store
[**VectorStoresTestVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresTestVectorDatabaseConnection) | **Post** /api/v1/workspaces/{workspace_id}/vector-database/test | Test Vector Database Connection
[**VectorStoresUpdateVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresUpdateVectorDatabaseConnection) | **Patch** /api/v1/workspaces/{workspace_id}/vector-database | Update Vector Database Connection
[**VectorStoresUpdateVectorStoreFile**](VectorStoresAPI.md#VectorStoresUpdateVectorStoreFile) | **Post** /api/v1/vector_stores/{vector_store_id}/files/{file_id} | Update Vector Store File



## VectorStoresCreateVectorStore

> VectorStoreObject VectorStoresCreateVectorStore(ctx).VectorStoreCreateRequest(vectorStoreCreateRequest).Execute()

Create Vector Store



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
	vectorStoreCreateRequest := *openapiclient.NewVectorStoreCreateRequest() // VectorStoreCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresCreateVectorStore(context.Background()).VectorStoreCreateRequest(vectorStoreCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresCreateVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresCreateVectorStore`: VectorStoreObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresCreateVectorStore`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresCreateVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **vectorStoreCreateRequest** | [**VectorStoreCreateRequest**](VectorStoreCreateRequest.md) |  | 

### Return type

[**VectorStoreObject**](VectorStoreObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresCreateVectorStoreFile

> VectorStoreFileObject VectorStoresCreateVectorStoreFile(ctx, vectorStoreId).VectorStoreFileCreateRequest(vectorStoreFileCreateRequest).Execute()

Create Vector Store File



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
	vectorStoreId := "vectorStoreId_example" // string | 
	vectorStoreFileCreateRequest := *openapiclient.NewVectorStoreFileCreateRequest("FileId_example") // VectorStoreFileCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresCreateVectorStoreFile(context.Background(), vectorStoreId).VectorStoreFileCreateRequest(vectorStoreFileCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresCreateVectorStoreFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresCreateVectorStoreFile`: VectorStoreFileObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresCreateVectorStoreFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresCreateVectorStoreFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **vectorStoreFileCreateRequest** | [**VectorStoreFileCreateRequest**](VectorStoreFileCreateRequest.md) |  | 

### Return type

[**VectorStoreFileObject**](VectorStoreFileObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresDeleteManagedVectorStore

> VectorStoreDeleted VectorStoresDeleteManagedVectorStore(ctx, workspaceId, vectorStoreId).Execute()

Delete Managed Vector Store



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	vectorStoreId := "vectorStoreId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresDeleteManagedVectorStore(context.Background(), workspaceId, vectorStoreId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresDeleteManagedVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresDeleteManagedVectorStore`: VectorStoreDeleted
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresDeleteManagedVectorStore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresDeleteManagedVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreDeleted**](VectorStoreDeleted.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresDeleteVectorDatabaseConnection

> VectorStoresDeleteVectorDatabaseConnection(ctx, workspaceId).Execute()

Delete Vector Database Connection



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.VectorStoresAPI.VectorStoresDeleteVectorDatabaseConnection(context.Background(), workspaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresDeleteVectorDatabaseConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresDeleteVectorDatabaseConnectionRequest struct via the builder pattern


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


## VectorStoresDeleteVectorStore

> VectorStoreDeleted VectorStoresDeleteVectorStore(ctx, vectorStoreId).Execute()

Delete Vector Store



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
	vectorStoreId := "vectorStoreId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresDeleteVectorStore(context.Background(), vectorStoreId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresDeleteVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresDeleteVectorStore`: VectorStoreDeleted
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresDeleteVectorStore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresDeleteVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VectorStoreDeleted**](VectorStoreDeleted.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresDeleteVectorStoreFile

> VectorStoreFileDeleted VectorStoresDeleteVectorStoreFile(ctx, vectorStoreId, fileId).Execute()

Delete Vector Store File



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
	vectorStoreId := "vectorStoreId_example" // string | 
	fileId := "fileId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresDeleteVectorStoreFile(context.Background(), vectorStoreId, fileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresDeleteVectorStoreFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresDeleteVectorStoreFile`: VectorStoreFileDeleted
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresDeleteVectorStoreFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**fileId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresDeleteVectorStoreFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreFileDeleted**](VectorStoreFileDeleted.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresForgetVectorStore

> ForgottenVectorStorePublic VectorStoresForgetVectorStore(ctx, workspaceId, vectorStoreId).Execute()

Forget Vector Store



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	vectorStoreId := "vectorStoreId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresForgetVectorStore(context.Background(), workspaceId, vectorStoreId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresForgetVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresForgetVectorStore`: ForgottenVectorStorePublic
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresForgetVectorStore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresForgetVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**ForgottenVectorStorePublic**](ForgottenVectorStorePublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresGetVectorDatabaseConnection

> VectorDatabaseConnectionPublic VectorStoresGetVectorDatabaseConnection(ctx, workspaceId).Execute()

Get Vector Database Connection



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresGetVectorDatabaseConnection(context.Background(), workspaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresGetVectorDatabaseConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresGetVectorDatabaseConnection`: VectorDatabaseConnectionPublic
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresGetVectorDatabaseConnection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresGetVectorDatabaseConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VectorDatabaseConnectionPublic**](VectorDatabaseConnectionPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresGetVectorStore

> VectorStoreObject VectorStoresGetVectorStore(ctx, vectorStoreId).Execute()

Get Vector Store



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
	vectorStoreId := "vectorStoreId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresGetVectorStore(context.Background(), vectorStoreId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresGetVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresGetVectorStore`: VectorStoreObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresGetVectorStore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresGetVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VectorStoreObject**](VectorStoreObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresGetVectorStoreFile

> VectorStoreFileObject VectorStoresGetVectorStoreFile(ctx, vectorStoreId, fileId).Execute()

Get Vector Store File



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
	vectorStoreId := "vectorStoreId_example" // string | 
	fileId := "fileId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresGetVectorStoreFile(context.Background(), vectorStoreId, fileId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresGetVectorStoreFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresGetVectorStoreFile`: VectorStoreFileObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresGetVectorStoreFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**fileId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresGetVectorStoreFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreFileObject**](VectorStoreFileObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresListAllForgottenVectorStores

> ForgottenVectorStoreList VectorStoresListAllForgottenVectorStores(ctx).WorkspaceId(workspaceId).Limit(limit).Order(order).After(after).Before(before).Execute()

List All Forgotten Vector Stores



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only this workspace's records. (optional)
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListAllForgottenVectorStores(context.Background()).WorkspaceId(workspaceId).Limit(limit).Order(order).After(after).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListAllForgottenVectorStores``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListAllForgottenVectorStores`: ForgottenVectorStoreList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListAllForgottenVectorStores`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListAllForgottenVectorStoresRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **workspaceId** | **string** | Only this workspace&#39;s records. | 
 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 

### Return type

[**ForgottenVectorStoreList**](ForgottenVectorStoreList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresListForgottenVectorStores

> ForgottenVectorStoreList VectorStoresListForgottenVectorStores(ctx, workspaceId).Limit(limit).Order(order).After(after).Before(before).Execute()

List Forgotten Vector Stores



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListForgottenVectorStores(context.Background(), workspaceId).Limit(limit).Order(order).After(after).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListForgottenVectorStores``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListForgottenVectorStores`: ForgottenVectorStoreList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListForgottenVectorStores`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListForgottenVectorStoresRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 

### Return type

[**ForgottenVectorStoreList**](ForgottenVectorStoreList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresListManagedVectorStores

> ManagedVectorStoreList VectorStoresListManagedVectorStores(ctx, workspaceId).Limit(limit).Order(order).After(after).Before(before).Execute()

List Managed Vector Stores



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListManagedVectorStores(context.Background(), workspaceId).Limit(limit).Order(order).After(after).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListManagedVectorStores``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListManagedVectorStores`: ManagedVectorStoreList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListManagedVectorStores`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListManagedVectorStoresRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 

### Return type

[**ManagedVectorStoreList**](ManagedVectorStoreList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresListVectorStoreFiles

> VectorStoreFileList VectorStoresListVectorStoreFiles(ctx, vectorStoreId).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()

List Vector Store Files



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
	vectorStoreId := "vectorStoreId_example" // string | 
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)
	filter := "filter_example" // string | Only files at this status. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListVectorStoreFiles(context.Background(), vectorStoreId).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListVectorStoreFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListVectorStoreFiles`: VectorStoreFileList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListVectorStoreFiles`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListVectorStoreFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 
 **filter** | **string** | Only files at this status. | 

### Return type

[**VectorStoreFileList**](VectorStoreFileList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresListVectorStores

> VectorStoreList VectorStoresListVectorStores(ctx).Limit(limit).Order(order).After(after).Before(before).Execute()

List Vector Stores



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
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListVectorStores(context.Background()).Limit(limit).Order(order).After(after).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListVectorStores``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListVectorStores`: VectorStoreList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListVectorStores`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListVectorStoresRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 

### Return type

[**VectorStoreList**](VectorStoreList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresModifyVectorStore

> VectorStoreObject VectorStoresModifyVectorStore(ctx, vectorStoreId).VectorStoreUpdateRequest(vectorStoreUpdateRequest).Execute()

Modify Vector Store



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
	vectorStoreId := "vectorStoreId_example" // string | 
	vectorStoreUpdateRequest := *openapiclient.NewVectorStoreUpdateRequest() // VectorStoreUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresModifyVectorStore(context.Background(), vectorStoreId).VectorStoreUpdateRequest(vectorStoreUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresModifyVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresModifyVectorStore`: VectorStoreObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresModifyVectorStore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresModifyVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **vectorStoreUpdateRequest** | [**VectorStoreUpdateRequest**](VectorStoreUpdateRequest.md) |  | 

### Return type

[**VectorStoreObject**](VectorStoreObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresPutVectorDatabaseConnection

> VectorDatabaseConnectionPublic VectorStoresPutVectorDatabaseConnection(ctx, workspaceId).VectorDatabaseConnectionWrite(vectorDatabaseConnectionWrite).Execute()

Put Vector Database Connection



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	vectorDatabaseConnectionWrite := *openapiclient.NewVectorDatabaseConnectionWrite("ApiBase_example", "Provider_example") // VectorDatabaseConnectionWrite | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresPutVectorDatabaseConnection(context.Background(), workspaceId).VectorDatabaseConnectionWrite(vectorDatabaseConnectionWrite).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresPutVectorDatabaseConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresPutVectorDatabaseConnection`: VectorDatabaseConnectionPublic
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresPutVectorDatabaseConnection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresPutVectorDatabaseConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **vectorDatabaseConnectionWrite** | [**VectorDatabaseConnectionWrite**](VectorDatabaseConnectionWrite.md) |  | 

### Return type

[**VectorDatabaseConnectionPublic**](VectorDatabaseConnectionPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresSearchVectorStore

> VectorStoreSearchResultsPage VectorStoresSearchVectorStore(ctx, vectorStoreId).VectorStoreSearchRequest(vectorStoreSearchRequest).Execute()

Search Vector Store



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
	vectorStoreId := "vectorStoreId_example" // string | 
	vectorStoreSearchRequest := *openapiclient.NewVectorStoreSearchRequest(*openapiclient.NewQuery()) // VectorStoreSearchRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresSearchVectorStore(context.Background(), vectorStoreId).VectorStoreSearchRequest(vectorStoreSearchRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresSearchVectorStore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresSearchVectorStore`: VectorStoreSearchResultsPage
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresSearchVectorStore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresSearchVectorStoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **vectorStoreSearchRequest** | [**VectorStoreSearchRequest**](VectorStoreSearchRequest.md) |  | 

### Return type

[**VectorStoreSearchResultsPage**](VectorStoreSearchResultsPage.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresTestVectorDatabaseConnection

> VectorDatabaseConnectionPublic VectorStoresTestVectorDatabaseConnection(ctx, workspaceId).Execute()

Test Vector Database Connection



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresTestVectorDatabaseConnection(context.Background(), workspaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresTestVectorDatabaseConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresTestVectorDatabaseConnection`: VectorDatabaseConnectionPublic
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresTestVectorDatabaseConnection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresTestVectorDatabaseConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VectorDatabaseConnectionPublic**](VectorDatabaseConnectionPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresUpdateVectorDatabaseConnection

> VectorDatabaseConnectionPublic VectorStoresUpdateVectorDatabaseConnection(ctx, workspaceId).VectorDatabaseConnectionUpdate(vectorDatabaseConnectionUpdate).Execute()

Update Vector Database Connection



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | 
	vectorDatabaseConnectionUpdate := *openapiclient.NewVectorDatabaseConnectionUpdate() // VectorDatabaseConnectionUpdate | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresUpdateVectorDatabaseConnection(context.Background(), workspaceId).VectorDatabaseConnectionUpdate(vectorDatabaseConnectionUpdate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresUpdateVectorDatabaseConnection``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresUpdateVectorDatabaseConnection`: VectorDatabaseConnectionPublic
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresUpdateVectorDatabaseConnection`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspaceId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresUpdateVectorDatabaseConnectionRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **vectorDatabaseConnectionUpdate** | [**VectorDatabaseConnectionUpdate**](VectorDatabaseConnectionUpdate.md) |  | 

### Return type

[**VectorDatabaseConnectionPublic**](VectorDatabaseConnectionPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresUpdateVectorStoreFile

> VectorStoreFileObject VectorStoresUpdateVectorStoreFile(ctx, vectorStoreId, fileId).VectorStoreFileUpdateRequest(vectorStoreFileUpdateRequest).Execute()

Update Vector Store File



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
	vectorStoreId := "vectorStoreId_example" // string | 
	fileId := "fileId_example" // string | 
	vectorStoreFileUpdateRequest := *openapiclient.NewVectorStoreFileUpdateRequest(map[string]AttributesValue{"key": *openapiclient.NewAttributesValue()}) // VectorStoreFileUpdateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresUpdateVectorStoreFile(context.Background(), vectorStoreId, fileId).VectorStoreFileUpdateRequest(vectorStoreFileUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresUpdateVectorStoreFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresUpdateVectorStoreFile`: VectorStoreFileObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresUpdateVectorStoreFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**fileId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresUpdateVectorStoreFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **vectorStoreFileUpdateRequest** | [**VectorStoreFileUpdateRequest**](VectorStoreFileUpdateRequest.md) |  | 

### Return type

[**VectorStoreFileObject**](VectorStoreFileObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

