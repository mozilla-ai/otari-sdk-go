# \AuditAPI

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**AuditExportDeploymentAuditEvents**](AuditAPI.md#AuditExportDeploymentAuditEvents) | **Get** /api/v1/admin/audit-events/export | Export Deployment Audit Events
[**AuditExportOrganizationAuditEvents**](AuditAPI.md#AuditExportOrganizationAuditEvents) | **Get** /api/v1/organizations/me/audit-events/export | Export Organization Audit Events
[**AuditListDeploymentAuditEvents**](AuditAPI.md#AuditListDeploymentAuditEvents) | **Get** /api/v1/admin/audit-events | List Deployment Audit Events
[**AuditListOrganizationAuditEvents**](AuditAPI.md#AuditListOrganizationAuditEvents) | **Get** /api/v1/organizations/me/audit-events | List Organization Audit Events



## AuditExportDeploymentAuditEvents

> AuditExportDeploymentAuditEvents(ctx).OrganizationId(organizationId).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()

Export Deployment Audit Events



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
	organizationId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes in this organization. (optional)
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes in this workspace. (optional)
	resourceType := "resourceType_example" // string | Only changes to this kind of row, such as 'api_keys'. (optional)
	resourceId := "resourceId_example" // string | Only changes to this row. (optional)
	actorUserId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes this person made. (optional)
	since := time.Now() // time.Time | Only changes at or after this time. (optional)
	until := time.Now() // time.Time | Only changes before this time. (optional)
	cursor := int32(56) // int32 | The previous page's next_cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AuditAPI.AuditExportDeploymentAuditEvents(context.Background()).OrganizationId(organizationId).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.AuditExportDeploymentAuditEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAuditExportDeploymentAuditEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **organizationId** | **string** | Only changes in this organization. | 
 **workspaceId** | **string** | Only changes in this workspace. | 
 **resourceType** | **string** | Only changes to this kind of row, such as &#39;api_keys&#39;. | 
 **resourceId** | **string** | Only changes to this row. | 
 **actorUserId** | **string** | Only changes this person made. | 
 **since** | **time.Time** | Only changes at or after this time. | 
 **until** | **time.Time** | Only changes before this time. | 
 **cursor** | **int32** | The previous page&#39;s next_cursor. | 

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


## AuditExportOrganizationAuditEvents

> AuditExportOrganizationAuditEvents(ctx).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()

Export Organization Audit Events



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
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes in this workspace. (optional)
	resourceType := "resourceType_example" // string | Only changes to this kind of row, such as 'api_keys'. (optional)
	resourceId := "resourceId_example" // string | Only changes to this row. (optional)
	actorUserId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes this person made. (optional)
	since := time.Now() // time.Time | Only changes at or after this time. (optional)
	until := time.Now() // time.Time | Only changes before this time. (optional)
	cursor := int32(56) // int32 | The previous page's next_cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.AuditAPI.AuditExportOrganizationAuditEvents(context.Background()).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.AuditExportOrganizationAuditEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAuditExportOrganizationAuditEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **workspaceId** | **string** | Only changes in this workspace. | 
 **resourceType** | **string** | Only changes to this kind of row, such as &#39;api_keys&#39;. | 
 **resourceId** | **string** | Only changes to this row. | 
 **actorUserId** | **string** | Only changes this person made. | 
 **since** | **time.Time** | Only changes at or after this time. | 
 **until** | **time.Time** | Only changes before this time. | 
 **cursor** | **int32** | The previous page&#39;s next_cursor. | 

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


## AuditListDeploymentAuditEvents

> AuditEventListPublic AuditListDeploymentAuditEvents(ctx).OrganizationId(organizationId).Limit(limit).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()

List Deployment Audit Events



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
	organizationId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes in this organization. (optional)
	limit := int32(56) // int32 | Events per page. (optional) (default to 100)
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes in this workspace. (optional)
	resourceType := "resourceType_example" // string | Only changes to this kind of row, such as 'api_keys'. (optional)
	resourceId := "resourceId_example" // string | Only changes to this row. (optional)
	actorUserId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes this person made. (optional)
	since := time.Now() // time.Time | Only changes at or after this time. (optional)
	until := time.Now() // time.Time | Only changes before this time. (optional)
	cursor := int32(56) // int32 | The previous page's next_cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuditAPI.AuditListDeploymentAuditEvents(context.Background()).OrganizationId(organizationId).Limit(limit).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.AuditListDeploymentAuditEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AuditListDeploymentAuditEvents`: AuditEventListPublic
	fmt.Fprintf(os.Stdout, "Response from `AuditAPI.AuditListDeploymentAuditEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAuditListDeploymentAuditEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **organizationId** | **string** | Only changes in this organization. | 
 **limit** | **int32** | Events per page. | [default to 100]
 **workspaceId** | **string** | Only changes in this workspace. | 
 **resourceType** | **string** | Only changes to this kind of row, such as &#39;api_keys&#39;. | 
 **resourceId** | **string** | Only changes to this row. | 
 **actorUserId** | **string** | Only changes this person made. | 
 **since** | **time.Time** | Only changes at or after this time. | 
 **until** | **time.Time** | Only changes before this time. | 
 **cursor** | **int32** | The previous page&#39;s next_cursor. | 

### Return type

[**AuditEventListPublic**](AuditEventListPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## AuditListOrganizationAuditEvents

> AuditEventListPublic AuditListOrganizationAuditEvents(ctx).Limit(limit).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()

List Organization Audit Events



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
	limit := int32(56) // int32 | Events per page. (optional) (default to 100)
	workspaceId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes in this workspace. (optional)
	resourceType := "resourceType_example" // string | Only changes to this kind of row, such as 'api_keys'. (optional)
	resourceId := "resourceId_example" // string | Only changes to this row. (optional)
	actorUserId := "38400000-8cf0-11bd-b23e-10b96e4ef00d" // string | Only changes this person made. (optional)
	since := time.Now() // time.Time | Only changes at or after this time. (optional)
	until := time.Now() // time.Time | Only changes before this time. (optional)
	cursor := int32(56) // int32 | The previous page's next_cursor. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AuditAPI.AuditListOrganizationAuditEvents(context.Background()).Limit(limit).WorkspaceId(workspaceId).ResourceType(resourceType).ResourceId(resourceId).ActorUserId(actorUserId).Since(since).Until(until).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AuditAPI.AuditListOrganizationAuditEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `AuditListOrganizationAuditEvents`: AuditEventListPublic
	fmt.Fprintf(os.Stdout, "Response from `AuditAPI.AuditListOrganizationAuditEvents`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiAuditListOrganizationAuditEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Events per page. | [default to 100]
 **workspaceId** | **string** | Only changes in this workspace. | 
 **resourceType** | **string** | Only changes to this kind of row, such as &#39;api_keys&#39;. | 
 **resourceId** | **string** | Only changes to this row. | 
 **actorUserId** | **string** | Only changes this person made. | 
 **since** | **time.Time** | Only changes at or after this time. | 
 **until** | **time.Time** | Only changes before this time. | 
 **cursor** | **int32** | The previous page&#39;s next_cursor. | 

### Return type

[**AuditEventListPublic**](AuditEventListPublic.md)

### Authorization

[XApiKeyAuth](../README.md#XApiKeyAuth), [ApiKeyAuth](../README.md#ApiKeyAuth)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

