# ActionCopyResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Automation** | Pointer to [**ActionCopyResultAutomation**](ActionCopyResultAutomation.md) |  | [optional] 
**SourceRootId** | **string** |  | 
**NewRootId** | **NullableString** |  | 
**IdMap** | [**[]ActionCopyResultIdMapInner**](ActionCopyResultIdMapInner.md) |  | 
**ExpectedCounts** | [**ActionCopyResultExpectedCounts**](ActionCopyResultExpectedCounts.md) |  | 
**ObservedCounts** | [**ActionCopyResultExpectedCounts**](ActionCopyResultExpectedCounts.md) |  | 
**Objects** | [**[]ActionCopyResultObjectsInner**](ActionCopyResultObjectsInner.md) |  | 
**Compensation** | [**NullableActionCopyResultCompensation**](ActionCopyResultCompensation.md) |  | 
**Reconciliation** | [**NullableActionCopyResultReconciliation**](ActionCopyResultReconciliation.md) |  | 
**Complete** | **bool** |  | 
**AllPaused** | **bool** |  | 
**Reconciled** | **bool** |  | 
**PauseRepairs** | [**[]ActionCopyResultPauseRepairsInner**](ActionCopyResultPauseRepairsInner.md) |  | 

## Methods

### NewActionCopyResult

`func NewActionCopyResult(sourceRootId string, newRootId NullableString, idMap []ActionCopyResultIdMapInner, expectedCounts ActionCopyResultExpectedCounts, observedCounts ActionCopyResultExpectedCounts, objects []ActionCopyResultObjectsInner, compensation NullableActionCopyResultCompensation, reconciliation NullableActionCopyResultReconciliation, complete bool, allPaused bool, reconciled bool, pauseRepairs []ActionCopyResultPauseRepairsInner, ) *ActionCopyResult`

NewActionCopyResult instantiates a new ActionCopyResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionCopyResultWithDefaults

`func NewActionCopyResultWithDefaults() *ActionCopyResult`

NewActionCopyResultWithDefaults instantiates a new ActionCopyResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutomation

`func (o *ActionCopyResult) GetAutomation() ActionCopyResultAutomation`

GetAutomation returns the Automation field if non-nil, zero value otherwise.

### GetAutomationOk

`func (o *ActionCopyResult) GetAutomationOk() (*ActionCopyResultAutomation, bool)`

GetAutomationOk returns a tuple with the Automation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutomation

`func (o *ActionCopyResult) SetAutomation(v ActionCopyResultAutomation)`

SetAutomation sets Automation field to given value.

### HasAutomation

`func (o *ActionCopyResult) HasAutomation() bool`

HasAutomation returns a boolean if a field has been set.

### GetSourceRootId

`func (o *ActionCopyResult) GetSourceRootId() string`

GetSourceRootId returns the SourceRootId field if non-nil, zero value otherwise.

### GetSourceRootIdOk

`func (o *ActionCopyResult) GetSourceRootIdOk() (*string, bool)`

GetSourceRootIdOk returns a tuple with the SourceRootId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceRootId

`func (o *ActionCopyResult) SetSourceRootId(v string)`

SetSourceRootId sets SourceRootId field to given value.


### GetNewRootId

`func (o *ActionCopyResult) GetNewRootId() string`

GetNewRootId returns the NewRootId field if non-nil, zero value otherwise.

### GetNewRootIdOk

`func (o *ActionCopyResult) GetNewRootIdOk() (*string, bool)`

GetNewRootIdOk returns a tuple with the NewRootId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewRootId

`func (o *ActionCopyResult) SetNewRootId(v string)`

SetNewRootId sets NewRootId field to given value.


### SetNewRootIdNil

`func (o *ActionCopyResult) SetNewRootIdNil(b bool)`

 SetNewRootIdNil sets the value for NewRootId to be an explicit nil

### UnsetNewRootId
`func (o *ActionCopyResult) UnsetNewRootId()`

UnsetNewRootId ensures that no value is present for NewRootId, not even an explicit nil
### GetIdMap

`func (o *ActionCopyResult) GetIdMap() []ActionCopyResultIdMapInner`

GetIdMap returns the IdMap field if non-nil, zero value otherwise.

### GetIdMapOk

`func (o *ActionCopyResult) GetIdMapOk() (*[]ActionCopyResultIdMapInner, bool)`

GetIdMapOk returns a tuple with the IdMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdMap

`func (o *ActionCopyResult) SetIdMap(v []ActionCopyResultIdMapInner)`

SetIdMap sets IdMap field to given value.


### GetExpectedCounts

`func (o *ActionCopyResult) GetExpectedCounts() ActionCopyResultExpectedCounts`

GetExpectedCounts returns the ExpectedCounts field if non-nil, zero value otherwise.

### GetExpectedCountsOk

`func (o *ActionCopyResult) GetExpectedCountsOk() (*ActionCopyResultExpectedCounts, bool)`

GetExpectedCountsOk returns a tuple with the ExpectedCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedCounts

`func (o *ActionCopyResult) SetExpectedCounts(v ActionCopyResultExpectedCounts)`

SetExpectedCounts sets ExpectedCounts field to given value.


### GetObservedCounts

`func (o *ActionCopyResult) GetObservedCounts() ActionCopyResultExpectedCounts`

GetObservedCounts returns the ObservedCounts field if non-nil, zero value otherwise.

### GetObservedCountsOk

`func (o *ActionCopyResult) GetObservedCountsOk() (*ActionCopyResultExpectedCounts, bool)`

GetObservedCountsOk returns a tuple with the ObservedCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObservedCounts

`func (o *ActionCopyResult) SetObservedCounts(v ActionCopyResultExpectedCounts)`

SetObservedCounts sets ObservedCounts field to given value.


### GetObjects

`func (o *ActionCopyResult) GetObjects() []ActionCopyResultObjectsInner`

GetObjects returns the Objects field if non-nil, zero value otherwise.

### GetObjectsOk

`func (o *ActionCopyResult) GetObjectsOk() (*[]ActionCopyResultObjectsInner, bool)`

GetObjectsOk returns a tuple with the Objects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjects

`func (o *ActionCopyResult) SetObjects(v []ActionCopyResultObjectsInner)`

SetObjects sets Objects field to given value.


### GetCompensation

`func (o *ActionCopyResult) GetCompensation() ActionCopyResultCompensation`

GetCompensation returns the Compensation field if non-nil, zero value otherwise.

### GetCompensationOk

`func (o *ActionCopyResult) GetCompensationOk() (*ActionCopyResultCompensation, bool)`

GetCompensationOk returns a tuple with the Compensation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompensation

`func (o *ActionCopyResult) SetCompensation(v ActionCopyResultCompensation)`

SetCompensation sets Compensation field to given value.


### SetCompensationNil

`func (o *ActionCopyResult) SetCompensationNil(b bool)`

 SetCompensationNil sets the value for Compensation to be an explicit nil

### UnsetCompensation
`func (o *ActionCopyResult) UnsetCompensation()`

UnsetCompensation ensures that no value is present for Compensation, not even an explicit nil
### GetReconciliation

`func (o *ActionCopyResult) GetReconciliation() ActionCopyResultReconciliation`

GetReconciliation returns the Reconciliation field if non-nil, zero value otherwise.

### GetReconciliationOk

`func (o *ActionCopyResult) GetReconciliationOk() (*ActionCopyResultReconciliation, bool)`

GetReconciliationOk returns a tuple with the Reconciliation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReconciliation

`func (o *ActionCopyResult) SetReconciliation(v ActionCopyResultReconciliation)`

SetReconciliation sets Reconciliation field to given value.


### SetReconciliationNil

`func (o *ActionCopyResult) SetReconciliationNil(b bool)`

 SetReconciliationNil sets the value for Reconciliation to be an explicit nil

### UnsetReconciliation
`func (o *ActionCopyResult) UnsetReconciliation()`

UnsetReconciliation ensures that no value is present for Reconciliation, not even an explicit nil
### GetComplete

`func (o *ActionCopyResult) GetComplete() bool`

GetComplete returns the Complete field if non-nil, zero value otherwise.

### GetCompleteOk

`func (o *ActionCopyResult) GetCompleteOk() (*bool, bool)`

GetCompleteOk returns a tuple with the Complete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComplete

`func (o *ActionCopyResult) SetComplete(v bool)`

SetComplete sets Complete field to given value.


### GetAllPaused

`func (o *ActionCopyResult) GetAllPaused() bool`

GetAllPaused returns the AllPaused field if non-nil, zero value otherwise.

### GetAllPausedOk

`func (o *ActionCopyResult) GetAllPausedOk() (*bool, bool)`

GetAllPausedOk returns a tuple with the AllPaused field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllPaused

`func (o *ActionCopyResult) SetAllPaused(v bool)`

SetAllPaused sets AllPaused field to given value.


### GetReconciled

`func (o *ActionCopyResult) GetReconciled() bool`

GetReconciled returns the Reconciled field if non-nil, zero value otherwise.

### GetReconciledOk

`func (o *ActionCopyResult) GetReconciledOk() (*bool, bool)`

GetReconciledOk returns a tuple with the Reconciled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReconciled

`func (o *ActionCopyResult) SetReconciled(v bool)`

SetReconciled sets Reconciled field to given value.


### GetPauseRepairs

`func (o *ActionCopyResult) GetPauseRepairs() []ActionCopyResultPauseRepairsInner`

GetPauseRepairs returns the PauseRepairs field if non-nil, zero value otherwise.

### GetPauseRepairsOk

`func (o *ActionCopyResult) GetPauseRepairsOk() (*[]ActionCopyResultPauseRepairsInner, bool)`

GetPauseRepairsOk returns a tuple with the PauseRepairs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPauseRepairs

`func (o *ActionCopyResult) SetPauseRepairs(v []ActionCopyResultPauseRepairsInner)`

SetPauseRepairs sets PauseRepairs field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


