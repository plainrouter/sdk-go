# GetReportRowsArrivalsWindow200ResponseRowsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Window** | **string** | The fixed window: 7_days, 30_days, 90_days or 12_months. | 
**Since** | **string** | Dimension. | 
**Until** | **string** | Dimension. | 
**Timezone** | **string** | Dimension. | 
**AdAccountId** | **NullableInt32** | Dimension. | 
**Status** | **string** | Dimension. | 
**ConnectionStatus** | **string** | Dimension. | 
**Currency** | **NullableString** | Dimension. | 
**CountedArrivals** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedArrivalsNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**CountedConversions** | **NullableInt32** | Counted by Plainrouter. Null stays null; it is never zero. | 
**CountedConversionsNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**MetaClaimedClicks** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedClicksNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**MetaClaimedClicksSource** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaClaimedClicksLastReadAt** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaImpressions** | **NullableInt32** | As Meta reports it. Null stays null; it is never zero. | 
**MetaSpend** | **NullableString** | As Meta reports it. Null stays null; it is never zero. | 
**MetaSpendNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**CountedMinusMetaClaimedClicks** | **NullableInt32** | counted_arrivals minus meta_claimed_clicks, as the arrivals comparison computes it; positive means more arrivals. | 
**CountedMinusMetaClaimedClicksNullReason** | **NullableString** | Why the field it names is null, where the read gives a reason. | 
**BasisNote** | **string** | How the two counting bases differ, verbatim from the JSON read. | 
**DataCaveat** | **string** | What to keep in mind when charting this row, in plain sentences. | 

## Methods

### NewGetReportRowsArrivalsWindow200ResponseRowsInner

`func NewGetReportRowsArrivalsWindow200ResponseRowsInner(window string, since string, until string, timezone string, adAccountId NullableInt32, status string, connectionStatus string, currency NullableString, countedArrivals NullableInt32, countedArrivalsNullReason NullableString, countedConversions NullableInt32, countedConversionsNullReason NullableString, metaClaimedClicks NullableInt32, metaClaimedClicksNullReason NullableString, metaClaimedClicksSource NullableString, metaClaimedClicksLastReadAt NullableString, metaImpressions NullableInt32, metaSpend NullableString, metaSpendNullReason NullableString, countedMinusMetaClaimedClicks NullableInt32, countedMinusMetaClaimedClicksNullReason NullableString, basisNote string, dataCaveat string, ) *GetReportRowsArrivalsWindow200ResponseRowsInner`

NewGetReportRowsArrivalsWindow200ResponseRowsInner instantiates a new GetReportRowsArrivalsWindow200ResponseRowsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetReportRowsArrivalsWindow200ResponseRowsInnerWithDefaults

`func NewGetReportRowsArrivalsWindow200ResponseRowsInnerWithDefaults() *GetReportRowsArrivalsWindow200ResponseRowsInner`

NewGetReportRowsArrivalsWindow200ResponseRowsInnerWithDefaults instantiates a new GetReportRowsArrivalsWindow200ResponseRowsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetWindow

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetWindow() string`

GetWindow returns the Window field if non-nil, zero value otherwise.

### GetWindowOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetWindowOk() (*string, bool)`

GetWindowOk returns a tuple with the Window field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindow

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetWindow(v string)`

SetWindow sets Window field to given value.


### GetSince

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetSince() string`

GetSince returns the Since field if non-nil, zero value otherwise.

### GetSinceOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetSinceOk() (*string, bool)`

GetSinceOk returns a tuple with the Since field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSince

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetSince(v string)`

SetSince sets Since field to given value.


### GetUntil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetUntil() string`

GetUntil returns the Until field if non-nil, zero value otherwise.

### GetUntilOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetUntilOk() (*string, bool)`

GetUntilOk returns a tuple with the Until field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetUntil(v string)`

SetUntil sets Until field to given value.


### GetTimezone

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetAdAccountId

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetAdAccountId() int32`

GetAdAccountId returns the AdAccountId field if non-nil, zero value otherwise.

### GetAdAccountIdOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetAdAccountIdOk() (*int32, bool)`

GetAdAccountIdOk returns a tuple with the AdAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdAccountId

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetAdAccountId(v int32)`

SetAdAccountId sets AdAccountId field to given value.


### SetAdAccountIdNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetAdAccountIdNil(b bool)`

 SetAdAccountIdNil sets the value for AdAccountId to be an explicit nil

