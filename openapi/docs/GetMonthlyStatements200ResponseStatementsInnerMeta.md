# GetMonthlyStatements200ResponseStatementsInnerMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Spend** | [**[]GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner**](GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner.md) |  | 
**Impressions** | **int32** |  | 
**Clicks** | **int32** |  | 
**InlineLinkClicks** | **int32** |  | 
**Purchases** | **string** |  | 
**PurchaseValue** | [**[]GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner**](GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner.md) |  | 
**DaysWithFigures** | **int32** |  | 
**Revisions** | [**GetMonthlyStatements200ResponseStatementsInnerMetaRevisions**](GetMonthlyStatements200ResponseStatementsInnerMetaRevisions.md) |  | 
**ChangesBySource** | [**[]GetMonthlyStatements200ResponseStatementsInnerMetaChangesBySourceInner**](GetMonthlyStatements200ResponseStatementsInnerMetaChangesBySourceInner.md) |  | 

## Methods

### NewGetMonthlyStatements200ResponseStatementsInnerMeta

`func NewGetMonthlyStatements200ResponseStatementsInnerMeta(spend []GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner, impressions int32, clicks int32, inlineLinkClicks int32, purchases string, purchaseValue []GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner, daysWithFigures int32, revisions GetMonthlyStatements200ResponseStatementsInnerMetaRevisions, changesBySource []GetMonthlyStatements200ResponseStatementsInnerMetaChangesBySourceInner, ) *GetMonthlyStatements200ResponseStatementsInnerMeta`

NewGetMonthlyStatements200ResponseStatementsInnerMeta instantiates a new GetMonthlyStatements200ResponseStatementsInnerMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMonthlyStatements200ResponseStatementsInnerMetaWithDefaults

`func NewGetMonthlyStatements200ResponseStatementsInnerMetaWithDefaults() *GetMonthlyStatements200ResponseStatementsInnerMeta`

NewGetMonthlyStatements200ResponseStatementsInnerMetaWithDefaults instantiates a new GetMonthlyStatements200ResponseStatementsInnerMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSpend

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetSpend() []GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner`

GetSpend returns the Spend field if non-nil, zero value otherwise.

### GetSpendOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetSpendOk() (*[]GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner, bool)`

GetSpendOk returns a tuple with the Spend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpend

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetSpend(v []GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner)`

SetSpend sets Spend field to given value.


### GetImpressions

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetImpressions() int32`

GetImpressions returns the Impressions field if non-nil, zero value otherwise.

### GetImpressionsOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetImpressionsOk() (*int32, bool)`

GetImpressionsOk returns a tuple with the Impressions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpressions

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetImpressions(v int32)`

SetImpressions sets Impressions field to given value.


### GetClicks

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetClicks() int32`

GetClicks returns the Clicks field if non-nil, zero value otherwise.

### GetClicksOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetClicksOk() (*int32, bool)`

GetClicksOk returns a tuple with the Clicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClicks

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetClicks(v int32)`

SetClicks sets Clicks field to given value.


### GetInlineLinkClicks

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetInlineLinkClicks() int32`

GetInlineLinkClicks returns the InlineLinkClicks field if non-nil, zero value otherwise.

### GetInlineLinkClicksOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetInlineLinkClicksOk() (*int32, bool)`

GetInlineLinkClicksOk returns a tuple with the InlineLinkClicks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInlineLinkClicks

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetInlineLinkClicks(v int32)`

SetInlineLinkClicks sets InlineLinkClicks field to given value.


### GetPurchases

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetPurchases() string`

GetPurchases returns the Purchases field if non-nil, zero value otherwise.

### GetPurchasesOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetPurchasesOk() (*string, bool)`

GetPurchasesOk returns a tuple with the Purchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchases

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetPurchases(v string)`

SetPurchases sets Purchases field to given value.


### GetPurchaseValue

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetPurchaseValue() []GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner`

GetPurchaseValue returns the PurchaseValue field if non-nil, zero value otherwise.

### GetPurchaseValueOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetPurchaseValueOk() (*[]GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner, bool)`

GetPurchaseValueOk returns a tuple with the PurchaseValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchaseValue

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetPurchaseValue(v []GetMonthlyStatements200ResponseStatementsInnerCountedJourneysKindsInnerChannelsInnerEarnedValueInner)`

SetPurchaseValue sets PurchaseValue field to given value.


### GetDaysWithFigures

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetDaysWithFigures() int32`

GetDaysWithFigures returns the DaysWithFigures field if non-nil, zero value otherwise.

### GetDaysWithFiguresOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetDaysWithFiguresOk() (*int32, bool)`

GetDaysWithFiguresOk returns a tuple with the DaysWithFigures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaysWithFigures

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetDaysWithFigures(v int32)`

SetDaysWithFigures sets DaysWithFigures field to given value.


### GetRevisions

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetRevisions() GetMonthlyStatements200ResponseStatementsInnerMetaRevisions`

GetRevisions returns the Revisions field if non-nil, zero value otherwise.

### GetRevisionsOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetRevisionsOk() (*GetMonthlyStatements200ResponseStatementsInnerMetaRevisions, bool)`

GetRevisionsOk returns a tuple with the Revisions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevisions

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetRevisions(v GetMonthlyStatements200ResponseStatementsInnerMetaRevisions)`

SetRevisions sets Revisions field to given value.


### GetChangesBySource

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetChangesBySource() []GetMonthlyStatements200ResponseStatementsInnerMetaChangesBySourceInner`

GetChangesBySource returns the ChangesBySource field if non-nil, zero value otherwise.

### GetChangesBySourceOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) GetChangesBySourceOk() (*[]GetMonthlyStatements200ResponseStatementsInnerMetaChangesBySourceInner, bool)`

GetChangesBySourceOk returns a tuple with the ChangesBySource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangesBySource

`func (o *GetMonthlyStatements200ResponseStatementsInnerMeta) SetChangesBySource(v []GetMonthlyStatements200ResponseStatementsInnerMetaChangesBySourceInner)`

SetChangesBySource sets ChangesBySource field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


