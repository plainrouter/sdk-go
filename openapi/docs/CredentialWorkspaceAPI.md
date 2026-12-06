# \CredentialWorkspaceAPI

All URIs are relative to *https://plainrouter.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ListWorkspaces**](CredentialWorkspaceAPI.md#ListWorkspaces) | **Get** /workspaces | List the workspaces this key can read



## ListWorkspaces

> ListWorkspaces200Response ListWorkspaces(ctx).Limit(limit).Cursor(cursor).Execute()

List the workspaces this key can read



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
	limit := int32(56) // int32 | Maximum workspaces on this page. A page may hold fewer. (optional) (default to 25)
	cursor := int32(56) // int32 | The next_cursor from the previous page, from REST or MCP. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.CredentialWorkspaceAPI.ListWorkspaces(context.Background()).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CredentialWorkspaceAPI.ListWorkspaces``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListWorkspaces`: ListWorkspaces200Response
	fmt.Fprintf(os.Stdout, "Response from `CredentialWorkspaceAPI.ListWorkspaces`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiListWorkspacesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **int32** | Maximum workspaces on this page. A page may hold fewer. | [default to 25]
 **cursor** | **int32** | The next_cursor from the previous page, from REST or MCP. | 

### Return type

[**ListWorkspaces200Response**](ListWorkspaces200Response.md)

### Authorization

[workspaceListKey](../README.md#workspaceListKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

