# ListWorkspaces200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Workspaces** | [**[]ListWorkspaces200ResponseWorkspacesInner**](ListWorkspaces200ResponseWorkspacesInner.md) |  | 
**Total** | **int32** | How many workspaces the key reaches in all. | 
**NextCursor** | **NullableInt32** | Send as cursor to read the next page. Null on the last page. | 
**Truncated** | **bool** | True when more workspaces follow this page. | 

## Methods

### NewListWorkspaces200Response

`func NewListWorkspaces200Response(workspaces []ListWorkspaces200ResponseWorkspacesInner, total int32, nextCursor NullableInt32, truncated bool, ) *ListWorkspaces200Response`

NewListWorkspaces200Response instantiates a new ListWorkspaces200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListWorkspaces200ResponseWithDefaults

`func NewListWorkspaces200ResponseWithDefaults() *ListWorkspaces200Response`

NewListWorkspaces200ResponseWithDefaults instantiates a new ListWorkspaces200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWorkspaces

`func (o *ListWorkspaces200Response) GetWorkspaces() []ListWorkspaces200ResponseWorkspacesInner`

GetWorkspaces returns the Workspaces field if non-nil, zero value otherwise.

### GetWorkspacesOk

`func (o *ListWorkspaces200Response) GetWorkspacesOk() (*[]ListWorkspaces200ResponseWorkspacesInner, bool)`

GetWorkspacesOk returns a tuple with the Workspaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaces

`func (o *ListWorkspaces200Response) SetWorkspaces(v []ListWorkspaces200ResponseWorkspacesInner)`

SetWorkspaces sets Workspaces field to given value.


### GetTotal

`func (o *ListWorkspaces200Response) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *ListWorkspaces200Response) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *ListWorkspaces200Response) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetNextCursor

`func (o *ListWorkspaces200Response) GetNextCursor() int32`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *ListWorkspaces200Response) GetNextCursorOk() (*int32, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *ListWorkspaces200Response) SetNextCursor(v int32)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *ListWorkspaces200Response) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *ListWorkspaces200Response) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil
### GetTruncated

`func (o *ListWorkspaces200Response) GetTruncated() bool`

GetTruncated returns the Truncated field if non-nil, zero value otherwise.

### GetTruncatedOk

`func (o *ListWorkspaces200Response) GetTruncatedOk() (*bool, bool)`

GetTruncatedOk returns a tuple with the Truncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTruncated

`func (o *ListWorkspaces200Response) SetTruncated(v bool)`

SetTruncated sets Truncated field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


