# GetArrivalsComparison200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Coverage** | [**GetConversionJourneys200ResponseCoverage**](GetConversionJourneys200ResponseCoverage.md) |  | 
**WorkspaceId** | **int32** |  | 
**Status** | **string** |  | 
**ConnectionStatus** | **string** |  | 
**StatusMessage** | **NullableString** |  | 
**BasisNote** | **string** | Explains the different counting bases; returned verbatim from the MCP read. | 
**Period** | [**GetArrivalsComparison200ResponsePeriod**](GetArrivalsComparison200ResponsePeriod.md) |  | 
**Conversions** | [**GetArrivalsComparison200ResponseConversions**](GetArrivalsComparison200ResponseConversions.md) |  | 
**Arrivals** | [**GetArrivalsComparison200ResponseArrivals**](GetArrivalsComparison200ResponseArrivals.md) |  | 
**TodaySoFar** | [**GetArrivalsComparison200ResponseArrivals**](GetArrivalsComparison200ResponseArrivals.md) |  | 
**ClaimedClicks** | **NullableInt32** |  | 
**ClaimedClicksLabel** | **string** |  | 
**ClaimedClicksOutboundSince** | **string** |  | 
**ClaimedClicksCaveat** | **string** |  | 
**PlatformImpressions** | **NullableInt32** |  | 
**PlatformDaily** | [**[]GetArrivalsComparison200ResponsePlatformDailyInner**](GetArrivalsComparison200ResponsePlatformDailyInner.md) |  | 
**ClaimedClicksSource** | **NullableString** |  | 
**ClaimedClicksLastReadAt** | **NullableString** |  | 
**PlatformSpend** | [**NullableGetArrivalsComparison200ResponsePlatformSpend**](GetArrivalsComparison200ResponsePlatformSpend.md) |  | 
**Difference** | **NullableInt32** |  | 
**VerifiedRevenue** | [**GetArrivalsComparison200ResponseVerifiedRevenue**](GetArrivalsComparison200ResponseVerifiedRevenue.md) |  | 
**ChannelSubset** | [**GetArrivalsComparison200ResponseChannelSubset**](GetArrivalsComparison200ResponseChannelSubset.md) |  | 
**Purchases** | [**NullableGetArrivalsComparison200ResponsePurchases**](GetArrivalsComparison200ResponsePurchases.md) |  | 

## Methods

### NewGetArrivalsComparison200Response

`func NewGetArrivalsComparison200Response(coverage GetConversionJourneys200ResponseCoverage, workspaceId int32, status string, connectionStatus string, statusMessage NullableString, basisNote string, period GetArrivalsComparison200ResponsePeriod, conversions GetArrivalsComparison200ResponseConversions, arrivals GetArrivalsComparison200ResponseArrivals, todaySoFar GetArrivalsComparison200ResponseArrivals, claimedClicks NullableInt32, claimedClicksLabel string, claimedClicksOutboundSince string, claimedClicksCaveat string, platformImpressions NullableInt32, platformDaily []GetArrivalsComparison200ResponsePlatformDailyInner, claimedClicksSource NullableString, claimedClicksLastReadAt NullableString, platformSpend NullableGetArrivalsComparison200ResponsePlatformSpend, difference NullableInt32, verifiedRevenue GetArrivalsComparison200ResponseVerifiedRevenue, channelSubset GetArrivalsComparison200ResponseChannelSubset, purchases NullableGetArrivalsComparison200ResponsePurchases, ) *GetArrivalsComparison200Response`

NewGetArrivalsComparison200Response instantiates a new GetArrivalsComparison200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetArrivalsComparison200ResponseWithDefaults

`func NewGetArrivalsComparison200ResponseWithDefaults() *GetArrivalsComparison200Response`

NewGetArrivalsComparison200ResponseWithDefaults instantiates a new GetArrivalsComparison200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCoverage

`func (o *GetArrivalsComparison200Response) GetCoverage() GetConversionJourneys200ResponseCoverage`

GetCoverage returns the Coverage field if non-nil, zero value otherwise.

### GetCoverageOk

