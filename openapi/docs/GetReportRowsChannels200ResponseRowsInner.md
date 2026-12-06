# GetReportRowsChannels200ResponseRowsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Level** | **string** | Dimension. | 
**Channel** | **NullableString** | Dimension. | 
**Currency** | **NullableString** | Dimension. | 
**From** | **string** | Dimension. | 
**To** | **string** | Dimension. | 
**Model** | **string** | Dimension. | 
**LookbackDays** | **int32** | Dimension. | 
**ConversionKind** | **string** | Dimension. | 
**CountedAppearedIn** | **int32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedEarned** | **string** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedEarnedValue** | **NullableString** | Counted by Plainrouter. Null stays null; it is never zero. | 
**PlatformSpend** | **NullableString** | As the ad platform named by platform_spend_source reports it. | 
**PlatformSpendNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**PlatformSpendSource** | **NullableString** | The ad platform that reported platform_spend: meta or google_ads. | 
**PlatformSpendLatestDate** | **NullableString** | As the ad platform named by platform_spend_source reports it. | 
**PlatformSpendComplete** | **NullableBool** | As the ad platform named by platform_spend_source reports it. | 
**MetaClaimedPurchases** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedPurchasesNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**MetaClaimedValue** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedCostPerResult** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedCostPerResultNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**MetaAttributionSettings** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaAttributionSettingsNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**BasisNote** | **string** | How the two counting bases differ, verbatim from the JSON read. | 
**DataCaveat** | **string** | What to keep in mind when charting this row, in plain sentences. | 

## Methods

### NewGetReportRowsChannels200ResponseRowsInner

`func NewGetReportRowsChannels200ResponseRowsInner(level string, channel NullableString, currency NullableString, from string, to string, model string, lookbackDays int32, conversionKind string, countedAppearedIn int32, countedEarned string, countedEarnedValue NullableString, platformSpend NullableString, platformSpendNullReason NullableString, platformSpendSource NullableString, platformSpendLatestDate NullableString, platformSpendComplete NullableBool, metaClaimedPurchases NullableString, metaClaimedPurchasesNullReason NullableString, metaClaimedValue NullableString, metaClaimedCostPerResult NullableString, metaClaimedCostPerResultNullReason NullableString, metaAttributionSettings NullableString, metaAttributionSettingsNullReason NullableString, basisNote string, dataCaveat string, ) *GetReportRowsChannels200ResponseRowsInner`

NewGetReportRowsChannels200ResponseRowsInner instantiates a new GetReportRowsChannels200ResponseRowsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetReportRowsChannels200ResponseRowsInnerWithDefaults

`func NewGetReportRowsChannels200ResponseRowsInnerWithDefaults() *GetReportRowsChannels200ResponseRowsInner`

NewGetReportRowsChannels200ResponseRowsInnerWithDefaults instantiates a new GetReportRowsChannels200ResponseRowsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLevel

`func (o *GetReportRowsChannels200ResponseRowsInner) GetLevel() string`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetLevelOk() (*string, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *GetReportRowsChannels200ResponseRowsInner) SetLevel(v string)`

SetLevel sets Level field to given value.


### GetChannel

`func (o *GetReportRowsChannels200ResponseRowsInner) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *GetReportRowsChannels200ResponseRowsInner) SetChannel(v string)`

SetChannel sets Channel field to given value.


### SetChannelNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetChannelNil(b bool)`

 SetChannelNil sets the value for Channel to be an explicit nil

### UnsetChannel
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetChannel()`

UnsetChannel ensures that no value is present for Channel, not even an explicit nil
### GetCurrency

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetReportRowsChannels200ResponseRowsInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetFrom

`func (o *GetReportRowsChannels200ResponseRowsInner) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *GetReportRowsChannels200ResponseRowsInner) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *GetReportRowsChannels200ResponseRowsInner) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *GetReportRowsChannels200ResponseRowsInner) SetTo(v string)`

SetTo sets To field to given value.


### GetModel

`func (o *GetReportRowsChannels200ResponseRowsInner) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *GetReportRowsChannels200ResponseRowsInner) SetModel(v string)`

SetModel sets Model field to given value.


### GetLookbackDays

`func (o *GetReportRowsChannels200ResponseRowsInner) GetLookbackDays() int32`

GetLookbackDays returns the LookbackDays field if non-nil, zero value otherwise.

### GetLookbackDaysOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetLookbackDaysOk() (*int32, bool)`

GetLookbackDaysOk returns a tuple with the LookbackDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLookbackDays

`func (o *GetReportRowsChannels200ResponseRowsInner) SetLookbackDays(v int32)`

