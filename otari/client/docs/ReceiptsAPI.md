# \ReceiptsAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ReceiptsListReceipts**](ReceiptsAPI.md#ReceiptsListReceipts) | **Get** /api/v1/organizations/me/receipts | List Receipts
[**ReceiptsReadReceipt**](ReceiptsAPI.md#ReceiptsReadReceipt) | **Get** /api/v1/organizations/me/receipts/detail | Read Receipt
[**ReceiptsReadTaskBudget**](ReceiptsAPI.md#ReceiptsReadTaskBudget) | **Get** /api/v1/agent-tasks/budget | Read Task Budget
[**ReceiptsReportTaskContext**](ReceiptsAPI.md#ReceiptsReportTaskContext) | **Post** /api/v1/agent-tasks | Report Task Context
[**ReceiptsSetOwnTaskBudget**](ReceiptsAPI.md#ReceiptsSetOwnTaskBudget) | **Put** /api/v1/organizations/me/receipts/budget | Set Own Task Budget
[**ReceiptsSetTaskBudget**](ReceiptsAPI.md#ReceiptsSetTaskBudget) | **Put** /api/v1/agent-tasks/budget | Set Task Budget



## ReceiptsListReceipts

> ReceiptList ReceiptsListReceipts(ctx).StartDate(startDate).EndDate(endDate).UserId(userId).WorkspaceId(workspaceId).Skip(skip).Limit(limit).WithBudget(withBudget).Execute()

List Receipts



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	startDate := time.Now() // time.Time | Return logs with timestamp >= start_date (ISO 8601 or Unix epoch seconds) (optional)
	endDate := time.Now() // time.Time | Return logs with timestamp < end_date (ISO 8601 or Unix epoch seconds) (optional)
	userId := []string{"Inner_example"} // []string | Filter to one or more users; repeatable (user_id=a&user_id=b). Several values match any of them. At most 50 per call. (optional)
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only usage recorded in this workspace. (optional)
	skip := int32(56) // int32 |  (optional) (default to 0)
	limit := int32(56) // int32 |  (optional) (default to 100)
	withBudget := true // bool | Add the caller's own budget to each branch they worked on or set one for. (optional) (default to false)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReceiptsAPI.ReceiptsListReceipts(context.Background()).StartDate(startDate).EndDate(endDate).UserId(userId).WorkspaceId(workspaceId).Skip(skip).Limit(limit).WithBudget(withBudget).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReceiptsAPI.ReceiptsListReceipts``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReceiptsListReceipts`: ReceiptList
	fmt.Fprintf(os.Stdout, "Response from `ReceiptsAPI.ReceiptsListReceipts`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReceiptsListReceiptsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **startDate** | **time.Time** | Return logs with timestamp &gt;&#x3D; start_date (ISO 8601 or Unix epoch seconds) | 
 **endDate** | **time.Time** | Return logs with timestamp &lt; end_date (ISO 8601 or Unix epoch seconds) | 
 **userId** | **[]string** | Filter to one or more users; repeatable (user_id&#x3D;a&amp;user_id&#x3D;b). Several values match any of them. At most 50 per call. | 
 **workspaceId** | **string** | Only usage recorded in this workspace. | 
 **skip** | **int32** |  | [default to 0]
 **limit** | **int32** |  | [default to 100]
 **withBudget** | **bool** | Add the caller&#39;s own budget to each branch they worked on or set one for. | [default to false]

### Return type

[**ReceiptList**](ReceiptList.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReceiptsReadReceipt

> ReceiptDetail ReceiptsReadReceipt(ctx).Repo(repo).Branch(branch).StartDate(startDate).EndDate(endDate).UserId(userId).WorkspaceId(workspaceId).Execute()

Read Receipt



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	repo := "repo_example" // string | 
	branch := "branch_example" // string | 
	startDate := time.Now() // time.Time | Return logs with timestamp >= start_date (ISO 8601 or Unix epoch seconds) (optional)
	endDate := time.Now() // time.Time | Return logs with timestamp < end_date (ISO 8601 or Unix epoch seconds) (optional)
	userId := []string{"Inner_example"} // []string | Filter to one or more users; repeatable (user_id=a&user_id=b). Several values match any of them. At most 50 per call. (optional)
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only usage recorded in this workspace. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReceiptsAPI.ReceiptsReadReceipt(context.Background()).Repo(repo).Branch(branch).StartDate(startDate).EndDate(endDate).UserId(userId).WorkspaceId(workspaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReceiptsAPI.ReceiptsReadReceipt``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReceiptsReadReceipt`: ReceiptDetail
	fmt.Fprintf(os.Stdout, "Response from `ReceiptsAPI.ReceiptsReadReceipt`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReceiptsReadReceiptRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **repo** | **string** |  | 
 **branch** | **string** |  | 
 **startDate** | **time.Time** | Return logs with timestamp &gt;&#x3D; start_date (ISO 8601 or Unix epoch seconds) | 
 **endDate** | **time.Time** | Return logs with timestamp &lt; end_date (ISO 8601 or Unix epoch seconds) | 
 **userId** | **[]string** | Filter to one or more users; repeatable (user_id&#x3D;a&amp;user_id&#x3D;b). Several values match any of them. At most 50 per call. | 
 **workspaceId** | **string** | Only usage recorded in this workspace. | 

### Return type

[**ReceiptDetail**](ReceiptDetail.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReceiptsReadTaskBudget

> TaskBudgetState ReceiptsReadTaskBudget(ctx).Repo(repo).Branch(branch).Execute()

Read Task Budget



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
	repo := "repo_example" // string | 
	branch := "branch_example" // string | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReceiptsAPI.ReceiptsReadTaskBudget(context.Background()).Repo(repo).Branch(branch).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReceiptsAPI.ReceiptsReadTaskBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReceiptsReadTaskBudget`: TaskBudgetState
	fmt.Fprintf(os.Stdout, "Response from `ReceiptsAPI.ReceiptsReadTaskBudget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReceiptsReadTaskBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **repo** | **string** |  | 
 **branch** | **string** |  | 

### Return type

[**TaskBudgetState**](TaskBudgetState.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReceiptsReportTaskContext

> TaskContextRecorded ReceiptsReportTaskContext(ctx).TaskContextReport(taskContextReport).Execute()

Report Task Context



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	taskContextReport := *openapiclient.NewTaskContextReport("Branch_example", "Harness_example", time.Now(), "Repo_example", "SessionId_example") // TaskContextReport | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReceiptsAPI.ReceiptsReportTaskContext(context.Background()).TaskContextReport(taskContextReport).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReceiptsAPI.ReceiptsReportTaskContext``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReceiptsReportTaskContext`: TaskContextRecorded
	fmt.Fprintf(os.Stdout, "Response from `ReceiptsAPI.ReceiptsReportTaskContext`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReceiptsReportTaskContextRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **taskContextReport** | [**TaskContextReport**](TaskContextReport.md) |  | 

### Return type

[**TaskContextRecorded**](TaskContextRecorded.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReceiptsSetOwnTaskBudget

> TaskBudgetState ReceiptsSetOwnTaskBudget(ctx).TaskBudgetUpdate(taskBudgetUpdate).WorkspaceId(workspaceId).Execute()

Set Own Task Budget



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
	taskBudgetUpdate := *openapiclient.NewTaskBudgetUpdate("Branch_example", NullableFloat32(123), "Repo_example") // TaskBudgetUpdate | 
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only usage recorded in this workspace. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReceiptsAPI.ReceiptsSetOwnTaskBudget(context.Background()).TaskBudgetUpdate(taskBudgetUpdate).WorkspaceId(workspaceId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReceiptsAPI.ReceiptsSetOwnTaskBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReceiptsSetOwnTaskBudget`: TaskBudgetState
	fmt.Fprintf(os.Stdout, "Response from `ReceiptsAPI.ReceiptsSetOwnTaskBudget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReceiptsSetOwnTaskBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **taskBudgetUpdate** | [**TaskBudgetUpdate**](TaskBudgetUpdate.md) |  | 
 **workspaceId** | **string** | Only usage recorded in this workspace. | 

### Return type

[**TaskBudgetState**](TaskBudgetState.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ReceiptsSetTaskBudget

> TaskBudgetState ReceiptsSetTaskBudget(ctx).TaskBudgetUpdate(taskBudgetUpdate).Execute()

Set Task Budget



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
	taskBudgetUpdate := *openapiclient.NewTaskBudgetUpdate("Branch_example", NullableFloat32(123), "Repo_example") // TaskBudgetUpdate | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ReceiptsAPI.ReceiptsSetTaskBudget(context.Background()).TaskBudgetUpdate(taskBudgetUpdate).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ReceiptsAPI.ReceiptsSetTaskBudget``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ReceiptsSetTaskBudget`: TaskBudgetState
	fmt.Fprintf(os.Stdout, "Response from `ReceiptsAPI.ReceiptsSetTaskBudget`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiReceiptsSetTaskBudgetRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **taskBudgetUpdate** | [**TaskBudgetUpdate**](TaskBudgetUpdate.md) |  | 

### Return type

[**TaskBudgetState**](TaskBudgetState.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

