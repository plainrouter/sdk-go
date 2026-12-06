# \SignalsExportAPI

All URIs are relative to *https://plainrouter.com/api/v1*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetArrivalsComparison**](SignalsExportAPI.md#GetArrivalsComparison) | **Get** /workspaces/{workspace}/admin/arrivals-comparison | Export counted arrivals beside Meta outbound clicks
[**GetCacByChannel**](SignalsExportAPI.md#GetCacByChannel) | **Get** /workspaces/{workspace}/admin/cac-by-channel | Export cost per earned conversion by channel
[**GetConversionJourneys**](SignalsExportAPI.md#GetConversionJourneys) | **Get** /workspaces/{workspace}/admin/conversion-journeys | Export conversion journeys
[**GetMonthlyStatements**](SignalsExportAPI.md#GetMonthlyStatements) | **Get** /workspaces/{workspace}/admin/monthly-statements | Export frozen monthly statements
[**GetReportRowsArrivalsWindow**](SignalsExportAPI.md#GetReportRowsArrivalsWindow) | **Get** /workspaces/{workspace}/admin/report-rows/arrivals-window | Report rows: counted arrivals beside Meta outbound clicks
[**GetReportRowsChannels**](SignalsExportAPI.md#GetReportRowsChannels) | **Get** /workspaces/{workspace}/admin/report-rows/channels | Report rows: earned conversions and spend by channel
[**GetReportRowsMonthlyStatements**](SignalsExportAPI.md#GetReportRowsMonthlyStatements) | **Get** /workspaces/{workspace}/admin/report-rows/monthly-statements | Report rows: frozen monthly statements



## GetArrivalsComparison

> GetArrivalsComparison200Response GetArrivalsComparison(ctx, workspace).AccountId(accountId).Days(days).Months(months).Execute()

Export counted arrivals beside Meta outbound clicks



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
	accountId := int32(56) // int32 | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. (optional)
	days := int32(56) // int32 | Trailing days, with the same coercion as MCP: 7, 30 or 90; other integers fall back to 7. (optional) (default to 7)
	months := int32(56) // int32 | Select the trailing twelve-month window. Takes precedence over days. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetArrivalsComparison(context.Background(), workspace).AccountId(accountId).Days(days).Months(months).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetArrivalsComparison``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetArrivalsComparison`: GetArrivalsComparison200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetArrivalsComparison`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetArrivalsComparisonRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **accountId** | **int32** | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. | 
 **days** | **int32** | Trailing days, with the same coercion as MCP: 7, 30 or 90; other integers fall back to 7. | [default to 7]
 **months** | **int32** | Select the trailing twelve-month window. Takes precedence over days. | 

### Return type

[**GetArrivalsComparison200Response**](GetArrivalsComparison200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetCacByChannel

> GetCacByChannel200Response GetCacByChannel(ctx, workspace).AccountId(accountId).From(from).To(to).Model(model).Lookback(lookback).Level(level).ConversionKind(conversionKind).Execute()

Export cost per earned conversion by channel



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
	accountId := int32(56) // int32 | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. (optional)
	from := time.Now() // time.Time | Inclusive conversion time; defaults to 30 days before to. Retention applies. (optional)
	to := time.Now() // time.Time | Inclusive conversion time; defaults to now. (optional)
	model := "model_example" // string | Journey credit model. (optional) (default to "position_based")
	lookback := int32(56) // int32 | Maximum touch age before conversion, in days. (optional) (default to 90)
	level := "level_example" // string | Channel dimension. (optional) (default to "platform")
	conversionKind := "conversionKind_example" // string | Conversion stage to count. (optional) (default to "subscribed")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetCacByChannel(context.Background(), workspace).AccountId(accountId).From(from).To(to).Model(model).Lookback(lookback).Level(level).ConversionKind(conversionKind).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetCacByChannel``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetCacByChannel`: GetCacByChannel200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetCacByChannel`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetCacByChannelRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **accountId** | **int32** | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. | 
 **from** | **time.Time** | Inclusive conversion time; defaults to 30 days before to. Retention applies. | 
 **to** | **time.Time** | Inclusive conversion time; defaults to now. | 
 **model** | **string** | Journey credit model. | [default to &quot;position_based&quot;]
 **lookback** | **int32** | Maximum touch age before conversion, in days. | [default to 90]
 **level** | **string** | Channel dimension. | [default to &quot;platform&quot;]
 **conversionKind** | **string** | Conversion stage to count. | [default to &quot;subscribed&quot;]

### Return type

[**GetCacByChannel200Response**](GetCacByChannel200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetConversionJourneys

> GetConversionJourneys200Response GetConversionJourneys(ctx, workspace).AccountId(accountId).From(from).To(to).Model(model).Lookback(lookback).Level(level).ConversionKinds(conversionKinds).Limit(limit).Cursor(cursor).Execute()

Export conversion journeys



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
	accountId := int32(56) // int32 | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. (optional)
	from := time.Now() // time.Time | Inclusive conversion time; defaults to 30 days before to. Retention applies. (optional)
	to := time.Now() // time.Time | Inclusive conversion time; defaults to now. (optional)
	model := "model_example" // string | Journey credit model. (optional) (default to "position_based")
	lookback := int32(56) // int32 | Maximum touch age before conversion, in days. (optional) (default to 90)
	level := "level_example" // string | Channel dimension. (optional) (default to "platform")
	conversionKinds := []string{"ConversionKinds_example"} // []string | Conversion stages to count. Encode as conversion_kinds[]=subscribed&conversion_kinds[]=purchase. (optional) (default to {"subscribed", "purchase"})
	limit := int32(56) // int32 | Maximum journeys per page; channel totals cover the full window. (optional) (default to 50)
	cursor := "cursor_example" // string | Encrypted next_cursor from either REST or MCP. Keep the same filters and account scope. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetConversionJourneys(context.Background(), workspace).AccountId(accountId).From(from).To(to).Model(model).Lookback(lookback).Level(level).ConversionKinds(conversionKinds).Limit(limit).Cursor(cursor).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetConversionJourneys``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetConversionJourneys`: GetConversionJourneys200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetConversionJourneys`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetConversionJourneysRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **accountId** | **int32** | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. | 
 **from** | **time.Time** | Inclusive conversion time; defaults to 30 days before to. Retention applies. | 
 **to** | **time.Time** | Inclusive conversion time; defaults to now. | 
 **model** | **string** | Journey credit model. | [default to &quot;position_based&quot;]
 **lookback** | **int32** | Maximum touch age before conversion, in days. | [default to 90]
 **level** | **string** | Channel dimension. | [default to &quot;platform&quot;]
 **conversionKinds** | **[]string** | Conversion stages to count. Encode as conversion_kinds[]&#x3D;subscribed&amp;conversion_kinds[]&#x3D;purchase. | [default to {&quot;subscribed&quot;, &quot;purchase&quot;}]
 **limit** | **int32** | Maximum journeys per page; channel totals cover the full window. | [default to 50]
 **cursor** | **string** | Encrypted next_cursor from either REST or MCP. Keep the same filters and account scope. | 

### Return type

[**GetConversionJourneys200Response**](GetConversionJourneys200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetMonthlyStatements

> GetMonthlyStatements200Response GetMonthlyStatements(ctx, workspace).From(from).To(to).Limit(limit).Execute()

Export frozen monthly statements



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
	from := "from_example" // string | First month to return, as YYYY-MM. (optional)
	to := "to_example" // string | Last month to return, as YYYY-MM. (optional)
	limit := int32(56) // int32 | Maximum statements to return, newest first. (optional) (default to 12)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetMonthlyStatements(context.Background(), workspace).From(from).To(to).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetMonthlyStatements``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetMonthlyStatements`: GetMonthlyStatements200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetMonthlyStatements`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetMonthlyStatementsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **from** | **string** | First month to return, as YYYY-MM. | 
 **to** | **string** | Last month to return, as YYYY-MM. | 
 **limit** | **int32** | Maximum statements to return, newest first. | [default to 12]

### Return type

[**GetMonthlyStatements200Response**](GetMonthlyStatements200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetReportRowsArrivalsWindow

> GetReportRowsArrivalsWindow200Response GetReportRowsArrivalsWindow(ctx, workspace).AccountId(accountId).Days(days).Months(months).Execute()

Report rows: counted arrivals beside Meta outbound clicks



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
	accountId := int32(56) // int32 | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. (optional)
	days := int32(56) // int32 | Trailing days: 7, 30 or 90. Any other value returns 422; it is never coerced. (optional) (default to 7)
	months := int32(56) // int32 | Select the trailing twelve-month window instead of days. Sending both returns 422. (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetReportRowsArrivalsWindow(context.Background(), workspace).AccountId(accountId).Days(days).Months(months).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetReportRowsArrivalsWindow``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetReportRowsArrivalsWindow`: GetReportRowsArrivalsWindow200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetReportRowsArrivalsWindow`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetReportRowsArrivalsWindowRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **accountId** | **int32** | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. | 
 **days** | **int32** | Trailing days: 7, 30 or 90. Any other value returns 422; it is never coerced. | [default to 7]
 **months** | **int32** | Select the trailing twelve-month window instead of days. Sending both returns 422. | 

### Return type

[**GetReportRowsArrivalsWindow200Response**](GetReportRowsArrivalsWindow200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetReportRowsChannels

> GetReportRowsChannels200Response GetReportRowsChannels(ctx, workspace).AccountId(accountId).From(from).To(to).Model(model).Lookback(lookback).Level(level).ConversionKind(conversionKind).Execute()

Report rows: earned conversions and spend by channel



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
	accountId := int32(56) // int32 | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. (optional)
	from := time.Now() // time.Time | Inclusive conversion time; defaults to 30 days before to. Retention applies. Unknown parameters return 422. (optional)
	to := time.Now() // time.Time | Inclusive conversion time; defaults to now. (optional)
	model := "model_example" // string | Journey credit model. (optional) (default to "position_based")
	lookback := int32(56) // int32 | Maximum touch age before conversion, in days. (optional) (default to 90)
	level := "level_example" // string | Channel dimension. (optional) (default to "platform")
	conversionKind := "conversionKind_example" // string | Conversion stage to count. (optional) (default to "subscribed")

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetReportRowsChannels(context.Background(), workspace).AccountId(accountId).From(from).To(to).Model(model).Lookback(lookback).Level(level).ConversionKind(conversionKind).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetReportRowsChannels``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetReportRowsChannels`: GetReportRowsChannels200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetReportRowsChannels`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetReportRowsChannelsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **accountId** | **int32** | Optional advertising account selector, restricted to the workspace and key binding. An account outside either returns 404. | 
 **from** | **time.Time** | Inclusive conversion time; defaults to 30 days before to. Retention applies. Unknown parameters return 422. | 
 **to** | **time.Time** | Inclusive conversion time; defaults to now. | 
 **model** | **string** | Journey credit model. | [default to &quot;position_based&quot;]
 **lookback** | **int32** | Maximum touch age before conversion, in days. | [default to 90]
 **level** | **string** | Channel dimension. | [default to &quot;platform&quot;]
 **conversionKind** | **string** | Conversion stage to count. | [default to &quot;subscribed&quot;]

### Return type

[**GetReportRowsChannels200Response**](GetReportRowsChannels200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetReportRowsMonthlyStatements

> GetReportRowsMonthlyStatements200Response GetReportRowsMonthlyStatements(ctx, workspace).From(from).To(to).Limit(limit).Execute()

Report rows: frozen monthly statements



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
	from := "from_example" // string | First month to return, as YYYY-MM. (optional)
	to := "to_example" // string | Last month to return, as YYYY-MM. (optional)
	limit := int32(56) // int32 | Maximum statements to return, newest first. (optional) (default to 12)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SignalsExportAPI.GetReportRowsMonthlyStatements(context.Background(), workspace).From(from).To(to).Limit(limit).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SignalsExportAPI.GetReportRowsMonthlyStatements``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetReportRowsMonthlyStatements`: GetReportRowsMonthlyStatements200Response
	fmt.Fprintf(os.Stdout, "Response from `SignalsExportAPI.GetReportRowsMonthlyStatements`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**workspace** | **int32** | The workspace ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetReportRowsMonthlyStatementsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **from** | **string** | First month to return, as YYYY-MM. | 
 **to** | **string** | Last month to return, as YYYY-MM. | 
 **limit** | **int32** | Maximum statements to return, newest first. | [default to 12]

### Return type

[**GetReportRowsMonthlyStatements200Response**](GetReportRowsMonthlyStatements200Response.md)

### Authorization

[workspaceExportKey](../README.md#workspaceExportKey)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

