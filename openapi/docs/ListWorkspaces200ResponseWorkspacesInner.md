# ListWorkspaces200ResponseWorkspacesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**WorkspaceId** | **int32** |  | 
**WorkspaceName** | **string** |  | 
**AdAccountName** | **NullableString** | The ad account the key is bound to, or the workspace&#39;s only active ad account. Null when there is none, or several and the key is not bound. | 
**Tier** | **NullableString** | The key&#39;s tier in this workspace. | 

## Methods

### NewListWorkspaces200ResponseWorkspacesInner

`func NewListWorkspaces200ResponseWorkspacesInner(workspaceId int32, workspaceName string, adAccountName NullableString, tier NullableString, ) *ListWorkspaces200ResponseWorkspacesInner`

NewListWorkspaces200ResponseWorkspacesInner instantiates a new ListWorkspaces200ResponseWorkspacesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListWorkspaces200ResponseWorkspacesInnerWithDefaults

`func NewListWorkspaces200ResponseWorkspacesInnerWithDefaults() *ListWorkspaces200ResponseWorkspacesInner`

NewListWorkspaces200ResponseWorkspacesInnerWithDefaults instantiates a new ListWorkspaces200ResponseWorkspacesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWorkspaceId

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetWorkspaceId() int32`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetWorkspaceIdOk() (*int32, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *ListWorkspaces200ResponseWorkspacesInner) SetWorkspaceId(v int32)`

SetWorkspaceId sets WorkspaceId field to given value.


### GetWorkspaceName

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetWorkspaceName() string`

GetWorkspaceName returns the WorkspaceName field if non-nil, zero value otherwise.

### GetWorkspaceNameOk

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetWorkspaceNameOk() (*string, bool)`

GetWorkspaceNameOk returns a tuple with the WorkspaceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceName

`func (o *ListWorkspaces200ResponseWorkspacesInner) SetWorkspaceName(v string)`

SetWorkspaceName sets WorkspaceName field to given value.


### GetAdAccountName

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetAdAccountName() string`

GetAdAccountName returns the AdAccountName field if non-nil, zero value otherwise.

### GetAdAccountNameOk

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetAdAccountNameOk() (*string, bool)`

GetAdAccountNameOk returns a tuple with the AdAccountName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdAccountName

`func (o *ListWorkspaces200ResponseWorkspacesInner) SetAdAccountName(v string)`

SetAdAccountName sets AdAccountName field to given value.


### SetAdAccountNameNil

`func (o *ListWorkspaces200ResponseWorkspacesInner) SetAdAccountNameNil(b bool)`

 SetAdAccountNameNil sets the value for AdAccountName to be an explicit nil

### UnsetAdAccountName
`func (o *ListWorkspaces200ResponseWorkspacesInner) UnsetAdAccountName()`

UnsetAdAccountName ensures that no value is present for AdAccountName, not even an explicit nil
### GetTier

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *ListWorkspaces200ResponseWorkspacesInner) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *ListWorkspaces200ResponseWorkspacesInner) SetTier(v string)`

SetTier sets Tier field to given value.


### SetTierNil

`func (o *ListWorkspaces200ResponseWorkspacesInner) SetTierNil(b bool)`

 SetTierNil sets the value for Tier to be an explicit nil

### UnsetTier
`func (o *ListWorkspaces200ResponseWorkspacesInner) UnsetTier()`

UnsetTier ensures that no value is present for Tier, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


