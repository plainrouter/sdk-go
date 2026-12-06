# GetAccountInventory200ResponseSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | **int32** |  | 
**ByLevel** | **map[string]int32** |  | 
**TagCoverage** | [**GetAccountInventory200ResponseSummaryTagCoverage**](GetAccountInventory200ResponseSummaryTagCoverage.md) |  | 

## Methods

### NewGetAccountInventory200ResponseSummary

`func NewGetAccountInventory200ResponseSummary(total int32, byLevel map[string]int32, tagCoverage GetAccountInventory200ResponseSummaryTagCoverage, ) *GetAccountInventory200ResponseSummary`

NewGetAccountInventory200ResponseSummary instantiates a new GetAccountInventory200ResponseSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAccountInventory200ResponseSummaryWithDefaults

`func NewGetAccountInventory200ResponseSummaryWithDefaults() *GetAccountInventory200ResponseSummary`

NewGetAccountInventory200ResponseSummaryWithDefaults instantiates a new GetAccountInventory200ResponseSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *GetAccountInventory200ResponseSummary) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *GetAccountInventory200ResponseSummary) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *GetAccountInventory200ResponseSummary) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetByLevel

`func (o *GetAccountInventory200ResponseSummary) GetByLevel() map[string]int32`

GetByLevel returns the ByLevel field if non-nil, zero value otherwise.

### GetByLevelOk

`func (o *GetAccountInventory200ResponseSummary) GetByLevelOk() (*map[string]int32, bool)`

GetByLevelOk returns a tuple with the ByLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByLevel

`func (o *GetAccountInventory200ResponseSummary) SetByLevel(v map[string]int32)`

SetByLevel sets ByLevel field to given value.


### GetTagCoverage

`func (o *GetAccountInventory200ResponseSummary) GetTagCoverage() GetAccountInventory200ResponseSummaryTagCoverage`

GetTagCoverage returns the TagCoverage field if non-nil, zero value otherwise.

### GetTagCoverageOk

`func (o *GetAccountInventory200ResponseSummary) GetTagCoverageOk() (*GetAccountInventory200ResponseSummaryTagCoverage, bool)`

GetTagCoverageOk returns a tuple with the TagCoverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagCoverage

`func (o *GetAccountInventory200ResponseSummary) SetTagCoverage(v GetAccountInventory200ResponseSummaryTagCoverage)`

SetTagCoverage sets TagCoverage field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


