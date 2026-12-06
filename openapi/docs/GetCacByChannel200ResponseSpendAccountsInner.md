# GetCacByChannel200ResponseSpendAccountsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PlatformAdAccountId** | **int32** |  | 
**Platform** | **string** |  | 
**Timezone** | **NullableString** |  | 
**ReportingDateRange** | [**NullableGetCacByChannel200ResponseSpendAccountsInnerReportingDateRange**](GetCacByChannel200ResponseSpendAccountsInnerReportingDateRange.md) |  | 
**LatestSpendDate** | **NullableString** |  | 
**EarliestSpendDate** | **NullableString** |  | 
**SpendDays** | **int32** |  | 
**SourceTable** | **NullableString** |  | 
**UnavailableReason** | **NullableString** |  | 

## Methods

### NewGetCacByChannel200ResponseSpendAccountsInner

`func NewGetCacByChannel200ResponseSpendAccountsInner(platformAdAccountId int32, platform string, timezone NullableString, reportingDateRange NullableGetCacByChannel200ResponseSpendAccountsInnerReportingDateRange, latestSpendDate NullableString, earliestSpendDate NullableString, spendDays int32, sourceTable NullableString, unavailableReason NullableString, ) *GetCacByChannel200ResponseSpendAccountsInner`

NewGetCacByChannel200ResponseSpendAccountsInner instantiates a new GetCacByChannel200ResponseSpendAccountsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCacByChannel200ResponseSpendAccountsInnerWithDefaults

`func NewGetCacByChannel200ResponseSpendAccountsInnerWithDefaults() *GetCacByChannel200ResponseSpendAccountsInner`

NewGetCacByChannel200ResponseSpendAccountsInnerWithDefaults instantiates a new GetCacByChannel200ResponseSpendAccountsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlatformAdAccountId

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetPlatformAdAccountId() int32`

GetPlatformAdAccountId returns the PlatformAdAccountId field if non-nil, zero value otherwise.

### GetPlatformAdAccountIdOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetPlatformAdAccountIdOk() (*int32, bool)`

GetPlatformAdAccountIdOk returns a tuple with the PlatformAdAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformAdAccountId

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetPlatformAdAccountId(v int32)`

SetPlatformAdAccountId sets PlatformAdAccountId field to given value.


### GetPlatform

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetPlatform(v string)`

SetPlatform sets Platform field to given value.


### GetTimezone

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### SetTimezoneNil

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetTimezoneNil(b bool)`

 SetTimezoneNil sets the value for Timezone to be an explicit nil

### UnsetTimezone
`func (o *GetCacByChannel200ResponseSpendAccountsInner) UnsetTimezone()`

UnsetTimezone ensures that no value is present for Timezone, not even an explicit nil
### GetReportingDateRange

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetReportingDateRange() GetCacByChannel200ResponseSpendAccountsInnerReportingDateRange`

GetReportingDateRange returns the ReportingDateRange field if non-nil, zero value otherwise.

### GetReportingDateRangeOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetReportingDateRangeOk() (*GetCacByChannel200ResponseSpendAccountsInnerReportingDateRange, bool)`

GetReportingDateRangeOk returns a tuple with the ReportingDateRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportingDateRange

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetReportingDateRange(v GetCacByChannel200ResponseSpendAccountsInnerReportingDateRange)`

SetReportingDateRange sets ReportingDateRange field to given value.


### SetReportingDateRangeNil

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetReportingDateRangeNil(b bool)`

 SetReportingDateRangeNil sets the value for ReportingDateRange to be an explicit nil

### UnsetReportingDateRange
`func (o *GetCacByChannel200ResponseSpendAccountsInner) UnsetReportingDateRange()`

UnsetReportingDateRange ensures that no value is present for ReportingDateRange, not even an explicit nil
### GetLatestSpendDate

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetLatestSpendDate() string`

GetLatestSpendDate returns the LatestSpendDate field if non-nil, zero value otherwise.

### GetLatestSpendDateOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetLatestSpendDateOk() (*string, bool)`

GetLatestSpendDateOk returns a tuple with the LatestSpendDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestSpendDate

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetLatestSpendDate(v string)`

SetLatestSpendDate sets LatestSpendDate field to given value.


### SetLatestSpendDateNil

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetLatestSpendDateNil(b bool)`

 SetLatestSpendDateNil sets the value for LatestSpendDate to be an explicit nil

### UnsetLatestSpendDate
`func (o *GetCacByChannel200ResponseSpendAccountsInner) UnsetLatestSpendDate()`

UnsetLatestSpendDate ensures that no value is present for LatestSpendDate, not even an explicit nil
### GetEarliestSpendDate

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetEarliestSpendDate() string`

GetEarliestSpendDate returns the EarliestSpendDate field if non-nil, zero value otherwise.

### GetEarliestSpendDateOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetEarliestSpendDateOk() (*string, bool)`

GetEarliestSpendDateOk returns a tuple with the EarliestSpendDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarliestSpendDate

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetEarliestSpendDate(v string)`

SetEarliestSpendDate sets EarliestSpendDate field to given value.


### SetEarliestSpendDateNil

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetEarliestSpendDateNil(b bool)`

 SetEarliestSpendDateNil sets the value for EarliestSpendDate to be an explicit nil

### UnsetEarliestSpendDate
`func (o *GetCacByChannel200ResponseSpendAccountsInner) UnsetEarliestSpendDate()`

UnsetEarliestSpendDate ensures that no value is present for EarliestSpendDate, not even an explicit nil
### GetSpendDays

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetSpendDays() int32`

GetSpendDays returns the SpendDays field if non-nil, zero value otherwise.

### GetSpendDaysOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetSpendDaysOk() (*int32, bool)`

GetSpendDaysOk returns a tuple with the SpendDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpendDays

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetSpendDays(v int32)`

SetSpendDays sets SpendDays field to given value.


### GetSourceTable

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetSourceTable() string`

GetSourceTable returns the SourceTable field if non-nil, zero value otherwise.

### GetSourceTableOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetSourceTableOk() (*string, bool)`

GetSourceTableOk returns a tuple with the SourceTable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTable

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetSourceTable(v string)`

SetSourceTable sets SourceTable field to given value.


### SetSourceTableNil

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetSourceTableNil(b bool)`

 SetSourceTableNil sets the value for SourceTable to be an explicit nil

### UnsetSourceTable
`func (o *GetCacByChannel200ResponseSpendAccountsInner) UnsetSourceTable()`

UnsetSourceTable ensures that no value is present for SourceTable, not even an explicit nil
### GetUnavailableReason

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetUnavailableReason() string`

GetUnavailableReason returns the UnavailableReason field if non-nil, zero value otherwise.

### GetUnavailableReasonOk

`func (o *GetCacByChannel200ResponseSpendAccountsInner) GetUnavailableReasonOk() (*string, bool)`

GetUnavailableReasonOk returns a tuple with the UnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableReason

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetUnavailableReason(v string)`

SetUnavailableReason sets UnavailableReason field to given value.


### SetUnavailableReasonNil

`func (o *GetCacByChannel200ResponseSpendAccountsInner) SetUnavailableReasonNil(b bool)`

 SetUnavailableReasonNil sets the value for UnavailableReason to be an explicit nil

### UnsetUnavailableReason
`func (o *GetCacByChannel200ResponseSpendAccountsInner) UnsetUnavailableReason()`

UnsetUnavailableReason ensures that no value is present for UnavailableReason, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


