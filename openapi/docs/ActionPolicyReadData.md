# ActionPolicyReadData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **NullableInt32** |  | 
**WorkspaceId** | **int32** |  | 
**ExecutionMode** | **string** |  | 
**AgentMode** | **string** |  | 
**AutoPermissions** | [**ActionPolicyReadDataAutoPermissions**](ActionPolicyReadDataAutoPermissions.md) |  | 
**OutcomeCheckAfterHours** | **int32** |  | 
**AnomalyThresholdPercent** | **string** |  | 
**AccountPolicy** | Pointer to [**ActionPolicyReadDataAccountPolicy**](ActionPolicyReadDataAccountPolicy.md) |  | [optional] 

## Methods

### NewActionPolicyReadData

`func NewActionPolicyReadData(id NullableInt32, workspaceId int32, executionMode string, agentMode string, autoPermissions ActionPolicyReadDataAutoPermissions, outcomeCheckAfterHours int32, anomalyThresholdPercent string, ) *ActionPolicyReadData`

NewActionPolicyReadData instantiates a new ActionPolicyReadData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionPolicyReadDataWithDefaults

`func NewActionPolicyReadDataWithDefaults() *ActionPolicyReadData`

NewActionPolicyReadDataWithDefaults instantiates a new ActionPolicyReadData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ActionPolicyReadData) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActionPolicyReadData) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActionPolicyReadData) SetId(v int32)`

SetId sets Id field to given value.


### SetIdNil

`func (o *ActionPolicyReadData) SetIdNil(b bool)`

 SetIdNil sets the value for Id to be an explicit nil

### UnsetId
`func (o *ActionPolicyReadData) UnsetId()`

UnsetId ensures that no value is present for Id, not even an explicit nil
### GetWorkspaceId

`func (o *ActionPolicyReadData) GetWorkspaceId() int32`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *ActionPolicyReadData) GetWorkspaceIdOk() (*int32, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *ActionPolicyReadData) SetWorkspaceId(v int32)`

SetWorkspaceId sets WorkspaceId field to given value.


### GetExecutionMode

`func (o *ActionPolicyReadData) GetExecutionMode() string`

GetExecutionMode returns the ExecutionMode field if non-nil, zero value otherwise.

### GetExecutionModeOk

`func (o *ActionPolicyReadData) GetExecutionModeOk() (*string, bool)`

GetExecutionModeOk returns a tuple with the ExecutionMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExecutionMode

`func (o *ActionPolicyReadData) SetExecutionMode(v string)`

SetExecutionMode sets ExecutionMode field to given value.


### GetAgentMode

`func (o *ActionPolicyReadData) GetAgentMode() string`

GetAgentMode returns the AgentMode field if non-nil, zero value otherwise.

### GetAgentModeOk

`func (o *ActionPolicyReadData) GetAgentModeOk() (*string, bool)`

GetAgentModeOk returns a tuple with the AgentMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentMode

`func (o *ActionPolicyReadData) SetAgentMode(v string)`

SetAgentMode sets AgentMode field to given value.


### GetAutoPermissions

`func (o *ActionPolicyReadData) GetAutoPermissions() ActionPolicyReadDataAutoPermissions`

GetAutoPermissions returns the AutoPermissions field if non-nil, zero value otherwise.

### GetAutoPermissionsOk

`func (o *ActionPolicyReadData) GetAutoPermissionsOk() (*ActionPolicyReadDataAutoPermissions, bool)`

GetAutoPermissionsOk returns a tuple with the AutoPermissions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoPermissions

`func (o *ActionPolicyReadData) SetAutoPermissions(v ActionPolicyReadDataAutoPermissions)`

SetAutoPermissions sets AutoPermissions field to given value.


### GetOutcomeCheckAfterHours

`func (o *ActionPolicyReadData) GetOutcomeCheckAfterHours() int32`

GetOutcomeCheckAfterHours returns the OutcomeCheckAfterHours field if non-nil, zero value otherwise.

### GetOutcomeCheckAfterHoursOk

`func (o *ActionPolicyReadData) GetOutcomeCheckAfterHoursOk() (*int32, bool)`

GetOutcomeCheckAfterHoursOk returns a tuple with the OutcomeCheckAfterHours field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcomeCheckAfterHours

`func (o *ActionPolicyReadData) SetOutcomeCheckAfterHours(v int32)`

SetOutcomeCheckAfterHours sets OutcomeCheckAfterHours field to given value.


### GetAnomalyThresholdPercent

`func (o *ActionPolicyReadData) GetAnomalyThresholdPercent() string`

GetAnomalyThresholdPercent returns the AnomalyThresholdPercent field if non-nil, zero value otherwise.

### GetAnomalyThresholdPercentOk

`func (o *ActionPolicyReadData) GetAnomalyThresholdPercentOk() (*string, bool)`

GetAnomalyThresholdPercentOk returns a tuple with the AnomalyThresholdPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnomalyThresholdPercent

`func (o *ActionPolicyReadData) SetAnomalyThresholdPercent(v string)`

SetAnomalyThresholdPercent sets AnomalyThresholdPercent field to given value.


### GetAccountPolicy

`func (o *ActionPolicyReadData) GetAccountPolicy() ActionPolicyReadDataAccountPolicy`

GetAccountPolicy returns the AccountPolicy field if non-nil, zero value otherwise.

### GetAccountPolicyOk

`func (o *ActionPolicyReadData) GetAccountPolicyOk() (*ActionPolicyReadDataAccountPolicy, bool)`

GetAccountPolicyOk returns a tuple with the AccountPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountPolicy

`func (o *ActionPolicyReadData) SetAccountPolicy(v ActionPolicyReadDataAccountPolicy)`

SetAccountPolicy sets AccountPolicy field to given value.

### HasAccountPolicy

`func (o *ActionPolicyReadData) HasAccountPolicy() bool`

HasAccountPolicy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


