# GetCacByChannel200ResponseChannelsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Value** | [**NullableGetConversionJourneys200ResponseChannelsInnerValue**](GetConversionJourneys200ResponseChannelsInnerValue.md) |  | 
**AppearedIn** | **int32** |  | 
**Earned** | **string** |  | 
**EarnedValue** | [**GetConversionJourneys200ResponseChannelsInnerEarnedValue**](GetConversionJourneys200ResponseChannelsInnerEarnedValue.md) |  | 
**BasisNote** | **string** |  | 
**ClaimedPurchases** | **NullableString** |  | 
**ClaimedValue** | **interface{}** |  | 
**ClaimedUnavailableReason** | **NullableString** |  | 
**MetaClaimAccountIds** | **[]int32** |  | 
**MetaAttributionSettings** | **[]string** |  | 
**MetaAttributionUnavailableReason** | **NullableString** |  | 
**Spend** | [**[]GetCacByChannel200ResponseChannelsInnerSpendInner**](GetCacByChannel200ResponseChannelsInnerSpendInner.md) |  | 
**SpendUnavailableReason** | **NullableString** |  | 
**SpendCoverage** | [**GetCacByChannel200ResponseChannelsInnerSpendCoverage**](GetCacByChannel200ResponseChannelsInnerSpendCoverage.md) |  | 
**SpendCacUnavailableReason** | Pointer to **string** |  | [optional] 
**Cac** | **map[string]string** |  | 
**CacUnavailableReason** | **NullableString** |  | 
**ClaimedCostPerResult** | Pointer to **interface{}** |  | [optional] 
**ClaimedCostUnavailableReason** | Pointer to **NullableString** |  | [optional] 
**ClaimedCostLabel** | Pointer to **string** |  | [optional] 

## Methods

### NewGetCacByChannel200ResponseChannelsInner

`func NewGetCacByChannel200ResponseChannelsInner(value NullableGetConversionJourneys200ResponseChannelsInnerValue, appearedIn int32, earned string, earnedValue GetConversionJourneys200ResponseChannelsInnerEarnedValue, basisNote string, claimedPurchases NullableString, claimedValue interface{}, claimedUnavailableReason NullableString, metaClaimAccountIds []int32, metaAttributionSettings []string, metaAttributionUnavailableReason NullableString, spend []GetCacByChannel200ResponseChannelsInnerSpendInner, spendUnavailableReason NullableString, spendCoverage GetCacByChannel200ResponseChannelsInnerSpendCoverage, cac map[string]*string, cacUnavailableReason NullableString, ) *GetCacByChannel200ResponseChannelsInner`

NewGetCacByChannel200ResponseChannelsInner instantiates a new GetCacByChannel200ResponseChannelsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCacByChannel200ResponseChannelsInnerWithDefaults

`func NewGetCacByChannel200ResponseChannelsInnerWithDefaults() *GetCacByChannel200ResponseChannelsInner`

NewGetCacByChannel200ResponseChannelsInnerWithDefaults instantiates a new GetCacByChannel200ResponseChannelsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValue

`func (o *GetCacByChannel200ResponseChannelsInner) GetValue() GetConversionJourneys200ResponseChannelsInnerValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetValueOk() (*GetConversionJourneys200ResponseChannelsInnerValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *GetCacByChannel200ResponseChannelsInner) SetValue(v GetConversionJourneys200ResponseChannelsInnerValue)`

SetValue sets Value field to given value.


### SetValueNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil
### GetAppearedIn

`func (o *GetCacByChannel200ResponseChannelsInner) GetAppearedIn() int32`

GetAppearedIn returns the AppearedIn field if non-nil, zero value otherwise.

### GetAppearedInOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetAppearedInOk() (*int32, bool)`

GetAppearedInOk returns a tuple with the AppearedIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppearedIn

`func (o *GetCacByChannel200ResponseChannelsInner) SetAppearedIn(v int32)`

SetAppearedIn sets AppearedIn field to given value.


### GetEarned

`func (o *GetCacByChannel200ResponseChannelsInner) GetEarned() string`

GetEarned returns the Earned field if non-nil, zero value otherwise.

### GetEarnedOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetEarnedOk() (*string, bool)`

GetEarnedOk returns a tuple with the Earned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarned

`func (o *GetCacByChannel200ResponseChannelsInner) SetEarned(v string)`

