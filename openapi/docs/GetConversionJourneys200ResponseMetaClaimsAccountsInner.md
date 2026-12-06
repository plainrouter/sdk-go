# GetConversionJourneys200ResponseMetaClaimsAccountsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PlatformAdAccountId** | **int32** |  | 
**Timezone** | **NullableString** |  | 
**ReportingDateRange** | [**NullableGetConversionJourneys200ResponseMetaClaimsAccountsInnerReportingDateRange**](GetConversionJourneys200ResponseMetaClaimsAccountsInnerReportingDateRange.md) |  | 
**ClaimedPurchases** | **NullableString** |  | 
**ClaimedValue** | **interface{}** |  | 
**ClaimedValueReason** | **string** |  | 
**AttributionSettings** | **[]string** |  | 
**StoredDays** | **int32** |  | 
**UnavailableReason** | **NullableString** |  | 

## Methods

### NewGetConversionJourneys200ResponseMetaClaimsAccountsInner

`func NewGetConversionJourneys200ResponseMetaClaimsAccountsInner(platformAdAccountId int32, timezone NullableString, reportingDateRange NullableGetConversionJourneys200ResponseMetaClaimsAccountsInnerReportingDateRange, claimedPurchases NullableString, claimedValue interface{}, claimedValueReason string, attributionSettings []string, storedDays int32, unavailableReason NullableString, ) *GetConversionJourneys200ResponseMetaClaimsAccountsInner`

NewGetConversionJourneys200ResponseMetaClaimsAccountsInner instantiates a new GetConversionJourneys200ResponseMetaClaimsAccountsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetConversionJourneys200ResponseMetaClaimsAccountsInnerWithDefaults

`func NewGetConversionJourneys200ResponseMetaClaimsAccountsInnerWithDefaults() *GetConversionJourneys200ResponseMetaClaimsAccountsInner`

NewGetConversionJourneys200ResponseMetaClaimsAccountsInnerWithDefaults instantiates a new GetConversionJourneys200ResponseMetaClaimsAccountsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPlatformAdAccountId

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetPlatformAdAccountId() int32`

GetPlatformAdAccountId returns the PlatformAdAccountId field if non-nil, zero value otherwise.

### GetPlatformAdAccountIdOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetPlatformAdAccountIdOk() (*int32, bool)`

GetPlatformAdAccountIdOk returns a tuple with the PlatformAdAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformAdAccountId

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetPlatformAdAccountId(v int32)`

SetPlatformAdAccountId sets PlatformAdAccountId field to given value.


### GetTimezone

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### SetTimezoneNil

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetTimezoneNil(b bool)`

 SetTimezoneNil sets the value for Timezone to be an explicit nil

### UnsetTimezone
`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) UnsetTimezone()`

UnsetTimezone ensures that no value is present for Timezone, not even an explicit nil
### GetReportingDateRange

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetReportingDateRange() GetConversionJourneys200ResponseMetaClaimsAccountsInnerReportingDateRange`

GetReportingDateRange returns the ReportingDateRange field if non-nil, zero value otherwise.

### GetReportingDateRangeOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetReportingDateRangeOk() (*GetConversionJourneys200ResponseMetaClaimsAccountsInnerReportingDateRange, bool)`

GetReportingDateRangeOk returns a tuple with the ReportingDateRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportingDateRange

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetReportingDateRange(v GetConversionJourneys200ResponseMetaClaimsAccountsInnerReportingDateRange)`

SetReportingDateRange sets ReportingDateRange field to given value.


### SetReportingDateRangeNil

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetReportingDateRangeNil(b bool)`

 SetReportingDateRangeNil sets the value for ReportingDateRange to be an explicit nil

### UnsetReportingDateRange
`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) UnsetReportingDateRange()`

UnsetReportingDateRange ensures that no value is present for ReportingDateRange, not even an explicit nil
### GetClaimedPurchases

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetClaimedPurchases() string`

GetClaimedPurchases returns the ClaimedPurchases field if non-nil, zero value otherwise.

### GetClaimedPurchasesOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetClaimedPurchasesOk() (*string, bool)`

GetClaimedPurchasesOk returns a tuple with the ClaimedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedPurchases

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetClaimedPurchases(v string)`

SetClaimedPurchases sets ClaimedPurchases field to given value.


### SetClaimedPurchasesNil

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetClaimedPurchasesNil(b bool)`

 SetClaimedPurchasesNil sets the value for ClaimedPurchases to be an explicit nil

### UnsetClaimedPurchases
`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) UnsetClaimedPurchases()`

UnsetClaimedPurchases ensures that no value is present for ClaimedPurchases, not even an explicit nil
### GetClaimedValue

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetClaimedValue() interface{}`

GetClaimedValue returns the ClaimedValue field if non-nil, zero value otherwise.

### GetClaimedValueOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetClaimedValueOk() (*interface{}, bool)`

GetClaimedValueOk returns a tuple with the ClaimedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedValue

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetClaimedValue(v interface{})`

SetClaimedValue sets ClaimedValue field to given value.


### SetClaimedValueNil

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetClaimedValueNil(b bool)`

 SetClaimedValueNil sets the value for ClaimedValue to be an explicit nil

### UnsetClaimedValue
`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) UnsetClaimedValue()`

UnsetClaimedValue ensures that no value is present for ClaimedValue, not even an explicit nil
### GetClaimedValueReason

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetClaimedValueReason() string`

GetClaimedValueReason returns the ClaimedValueReason field if non-nil, zero value otherwise.

### GetClaimedValueReasonOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetClaimedValueReasonOk() (*string, bool)`

GetClaimedValueReasonOk returns a tuple with the ClaimedValueReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedValueReason

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetClaimedValueReason(v string)`

SetClaimedValueReason sets ClaimedValueReason field to given value.


### GetAttributionSettings

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetAttributionSettings() []string`

GetAttributionSettings returns the AttributionSettings field if non-nil, zero value otherwise.

### GetAttributionSettingsOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetAttributionSettingsOk() (*[]string, bool)`

GetAttributionSettingsOk returns a tuple with the AttributionSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionSettings

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetAttributionSettings(v []string)`

SetAttributionSettings sets AttributionSettings field to given value.


### GetStoredDays

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetStoredDays() int32`

GetStoredDays returns the StoredDays field if non-nil, zero value otherwise.

### GetStoredDaysOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetStoredDaysOk() (*int32, bool)`

GetStoredDaysOk returns a tuple with the StoredDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStoredDays

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetStoredDays(v int32)`

SetStoredDays sets StoredDays field to given value.


### GetUnavailableReason

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetUnavailableReason() string`

GetUnavailableReason returns the UnavailableReason field if non-nil, zero value otherwise.

### GetUnavailableReasonOk

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) GetUnavailableReasonOk() (*string, bool)`

GetUnavailableReasonOk returns a tuple with the UnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableReason

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetUnavailableReason(v string)`

SetUnavailableReason sets UnavailableReason field to given value.


### SetUnavailableReasonNil

`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) SetUnavailableReasonNil(b bool)`

 SetUnavailableReasonNil sets the value for UnavailableReason to be an explicit nil

### UnsetUnavailableReason
`func (o *GetConversionJourneys200ResponseMetaClaimsAccountsInner) UnsetUnavailableReason()`

UnsetUnavailableReason ensures that no value is present for UnavailableReason, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


