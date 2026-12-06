# GetCacByChannel200ResponseChannelsInnerSpendInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Currency** | **string** |  | 
**Amount** | **string** |  | 
**SourceTable** | **string** |  | 
**LatestSpendDate** | **NullableString** |  | 
**PlatformAdAccountIds** | **[]int32** |  | 
**Cac** | **NullableString** |  | 
**CacUnavailableReason** | **NullableString** |  | 
**ClaimedCostPerResult** | Pointer to **NullableString** |  | [optional] 
**ClaimedCostUnavailableReason** | Pointer to **NullableString** |  | [optional] 
**ClaimedCostLabel** | Pointer to **string** |  | [optional] 
**BasisNote** | Pointer to **string** |  | [optional] 

## Methods

### NewGetCacByChannel200ResponseChannelsInnerSpendInner

`func NewGetCacByChannel200ResponseChannelsInnerSpendInner(currency string, amount string, sourceTable string, latestSpendDate NullableString, platformAdAccountIds []int32, cac NullableString, cacUnavailableReason NullableString, ) *GetCacByChannel200ResponseChannelsInnerSpendInner`

NewGetCacByChannel200ResponseChannelsInnerSpendInner instantiates a new GetCacByChannel200ResponseChannelsInnerSpendInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCacByChannel200ResponseChannelsInnerSpendInnerWithDefaults

`func NewGetCacByChannel200ResponseChannelsInnerSpendInnerWithDefaults() *GetCacByChannel200ResponseChannelsInnerSpendInner`

NewGetCacByChannel200ResponseChannelsInnerSpendInnerWithDefaults instantiates a new GetCacByChannel200ResponseChannelsInnerSpendInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrency

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### GetAmount

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetAmount() string`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetAmountOk() (*string, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetAmount(v string)`

SetAmount sets Amount field to given value.


### GetSourceTable

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetSourceTable() string`

GetSourceTable returns the SourceTable field if non-nil, zero value otherwise.

### GetSourceTableOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetSourceTableOk() (*string, bool)`

GetSourceTableOk returns a tuple with the SourceTable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTable

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetSourceTable(v string)`

SetSourceTable sets SourceTable field to given value.


### GetLatestSpendDate

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetLatestSpendDate() string`

GetLatestSpendDate returns the LatestSpendDate field if non-nil, zero value otherwise.

### GetLatestSpendDateOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetLatestSpendDateOk() (*string, bool)`

GetLatestSpendDateOk returns a tuple with the LatestSpendDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatestSpendDate

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetLatestSpendDate(v string)`

SetLatestSpendDate sets LatestSpendDate field to given value.


### SetLatestSpendDateNil

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetLatestSpendDateNil(b bool)`

 SetLatestSpendDateNil sets the value for LatestSpendDate to be an explicit nil

### UnsetLatestSpendDate
`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) UnsetLatestSpendDate()`

UnsetLatestSpendDate ensures that no value is present for LatestSpendDate, not even an explicit nil
### GetPlatformAdAccountIds

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetPlatformAdAccountIds() []int32`

GetPlatformAdAccountIds returns the PlatformAdAccountIds field if non-nil, zero value otherwise.

### GetPlatformAdAccountIdsOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetPlatformAdAccountIdsOk() (*[]int32, bool)`

GetPlatformAdAccountIdsOk returns a tuple with the PlatformAdAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformAdAccountIds

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetPlatformAdAccountIds(v []int32)`

SetPlatformAdAccountIds sets PlatformAdAccountIds field to given value.


### GetCac

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetCac() string`

GetCac returns the Cac field if non-nil, zero value otherwise.

### GetCacOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetCacOk() (*string, bool)`

GetCacOk returns a tuple with the Cac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCac

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetCac(v string)`

SetCac sets Cac field to given value.


### SetCacNil

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetCacNil(b bool)`

 SetCacNil sets the value for Cac to be an explicit nil

### UnsetCac
`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) UnsetCac()`

UnsetCac ensures that no value is present for Cac, not even an explicit nil
### GetCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetCacUnavailableReason() string`

GetCacUnavailableReason returns the CacUnavailableReason field if non-nil, zero value otherwise.

### GetCacUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetCacUnavailableReasonOk() (*string, bool)`

GetCacUnavailableReasonOk returns a tuple with the CacUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetCacUnavailableReason(v string)`

SetCacUnavailableReason sets CacUnavailableReason field to given value.


### SetCacUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetCacUnavailableReasonNil(b bool)`

 SetCacUnavailableReasonNil sets the value for CacUnavailableReason to be an explicit nil

### UnsetCacUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) UnsetCacUnavailableReason()`

UnsetCacUnavailableReason ensures that no value is present for CacUnavailableReason, not even an explicit nil
### GetClaimedCostPerResult

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetClaimedCostPerResult() string`

GetClaimedCostPerResult returns the ClaimedCostPerResult field if non-nil, zero value otherwise.

### GetClaimedCostPerResultOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetClaimedCostPerResultOk() (*string, bool)`

GetClaimedCostPerResultOk returns a tuple with the ClaimedCostPerResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedCostPerResult

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetClaimedCostPerResult(v string)`

SetClaimedCostPerResult sets ClaimedCostPerResult field to given value.

### HasClaimedCostPerResult

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) HasClaimedCostPerResult() bool`

HasClaimedCostPerResult returns a boolean if a field has been set.

### SetClaimedCostPerResultNil

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetClaimedCostPerResultNil(b bool)`

 SetClaimedCostPerResultNil sets the value for ClaimedCostPerResult to be an explicit nil

### UnsetClaimedCostPerResult
`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) UnsetClaimedCostPerResult()`

UnsetClaimedCostPerResult ensures that no value is present for ClaimedCostPerResult, not even an explicit nil
### GetClaimedCostUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetClaimedCostUnavailableReason() string`

GetClaimedCostUnavailableReason returns the ClaimedCostUnavailableReason field if non-nil, zero value otherwise.

### GetClaimedCostUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetClaimedCostUnavailableReasonOk() (*string, bool)`

GetClaimedCostUnavailableReasonOk returns a tuple with the ClaimedCostUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedCostUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetClaimedCostUnavailableReason(v string)`

SetClaimedCostUnavailableReason sets ClaimedCostUnavailableReason field to given value.

### HasClaimedCostUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) HasClaimedCostUnavailableReason() bool`

HasClaimedCostUnavailableReason returns a boolean if a field has been set.

### SetClaimedCostUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetClaimedCostUnavailableReasonNil(b bool)`

 SetClaimedCostUnavailableReasonNil sets the value for ClaimedCostUnavailableReason to be an explicit nil

### UnsetClaimedCostUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) UnsetClaimedCostUnavailableReason()`

UnsetClaimedCostUnavailableReason ensures that no value is present for ClaimedCostUnavailableReason, not even an explicit nil
### GetClaimedCostLabel

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetClaimedCostLabel() string`

GetClaimedCostLabel returns the ClaimedCostLabel field if non-nil, zero value otherwise.

### GetClaimedCostLabelOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetClaimedCostLabelOk() (*string, bool)`

GetClaimedCostLabelOk returns a tuple with the ClaimedCostLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedCostLabel

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetClaimedCostLabel(v string)`

SetClaimedCostLabel sets ClaimedCostLabel field to given value.

### HasClaimedCostLabel

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) HasClaimedCostLabel() bool`

HasClaimedCostLabel returns a boolean if a field has been set.

### GetBasisNote

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.

### HasBasisNote

`func (o *GetCacByChannel200ResponseChannelsInnerSpendInner) HasBasisNote() bool`

HasBasisNote returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


