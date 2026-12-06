# GetArrivalsComparison200ResponsePeriod

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Days** | **int32** |  | 
**Since** | **string** |  | 
**Until** | **string** |  | 
**Timezone** | **string** |  | 
**DayStartUtcInclusive** | **string** |  | 
**DayEndUtcExclusive** | **string** |  | 
**LedgerStartUtcInclusive** | **string** |  | 
**LedgerEndUtcExclusive** | **string** |  | 
**TodayStartUtcInclusive** | **string** |  | 

## Methods

### NewGetArrivalsComparison200ResponsePeriod

`func NewGetArrivalsComparison200ResponsePeriod(days int32, since string, until string, timezone string, dayStartUtcInclusive string, dayEndUtcExclusive string, ledgerStartUtcInclusive string, ledgerEndUtcExclusive string, todayStartUtcInclusive string, ) *GetArrivalsComparison200ResponsePeriod`

NewGetArrivalsComparison200ResponsePeriod instantiates a new GetArrivalsComparison200ResponsePeriod object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetArrivalsComparison200ResponsePeriodWithDefaults

`func NewGetArrivalsComparison200ResponsePeriodWithDefaults() *GetArrivalsComparison200ResponsePeriod`

NewGetArrivalsComparison200ResponsePeriodWithDefaults instantiates a new GetArrivalsComparison200ResponsePeriod object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDays

`func (o *GetArrivalsComparison200ResponsePeriod) GetDays() int32`

GetDays returns the Days field if non-nil, zero value otherwise.

### GetDaysOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetDaysOk() (*int32, bool)`

GetDaysOk returns a tuple with the Days field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDays

`func (o *GetArrivalsComparison200ResponsePeriod) SetDays(v int32)`

SetDays sets Days field to given value.


### GetSince

`func (o *GetArrivalsComparison200ResponsePeriod) GetSince() string`

GetSince returns the Since field if non-nil, zero value otherwise.

### GetSinceOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetSinceOk() (*string, bool)`

GetSinceOk returns a tuple with the Since field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSince

`func (o *GetArrivalsComparison200ResponsePeriod) SetSince(v string)`

SetSince sets Since field to given value.


### GetUntil

`func (o *GetArrivalsComparison200ResponsePeriod) GetUntil() string`

GetUntil returns the Until field if non-nil, zero value otherwise.

### GetUntilOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetUntilOk() (*string, bool)`

GetUntilOk returns a tuple with the Until field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntil

`func (o *GetArrivalsComparison200ResponsePeriod) SetUntil(v string)`

SetUntil sets Until field to given value.


### GetTimezone

`func (o *GetArrivalsComparison200ResponsePeriod) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetArrivalsComparison200ResponsePeriod) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetDayStartUtcInclusive

`func (o *GetArrivalsComparison200ResponsePeriod) GetDayStartUtcInclusive() string`

GetDayStartUtcInclusive returns the DayStartUtcInclusive field if non-nil, zero value otherwise.

### GetDayStartUtcInclusiveOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetDayStartUtcInclusiveOk() (*string, bool)`

GetDayStartUtcInclusiveOk returns a tuple with the DayStartUtcInclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayStartUtcInclusive

`func (o *GetArrivalsComparison200ResponsePeriod) SetDayStartUtcInclusive(v string)`

SetDayStartUtcInclusive sets DayStartUtcInclusive field to given value.


### GetDayEndUtcExclusive

`func (o *GetArrivalsComparison200ResponsePeriod) GetDayEndUtcExclusive() string`

GetDayEndUtcExclusive returns the DayEndUtcExclusive field if non-nil, zero value otherwise.

### GetDayEndUtcExclusiveOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetDayEndUtcExclusiveOk() (*string, bool)`

GetDayEndUtcExclusiveOk returns a tuple with the DayEndUtcExclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayEndUtcExclusive

`func (o *GetArrivalsComparison200ResponsePeriod) SetDayEndUtcExclusive(v string)`

SetDayEndUtcExclusive sets DayEndUtcExclusive field to given value.


### GetLedgerStartUtcInclusive

`func (o *GetArrivalsComparison200ResponsePeriod) GetLedgerStartUtcInclusive() string`

GetLedgerStartUtcInclusive returns the LedgerStartUtcInclusive field if non-nil, zero value otherwise.

### GetLedgerStartUtcInclusiveOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetLedgerStartUtcInclusiveOk() (*string, bool)`

GetLedgerStartUtcInclusiveOk returns a tuple with the LedgerStartUtcInclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLedgerStartUtcInclusive

`func (o *GetArrivalsComparison200ResponsePeriod) SetLedgerStartUtcInclusive(v string)`

SetLedgerStartUtcInclusive sets LedgerStartUtcInclusive field to given value.


### GetLedgerEndUtcExclusive

`func (o *GetArrivalsComparison200ResponsePeriod) GetLedgerEndUtcExclusive() string`

GetLedgerEndUtcExclusive returns the LedgerEndUtcExclusive field if non-nil, zero value otherwise.

### GetLedgerEndUtcExclusiveOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetLedgerEndUtcExclusiveOk() (*string, bool)`

GetLedgerEndUtcExclusiveOk returns a tuple with the LedgerEndUtcExclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLedgerEndUtcExclusive

`func (o *GetArrivalsComparison200ResponsePeriod) SetLedgerEndUtcExclusive(v string)`

SetLedgerEndUtcExclusive sets LedgerEndUtcExclusive field to given value.


### GetTodayStartUtcInclusive

`func (o *GetArrivalsComparison200ResponsePeriod) GetTodayStartUtcInclusive() string`

GetTodayStartUtcInclusive returns the TodayStartUtcInclusive field if non-nil, zero value otherwise.

### GetTodayStartUtcInclusiveOk

`func (o *GetArrivalsComparison200ResponsePeriod) GetTodayStartUtcInclusiveOk() (*string, bool)`

GetTodayStartUtcInclusiveOk returns a tuple with the TodayStartUtcInclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTodayStartUtcInclusive

`func (o *GetArrivalsComparison200ResponsePeriod) SetTodayStartUtcInclusive(v string)`

SetTodayStartUtcInclusive sets TodayStartUtcInclusive field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