SetLookbackDays sets LookbackDays field to given value.


### GetConversionKind

`func (o *GetReportRowsChannels200ResponseRowsInner) GetConversionKind() string`

GetConversionKind returns the ConversionKind field if non-nil, zero value otherwise.

### GetConversionKindOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetConversionKindOk() (*string, bool)`

GetConversionKindOk returns a tuple with the ConversionKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversionKind

`func (o *GetReportRowsChannels200ResponseRowsInner) SetConversionKind(v string)`

SetConversionKind sets ConversionKind field to given value.


### GetCountedAppearedIn

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCountedAppearedIn() int32`

GetCountedAppearedIn returns the CountedAppearedIn field if non-nil, zero value otherwise.

### GetCountedAppearedInOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCountedAppearedInOk() (*int32, bool)`

GetCountedAppearedInOk returns a tuple with the CountedAppearedIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedAppearedIn

`func (o *GetReportRowsChannels200ResponseRowsInner) SetCountedAppearedIn(v int32)`

SetCountedAppearedIn sets CountedAppearedIn field to given value.


### GetCountedEarned

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCountedEarned() string`

GetCountedEarned returns the CountedEarned field if non-nil, zero value otherwise.

### GetCountedEarnedOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCountedEarnedOk() (*string, bool)`

GetCountedEarnedOk returns a tuple with the CountedEarned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedEarned

`func (o *GetReportRowsChannels200ResponseRowsInner) SetCountedEarned(v string)`

SetCountedEarned sets CountedEarned field to given value.


### GetCountedEarnedValue

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCountedEarnedValue() string`

GetCountedEarnedValue returns the CountedEarnedValue field if non-nil, zero value otherwise.

### GetCountedEarnedValueOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetCountedEarnedValueOk() (*string, bool)`

GetCountedEarnedValueOk returns a tuple with the CountedEarnedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedEarnedValue

`func (o *GetReportRowsChannels200ResponseRowsInner) SetCountedEarnedValue(v string)`

SetCountedEarnedValue sets CountedEarnedValue field to given value.


### SetCountedEarnedValueNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetCountedEarnedValueNil(b bool)`

 SetCountedEarnedValueNil sets the value for CountedEarnedValue to be an explicit nil

### UnsetCountedEarnedValue
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetCountedEarnedValue()`

UnsetCountedEarnedValue ensures that no value is present for CountedEarnedValue, not even an explicit nil
### GetPlatformSpend

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpend() string`

GetPlatformSpend returns the PlatformSpend field if non-nil, zero value otherwise.

### GetPlatformSpendOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendOk() (*string, bool)`

GetPlatformSpendOk returns a tuple with the PlatformSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSpend

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpend(v string)`

SetPlatformSpend sets PlatformSpend field to given value.


### SetPlatformSpendNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendNil(b bool)`

 SetPlatformSpendNil sets the value for PlatformSpend to be an explicit nil

### UnsetPlatformSpend
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetPlatformSpend()`

UnsetPlatformSpend ensures that no value is present for PlatformSpend, not even an explicit nil
### GetPlatformSpendNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendNullReason() string`

GetPlatformSpendNullReason returns the PlatformSpendNullReason field if non-nil, zero value otherwise.

### GetPlatformSpendNullReasonOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendNullReasonOk() (*string, bool)`

GetPlatformSpendNullReasonOk returns a tuple with the PlatformSpendNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSpendNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendNullReason(v string)`

SetPlatformSpendNullReason sets PlatformSpendNullReason field to given value.


### SetPlatformSpendNullReasonNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendNullReasonNil(b bool)`

 SetPlatformSpendNullReasonNil sets the value for PlatformSpendNullReason to be an explicit nil

### UnsetPlatformSpendNullReason
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetPlatformSpendNullReason()`

UnsetPlatformSpendNullReason ensures that no value is present for PlatformSpendNullReason, not even an explicit nil
### GetPlatformSpendSource

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendSource() string`

GetPlatformSpendSource returns the PlatformSpendSource field if non-nil, zero value otherwise.

### GetPlatformSpendSourceOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendSourceOk() (*string, bool)`

GetPlatformSpendSourceOk returns a tuple with the PlatformSpendSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSpendSource

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendSource(v string)`

SetPlatformSpendSource sets PlatformSpendSource field to given value.


### SetPlatformSpendSourceNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendSourceNil(b bool)`

 SetPlatformSpendSourceNil sets the value for PlatformSpendSource to be an explicit nil

### UnsetPlatformSpendSource
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetPlatformSpendSource()`

UnsetPlatformSpendSource ensures that no value is present for PlatformSpendSource, not even an explicit nil
### GetPlatformSpendLatestDate

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendLatestDate() string`

