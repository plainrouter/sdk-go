# GetInventoryMetrics200ResponseRevisions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rows** | [**[]GetInventoryMetrics200ResponseRevisionsRowsInner**](GetInventoryMetrics200ResponseRevisionsRowsInner.md) |  | 
**Count** | **int32** |  | 
**Capped** | **bool** |  | 

## Methods

### NewGetInventoryMetrics200ResponseRevisions

`func NewGetInventoryMetrics200ResponseRevisions(rows []GetInventoryMetrics200ResponseRevisionsRowsInner, count int32, capped bool, ) *GetInventoryMetrics200ResponseRevisions`

NewGetInventoryMetrics200ResponseRevisions instantiates a new GetInventoryMetrics200ResponseRevisions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInventoryMetrics200ResponseRevisionsWithDefaults

`func NewGetInventoryMetrics200ResponseRevisionsWithDefaults() *GetInventoryMetrics200ResponseRevisions`

NewGetInventoryMetrics200ResponseRevisionsWithDefaults instantiates a new GetInventoryMetrics200ResponseRevisions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRows

`func (o *GetInventoryMetrics200ResponseRevisions) GetRows() []GetInventoryMetrics200ResponseRevisionsRowsInner`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *GetInventoryMetrics200ResponseRevisions) GetRowsOk() (*[]GetInventoryMetrics200ResponseRevisionsRowsInner, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *GetInventoryMetrics200ResponseRevisions) SetRows(v []GetInventoryMetrics200ResponseRevisionsRowsInner)`

SetRows sets Rows field to given value.


### GetCount

`func (o *GetInventoryMetrics200ResponseRevisions) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *GetInventoryMetrics200ResponseRevisions) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *GetInventoryMetrics200ResponseRevisions) SetCount(v int32)`

SetCount sets Count field to given value.


### GetCapped

`func (o *GetInventoryMetrics200ResponseRevisions) GetCapped() bool`

GetCapped returns the Capped field if non-nil, zero value otherwise.

### GetCappedOk

`func (o *GetInventoryMetrics200ResponseRevisions) GetCappedOk() (*bool, bool)`

GetCappedOk returns a tuple with the Capped field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapped

`func (o *GetInventoryMetrics200ResponseRevisions) SetCapped(v bool)`

SetCapped sets Capped field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


