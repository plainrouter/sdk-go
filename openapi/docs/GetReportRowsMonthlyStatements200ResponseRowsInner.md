# GetReportRowsMonthlyStatements200ResponseRowsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Month** | **string** | Dimension. | 
**Version** | **int32** | Dimension. | 
**Timezone** | **string** | Dimension. | 
**FrozenAt** | **string** | Dimension. | 
**Line** | **string** | The statement line this row holds: month, meta_currency, conversion_kind or channel. Fields of other lines are null. | 
**ConversionKind** | **NullableString** | Dimension. | 
**Channel** | **NullableString** | Dimension. | 
**Currency** | **NullableString** | Dimension. | 
**CountedArrivals** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedConversions** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedKindConversions** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedUnattributed** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedAppearedIn** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedEarned** | **NullableString** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedEarnedValue** | **NullableString** | Counted by Plainrouter. Null stays null; it is never zero. | 
**MetaImpressions** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClicks** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaLinkClicks** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedPurchases** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaDaysWithFigures** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaRevisions** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaSpend** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedPurchaseValue** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**BasisNote** | **string** | How the two counting bases differ, verbatim from the JSON read. | 
**DataCaveat** | **string** | What to keep in mind when charting this row, in plain sentences. | 

## Methods

### NewGetReportRowsMonthlyStatements200ResponseRowsInner

`func NewGetReportRowsMonthlyStatements200ResponseRowsInner(month string, version int32, timezone string, frozenAt string, line string, conversionKind NullableString, channel NullableString, currency NullableString, countedArrivals NullableInt32, countedConversions NullableInt32, countedKindConversions NullableInt32, countedUnattributed NullableInt32, countedAppearedIn NullableInt32, countedEarned NullableString, countedEarnedValue NullableString, metaImpressions NullableInt32, metaClicks NullableInt32, metaLinkClicks NullableInt32, metaClaimedPurchases NullableString, metaDaysWithFigures NullableInt32, metaRevisions NullableInt32, metaSpend NullableString, metaClaimedPurchaseValue NullableString, metaNullReason NullableString, basisNote string, dataCaveat string, ) *GetReportRowsMonthlyStatements200ResponseRowsInner`

NewGetReportRowsMonthlyStatements200ResponseRowsInner instantiates a new GetReportRowsMonthlyStatements200ResponseRowsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetReportRowsMonthlyStatements200ResponseRowsInnerWithDefaults

`func NewGetReportRowsMonthlyStatements200ResponseRowsInnerWithDefaults() *GetReportRowsMonthlyStatements200ResponseRowsInner`

NewGetReportRowsMonthlyStatements200ResponseRowsInnerWithDefaults instantiates a new GetReportRowsMonthlyStatements200ResponseRowsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonth

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMonth(v string)`

SetMonth sets Month field to given value.


### GetVersion

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetVersion(v int32)`

SetVersion sets Version field to given value.


### GetTimezone

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetFrozenAt

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetFrozenAt() string`

GetFrozenAt returns the FrozenAt field if non-nil, zero value otherwise.

### GetFrozenAtOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetFrozenAtOk() (*string, bool)`

GetFrozenAtOk returns a tuple with the FrozenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrozenAt

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetFrozenAt(v string)`

SetFrozenAt sets FrozenAt field to given value.


### GetLine

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetLine() string`

GetLine returns the Line field if non-nil, zero value otherwise.

### GetLineOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetLineOk() (*string, bool)`

GetLineOk returns a tuple with the Line field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLine

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetLine(v string)`

SetLine sets Line field to given value.


### GetConversionKind

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetConversionKind() string`

GetConversionKind returns the ConversionKind field if non-nil, zero value otherwise.

### GetConversionKindOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetConversionKindOk() (*string, bool)`

GetConversionKindOk returns a tuple with the ConversionKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversionKind

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetConversionKind(v string)`

SetConversionKind sets ConversionKind field to given value.


### SetConversionKindNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetConversionKindNil(b bool)`

 SetConversionKindNil sets the value for ConversionKind to be an explicit nil

### UnsetConversionKind
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetConversionKind()`

UnsetConversionKind ensures that no value is present for ConversionKind, not even an explicit nil
### GetChannel

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetChannel(v string)`

SetChannel sets Channel field to given value.


### SetChannelNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetChannelNil(b bool)`

 SetChannelNil sets the value for Channel to be an explicit nil

### UnsetChannel
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetChannel()`

UnsetChannel ensures that no value is present for Channel, not even an explicit nil
### GetCurrency

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetCountedArrivals

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedArrivals() int32`

GetCountedArrivals returns the CountedArrivals field if non-nil, zero value otherwise.

### GetCountedArrivalsOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedArrivalsOk() (*int32, bool)`

GetCountedArrivalsOk returns a tuple with the CountedArrivals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedArrivals

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedArrivals(v int32)`

SetCountedArrivals sets CountedArrivals field to given value.


### SetCountedArrivalsNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedArrivalsNil(b bool)`

 SetCountedArrivalsNil sets the value for CountedArrivals to be an explicit nil

### UnsetCountedArrivals
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedArrivals()`

UnsetCountedArrivals ensures that no value is present for CountedArrivals, not even an explicit nil
### GetCountedConversions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedConversions() int32`

GetCountedConversions returns the CountedConversions field if non-nil, zero value otherwise.

### GetCountedConversionsOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedConversionsOk() (*int32, bool)`

GetCountedConversionsOk returns a tuple with the CountedConversions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedConversions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedConversions(v int32)`

SetCountedConversions sets CountedConversions field to given value.


### SetCountedConversionsNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedConversionsNil(b bool)`

 SetCountedConversionsNil sets the value for CountedConversions to be an explicit nil

### UnsetCountedConversions
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedConversions()`

UnsetCountedConversions ensures that no value is present for CountedConversions, not even an explicit nil
### GetCountedKindConversions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedKindConversions() int32`

GetCountedKindConversions returns the CountedKindConversions field if non-nil, zero value otherwise.

### GetCountedKindConversionsOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedKindConversionsOk() (*int32, bool)`

GetCountedKindConversionsOk returns a tuple with the CountedKindConversions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedKindConversions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedKindConversions(v int32)`

SetCountedKindConversions sets CountedKindConversions field to given value.


### SetCountedKindConversionsNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedKindConversionsNil(b bool)`

 SetCountedKindConversionsNil sets the value for CountedKindConversions to be an explicit nil

### UnsetCountedKindConversions
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedKindConversions()`

UnsetCountedKindConversions ensures that no value is present for CountedKindConversions, not even an explicit nil
### GetCountedUnattributed

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedUnattributed() int32`

GetCountedUnattributed returns the CountedUnattributed field if non-nil, zero value otherwise.

### GetCountedUnattributedOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedUnattributedOk() (*int32, bool)`

GetCountedUnattributedOk returns a tuple with the CountedUnattributed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedUnattributed

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedUnattributed(v int32)`

SetCountedUnattributed sets CountedUnattributed field to given value.


### SetCountedUnattributedNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedUnattributedNil(b bool)`

 SetCountedUnattributedNil sets the value for CountedUnattributed to be an explicit nil

### UnsetCountedUnattributed
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedUnattributed()`

UnsetCountedUnattributed ensures that no value is present for CountedUnattributed, not even an explicit nil
### GetCountedAppearedIn

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedAppearedIn() int32`

GetCountedAppearedIn returns the CountedAppearedIn field if non-nil, zero value otherwise.

### GetCountedAppearedInOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedAppearedInOk() (*int32, bool)`

GetCountedAppearedInOk returns a tuple with the CountedAppearedIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedAppearedIn

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedAppearedIn(v int32)`

SetCountedAppearedIn sets CountedAppearedIn field to given value.


### SetCountedAppearedInNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedAppearedInNil(b bool)`

 SetCountedAppearedInNil sets the value for CountedAppearedIn to be an explicit nil

### UnsetCountedAppearedIn
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedAppearedIn()`

UnsetCountedAppearedIn ensures that no value is present for CountedAppearedIn, not even an explicit nil
### GetCountedEarned

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedEarned() string`

GetCountedEarned returns the CountedEarned field if non-nil, zero value otherwise.

### GetCountedEarnedOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedEarnedOk() (*string, bool)`

GetCountedEarnedOk returns a tuple with the CountedEarned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedEarned

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedEarned(v string)`

SetCountedEarned sets CountedEarned field to given value.


### SetCountedEarnedNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedEarnedNil(b bool)`

 SetCountedEarnedNil sets the value for CountedEarned to be an explicit nil