`func (o *GetArrivalsComparison200Response) GetCoverageOk() (*GetConversionJourneys200ResponseCoverage, bool)`

GetCoverageOk returns a tuple with the Coverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverage

`func (o *GetArrivalsComparison200Response) SetCoverage(v GetConversionJourneys200ResponseCoverage)`

SetCoverage sets Coverage field to given value.


### GetWorkspaceId

`func (o *GetArrivalsComparison200Response) GetWorkspaceId() int32`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *GetArrivalsComparison200Response) GetWorkspaceIdOk() (*int32, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *GetArrivalsComparison200Response) SetWorkspaceId(v int32)`

SetWorkspaceId sets WorkspaceId field to given value.


### GetStatus

`func (o *GetArrivalsComparison200Response) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *GetArrivalsComparison200Response) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *GetArrivalsComparison200Response) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetConnectionStatus

`func (o *GetArrivalsComparison200Response) GetConnectionStatus() string`

GetConnectionStatus returns the ConnectionStatus field if non-nil, zero value otherwise.

### GetConnectionStatusOk

`func (o *GetArrivalsComparison200Response) GetConnectionStatusOk() (*string, bool)`

GetConnectionStatusOk returns a tuple with the ConnectionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionStatus

`func (o *GetArrivalsComparison200Response) SetConnectionStatus(v string)`

SetConnectionStatus sets ConnectionStatus field to given value.


### GetStatusMessage

`func (o *GetArrivalsComparison200Response) GetStatusMessage() string`

GetStatusMessage returns the StatusMessage field if non-nil, zero value otherwise.

### GetStatusMessageOk

`func (o *GetArrivalsComparison200Response) GetStatusMessageOk() (*string, bool)`

GetStatusMessageOk returns a tuple with the StatusMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusMessage

`func (o *GetArrivalsComparison200Response) SetStatusMessage(v string)`

SetStatusMessage sets StatusMessage field to given value.


### SetStatusMessageNil

`func (o *GetArrivalsComparison200Response) SetStatusMessageNil(b bool)`

 SetStatusMessageNil sets the value for StatusMessage to be an explicit nil

### UnsetStatusMessage
`func (o *GetArrivalsComparison200Response) UnsetStatusMessage()`

UnsetStatusMessage ensures that no value is present for StatusMessage, not even an explicit nil
### GetBasisNote

