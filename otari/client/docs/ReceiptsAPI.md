# \ReceiptsAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ReceiptsReportTaskContext**](ReceiptsAPI.md#ReceiptsReportTaskContext) | **Post** /api/v1/agent-tasks | Report Task Context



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