### UnsetCountedEarned
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedEarned()`

UnsetCountedEarned ensures that no value is present for CountedEarned, not even an explicit nil
### GetCountedEarnedValue

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedEarnedValue() string`

GetCountedEarnedValue returns the CountedEarnedValue field if non-nil, zero value otherwise.

### GetCountedEarnedValueOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetCountedEarnedValueOk() (*string, bool)`

GetCountedEarnedValueOk returns a tuple with the CountedEarnedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedEarnedValue

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedEarnedValue(v string)`

SetCountedEarnedValue sets CountedEarnedValue field to given value.


### SetCountedEarnedValueNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetCountedEarnedValueNil(b bool)`

 SetCountedEarnedValueNil sets the value for CountedEarnedValue to be an explicit nil

### UnsetCountedEarnedValue
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetCountedEarnedValue()`

UnsetCountedEarnedValue ensures that no value is present for CountedEarnedValue, not even an explicit nil
### GetMetaImpressions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaImpressions() int32`

GetMetaImpressions returns the MetaImpressions field if non-nil, zero value otherwise.

### GetMetaImpressionsOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaImpressionsOk() (*int32, bool)`

GetMetaImpressionsOk returns a tuple with the MetaImpressions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaImpressions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaImpressions(v int32)`

SetMetaImpressions sets MetaImpressions field to given value.


### SetMetaImpressionsNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaImpressionsNil(b bool)`

 SetMetaImpressionsNil sets the value for MetaImpressions to be an explicit nil

### UnsetMetaImpressions
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaImpressions()`

UnsetMetaImpressions ensures that no value is present for MetaImpressions, not even an explicit nil
### GetMetaClicks

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaClicks() int32`

GetMetaClicks returns the MetaClicks field if non-nil, zero value otherwise.

### GetMetaClicksOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaClicksOk() (*int32, bool)`

GetMetaClicksOk returns a tuple with the MetaClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClicks

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaClicks(v int32)`

SetMetaClicks sets MetaClicks field to given value.


### SetMetaClicksNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaClicksNil(b bool)`

 SetMetaClicksNil sets the value for MetaClicks to be an explicit nil

### UnsetMetaClicks
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaClicks()`

UnsetMetaClicks ensures that no value is present for MetaClicks, not even an explicit nil
### GetMetaLinkClicks

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaLinkClicks() int32`

GetMetaLinkClicks returns the MetaLinkClicks field if non-nil, zero value otherwise.

### GetMetaLinkClicksOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaLinkClicksOk() (*int32, bool)`

GetMetaLinkClicksOk returns a tuple with the MetaLinkClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaLinkClicks

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaLinkClicks(v int32)`

SetMetaLinkClicks sets MetaLinkClicks field to given value.


### SetMetaLinkClicksNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaLinkClicksNil(b bool)`

 SetMetaLinkClicksNil sets the value for MetaLinkClicks to be an explicit nil

### UnsetMetaLinkClicks
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaLinkClicks()`

UnsetMetaLinkClicks ensures that no value is present for MetaLinkClicks, not even an explicit nil
### GetMetaClaimedPurchases

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaClaimedPurchases() string`

GetMetaClaimedPurchases returns the MetaClaimedPurchases field if non-nil, zero value otherwise.

### GetMetaClaimedPurchasesOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaClaimedPurchasesOk() (*string, bool)`

GetMetaClaimedPurchasesOk returns a tuple with the MetaClaimedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedPurchases

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaClaimedPurchases(v string)`

SetMetaClaimedPurchases sets MetaClaimedPurchases field to given value.


### SetMetaClaimedPurchasesNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaClaimedPurchasesNil(b bool)`

 SetMetaClaimedPurchasesNil sets the value for MetaClaimedPurchases to be an explicit nil

### UnsetMetaClaimedPurchases
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaClaimedPurchases()`

UnsetMetaClaimedPurchases ensures that no value is present for MetaClaimedPurchases, not even an explicit nil
### GetMetaDaysWithFigures

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaDaysWithFigures() int32`

GetMetaDaysWithFigures returns the MetaDaysWithFigures field if non-nil, zero value otherwise.

### GetMetaDaysWithFiguresOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaDaysWithFiguresOk() (*int32, bool)`

GetMetaDaysWithFiguresOk returns a tuple with the MetaDaysWithFigures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaDaysWithFigures

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaDaysWithFigures(v int32)`

SetMetaDaysWithFigures sets MetaDaysWithFigures field to given value.


### SetMetaDaysWithFiguresNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaDaysWithFiguresNil(b bool)`

 SetMetaDaysWithFiguresNil sets the value for MetaDaysWithFigures to be an explicit nil

### UnsetMetaDaysWithFigures
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaDaysWithFigures()`

UnsetMetaDaysWithFigures ensures that no value is present for MetaDaysWithFigures, not even an explicit nil
### GetMetaRevisions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaRevisions() int32`

GetMetaRevisions returns the MetaRevisions field if non-nil, zero value otherwise.

### GetMetaRevisionsOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaRevisionsOk() (*int32, bool)`

GetMetaRevisionsOk returns a tuple with the MetaRevisions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaRevisions

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaRevisions(v int32)`

SetMetaRevisions sets MetaRevisions field to given value.


### SetMetaRevisionsNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaRevisionsNil(b bool)`

 SetMetaRevisionsNil sets the value for MetaRevisions to be an explicit nil

### UnsetMetaRevisions
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaRevisions()`

UnsetMetaRevisions ensures that no value is present for MetaRevisions, not even an explicit nil
### GetMetaSpend

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaSpend() string`

GetMetaSpend returns the MetaSpend field if non-nil, zero value otherwise.

### GetMetaSpendOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaSpendOk() (*string, bool)`

GetMetaSpendOk returns a tuple with the MetaSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaSpend

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaSpend(v string)`

SetMetaSpend sets MetaSpend field to given value.


### SetMetaSpendNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaSpendNil(b bool)`

 SetMetaSpendNil sets the value for MetaSpend to be an explicit nil

### UnsetMetaSpend
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaSpend()`

UnsetMetaSpend ensures that no value is present for MetaSpend, not even an explicit nil
### GetMetaClaimedPurchaseValue

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaClaimedPurchaseValue() string`

GetMetaClaimedPurchaseValue returns the MetaClaimedPurchaseValue field if non-nil, zero value otherwise.

### GetMetaClaimedPurchaseValueOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaClaimedPurchaseValueOk() (*string, bool)`

GetMetaClaimedPurchaseValueOk returns a tuple with the MetaClaimedPurchaseValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedPurchaseValue

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaClaimedPurchaseValue(v string)`

SetMetaClaimedPurchaseValue sets MetaClaimedPurchaseValue field to given value.


### SetMetaClaimedPurchaseValueNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaClaimedPurchaseValueNil(b bool)`

 SetMetaClaimedPurchaseValueNil sets the value for MetaClaimedPurchaseValue to be an explicit nil

### UnsetMetaClaimedPurchaseValue
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaClaimedPurchaseValue()`

UnsetMetaClaimedPurchaseValue ensures that no value is present for MetaClaimedPurchaseValue, not even an explicit nil
### GetMetaNullReason

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaNullReason() string`

GetMetaNullReason returns the MetaNullReason field if non-nil, zero value otherwise.

### GetMetaNullReasonOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetMetaNullReasonOk() (*string, bool)`

GetMetaNullReasonOk returns a tuple with the MetaNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaNullReason

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaNullReason(v string)`

SetMetaNullReason sets MetaNullReason field to given value.


### SetMetaNullReasonNil

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetMetaNullReasonNil(b bool)`

 SetMetaNullReasonNil sets the value for MetaNullReason to be an explicit nil

### UnsetMetaNullReason
`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) UnsetMetaNullReason()`

UnsetMetaNullReason ensures that no value is present for MetaNullReason, not even an explicit nil
### GetBasisNote

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetDataCaveat

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetDataCaveat() string`

GetDataCaveat returns the DataCaveat field if non-nil, zero value otherwise.

### GetDataCaveatOk

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) GetDataCaveatOk() (*string, bool)`

GetDataCaveatOk returns a tuple with the DataCaveat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCaveat

`func (o *GetReportRowsMonthlyStatements200ResponseRowsInner) SetDataCaveat(v string)`

SetDataCaveat sets DataCaveat field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