### UnsetAdAccountId
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetAdAccountId()`

UnsetAdAccountId ensures that no value is present for AdAccountId, not even an explicit nil
### GetStatus

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetConnectionStatus

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetConnectionStatus() string`

GetConnectionStatus returns the ConnectionStatus field if non-nil, zero value otherwise.

### GetConnectionStatusOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetConnectionStatusOk() (*string, bool)`

GetConnectionStatusOk returns a tuple with the ConnectionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionStatus

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetConnectionStatus(v string)`

SetConnectionStatus sets ConnectionStatus field to given value.


### GetCurrency

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetCountedArrivals

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedArrivals() int32`

GetCountedArrivals returns the CountedArrivals field if non-nil, zero value otherwise.

### GetCountedArrivalsOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedArrivalsOk() (*int32, bool)`

GetCountedArrivalsOk returns a tuple with the CountedArrivals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedArrivals

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedArrivals(v int32)`

SetCountedArrivals sets CountedArrivals field to given value.


### SetCountedArrivalsNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedArrivalsNil(b bool)`

 SetCountedArrivalsNil sets the value for CountedArrivals to be an explicit nil

### UnsetCountedArrivals
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCountedArrivals()`

UnsetCountedArrivals ensures that no value is present for CountedArrivals, not even an explicit nil
### GetCountedArrivalsNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedArrivalsNullReason() string`

GetCountedArrivalsNullReason returns the CountedArrivalsNullReason field if non-nil, zero value otherwise.

### GetCountedArrivalsNullReasonOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedArrivalsNullReasonOk() (*string, bool)`

GetCountedArrivalsNullReasonOk returns a tuple with the CountedArrivalsNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedArrivalsNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedArrivalsNullReason(v string)`

SetCountedArrivalsNullReason sets CountedArrivalsNullReason field to given value.


### SetCountedArrivalsNullReasonNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedArrivalsNullReasonNil(b bool)`

 SetCountedArrivalsNullReasonNil sets the value for CountedArrivalsNullReason to be an explicit nil

### UnsetCountedArrivalsNullReason
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCountedArrivalsNullReason()`

UnsetCountedArrivalsNullReason ensures that no value is present for CountedArrivalsNullReason, not even an explicit nil
### GetCountedConversions

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedConversions() int32`

GetCountedConversions returns the CountedConversions field if non-nil, zero value otherwise.

### GetCountedConversionsOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedConversionsOk() (*int32, bool)`

GetCountedConversionsOk returns a tuple with the CountedConversions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedConversions

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedConversions(v int32)`

SetCountedConversions sets CountedConversions field to given value.


### SetCountedConversionsNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedConversionsNil(b bool)`

 SetCountedConversionsNil sets the value for CountedConversions to be an explicit nil

### UnsetCountedConversions
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCountedConversions()`

UnsetCountedConversions ensures that no value is present for CountedConversions, not even an explicit nil
### GetCountedConversionsNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedConversionsNullReason() string`

GetCountedConversionsNullReason returns the CountedConversionsNullReason field if non-nil, zero value otherwise.

### GetCountedConversionsNullReasonOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedConversionsNullReasonOk() (*string, bool)`

GetCountedConversionsNullReasonOk returns a tuple with the CountedConversionsNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedConversionsNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedConversionsNullReason(v string)`

SetCountedConversionsNullReason sets CountedConversionsNullReason field to given value.


### SetCountedConversionsNullReasonNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedConversionsNullReasonNil(b bool)`

 SetCountedConversionsNullReasonNil sets the value for CountedConversionsNullReason to be an explicit nil

### UnsetCountedConversionsNullReason
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCountedConversionsNullReason()`

UnsetCountedConversionsNullReason ensures that no value is present for CountedConversionsNullReason, not even an explicit nil
### GetMetaClaimedClicks

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicks() int32`

GetMetaClaimedClicks returns the MetaClaimedClicks field if non-nil, zero value otherwise.

### GetMetaClaimedClicksOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksOk() (*int32, bool)`

