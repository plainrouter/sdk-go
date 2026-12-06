# GetInventoryMetrics200ResponseCoverageMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **int32** |  | 
**OtherAccountIds** | **[]int32** |  | 
**Note** | **string** |  | 
**Revisable** | [**GetInventoryMetrics200ResponseCoverageMetaRevisable**](GetInventoryMetrics200ResponseCoverageMetaRevisable.md) |  | 
**UnreadDays** | [**GetInventoryMetrics200ResponseCoverageMetaUnreadDays**](GetInventoryMetrics200ResponseCoverageMetaUnreadDays.md) |  | 
**Activity** | [**NullableGetInventoryMetrics200ResponseCoverageMetaActivity**](GetInventoryMetrics200ResponseCoverageMetaActivity.md) |  | 
**UntaggedSpend** | [**GetInventoryMetrics200ResponseCoverageMetaUntaggedSpend**](GetInventoryMetrics200ResponseCoverageMetaUntaggedSpend.md) |  | 

## Methods

### NewGetInventoryMetrics200ResponseCoverageMeta

`func NewGetInventoryMetrics200ResponseCoverageMeta(accountId int32, otherAccountIds []int32, note string, revisable GetInventoryMetrics200ResponseCoverageMetaRevisable, unreadDays GetInventoryMetrics200ResponseCoverageMetaUnreadDays, activity NullableGetInventoryMetrics200ResponseCoverageMetaActivity, untaggedSpend GetInventoryMetrics200ResponseCoverageMetaUntaggedSpend, ) *GetInventoryMetrics200ResponseCoverageMeta`

NewGetInventoryMetrics200ResponseCoverageMeta instantiates a new GetInventoryMetrics200ResponseCoverageMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInventoryMetrics200ResponseCoverageMetaWithDefaults

`func NewGetInventoryMetrics200ResponseCoverageMetaWithDefaults() *GetInventoryMetrics200ResponseCoverageMeta`

NewGetInventoryMetrics200ResponseCoverageMetaWithDefaults instantiates a new GetInventoryMetrics200ResponseCoverageMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetAccountId() int32`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetAccountIdOk() (*int32, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetAccountId(v int32)`

SetAccountId sets AccountId field to given value.


### GetOtherAccountIds

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetOtherAccountIds() []int32`

GetOtherAccountIds returns the OtherAccountIds field if non-nil, zero value otherwise.

### GetOtherAccountIdsOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetOtherAccountIdsOk() (*[]int32, bool)`

GetOtherAccountIdsOk returns a tuple with the OtherAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOtherAccountIds

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetOtherAccountIds(v []int32)`

SetOtherAccountIds sets OtherAccountIds field to given value.


### GetNote

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetNote(v string)`

SetNote sets Note field to given value.


### GetRevisable

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetRevisable() GetInventoryMetrics200ResponseCoverageMetaRevisable`

GetRevisable returns the Revisable field if non-nil, zero value otherwise.

### GetRevisableOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetRevisableOk() (*GetInventoryMetrics200ResponseCoverageMetaRevisable, bool)`

GetRevisableOk returns a tuple with the Revisable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevisable

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetRevisable(v GetInventoryMetrics200ResponseCoverageMetaRevisable)`

SetRevisable sets Revisable field to given value.


### GetUnreadDays

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetUnreadDays() GetInventoryMetrics200ResponseCoverageMetaUnreadDays`

GetUnreadDays returns the UnreadDays field if non-nil, zero value otherwise.

### GetUnreadDaysOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetUnreadDaysOk() (*GetInventoryMetrics200ResponseCoverageMetaUnreadDays, bool)`

GetUnreadDaysOk returns a tuple with the UnreadDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnreadDays

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetUnreadDays(v GetInventoryMetrics200ResponseCoverageMetaUnreadDays)`

SetUnreadDays sets UnreadDays field to given value.


### GetActivity

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetActivity() GetInventoryMetrics200ResponseCoverageMetaActivity`

GetActivity returns the Activity field if non-nil, zero value otherwise.

### GetActivityOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetActivityOk() (*GetInventoryMetrics200ResponseCoverageMetaActivity, bool)`

GetActivityOk returns a tuple with the Activity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActivity

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetActivity(v GetInventoryMetrics200ResponseCoverageMetaActivity)`

SetActivity sets Activity field to given value.


### SetActivityNil

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetActivityNil(b bool)`

 SetActivityNil sets the value for Activity to be an explicit nil

### UnsetActivity
`func (o *GetInventoryMetrics200ResponseCoverageMeta) UnsetActivity()`

UnsetActivity ensures that no value is present for Activity, not even an explicit nil
### GetUntaggedSpend

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetUntaggedSpend() GetInventoryMetrics200ResponseCoverageMetaUntaggedSpend`

GetUntaggedSpend returns the UntaggedSpend field if non-nil, zero value otherwise.

### GetUntaggedSpendOk

`func (o *GetInventoryMetrics200ResponseCoverageMeta) GetUntaggedSpendOk() (*GetInventoryMetrics200ResponseCoverageMetaUntaggedSpend, bool)`

GetUntaggedSpendOk returns a tuple with the UntaggedSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntaggedSpend

`func (o *GetInventoryMetrics200ResponseCoverageMeta) SetUntaggedSpend(v GetInventoryMetrics200ResponseCoverageMetaUntaggedSpend)`

SetUntaggedSpend sets UntaggedSpend field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


