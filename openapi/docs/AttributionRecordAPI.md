# \AttributionRecordAPI

All URIs are relative to *https://plainrouter.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetAttributionRecord**](AttributionRecordAPI.md#GetAttributionRecord) | **Get** /workspaces/{workspace}/admin/attribution-record | Download the attribution record



## GetAttributionRecord

> GetAttributionRecord200Response GetAttributionRecord(ctx, workspace).From(from).To(to).Execute()

Download the attribution record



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
	from := time.Now() // string | First day of the range, as YYYY-MM-DD. Days are days in the time zone of the workspace advertising account, or UTC without one.
	to := time.Now() // string | Last day of the range, as YYYY-MM-DD, on or after from. A range may hold at most 366 days.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.AttributionRecordAPI.GetAttributionRecord(context.Background(), workspace).From(from).To(to).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AttributionRecordAPI.GetAttributionRecord``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetAttributionRecord`: GetAttributionRecord200Response
	fmt.Fprintf(os.Stdout, "Response from `AttributionRecordAPI.GetAttributionRecord`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetAttributionRecordRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **from** | **string** | First day of the range, as YYYY-MM-DD. Days are days in the time zone of the workspace advertising account, or UTC without one. | 
 **to** | **string** | Last day of the range, as YYYY-MM-DD, on or after from. A range may hold at most 366 days. | 

### Return type

[**GetAttributionRecord200Response**](GetAttributionRecord200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

