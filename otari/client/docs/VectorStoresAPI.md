# \VectorStoresAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**VectorStoresCancelVectorStoreReindex**](VectorStoresAPI.md#VectorStoresCancelVectorStoreReindex) | **Post** /api/v1/vector_stores/{vector_store_id}/reindexes/{reindex_id}/cancel | Cancel Vector Store Reindex
[**VectorStoresCreateVectorStore**](VectorStoresAPI.md#VectorStoresCreateVectorStore) | **Post** /api/v1/vector_stores | Create Vector Store
[**VectorStoresCreateVectorStoreFile**](VectorStoresAPI.md#VectorStoresCreateVectorStoreFile) | **Post** /api/v1/vector_stores/{vector_store_id}/files | Create Vector Store File
[**VectorStoresCreateVectorStoreReindex**](VectorStoresAPI.md#VectorStoresCreateVectorStoreReindex) | **Post** /api/v1/vector_stores/{vector_store_id}/reindexes | Create Vector Store Reindex
[**VectorStoresCreateWorkspaceReindex**](VectorStoresAPI.md#VectorStoresCreateWorkspaceReindex) | **Post** /api/v1/vector_stores/reindexes | Create Workspace Reindex
[**VectorStoresDeleteManagedVectorStore**](VectorStoresAPI.md#VectorStoresDeleteManagedVectorStore) | **Delete** /api/v1/workspaces/{workspace_id}/vector-stores/{vector_store_id} | Delete Managed Vector Store
[**VectorStoresDeleteVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresDeleteVectorDatabaseConnection) | **Delete** /api/v1/workspaces/{workspace_id}/vector-database | Delete Vector Database Connection
[**VectorStoresDeleteVectorStore**](VectorStoresAPI.md#VectorStoresDeleteVectorStore) | **Delete** /api/v1/vector_stores/{vector_store_id} | Delete Vector Store
[**VectorStoresDeleteVectorStoreFile**](VectorStoresAPI.md#VectorStoresDeleteVectorStoreFile) | **Delete** /api/v1/vector_stores/{vector_store_id}/files/{file_id} | Delete Vector Store File
[**VectorStoresDeleteVectorStoreReindexOldIndex**](VectorStoresAPI.md#VectorStoresDeleteVectorStoreReindexOldIndex) | **Post** /api/v1/vector_stores/{vector_store_id}/reindexes/{reindex_id}/delete_old_index | Delete Vector Store Reindex Old Index
[**VectorStoresEstimateVectorStoreReindex**](VectorStoresAPI.md#VectorStoresEstimateVectorStoreReindex) | **Post** /api/v1/vector_stores/{vector_store_id}/reindexes/estimate | Estimate Vector Store Reindex
[**VectorStoresEstimateWorkspaceReindex**](VectorStoresAPI.md#VectorStoresEstimateWorkspaceReindex) | **Post** /api/v1/vector_stores/reindexes/estimate | Estimate Workspace Reindex
[**VectorStoresForgetVectorStore**](VectorStoresAPI.md#VectorStoresForgetVectorStore) | **Post** /api/v1/workspaces/{workspace_id}/vector-stores/{vector_store_id}/forget | Forget Vector Store
[**VectorStoresGetVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresGetVectorDatabaseConnection) | **Get** /api/v1/workspaces/{workspace_id}/vector-database | Get Vector Database Connection
[**VectorStoresGetVectorStore**](VectorStoresAPI.md#VectorStoresGetVectorStore) | **Get** /api/v1/vector_stores/{vector_store_id} | Get Vector Store
[**VectorStoresGetVectorStoreFile**](VectorStoresAPI.md#VectorStoresGetVectorStoreFile) | **Get** /api/v1/vector_stores/{vector_store_id}/files/{file_id} | Get Vector Store File
[**VectorStoresGetVectorStoreReindex**](VectorStoresAPI.md#VectorStoresGetVectorStoreReindex) | **Get** /api/v1/vector_stores/{vector_store_id}/reindexes/{reindex_id} | Get Vector Store Reindex
[**VectorStoresListAllForgottenVectorStores**](VectorStoresAPI.md#VectorStoresListAllForgottenVectorStores) | **Get** /api/v1/forgotten-vector-stores | List All Forgotten Vector Stores
[**VectorStoresListForgottenVectorStores**](VectorStoresAPI.md#VectorStoresListForgottenVectorStores) | **Get** /api/v1/workspaces/{workspace_id}/vector-stores/forgotten | List Forgotten Vector Stores
[**VectorStoresListManagedVectorStores**](VectorStoresAPI.md#VectorStoresListManagedVectorStores) | **Get** /api/v1/workspaces/{workspace_id}/vector-stores | List Managed Vector Stores
[**VectorStoresListVectorStoreFiles**](VectorStoresAPI.md#VectorStoresListVectorStoreFiles) | **Get** /api/v1/vector_stores/{vector_store_id}/files | List Vector Store Files
[**VectorStoresListVectorStoreReindexFiles**](VectorStoresAPI.md#VectorStoresListVectorStoreReindexFiles) | **Get** /api/v1/vector_stores/{vector_store_id}/reindexes/{reindex_id}/files | List Vector Store Reindex Files
[**VectorStoresListVectorStoreReindexes**](VectorStoresAPI.md#VectorStoresListVectorStoreReindexes) | **Get** /api/v1/vector_stores/{vector_store_id}/reindexes | List Vector Store Reindexes
[**VectorStoresListVectorStores**](VectorStoresAPI.md#VectorStoresListVectorStores) | **Get** /api/v1/vector_stores | List Vector Stores
[**VectorStoresListWorkspaceReindexes**](VectorStoresAPI.md#VectorStoresListWorkspaceReindexes) | **Get** /api/v1/vector_stores/reindexes | List Workspace Reindexes
[**VectorStoresModifyVectorStore**](VectorStoresAPI.md#VectorStoresModifyVectorStore) | **Post** /api/v1/vector_stores/{vector_store_id} | Modify Vector Store
[**VectorStoresPutVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresPutVectorDatabaseConnection) | **Put** /api/v1/workspaces/{workspace_id}/vector-database | Put Vector Database Connection
[**VectorStoresResumeVectorStoreReindex**](VectorStoresAPI.md#VectorStoresResumeVectorStoreReindex) | **Post** /api/v1/vector_stores/{vector_store_id}/reindexes/{reindex_id}/resume | Resume Vector Store Reindex
[**VectorStoresResumeWorkspaceReindexes**](VectorStoresAPI.md#VectorStoresResumeWorkspaceReindexes) | **Post** /api/v1/vector_stores/reindexes/resume | Resume Workspace Reindexes
[**VectorStoresRollBackVectorStoreReindex**](VectorStoresAPI.md#VectorStoresRollBackVectorStoreReindex) | **Post** /api/v1/vector_stores/{vector_store_id}/reindexes/{reindex_id}/roll_back | Roll Back Vector Store Reindex
[**VectorStoresSearchVectorStore**](VectorStoresAPI.md#VectorStoresSearchVectorStore) | **Post** /api/v1/vector_stores/{vector_store_id}/search | Search Vector Store
[**VectorStoresTestVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresTestVectorDatabaseConnection) | **Post** /api/v1/workspaces/{workspace_id}/vector-database/test | Test Vector Database Connection
[**VectorStoresUpdateVectorDatabaseConnection**](VectorStoresAPI.md#VectorStoresUpdateVectorDatabaseConnection) | **Patch** /api/v1/workspaces/{workspace_id}/vector-database | Update Vector Database Connection
[**VectorStoresUpdateVectorStoreFile**](VectorStoresAPI.md#VectorStoresUpdateVectorStoreFile) | **Post** /api/v1/vector_stores/{vector_store_id}/files/{file_id} | Update Vector Store File



## VectorStoresCancelVectorStoreReindex

> VectorStoreReindexObject VectorStoresCancelVectorStoreReindex(ctx, vectorStoreId, reindexId).Execute()

Cancel Vector Store Reindex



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
	reindexId := "reindexId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresCancelVectorStoreReindex(context.Background(), vectorStoreId, reindexId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresCancelVectorStoreReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresCancelVectorStoreReindex`: VectorStoreReindexObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresCancelVectorStoreReindex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**reindexId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresCancelVectorStoreReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreReindexObject**](VectorStoreReindexObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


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


## VectorStoresCreateVectorStoreReindex

> VectorStoreReindexObject VectorStoresCreateVectorStoreReindex(ctx, vectorStoreId).VectorStoreReindexCreateRequest(vectorStoreReindexCreateRequest).Execute()

Create Vector Store Reindex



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
	vectorStoreReindexCreateRequest := *openapiclient.NewVectorStoreReindexCreateRequest("EmbeddingModel_example") // VectorStoreReindexCreateRequest | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresCreateVectorStoreReindex(context.Background(), vectorStoreId).VectorStoreReindexCreateRequest(vectorStoreReindexCreateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresCreateVectorStoreReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresCreateVectorStoreReindex`: VectorStoreReindexObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresCreateVectorStoreReindex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresCreateVectorStoreReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **vectorStoreReindexCreateRequest** | [**VectorStoreReindexCreateRequest**](VectorStoreReindexCreateRequest.md) |  | 

### Return type

[**VectorStoreReindexObject**](VectorStoreReindexObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresCreateWorkspaceReindex

> WorkspaceReindexStart VectorStoresCreateWorkspaceReindex(ctx).VectorStoreReindexCreateRequest(vectorStoreReindexCreateRequest).Limit(limit).Execute()

Create Workspace Reindex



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
	vectorStoreReindexCreateRequest := *openapiclient.NewVectorStoreReindexCreateRequest("EmbeddingModel_example") // VectorStoreReindexCreateRequest | 
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresCreateWorkspaceReindex(context.Background()).VectorStoreReindexCreateRequest(vectorStoreReindexCreateRequest).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresCreateWorkspaceReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresCreateWorkspaceReindex`: WorkspaceReindexStart
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresCreateWorkspaceReindex`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresCreateWorkspaceReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **vectorStoreReindexCreateRequest** | [**VectorStoreReindexCreateRequest**](VectorStoreReindexCreateRequest.md) |  | 
 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]

### Return type

[**WorkspaceReindexStart**](WorkspaceReindexStart.md)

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


## VectorStoresDeleteVectorStoreReindexOldIndex

> VectorStoreReindexObject VectorStoresDeleteVectorStoreReindexOldIndex(ctx, vectorStoreId, reindexId).Execute()

Delete Vector Store Reindex Old Index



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
	reindexId := "reindexId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresDeleteVectorStoreReindexOldIndex(context.Background(), vectorStoreId, reindexId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresDeleteVectorStoreReindexOldIndex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresDeleteVectorStoreReindexOldIndex`: VectorStoreReindexObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresDeleteVectorStoreReindexOldIndex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**reindexId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresDeleteVectorStoreReindexOldIndexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreReindexObject**](VectorStoreReindexObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresEstimateVectorStoreReindex

> VectorStoreReindexEstimate VectorStoresEstimateVectorStoreReindex(ctx, vectorStoreId).ReindexTarget(reindexTarget).Execute()

Estimate Vector Store Reindex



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
	reindexTarget := *openapiclient.NewReindexTarget("EmbeddingModel_example") // ReindexTarget | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresEstimateVectorStoreReindex(context.Background(), vectorStoreId).ReindexTarget(reindexTarget).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresEstimateVectorStoreReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresEstimateVectorStoreReindex`: VectorStoreReindexEstimate
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresEstimateVectorStoreReindex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresEstimateVectorStoreReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **reindexTarget** | [**ReindexTarget**](ReindexTarget.md) |  | 

### Return type

[**VectorStoreReindexEstimate**](VectorStoreReindexEstimate.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresEstimateWorkspaceReindex

> WorkspaceReindexEstimate VectorStoresEstimateWorkspaceReindex(ctx).ReindexTarget(reindexTarget).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()

Estimate Workspace Reindex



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
	reindexTarget := *openapiclient.NewReindexTarget("EmbeddingModel_example") // ReindexTarget | 
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)
	filter := "filter_example" // string | Only stores that stand this way. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresEstimateWorkspaceReindex(context.Background()).ReindexTarget(reindexTarget).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresEstimateWorkspaceReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresEstimateWorkspaceReindex`: WorkspaceReindexEstimate
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresEstimateWorkspaceReindex`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresEstimateWorkspaceReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **reindexTarget** | [**ReindexTarget**](ReindexTarget.md) |  | 
 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 
 **filter** | **string** | Only stores that stand this way. | 

### Return type

[**WorkspaceReindexEstimate**](WorkspaceReindexEstimate.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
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


## VectorStoresGetVectorStoreReindex

> VectorStoreReindexObject VectorStoresGetVectorStoreReindex(ctx, vectorStoreId, reindexId).Execute()

Get Vector Store Reindex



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
	reindexId := "reindexId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresGetVectorStoreReindex(context.Background(), vectorStoreId, reindexId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresGetVectorStoreReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresGetVectorStoreReindex`: VectorStoreReindexObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresGetVectorStoreReindex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**reindexId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresGetVectorStoreReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreReindexObject**](VectorStoreReindexObject.md)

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


## VectorStoresListVectorStoreReindexFiles

> VectorStoreReindexFileList VectorStoresListVectorStoreReindexFiles(ctx, vectorStoreId, reindexId).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()

List Vector Store Reindex Files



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
	reindexId := "reindexId_example" // string | 
	limit := int32(56) // int32 | How many to return, 1 to 100. (optional) (default to 20)
	order := "order_example" // string | Sort by created_at. (optional) (default to "desc")
	after := "after_example" // string | An id from a previous page. (optional)
	before := "before_example" // string | An id from a previous page. (optional)
	filter := "filter_example" // string | Only files at this status in the re-index. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListVectorStoreReindexFiles(context.Background(), vectorStoreId, reindexId).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListVectorStoreReindexFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListVectorStoreReindexFiles`: VectorStoreReindexFileList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListVectorStoreReindexFiles`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**reindexId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListVectorStoreReindexFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 
 **filter** | **string** | Only files at this status in the re-index. | 

### Return type

[**VectorStoreReindexFileList**](VectorStoreReindexFileList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresListVectorStoreReindexes

> VectorStoreReindexList VectorStoresListVectorStoreReindexes(ctx, vectorStoreId).Limit(limit).Order(order).After(after).Before(before).Execute()

List Vector Store Reindexes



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

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListVectorStoreReindexes(context.Background(), vectorStoreId).Limit(limit).Order(order).After(after).Before(before).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListVectorStoreReindexes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListVectorStoreReindexes`: VectorStoreReindexList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListVectorStoreReindexes`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListVectorStoreReindexesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 

### Return type

[**VectorStoreReindexList**](VectorStoreReindexList.md)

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


## VectorStoresListWorkspaceReindexes

> VectorStoreReindexList VectorStoresListWorkspaceReindexes(ctx).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()

List Workspace Reindexes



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
	filter := "filter_example" // string | Only re-indexes at this status. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresListWorkspaceReindexes(context.Background()).Limit(limit).Order(order).After(after).Before(before).Filter(filter).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresListWorkspaceReindexes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresListWorkspaceReindexes`: VectorStoreReindexList
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresListWorkspaceReindexes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresListWorkspaceReindexesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | How many to return, 1 to 100. | [default to 20]
 **order** | **string** | Sort by created_at. | [default to &quot;desc&quot;]
 **after** | **string** | An id from a previous page. | 
 **before** | **string** | An id from a previous page. | 
 **filter** | **string** | Only re-indexes at this status. | 

### Return type

[**VectorStoreReindexList**](VectorStoreReindexList.md)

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
	vectorDatabaseConnectionWrite := *openapiclient.NewVectorDatabaseConnectionWrite("Provider_example") // VectorDatabaseConnectionWrite | 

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


## VectorStoresResumeVectorStoreReindex

> VectorStoreReindexObject VectorStoresResumeVectorStoreReindex(ctx, vectorStoreId, reindexId).VectorStoreReindexResumeRequest(vectorStoreReindexResumeRequest).Execute()

Resume Vector Store Reindex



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
	reindexId := "reindexId_example" // string | 
	vectorStoreReindexResumeRequest := *openapiclient.NewVectorStoreReindexResumeRequest() // VectorStoreReindexResumeRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresResumeVectorStoreReindex(context.Background(), vectorStoreId, reindexId).VectorStoreReindexResumeRequest(vectorStoreReindexResumeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresResumeVectorStoreReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresResumeVectorStoreReindex`: VectorStoreReindexObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresResumeVectorStoreReindex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**reindexId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresResumeVectorStoreReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **vectorStoreReindexResumeRequest** | [**VectorStoreReindexResumeRequest**](VectorStoreReindexResumeRequest.md) |  | 

### Return type

[**VectorStoreReindexObject**](VectorStoreReindexObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresResumeWorkspaceReindexes

> WorkspaceReindexResume VectorStoresResumeWorkspaceReindexes(ctx).VectorStoreReindexResumeRequest(vectorStoreReindexResumeRequest).Execute()

Resume Workspace Reindexes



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
	vectorStoreReindexResumeRequest := *openapiclient.NewVectorStoreReindexResumeRequest() // VectorStoreReindexResumeRequest |  (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresResumeWorkspaceReindexes(context.Background()).VectorStoreReindexResumeRequest(vectorStoreReindexResumeRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresResumeWorkspaceReindexes``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresResumeWorkspaceReindexes`: WorkspaceReindexResume
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresResumeWorkspaceReindexes`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresResumeWorkspaceReindexesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **vectorStoreReindexResumeRequest** | [**VectorStoreReindexResumeRequest**](VectorStoreReindexResumeRequest.md) |  | 

### Return type

[**WorkspaceReindexResume**](WorkspaceReindexResume.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VectorStoresRollBackVectorStoreReindex

> VectorStoreReindexObject VectorStoresRollBackVectorStoreReindex(ctx, vectorStoreId, reindexId).Execute()

Roll Back Vector Store Reindex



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
	reindexId := "reindexId_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.VectorStoresAPI.VectorStoresRollBackVectorStoreReindex(context.Background(), vectorStoreId, reindexId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `VectorStoresAPI.VectorStoresRollBackVectorStoreReindex``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VectorStoresRollBackVectorStoreReindex`: VectorStoreReindexObject
	fmt.Fprintf(os.Stdout, "Response from `VectorStoresAPI.VectorStoresRollBackVectorStoreReindex`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**vectorStoreId** | **string** |  | 
**reindexId** | **string** |  | 

### Other Parameters

Other parameters are passed through a pointer to a apiVectorStoresRollBackVectorStoreReindexRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**VectorStoreReindexObject**](VectorStoreReindexObject.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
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