GetMetaClaimedClicksOk returns a tuple with the MetaClaimedClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedClicks

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicks(v int32)`

SetMetaClaimedClicks sets MetaClaimedClicks field to given value.


### SetMetaClaimedClicksNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksNil(b bool)`

 SetMetaClaimedClicksNil sets the value for MetaClaimedClicks to be an explicit nil

### UnsetMetaClaimedClicks
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaClaimedClicks()`

UnsetMetaClaimedClicks ensures that no value is present for MetaClaimedClicks, not even an explicit nil
### GetMetaClaimedClicksNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksNullReason() string`

GetMetaClaimedClicksNullReason returns the MetaClaimedClicksNullReason field if non-nil, zero value otherwise.

### GetMetaClaimedClicksNullReasonOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksNullReasonOk() (*string, bool)`

GetMetaClaimedClicksNullReasonOk returns a tuple with the MetaClaimedClicksNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedClicksNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksNullReason(v string)`

SetMetaClaimedClicksNullReason sets MetaClaimedClicksNullReason field to given value.


### SetMetaClaimedClicksNullReasonNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksNullReasonNil(b bool)`

 SetMetaClaimedClicksNullReasonNil sets the value for MetaClaimedClicksNullReason to be an explicit nil

### UnsetMetaClaimedClicksNullReason
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaClaimedClicksNullReason()`

UnsetMetaClaimedClicksNullReason ensures that no value is present for MetaClaimedClicksNullReason, not even an explicit nil
### GetMetaClaimedClicksSource

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksSource() string`

GetMetaClaimedClicksSource returns the MetaClaimedClicksSource field if non-nil, zero value otherwise.

### GetMetaClaimedClicksSourceOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksSourceOk() (*string, bool)`

GetMetaClaimedClicksSourceOk returns a tuple with the MetaClaimedClicksSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedClicksSource

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksSource(v string)`

SetMetaClaimedClicksSource sets MetaClaimedClicksSource field to given value.


### SetMetaClaimedClicksSourceNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksSourceNil(b bool)`

 SetMetaClaimedClicksSourceNil sets the value for MetaClaimedClicksSource to be an explicit nil

### UnsetMetaClaimedClicksSource
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaClaimedClicksSource()`

UnsetMetaClaimedClicksSource ensures that no value is present for MetaClaimedClicksSource, not even an explicit nil
### GetMetaClaimedClicksLastReadAt

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksLastReadAt() string`

GetMetaClaimedClicksLastReadAt returns the MetaClaimedClicksLastReadAt field if non-nil, zero value otherwise.

### GetMetaClaimedClicksLastReadAtOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaClaimedClicksLastReadAtOk() (*string, bool)`

GetMetaClaimedClicksLastReadAtOk returns a tuple with the MetaClaimedClicksLastReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimedClicksLastReadAt

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksLastReadAt(v string)`

SetMetaClaimedClicksLastReadAt sets MetaClaimedClicksLastReadAt field to given value.


### SetMetaClaimedClicksLastReadAtNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaClaimedClicksLastReadAtNil(b bool)`

 SetMetaClaimedClicksLastReadAtNil sets the value for MetaClaimedClicksLastReadAt to be an explicit nil

### UnsetMetaClaimedClicksLastReadAt
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaClaimedClicksLastReadAt()`

UnsetMetaClaimedClicksLastReadAt ensures that no value is present for MetaClaimedClicksLastReadAt, not even an explicit nil
### GetMetaImpressions

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaImpressions() int32`

GetMetaImpressions returns the MetaImpressions field if non-nil, zero value otherwise.

### GetMetaImpressionsOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaImpressionsOk() (*int32, bool)`

GetMetaImpressionsOk returns a tuple with the MetaImpressions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaImpressions

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaImpressions(v int32)`

SetMetaImpressions sets MetaImpressions field to given value.


### SetMetaImpressionsNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaImpressionsNil(b bool)`

 SetMetaImpressionsNil sets the value for MetaImpressions to be an explicit nil

### UnsetMetaImpressions
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaImpressions()`

UnsetMetaImpressions ensures that no value is present for MetaImpressions, not even an explicit nil
### GetMetaSpend

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaSpend() string`

GetMetaSpend returns the MetaSpend field if non-nil, zero value otherwise.

### GetMetaSpendOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaSpendOk() (*string, bool)`

