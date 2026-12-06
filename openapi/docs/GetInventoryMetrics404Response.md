# GetInventoryMetrics404Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | [**ApiRouteNotFoundError**](ApiRouteNotFoundError.md) |  | 
**Request** | [**ApiRouteNotFoundRequest**](ApiRouteNotFoundRequest.md) |  | 
**Resources** | [**ApiRouteNotFoundResources**](ApiRouteNotFoundResources.md) |  | 
**Message** | **string** |  | 

## Methods

### NewGetInventoryMetrics404Response

`func NewGetInventoryMetrics404Response(error_ ApiRouteNotFoundError, request ApiRouteNotFoundRequest, resources ApiRouteNotFoundResources, message string, ) *GetInventoryMetrics404Response`

NewGetInventoryMetrics404Response instantiates a new GetInventoryMetrics404Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInventoryMetrics404ResponseWithDefaults

`func NewGetInventoryMetrics404ResponseWithDefaults() *GetInventoryMetrics404Response`

NewGetInventoryMetrics404ResponseWithDefaults instantiates a new GetInventoryMetrics404Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *GetInventoryMetrics404Response) GetError() ApiRouteNotFoundError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *GetInventoryMetrics404Response) GetErrorOk() (*ApiRouteNotFoundError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *GetInventoryMetrics404Response) SetError(v ApiRouteNotFoundError)`

SetError sets Error field to given value.


### GetRequest

`func (o *GetInventoryMetrics404Response) GetRequest() ApiRouteNotFoundRequest`

GetRequest returns the Request field if non-nil, zero value otherwise.

### GetRequestOk

`func (o *GetInventoryMetrics404Response) GetRequestOk() (*ApiRouteNotFoundRequest, bool)`

GetRequestOk returns a tuple with the Request field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequest

`func (o *GetInventoryMetrics404Response) SetRequest(v ApiRouteNotFoundRequest)`

SetRequest sets Request field to given value.


### GetResources

`func (o *GetInventoryMetrics404Response) GetResources() ApiRouteNotFoundResources`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *GetInventoryMetrics404Response) GetResourcesOk() (*ApiRouteNotFoundResources, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *GetInventoryMetrics404Response) SetResources(v ApiRouteNotFoundResources)`

SetResources sets Resources field to given value.


### GetMessage

`func (o *GetInventoryMetrics404Response) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *GetInventoryMetrics404Response) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *GetInventoryMetrics404Response) SetMessage(v string)`

SetMessage sets Message field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


