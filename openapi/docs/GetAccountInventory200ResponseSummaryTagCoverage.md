# GetAccountInventory200ResponseSummaryTagCoverage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Counts** | [**GetAccountInventory200ResponseSummaryTagCoverageCounts**](GetAccountInventory200ResponseSummaryTagCoverageCounts.md) |  | 
**RunningAds** | **int32** | Current ACTIVE inventory count; does not filter the spend population. | 
**Currency** | **NullableString** |  | 
**Window** | [**GetAccountInventory200ResponseSummaryTagCoverageWindow**](GetAccountInventory200ResponseSummaryTagCoverageWindow.md) |  | 
**SpendMinor** | [**GetAccountInventory200ResponseSummaryTagCoverageSpendMinor**](GetAccountInventory200ResponseSummaryTagCoverageSpendMinor.md) |  | 
**CoverageBasisPoints** | **NullableInt32** | Tagged spend divided by total spend, rounded down in basis points. Null for incomplete or zero total spend. | 
**MissingDays** | **int32** |  | 
**MissingAdDays** | **int32** |  | 
**MissingDates** | **[]string** |  | 
**UnreadableSpendAdDays** | **int32** |  | 

## Methods

### NewGetAccountInventory200ResponseSummaryTagCoverage

`func NewGetAccountInventory200ResponseSummaryTagCoverage(counts GetAccountInventory200ResponseSummaryTagCoverageCounts, runningAds int32, currency NullableString, window GetAccountInventory200ResponseSummaryTagCoverageWindow, spendMinor GetAccountInventory200ResponseSummaryTagCoverageSpendMinor, coverageBasisPoints NullableInt32, missingDays int32, missingAdDays int32, missingDates []string, unreadableSpendAdDays int32, ) *GetAccountInventory200ResponseSummaryTagCoverage`

NewGetAccountInventory200ResponseSummaryTagCoverage instantiates a new GetAccountInventory200ResponseSummaryTagCoverage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAccountInventory200ResponseSummaryTagCoverageWithDefaults

`func NewGetAccountInventory200ResponseSummaryTagCoverageWithDefaults() *GetAccountInventory200ResponseSummaryTagCoverage`

NewGetAccountInventory200ResponseSummaryTagCoverageWithDefaults instantiates a new GetAccountInventory200ResponseSummaryTagCoverage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCounts

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetCounts() GetAccountInventory200ResponseSummaryTagCoverageCounts`

GetCounts returns the Counts field if non-nil, zero value otherwise.

### GetCountsOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetCountsOk() (*GetAccountInventory200ResponseSummaryTagCoverageCounts, bool)`

GetCountsOk returns a tuple with the Counts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCounts

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetCounts(v GetAccountInventory200ResponseSummaryTagCoverageCounts)`

SetCounts sets Counts field to given value.


### GetRunningAds

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetRunningAds() int32`

GetRunningAds returns the RunningAds field if non-nil, zero value otherwise.

### GetRunningAdsOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetRunningAdsOk() (*int32, bool)`

GetRunningAdsOk returns a tuple with the RunningAds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRunningAds

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetRunningAds(v int32)`

SetRunningAds sets RunningAds field to given value.


### GetCurrency

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetAccountInventory200ResponseSummaryTagCoverage) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetWindow

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetWindow() GetAccountInventory200ResponseSummaryTagCoverageWindow`

GetWindow returns the Window field if non-nil, zero value otherwise.

### GetWindowOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetWindowOk() (*GetAccountInventory200ResponseSummaryTagCoverageWindow, bool)`

GetWindowOk returns a tuple with the Window field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindow

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetWindow(v GetAccountInventory200ResponseSummaryTagCoverageWindow)`

SetWindow sets Window field to given value.


### GetSpendMinor

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetSpendMinor() GetAccountInventory200ResponseSummaryTagCoverageSpendMinor`

GetSpendMinor returns the SpendMinor field if non-nil, zero value otherwise.

### GetSpendMinorOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetSpendMinorOk() (*GetAccountInventory200ResponseSummaryTagCoverageSpendMinor, bool)`

GetSpendMinorOk returns a tuple with the SpendMinor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpendMinor

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetSpendMinor(v GetAccountInventory200ResponseSummaryTagCoverageSpendMinor)`

SetSpendMinor sets SpendMinor field to given value.


### GetCoverageBasisPoints

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetCoverageBasisPoints() int32`

GetCoverageBasisPoints returns the CoverageBasisPoints field if non-nil, zero value otherwise.

### GetCoverageBasisPointsOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetCoverageBasisPointsOk() (*int32, bool)`

GetCoverageBasisPointsOk returns a tuple with the CoverageBasisPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverageBasisPoints

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetCoverageBasisPoints(v int32)`

SetCoverageBasisPoints sets CoverageBasisPoints field to given value.


### SetCoverageBasisPointsNil

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetCoverageBasisPointsNil(b bool)`

 SetCoverageBasisPointsNil sets the value for CoverageBasisPoints to be an explicit nil

### UnsetCoverageBasisPoints
`func (o *GetAccountInventory200ResponseSummaryTagCoverage) UnsetCoverageBasisPoints()`

UnsetCoverageBasisPoints ensures that no value is present for CoverageBasisPoints, not even an explicit nil
### GetMissingDays

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetMissingDays() int32`

GetMissingDays returns the MissingDays field if non-nil, zero value otherwise.

### GetMissingDaysOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetMissingDaysOk() (*int32, bool)`

GetMissingDaysOk returns a tuple with the MissingDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissingDays

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetMissingDays(v int32)`

SetMissingDays sets MissingDays field to given value.


### GetMissingAdDays

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetMissingAdDays() int32`

GetMissingAdDays returns the MissingAdDays field if non-nil, zero value otherwise.

### GetMissingAdDaysOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetMissingAdDaysOk() (*int32, bool)`

GetMissingAdDaysOk returns a tuple with the MissingAdDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissingAdDays

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetMissingAdDays(v int32)`

SetMissingAdDays sets MissingAdDays field to given value.


### GetMissingDates

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetMissingDates() []string`

GetMissingDates returns the MissingDates field if non-nil, zero value otherwise.

### GetMissingDatesOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetMissingDatesOk() (*[]string, bool)`

GetMissingDatesOk returns a tuple with the MissingDates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissingDates

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetMissingDates(v []string)`

SetMissingDates sets MissingDates field to given value.


### GetUnreadableSpendAdDays

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetUnreadableSpendAdDays() int32`

GetUnreadableSpendAdDays returns the UnreadableSpendAdDays field if non-nil, zero value otherwise.

### GetUnreadableSpendAdDaysOk

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) GetUnreadableSpendAdDaysOk() (*int32, bool)`

GetUnreadableSpendAdDaysOk returns a tuple with the UnreadableSpendAdDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnreadableSpendAdDays

`func (o *GetAccountInventory200ResponseSummaryTagCoverage) SetUnreadableSpendAdDays(v int32)`

SetUnreadableSpendAdDays sets UnreadableSpendAdDays field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