`func (o *GetArrivalsComparison200Response) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetArrivalsComparison200Response) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetArrivalsComparison200Response) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetPeriod

`func (o *GetArrivalsComparison200Response) GetPeriod() GetArrivalsComparison200ResponsePeriod`

GetPeriod returns the Period field if non-nil, zero value otherwise.

### GetPeriodOk

`func (o *GetArrivalsComparison200Response) GetPeriodOk() (*GetArrivalsComparison200ResponsePeriod, bool)`

GetPeriodOk returns a tuple with the Period field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeriod

`func (o *GetArrivalsComparison200Response) SetPeriod(v GetArrivalsComparison200ResponsePeriod)`

SetPeriod sets Period field to given value.


### GetConversions

`func (o *GetArrivalsComparison200Response) GetConversions() GetArrivalsComparison200ResponseConversions`

GetConversions returns the Conversions field if non-nil, zero value otherwise.

### GetConversionsOk

`func (o *GetArrivalsComparison200Response) GetConversionsOk() (*GetArrivalsComparison200ResponseConversions, bool)`

GetConversionsOk returns a tuple with the Conversions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversions

`func (o *GetArrivalsComparison200Response) SetConversions(v GetArrivalsComparison200ResponseConversions)`

SetConversions sets Conversions field to given value.


### GetArrivals

`func (o *GetArrivalsComparison200Response) GetArrivals() GetArrivalsComparison200ResponseArrivals`

GetArrivals returns the Arrivals field if non-nil, zero value otherwise.

### GetArrivalsOk

`func (o *GetArrivalsComparison200Response) GetArrivalsOk() (*GetArrivalsComparison200ResponseArrivals, bool)`

GetArrivalsOk returns a tuple with the Arrivals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArrivals

`func (o *GetArrivalsComparison200Response) SetArrivals(v GetArrivalsComparison200ResponseArrivals)`

SetArrivals sets Arrivals field to given value.


### GetTodaySoFar

`func (o *GetArrivalsComparison200Response) GetTodaySoFar() GetArrivalsComparison200ResponseArrivals`

GetTodaySoFar returns the TodaySoFar field if non-nil, zero value otherwise.

### GetTodaySoFarOk

`func (o *GetArrivalsComparison200Response) GetTodaySoFarOk() (*GetArrivalsComparison200ResponseArrivals, bool)`

GetTodaySoFarOk returns a tuple with the TodaySoFar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTodaySoFar

`func (o *GetArrivalsComparison200Response) SetTodaySoFar(v GetArrivalsComparison200ResponseArrivals)`

SetTodaySoFar sets TodaySoFar field to given value.


### GetClaimedClicks

`func (o *GetArrivalsComparison200Response) GetClaimedClicks() int32`

GetClaimedClicks returns the ClaimedClicks field if non-nil, zero value otherwise.

### GetClaimedClicksOk

`func (o *GetArrivalsComparison200Response) GetClaimedClicksOk() (*int32, bool)`

GetClaimedClicksOk returns a tuple with the ClaimedClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedClicks

`func (o *GetArrivalsComparison200Response) SetClaimedClicks(v int32)`

SetClaimedClicks sets ClaimedClicks field to given value.


### SetClaimedClicksNil

`func (o *GetArrivalsComparison200Response) SetClaimedClicksNil(b bool)`

 SetClaimedClicksNil sets the value for ClaimedClicks to be an explicit nil

### UnsetClaimedClicks
`func (o *GetArrivalsComparison200Response) UnsetClaimedClicks()`

UnsetClaimedClicks ensures that no value is present for ClaimedClicks, not even an explicit nil
### GetClaimedClicksLabel

`func (o *GetArrivalsComparison200Response) GetClaimedClicksLabel() string`

GetClaimedClicksLabel returns the ClaimedClicksLabel field if non-nil, zero value otherwise.

### GetClaimedClicksLabelOk

`func (o *GetArrivalsComparison200Response) GetClaimedClicksLabelOk() (*string, bool)`

GetClaimedClicksLabelOk returns a tuple with the ClaimedClicksLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedClicksLabel

`func (o *GetArrivalsComparison200Response) SetClaimedClicksLabel(v string)`

SetClaimedClicksLabel sets ClaimedClicksLabel field to given value.


### GetClaimedClicksOutboundSince

`func (o *GetArrivalsComparison200Response) GetClaimedClicksOutboundSince() string`

GetClaimedClicksOutboundSince returns the ClaimedClicksOutboundSince field if non-nil, zero value otherwise.

### GetClaimedClicksOutboundSinceOk

`func (o *GetArrivalsComparison200Response) GetClaimedClicksOutboundSinceOk() (*string, bool)`

GetClaimedClicksOutboundSinceOk returns a tuple with the ClaimedClicksOutboundSince field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedClicksOutboundSince

`func (o *GetArrivalsComparison200Response) SetClaimedClicksOutboundSince(v string)`

SetClaimedClicksOutboundSince sets ClaimedClicksOutboundSince field to given value.


### GetClaimedClicksCaveat

`func (o *GetArrivalsComparison200Response) GetClaimedClicksCaveat() string`

GetClaimedClicksCaveat returns the ClaimedClicksCaveat field if non-nil, zero value otherwise.

### GetClaimedClicksCaveatOk

`func (o *GetArrivalsComparison200Response) GetClaimedClicksCaveatOk() (*string, bool)`

GetClaimedClicksCaveatOk returns a tuple with the ClaimedClicksCaveat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedClicksCaveat

`func (o *GetArrivalsComparison200Response) SetClaimedClicksCaveat(v string)`

SetClaimedClicksCaveat sets ClaimedClicksCaveat field to given value.


### GetPlatformImpressions

`func (o *GetArrivalsComparison200Response) GetPlatformImpressions() int32`

GetPlatformImpressions returns the PlatformImpressions field if non-nil, zero value otherwise.

### GetPlatformImpressionsOk

`func (o *GetArrivalsComparison200Response) GetPlatformImpressionsOk() (*int32, bool)`

GetPlatformImpressionsOk returns a tuple with the PlatformImpressions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformImpressions

`func (o *GetArrivalsComparison200Response) SetPlatformImpressions(v int32)`

SetPlatformImpressions sets PlatformImpressions field to given value.


### SetPlatformImpressionsNil

`func (o *GetArrivalsComparison200Response) SetPlatformImpressionsNil(b bool)`

 SetPlatformImpressionsNil sets the value for PlatformImpressions to be an explicit nil

### UnsetPlatformImpressions
`func (o *GetArrivalsComparison200Response) UnsetPlatformImpressions()`

UnsetPlatformImpressions ensures that no value is present for PlatformImpressions, not even an explicit nil
### GetPlatformDaily

`func (o *GetArrivalsComparison200Response) GetPlatformDaily() []GetArrivalsComparison200ResponsePlatformDailyInner`

GetPlatformDaily returns the PlatformDaily field if non-nil, zero value otherwise.

### GetPlatformDailyOk

`func (o *GetArrivalsComparison200Response) GetPlatformDailyOk() (*[]GetArrivalsComparison200ResponsePlatformDailyInner, bool)`

GetPlatformDailyOk returns a tuple with the PlatformDaily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformDaily

`func (o *GetArrivalsComparison200Response) SetPlatformDaily(v []GetArrivalsComparison200ResponsePlatformDailyInner)`

SetPlatformDaily sets PlatformDaily field to given value.


### GetClaimedClicksSource

`func (o *GetArrivalsComparison200Response) GetClaimedClicksSource() string`

GetClaimedClicksSource returns the ClaimedClicksSource field if non-nil, zero value otherwise.

### GetClaimedClicksSourceOk

`func (o *GetArrivalsComparison200Response) GetClaimedClicksSourceOk() (*string, bool)`

GetClaimedClicksSourceOk returns a tuple with the ClaimedClicksSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedClicksSource

`func (o *GetArrivalsComparison200Response) SetClaimedClicksSource(v string)`

SetClaimedClicksSource sets ClaimedClicksSource field to given value.


### SetClaimedClicksSourceNil

`func (o *GetArrivalsComparison200Response) SetClaimedClicksSourceNil(b bool)`

 SetClaimedClicksSourceNil sets the value for ClaimedClicksSource to be an explicit nil

### UnsetClaimedClicksSource
`func (o *GetArrivalsComparison200Response) UnsetClaimedClicksSource()`

UnsetClaimedClicksSource ensures that no value is present for ClaimedClicksSource, not even an explicit nil
### GetClaimedClicksLastReadAt

`func (o *GetArrivalsComparison200Response) GetClaimedClicksLastReadAt() string`

GetClaimedClicksLastReadAt returns the ClaimedClicksLastReadAt field if non-nil, zero value otherwise.

### GetClaimedClicksLastReadAtOk

`func (o *GetArrivalsComparison200Response) GetClaimedClicksLastReadAtOk() (*string, bool)`

GetClaimedClicksLastReadAtOk returns a tuple with the ClaimedClicksLastReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedClicksLastReadAt

`func (o *GetArrivalsComparison200Response) SetClaimedClicksLastReadAt(v string)`

SetClaimedClicksLastReadAt sets ClaimedClicksLastReadAt field to given value.


### SetClaimedClicksLastReadAtNil

`func (o *GetArrivalsComparison200Response) SetClaimedClicksLastReadAtNil(b bool)`

 SetClaimedClicksLastReadAtNil sets the value for ClaimedClicksLastReadAt to be an explicit nil

### UnsetClaimedClicksLastReadAt
`func (o *GetArrivalsComparison200Response) UnsetClaimedClicksLastReadAt()`

UnsetClaimedClicksLastReadAt ensures that no value is present for ClaimedClicksLastReadAt, not even an explicit nil
### GetPlatformSpend

`func (o *GetArrivalsComparison200Response) GetPlatformSpend() GetArrivalsComparison200ResponsePlatformSpend`

GetPlatformSpend returns the PlatformSpend field if non-nil, zero value otherwise.

### GetPlatformSpendOk

`func (o *GetArrivalsComparison200Response) GetPlatformSpendOk() (*GetArrivalsComparison200ResponsePlatformSpend, bool)`

GetPlatformSpendOk returns a tuple with the PlatformSpend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSpend

`func (o *GetArrivalsComparison200Response) SetPlatformSpend(v GetArrivalsComparison200ResponsePlatformSpend)`

SetPlatformSpend sets PlatformSpend field to given value.


### SetPlatformSpendNil

`func (o *GetArrivalsComparison200Response) SetPlatformSpendNil(b bool)`

 SetPlatformSpendNil sets the value for PlatformSpend to be an explicit nil

### UnsetPlatformSpend
`func (o *GetArrivalsComparison200Response) UnsetPlatformSpend()`

UnsetPlatformSpend ensures that no value is present for PlatformSpend, not even an explicit nil
### GetDifference

`func (o *GetArrivalsComparison200Response) GetDifference() int32`

GetDifference returns the Difference field if non-nil, zero value otherwise.

### GetDifferenceOk

`func (o *GetArrivalsComparison200Response) GetDifferenceOk() (*int32, bool)`

GetDifferenceOk returns a tuple with the Difference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDifference

`func (o *GetArrivalsComparison200Response) SetDifference(v int32)`

SetDifference sets Difference field to given value.


### SetDifferenceNil

`func (o *GetArrivalsComparison200Response) SetDifferenceNil(b bool)`

 SetDifferenceNil sets the value for Difference to be an explicit nil

### UnsetDifference
`func (o *GetArrivalsComparison200Response) UnsetDifference()`

UnsetDifference ensures that no value is present for Difference, not even an explicit nil
### GetVerifiedRevenue

`func (o *GetArrivalsComparison200Response) GetVerifiedRevenue() GetArrivalsComparison200ResponseVerifiedRevenue`

GetVerifiedRevenue returns the VerifiedRevenue field if non-nil, zero value otherwise.

### GetVerifiedRevenueOk

`func (o *GetArrivalsComparison200Response) GetVerifiedRevenueOk() (*GetArrivalsComparison200ResponseVerifiedRevenue, bool)`

GetVerifiedRevenueOk returns a tuple with the VerifiedRevenue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedRevenue

`func (o *GetArrivalsComparison200Response) SetVerifiedRevenue(v GetArrivalsComparison200ResponseVerifiedRevenue)`

SetVerifiedRevenue sets VerifiedRevenue field to given value.


### GetChannelSubset

`func (o *GetArrivalsComparison200Response) GetChannelSubset() GetArrivalsComparison200ResponseChannelSubset`

GetChannelSubset returns the ChannelSubset field if non-nil, zero value otherwise.

### GetChannelSubsetOk

`func (o *GetArrivalsComparison200Response) GetChannelSubsetOk() (*GetArrivalsComparison200ResponseChannelSubset, bool)`

GetChannelSubsetOk returns a tuple with the ChannelSubset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelSubset

`func (o *GetArrivalsComparison200Response) SetChannelSubset(v GetArrivalsComparison200ResponseChannelSubset)`

SetChannelSubset sets ChannelSubset field to given value.


### GetPurchases

`func (o *GetArrivalsComparison200Response) GetPurchases() GetArrivalsComparison200ResponsePurchases`

GetPurchases returns the Purchases field if non-nil, zero value otherwise.

### GetPurchasesOk

`func (o *GetArrivalsComparison200Response) GetPurchasesOk() (*GetArrivalsComparison200ResponsePurchases, bool)`

GetPurchasesOk returns a tuple with the Purchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchases

`func (o *GetArrivalsComparison200Response) SetPurchases(v GetArrivalsComparison200ResponsePurchases)`

SetPurchases sets Purchases field to given value.


### SetPurchasesNil

`func (o *GetArrivalsComparison200Response) SetPurchasesNil(b bool)`

 SetPurchasesNil sets the value for Purchases to be an explicit nil

### UnsetPurchases
`func (o *GetArrivalsComparison200Response) UnsetPurchases()`

UnsetPurchases ensures that no value is present for Purchases, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


