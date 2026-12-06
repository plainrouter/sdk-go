# \ActionAuditExportApiAPI

All URIs are relative to *https://plainrouter.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAuditEvents**](ActionAuditExportApiAPI.md#GetAuditEvents) | **Get** /workspaces/{workspace}/admin/audit-events | Export the workspace audit log
[**VerifyAuditEvents**](ActionAuditExportApiAPI.md#VerifyAuditEvents) | **Get** /workspaces/{workspace}/admin/audit-events/verify | Check the workspace audit hash chain



## GetAuditEvents

> GetAuditEvents200Response GetAuditEvents(ctx, workspace).Limit(limit).Cursor(cursor).From(from).To(to).Execute()

Export the workspace audit log



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
    "time"
	openapiclient "github.com/plainrouter/sdk-go/openapi"
)

func main() {
	workspace := int32(56) // int32 | The workspace ID
	limit := int32(56) // int32 | Events per page, ordered by sequence. (optional) (default to 100)
	cursor := "cursor_example" // string | Opaque next_cursor with after_sequence semantics; keep the same workspace, from and to. (optional)
	from := time.Now() // time.Time | Inclusive created_at lower bound, years 0001 through 9999; optional, with no default time restriction. (optional)
	to := time.Now() // time.Time | Inclusive created_at upper bound, years 0001 through 9999; must be at or after from when both are supplied. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionAuditExportApiAPI.GetAuditEvents(context.Background(), workspace).Limit(limit).Cursor(cursor).From(from).To(to).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionAuditExportApiAPI.GetAuditEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAuditEvents`: GetAuditEvents200Response
	fmt.Fprintf(os.Stdout, "Response from `ActionAuditExportApiAPI.GetAuditEvents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAuditEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **limit** | **int32** | Events per page, ordered by sequence. | [default to 100]
 **cursor** | **string** | Opaque next_cursor with after_sequence semantics; keep the same workspace, from and to. | 
 **from** | **time.Time** | Inclusive created_at lower bound, years 0001 through 9999; optional, with no default time restriction. | 
 **to** | **time.Time** | Inclusive created_at upper bound, years 0001 through 9999; must be at or after from when both are supplied. | 

### Return type

[**GetAuditEvents200Response**](GetAuditEvents200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VerifyAuditEvents

> VerifyAuditEvents200Response VerifyAuditEvents(ctx, workspace).Execute()

Check the workspace audit hash chain



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/plainrouter/sdk-go/openapi"
)

func main() {
	workspace := int32(56) // int32 | The workspace ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.ActionAuditExportApiAPI.VerifyAuditEvents(context.Background(), workspace).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ActionAuditExportApiAPI.VerifyAuditEvents``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VerifyAuditEvents`: VerifyAuditEvents200Response
	fmt.Fprintf(os.Stdout, "Response from `ActionAuditExportApiAPI.VerifyAuditEvents`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiVerifyAuditEventsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**VerifyAuditEvents200Response**](VerifyAuditEvents200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