GetPlatformSpendLatestDate returns the PlatformSpendLatestDate field if non-nil, zero value otherwise.

### GetPlatformSpendLatestDateOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendLatestDateOk() (*string, bool)`

GetPlatformSpendLatestDateOk returns a tuple with the PlatformSpendLatestDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSpendLatestDate

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendLatestDate(v string)`

SetPlatformSpendLatestDate sets PlatformSpendLatestDate field to given value.


### SetPlatformSpendLatestDateNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendLatestDateNil(b bool)`

 SetPlatformSpendLatestDateNil sets the value for PlatformSpendLatestDate to be an explicit nil

### UnsetPlatformSpendLatestDate
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetPlatformSpendLatestDate()`

UnsetPlatformSpendLatestDate ensures that no value is present for PlatformSpendLatestDate, not even an explicit nil
### GetPlatformSpendComplete

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendComplete() bool`

GetPlatformSpendComplete returns the PlatformSpendComplete field if non-nil, zero value otherwise.

### GetPlatformSpendCompleteOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetPlatformSpendCompleteOk() (*bool, bool)`

GetPlatformSpendCompleteOk returns a tuple with the PlatformSpendComplete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSpendComplete

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendComplete(v bool)`

SetPlatformSpendComplete sets PlatformSpendComplete field to given value.


### SetPlatformSpendCompleteNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetPlatformSpendCompleteNil(b bool)`

 SetPlatformSpendCompleteNil sets the value for PlatformSpendComplete to be an explicit nil

### UnsetPlatformSpendComplete
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetPlatformSpendComplete()`

UnsetPlatformSpendComplete ensures that no value is present for PlatformSpendComplete, not even an explicit nil
### GetMetaClaimedPurchases

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedPurchases() string`

GetMetaClaimedPurchases returns the MetaClaimedPurchases field if non-nil, zero value otherwise.

### GetMetaClaimedPurchasesOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedPurchasesOk() (*string, bool)`

GetMetaClaimedPurchasesOk returns a tuple with the MetaClaimedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedPurchases

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedPurchases(v string)`

SetMetaClaimedPurchases sets MetaClaimedPurchases field to given value.


### SetMetaClaimedPurchasesNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedPurchasesNil(b bool)`

 SetMetaClaimedPurchasesNil sets the value for MetaClaimedPurchases to be an explicit nil

### UnsetMetaClaimedPurchases
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaClaimedPurchases()`

UnsetMetaClaimedPurchases ensures that no value is present for MetaClaimedPurchases, not even an explicit nil
### GetMetaClaimedPurchasesNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedPurchasesNullReason() string`

GetMetaClaimedPurchasesNullReason returns the MetaClaimedPurchasesNullReason field if non-nil, zero value otherwise.

### GetMetaClaimedPurchasesNullReasonOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedPurchasesNullReasonOk() (*string, bool)`

GetMetaClaimedPurchasesNullReasonOk returns a tuple with the MetaClaimedPurchasesNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedPurchasesNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedPurchasesNullReason(v string)`

SetMetaClaimedPurchasesNullReason sets MetaClaimedPurchasesNullReason field to given value.


### SetMetaClaimedPurchasesNullReasonNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedPurchasesNullReasonNil(b bool)`

 SetMetaClaimedPurchasesNullReasonNil sets the value for MetaClaimedPurchasesNullReason to be an explicit nil

### UnsetMetaClaimedPurchasesNullReason
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaClaimedPurchasesNullReason()`

UnsetMetaClaimedPurchasesNullReason ensures that no value is present for MetaClaimedPurchasesNullReason, not even an explicit nil
### GetMetaClaimedValue

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedValue() string`

GetMetaClaimedValue returns the MetaClaimedValue field if non-nil, zero value otherwise.

### GetMetaClaimedValueOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedValueOk() (*string, bool)`

GetMetaClaimedValueOk returns a tuple with the MetaClaimedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedValue

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedValue(v string)`

SetMetaClaimedValue sets MetaClaimedValue field to given value.


### SetMetaClaimedValueNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedValueNil(b bool)`

 SetMetaClaimedValueNil sets the value for MetaClaimedValue to be an explicit nil

### UnsetMetaClaimedValue
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaClaimedValue()`

UnsetMetaClaimedValue ensures that no value is present for MetaClaimedValue, not even an explicit nil
### GetMetaClaimedCostPerResult

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedCostPerResult() string`

GetMetaClaimedCostPerResult returns the MetaClaimedCostPerResult field if non-nil, zero value otherwise.

### GetMetaClaimedCostPerResultOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedCostPerResultOk() (*string, bool)`