GetMetaSpendOk returns a tuple with the MetaSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaSpend

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaSpend(v string)`

SetMetaSpend sets MetaSpend field to given value.


### SetMetaSpendNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaSpendNil(b bool)`

 SetMetaSpendNil sets the value for MetaSpend to be an explicit nil

### UnsetMetaSpend
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaSpend()`

UnsetMetaSpend ensures that no value is present for MetaSpend, not even an explicit nil
### GetMetaSpendNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaSpendNullReason() string`

GetMetaSpendNullReason returns the MetaSpendNullReason field if non-nil, zero value otherwise.

### GetMetaSpendNullReasonOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetMetaSpendNullReasonOk() (*string, bool)`

GetMetaSpendNullReasonOk returns a tuple with the MetaSpendNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaSpendNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaSpendNullReason(v string)`

SetMetaSpendNullReason sets MetaSpendNullReason field to given value.


### SetMetaSpendNullReasonNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetMetaSpendNullReasonNil(b bool)`

 SetMetaSpendNullReasonNil sets the value for MetaSpendNullReason to be an explicit nil

### UnsetMetaSpendNullReason
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetMetaSpendNullReason()`

UnsetMetaSpendNullReason ensures that no value is present for MetaSpendNullReason, not even an explicit nil
### GetCountedMinusMetaClaimedClicks

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedMinusMetaClaimedClicks() int32`

GetCountedMinusMetaClaimedClicks returns the CountedMinusMetaClaimedClicks field if non-nil, zero value otherwise.

### GetCountedMinusMetaClaimedClicksOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedMinusMetaClaimedClicksOk() (*int32, bool)`

GetCountedMinusMetaClaimedClicksOk returns a tuple with the CountedMinusMetaClaimedClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedMinusMetaClaimedClicks

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedMinusMetaClaimedClicks(v int32)`

SetCountedMinusMetaClaimedClicks sets CountedMinusMetaClaimedClicks field to given value.


### SetCountedMinusMetaClaimedClicksNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedMinusMetaClaimedClicksNil(b bool)`

 SetCountedMinusMetaClaimedClicksNil sets the value for CountedMinusMetaClaimedClicks to be an explicit nil

### UnsetCountedMinusMetaClaimedClicks
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCountedMinusMetaClaimedClicks()`

UnsetCountedMinusMetaClaimedClicks ensures that no value is present for CountedMinusMetaClaimedClicks, not even an explicit nil
### GetCountedMinusMetaClaimedClicksNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedMinusMetaClaimedClicksNullReason() string`

GetCountedMinusMetaClaimedClicksNullReason returns the CountedMinusMetaClaimedClicksNullReason field if non-nil, zero value otherwise.

### GetCountedMinusMetaClaimedClicksNullReasonOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetCountedMinusMetaClaimedClicksNullReasonOk() (*string, bool)`

GetCountedMinusMetaClaimedClicksNullReasonOk returns a tuple with the CountedMinusMetaClaimedClicksNullReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedMinusMetaClaimedClicksNullReason

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedMinusMetaClaimedClicksNullReason(v string)`

SetCountedMinusMetaClaimedClicksNullReason sets CountedMinusMetaClaimedClicksNullReason field to given value.


### SetCountedMinusMetaClaimedClicksNullReasonNil

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetCountedMinusMetaClaimedClicksNullReasonNil(b bool)`

 SetCountedMinusMetaClaimedClicksNullReasonNil sets the value for CountedMinusMetaClaimedClicksNullReason to be an explicit nil

### UnsetCountedMinusMetaClaimedClicksNullReason
`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) UnsetCountedMinusMetaClaimedClicksNullReason()`

UnsetCountedMinusMetaClaimedClicksNullReason ensures that no value is present for CountedMinusMetaClaimedClicksNullReason, not even an explicit nil
### GetBasisNote

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetDataCaveat

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetDataCaveat() string`

GetDataCaveat returns the DataCaveat field if non-nil, zero value otherwise.

### GetDataCaveatOk

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) GetDataCaveatOk() (*string, bool)`

GetDataCaveatOk returns a tuple with the DataCaveat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataCaveat

`func (o *GetReportRowsArrivalsWindow200ResponseRowsInner) SetDataCaveat(v string)`

SetDataCaveat sets DataCaveat field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