SetEarned sets Earned field to given value.


### GetEarnedValue

`func (o *GetCacByChannel200ResponseChannelsInner) GetEarnedValue() GetConversionJourneys200ResponseChannelsInnerEarnedValue`

GetEarnedValue returns the EarnedValue field if non-nil, zero value otherwise.

### GetEarnedValueOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetEarnedValueOk() (*GetConversionJourneys200ResponseChannelsInnerEarnedValue, bool)`

GetEarnedValueOk returns a tuple with the EarnedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarnedValue

`func (o *GetCacByChannel200ResponseChannelsInner) SetEarnedValue(v GetConversionJourneys200ResponseChannelsInnerEarnedValue)`

SetEarnedValue sets EarnedValue field to given value.


### GetBasisNote

`func (o *GetCacByChannel200ResponseChannelsInner) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetCacByChannel200ResponseChannelsInner) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetClaimedPurchases

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedPurchases() string`

GetClaimedPurchases returns the ClaimedPurchases field if non-nil, zero value otherwise.

### GetClaimedPurchasesOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedPurchasesOk() (*string, bool)`

GetClaimedPurchasesOk returns a tuple with the ClaimedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedPurchases

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedPurchases(v string)`

SetClaimedPurchases sets ClaimedPurchases field to given value.


### SetClaimedPurchasesNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedPurchasesNil(b bool)`

 SetClaimedPurchasesNil sets the value for ClaimedPurchases to be an explicit nil

### UnsetClaimedPurchases
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetClaimedPurchases()`

UnsetClaimedPurchases ensures that no value is present for ClaimedPurchases, not even an explicit nil
### GetClaimedValue

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedValue() interface{}`

GetClaimedValue returns the ClaimedValue field if non-nil, zero value otherwise.

### GetClaimedValueOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedValueOk() (*interface{}, bool)`

GetClaimedValueOk returns a tuple with the ClaimedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedValue

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedValue(v interface{})`

SetClaimedValue sets ClaimedValue field to given value.


### SetClaimedValueNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedValueNil(b bool)`

 SetClaimedValueNil sets the value for ClaimedValue to be an explicit nil

### UnsetClaimedValue
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetClaimedValue()`

UnsetClaimedValue ensures that no value is present for ClaimedValue, not even an explicit nil
### GetClaimedUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedUnavailableReason() string`

GetClaimedUnavailableReason returns the ClaimedUnavailableReason field if non-nil, zero value otherwise.

### GetClaimedUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedUnavailableReasonOk() (*string, bool)`

GetClaimedUnavailableReasonOk returns a tuple with the ClaimedUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedUnavailableReason(v string)`

SetClaimedUnavailableReason sets ClaimedUnavailableReason field to given value.


### SetClaimedUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedUnavailableReasonNil(b bool)`

 SetClaimedUnavailableReasonNil sets the value for ClaimedUnavailableReason to be an explicit nil

### UnsetClaimedUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetClaimedUnavailableReason()`

UnsetClaimedUnavailableReason ensures that no value is present for ClaimedUnavailableReason, not even an explicit nil
### GetMetaClaimAccountIds

`func (o *GetCacByChannel200ResponseChannelsInner) GetMetaClaimAccountIds() []int32`

GetMetaClaimAccountIds returns the MetaClaimAccountIds field if non-nil, zero value otherwise.

### GetMetaClaimAccountIdsOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetMetaClaimAccountIdsOk() (*[]int32, bool)`

GetMetaClaimAccountIdsOk returns a tuple with the MetaClaimAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimAccountIds

`func (o *GetCacByChannel200ResponseChannelsInner) SetMetaClaimAccountIds(v []int32)`

SetMetaClaimAccountIds sets MetaClaimAccountIds field to given value.


### GetMetaAttributionSettings

`func (o *GetCacByChannel200ResponseChannelsInner) GetMetaAttributionSettings() []string`

GetMetaAttributionSettings returns the MetaAttributionSettings field if non-nil, zero value otherwise.

### GetMetaAttributionSettingsOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetMetaAttributionSettingsOk() (*[]string, bool)`

GetMetaAttributionSettingsOk returns a tuple with the MetaAttributionSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaAttributionSettings

`func (o *GetCacByChannel200ResponseChannelsInner) SetMetaAttributionSettings(v []string)`

SetMetaAttributionSettings sets MetaAttributionSettings field to given value.


### SetMetaAttributionSettingsNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetMetaAttributionSettingsNil(b bool)`

 SetMetaAttributionSettingsNil sets the value for MetaAttributionSettings to be an explicit nil

### UnsetMetaAttributionSettings
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetMetaAttributionSettings()`

UnsetMetaAttributionSettings ensures that no value is present for MetaAttributionSettings, not even an explicit nil
### GetMetaAttributionUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) GetMetaAttributionUnavailableReason() string`

GetMetaAttributionUnavailableReason returns the MetaAttributionUnavailableReason field if non-nil, zero value otherwise.

### GetMetaAttributionUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetMetaAttributionUnavailableReasonOk() (*string, bool)`

GetMetaAttributionUnavailableReasonOk returns a tuple with the MetaAttributionUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaAttributionUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) SetMetaAttributionUnavailableReason(v string)`

SetMetaAttributionUnavailableReason sets MetaAttributionUnavailableReason field to given value.


### SetMetaAttributionUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetMetaAttributionUnavailableReasonNil(b bool)`

 SetMetaAttributionUnavailableReasonNil sets the value for MetaAttributionUnavailableReason to be an explicit nil

### UnsetMetaAttributionUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetMetaAttributionUnavailableReason()`

UnsetMetaAttributionUnavailableReason ensures that no value is present for MetaAttributionUnavailableReason, not even an explicit nil
### GetSpend

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpend() []GetCacByChannel200ResponseChannelsInnerSpendInner`

GetSpend returns the Spend field if non-nil, zero value otherwise.

### GetSpendOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendOk() (*[]GetCacByChannel200ResponseChannelsInnerSpendInner, bool)`

GetSpendOk returns a tuple with the Spend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpend

`func (o *GetCacByChannel200ResponseChannelsInner) SetSpend(v []GetCacByChannel200ResponseChannelsInnerSpendInner)`

SetSpend sets Spend field to given value.


### SetSpendNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetSpendNil(b bool)`

 SetSpendNil sets the value for Spend to be an explicit nil

### UnsetSpend
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetSpend()`

UnsetSpend ensures that no value is present for Spend, not even an explicit nil
### GetSpendUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendUnavailableReason() string`

GetSpendUnavailableReason returns the SpendUnavailableReason field if non-nil, zero value otherwise.

### GetSpendUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendUnavailableReasonOk() (*string, bool)`

GetSpendUnavailableReasonOk returns a tuple with the SpendUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpendUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) SetSpendUnavailableReason(v string)`

SetSpendUnavailableReason sets SpendUnavailableReason field to given value.


### SetSpendUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetSpendUnavailableReasonNil(b bool)`

 SetSpendUnavailableReasonNil sets the value for SpendUnavailableReason to be an explicit nil

### UnsetSpendUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetSpendUnavailableReason()`

UnsetSpendUnavailableReason ensures that no value is present for SpendUnavailableReason, not even an explicit nil
### GetSpendCoverage

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendCoverage() GetCacByChannel200ResponseChannelsInnerSpendCoverage`

GetSpendCoverage returns the SpendCoverage field if non-nil, zero value otherwise.

### GetSpendCoverageOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendCoverageOk() (*GetCacByChannel200ResponseChannelsInnerSpendCoverage, bool)`

GetSpendCoverageOk returns a tuple with the SpendCoverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpendCoverage

`func (o *GetCacByChannel200ResponseChannelsInner) SetSpendCoverage(v GetCacByChannel200ResponseChannelsInnerSpendCoverage)`

SetSpendCoverage sets SpendCoverage field to given value.


### GetSpendCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendCacUnavailableReason() string`

GetSpendCacUnavailableReason returns the SpendCacUnavailableReason field if non-nil, zero value otherwise.

### GetSpendCacUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetSpendCacUnavailableReasonOk() (*string, bool)`

GetSpendCacUnavailableReasonOk returns a tuple with the SpendCacUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpendCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) SetSpendCacUnavailableReason(v string)`

SetSpendCacUnavailableReason sets SpendCacUnavailableReason field to given value.

### HasSpendCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) HasSpendCacUnavailableReason() bool`

HasSpendCacUnavailableReason returns a boolean if a field has been set.

### GetCac

`func (o *GetCacByChannel200ResponseChannelsInner) GetCac() map[string]*string`