GetMetaClaimedCostPerResultOk returns a tuple with the MetaClaimedCostPerResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedCostPerResult

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedCostPerResult(v string)`

SetMetaClaimedCostPerResult sets MetaClaimedCostPerResult field to given value.


### SetMetaClaimedCostPerResultNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedCostPerResultNil(b bool)`

 SetMetaClaimedCostPerResultNil sets the value for MetaClaimedCostPerResult to be an explicit nil

### UnsetMetaClaimedCostPerResult
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaClaimedCostPerResult()`

UnsetMetaClaimedCostPerResult ensures that no value is present for MetaClaimedCostPerResult, not even an explicit nil
### GetMetaClaimedCostPerResultNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedCostPerResultNullReason() string`

GetMetaClaimedCostPerResultNullReason returns the MetaClaimedCostPerResultNullReason field if non-nil, zero value otherwise.

### GetMetaClaimedCostPerResultNullReasonOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaClaimedCostPerResultNullReasonOk() (*string, bool)`

GetMetaClaimedCostPerResultNullReasonOk returns a tuple with the MetaClaimedCostPerResultNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedCostPerResultNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedCostPerResultNullReason(v string)`

SetMetaClaimedCostPerResultNullReason sets MetaClaimedCostPerResultNullReason field to given value.


### SetMetaClaimedCostPerResultNullReasonNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaClaimedCostPerResultNullReasonNil(b bool)`

 SetMetaClaimedCostPerResultNullReasonNil sets the value for MetaClaimedCostPerResultNullReason to be an explicit nil

### UnsetMetaClaimedCostPerResultNullReason
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaClaimedCostPerResultNullReason()`

UnsetMetaClaimedCostPerResultNullReason ensures that no value is present for MetaClaimedCostPerResultNullReason, not even an explicit nil
### GetMetaAttributionSettings

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaAttributionSettings() string`

GetMetaAttributionSettings returns the MetaAttributionSettings field if non-nil, zero value otherwise.

### GetMetaAttributionSettingsOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaAttributionSettingsOk() (*string, bool)`

GetMetaAttributionSettingsOk returns a tuple with the MetaAttributionSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaAttributionSettings

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaAttributionSettings(v string)`

SetMetaAttributionSettings sets MetaAttributionSettings field to given value.


### SetMetaAttributionSettingsNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaAttributionSettingsNil(b bool)`

 SetMetaAttributionSettingsNil sets the value for MetaAttributionSettings to be an explicit nil

### UnsetMetaAttributionSettings
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaAttributionSettings()`

UnsetMetaAttributionSettings ensures that no value is present for MetaAttributionSettings, not even an explicit nil
### GetMetaAttributionSettingsNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaAttributionSettingsNullReason() string`

GetMetaAttributionSettingsNullReason returns the MetaAttributionSettingsNullReason field if non-nil, zero value otherwise.

### GetMetaAttributionSettingsNullReasonOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetMetaAttributionSettingsNullReasonOk() (*string, bool)`

GetMetaAttributionSettingsNullReasonOk returns a tuple with the MetaAttributionSettingsNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaAttributionSettingsNullReason

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaAttributionSettingsNullReason(v string)`

SetMetaAttributionSettingsNullReason sets MetaAttributionSettingsNullReason field to given value.


### SetMetaAttributionSettingsNullReasonNil

`func (o *GetReportRowsChannels200ResponseRowsInner) SetMetaAttributionSettingsNullReasonNil(b bool)`

 SetMetaAttributionSettingsNullReasonNil sets the value for MetaAttributionSettingsNullReason to be an explicit nil

### UnsetMetaAttributionSettingsNullReason
`func (o *GetReportRowsChannels200ResponseRowsInner) UnsetMetaAttributionSettingsNullReason()`

UnsetMetaAttributionSettingsNullReason ensures that no value is present for MetaAttributionSettingsNullReason, not even an explicit nil
### GetBasisNote

`func (o *GetReportRowsChannels200ResponseRowsInner) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetReportRowsChannels200ResponseRowsInner) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetDataCaveat

`func (o *GetReportRowsChannels200ResponseRowsInner) GetDataCaveat() string`

GetDataCaveat returns the DataCaveat field if non-nil, zero value otherwise.

### GetDataCaveatOk

`func (o *GetReportRowsChannels200ResponseRowsInner) GetDataCaveatOk() (*string, bool)`

GetDataCaveatOk returns a tuple with the DataCaveat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCaveat

`func (o *GetReportRowsChannels200ResponseRowsInner) SetDataCaveat(v string)`

SetDataCaveat sets DataCaveat field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