GetCac returns the Cac field if non-nil, zero value otherwise.

### GetCacOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetCacOk() (*map[string]*string, bool)`

GetCacOk returns a tuple with the Cac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCac

`func (o *GetCacByChannel200ResponseChannelsInner) SetCac(v map[string]*string)`

SetCac sets Cac field to given value.


### SetCacNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetCacNil(b bool)`

 SetCacNil sets the value for Cac to be an explicit nil

### UnsetCac
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetCac()`

UnsetCac ensures that no value is present for Cac, not even an explicit nil
### GetCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) GetCacUnavailableReason() string`

GetCacUnavailableReason returns the CacUnavailableReason field if non-nil, zero value otherwise.

### GetCacUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetCacUnavailableReasonOk() (*string, bool)`

GetCacUnavailableReasonOk returns a tuple with the CacUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) SetCacUnavailableReason(v string)`

SetCacUnavailableReason sets CacUnavailableReason field to given value.


### SetCacUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetCacUnavailableReasonNil(b bool)`

 SetCacUnavailableReasonNil sets the value for CacUnavailableReason to be an explicit nil

### UnsetCacUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetCacUnavailableReason()`

UnsetCacUnavailableReason ensures that no value is present for CacUnavailableReason, not even an explicit nil
### GetClaimedCostPerResult

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedCostPerResult() interface{}`

GetClaimedCostPerResult returns the ClaimedCostPerResult field if non-nil, zero value otherwise.

### GetClaimedCostPerResultOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedCostPerResultOk() (*interface{}, bool)`

GetClaimedCostPerResultOk returns a tuple with the ClaimedCostPerResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedCostPerResult

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedCostPerResult(v interface{})`

SetClaimedCostPerResult sets ClaimedCostPerResult field to given value.

### HasClaimedCostPerResult

`func (o *GetCacByChannel200ResponseChannelsInner) HasClaimedCostPerResult() bool`

HasClaimedCostPerResult returns a boolean if a field has been set.

### SetClaimedCostPerResultNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedCostPerResultNil(b bool)`

 SetClaimedCostPerResultNil sets the value for ClaimedCostPerResult to be an explicit nil

### UnsetClaimedCostPerResult
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetClaimedCostPerResult()`

UnsetClaimedCostPerResult ensures that no value is present for ClaimedCostPerResult, not even an explicit nil
### GetClaimedCostUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedCostUnavailableReason() string`

GetClaimedCostUnavailableReason returns the ClaimedCostUnavailableReason field if non-nil, zero value otherwise.

### GetClaimedCostUnavailableReasonOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedCostUnavailableReasonOk() (*string, bool)`

GetClaimedCostUnavailableReasonOk returns a tuple with the ClaimedCostUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedCostUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedCostUnavailableReason(v string)`

SetClaimedCostUnavailableReason sets ClaimedCostUnavailableReason field to given value.

### HasClaimedCostUnavailableReason

`func (o *GetCacByChannel200ResponseChannelsInner) HasClaimedCostUnavailableReason() bool`

HasClaimedCostUnavailableReason returns a boolean if a field has been set.

### SetClaimedCostUnavailableReasonNil

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedCostUnavailableReasonNil(b bool)`

 SetClaimedCostUnavailableReasonNil sets the value for ClaimedCostUnavailableReason to be an explicit nil

### UnsetClaimedCostUnavailableReason
`func (o *GetCacByChannel200ResponseChannelsInner) UnsetClaimedCostUnavailableReason()`

UnsetClaimedCostUnavailableReason ensures that no value is present for ClaimedCostUnavailableReason, not even an explicit nil
### GetClaimedCostLabel

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedCostLabel() string`

GetClaimedCostLabel returns the ClaimedCostLabel field if non-nil, zero value otherwise.

### GetClaimedCostLabelOk

`func (o *GetCacByChannel200ResponseChannelsInner) GetClaimedCostLabelOk() (*string, bool)`

GetClaimedCostLabelOk returns a tuple with the ClaimedCostLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedCostLabel

`func (o *GetCacByChannel200ResponseChannelsInner) SetClaimedCostLabel(v string)`

SetClaimedCostLabel sets ClaimedCostLabel field to given value.

### HasClaimedCostLabel

`func (o *GetCacByChannel200ResponseChannelsInner) HasClaimedCostLabel() bool`

HasClaimedCostLabel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


