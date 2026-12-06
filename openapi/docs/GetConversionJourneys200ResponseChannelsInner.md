# GetConversionJourneys200ResponseChannelsInner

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

## Methods

### NewGetConversionJourneys200ResponseChannelsInner

`func NewGetConversionJourneys200ResponseChannelsInner(value NullableGetConversionJourneys200ResponseChannelsInnerValue, appearedIn int32, earned string, earnedValue GetConversionJourneys200ResponseChannelsInnerEarnedValue, basisNote string, claimedPurchases NullableString, claimedValue interface{}, claimedUnavailableReason NullableString, metaClaimAccountIds []int32, metaAttributionSettings []string, metaAttributionUnavailableReason NullableString, ) *GetConversionJourneys200ResponseChannelsInner`

NewGetConversionJourneys200ResponseChannelsInner instantiates a new GetConversionJourneys200ResponseChannelsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetConversionJourneys200ResponseChannelsInnerWithDefaults

`func NewGetConversionJourneys200ResponseChannelsInnerWithDefaults() *GetConversionJourneys200ResponseChannelsInner`

NewGetConversionJourneys200ResponseChannelsInnerWithDefaults instantiates a new GetConversionJourneys200ResponseChannelsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValue

`func (o *GetConversionJourneys200ResponseChannelsInner) GetValue() GetConversionJourneys200ResponseChannelsInnerValue`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetValueOk() (*GetConversionJourneys200ResponseChannelsInnerValue, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *GetConversionJourneys200ResponseChannelsInner) SetValue(v GetConversionJourneys200ResponseChannelsInnerValue)`

SetValue sets Value field to given value.


### SetValueNil

`func (o *GetConversionJourneys200ResponseChannelsInner) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *GetConversionJourneys200ResponseChannelsInner) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil
### GetAppearedIn

`func (o *GetConversionJourneys200ResponseChannelsInner) GetAppearedIn() int32`

GetAppearedIn returns the AppearedIn field if non-nil, zero value otherwise.

### GetAppearedInOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetAppearedInOk() (*int32, bool)`

GetAppearedInOk returns a tuple with the AppearedIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppearedIn

`func (o *GetConversionJourneys200ResponseChannelsInner) SetAppearedIn(v int32)`

SetAppearedIn sets AppearedIn field to given value.


### GetEarned

`func (o *GetConversionJourneys200ResponseChannelsInner) GetEarned() string`

GetEarned returns the Earned field if non-nil, zero value otherwise.

### GetEarnedOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetEarnedOk() (*string, bool)`

GetEarnedOk returns a tuple with the Earned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarned

`func (o *GetConversionJourneys200ResponseChannelsInner) SetEarned(v string)`

SetEarned sets Earned field to given value.


### GetEarnedValue

`func (o *GetConversionJourneys200ResponseChannelsInner) GetEarnedValue() GetConversionJourneys200ResponseChannelsInnerEarnedValue`

GetEarnedValue returns the EarnedValue field if non-nil, zero value otherwise.

### GetEarnedValueOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetEarnedValueOk() (*GetConversionJourneys200ResponseChannelsInnerEarnedValue, bool)`

GetEarnedValueOk returns a tuple with the EarnedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEarnedValue

`func (o *GetConversionJourneys200ResponseChannelsInner) SetEarnedValue(v GetConversionJourneys200ResponseChannelsInnerEarnedValue)`

SetEarnedValue sets EarnedValue field to given value.


### GetBasisNote

`func (o *GetConversionJourneys200ResponseChannelsInner) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetConversionJourneys200ResponseChannelsInner) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetClaimedPurchases

`func (o *GetConversionJourneys200ResponseChannelsInner) GetClaimedPurchases() string`

GetClaimedPurchases returns the ClaimedPurchases field if non-nil, zero value otherwise.

### GetClaimedPurchasesOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetClaimedPurchasesOk() (*string, bool)`

GetClaimedPurchasesOk returns a tuple with the ClaimedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedPurchases

`func (o *GetConversionJourneys200ResponseChannelsInner) SetClaimedPurchases(v string)`

SetClaimedPurchases sets ClaimedPurchases field to given value.


### SetClaimedPurchasesNil

`func (o *GetConversionJourneys200ResponseChannelsInner) SetClaimedPurchasesNil(b bool)`

 SetClaimedPurchasesNil sets the value for ClaimedPurchases to be an explicit nil

### UnsetClaimedPurchases
`func (o *GetConversionJourneys200ResponseChannelsInner) UnsetClaimedPurchases()`

UnsetClaimedPurchases ensures that no value is present for ClaimedPurchases, not even an explicit nil
### GetClaimedValue

`func (o *GetConversionJourneys200ResponseChannelsInner) GetClaimedValue() interface{}`

GetClaimedValue returns the ClaimedValue field if non-nil, zero value otherwise.

### GetClaimedValueOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetClaimedValueOk() (*interface{}, bool)`

GetClaimedValueOk returns a tuple with the ClaimedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedValue

`func (o *GetConversionJourneys200ResponseChannelsInner) SetClaimedValue(v interface{})`

SetClaimedValue sets ClaimedValue field to given value.


### SetClaimedValueNil

`func (o *GetConversionJourneys200ResponseChannelsInner) SetClaimedValueNil(b bool)`

 SetClaimedValueNil sets the value for ClaimedValue to be an explicit nil

### UnsetClaimedValue
`func (o *GetConversionJourneys200ResponseChannelsInner) UnsetClaimedValue()`

UnsetClaimedValue ensures that no value is present for ClaimedValue, not even an explicit nil
### GetClaimedUnavailableReason

`func (o *GetConversionJourneys200ResponseChannelsInner) GetClaimedUnavailableReason() string`

GetClaimedUnavailableReason returns the ClaimedUnavailableReason field if non-nil, zero value otherwise.

### GetClaimedUnavailableReasonOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetClaimedUnavailableReasonOk() (*string, bool)`

GetClaimedUnavailableReasonOk returns a tuple with the ClaimedUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimedUnavailableReason

`func (o *GetConversionJourneys200ResponseChannelsInner) SetClaimedUnavailableReason(v string)`

SetClaimedUnavailableReason sets ClaimedUnavailableReason field to given value.


### SetClaimedUnavailableReasonNil

`func (o *GetConversionJourneys200ResponseChannelsInner) SetClaimedUnavailableReasonNil(b bool)`

 SetClaimedUnavailableReasonNil sets the value for ClaimedUnavailableReason to be an explicit nil

### UnsetClaimedUnavailableReason
`func (o *GetConversionJourneys200ResponseChannelsInner) UnsetClaimedUnavailableReason()`

UnsetClaimedUnavailableReason ensures that no value is present for ClaimedUnavailableReason, not even an explicit nil
### GetMetaClaimAccountIds

`func (o *GetConversionJourneys200ResponseChannelsInner) GetMetaClaimAccountIds() []int32`

GetMetaClaimAccountIds returns the MetaClaimAccountIds field if non-nil, zero value otherwise.

### GetMetaClaimAccountIdsOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetMetaClaimAccountIdsOk() (*[]int32, bool)`

GetMetaClaimAccountIdsOk returns a tuple with the MetaClaimAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaimAccountIds

`func (o *GetConversionJourneys200ResponseChannelsInner) SetMetaClaimAccountIds(v []int32)`

SetMetaClaimAccountIds sets MetaClaimAccountIds field to given value.


### GetMetaAttributionSettings

`func (o *GetConversionJourneys200ResponseChannelsInner) GetMetaAttributionSettings() []string`

GetMetaAttributionSettings returns the MetaAttributionSettings field if non-nil, zero value otherwise.

### GetMetaAttributionSettingsOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetMetaAttributionSettingsOk() (*[]string, bool)`

GetMetaAttributionSettingsOk returns a tuple with the MetaAttributionSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaAttributionSettings

`func (o *GetConversionJourneys200ResponseChannelsInner) SetMetaAttributionSettings(v []string)`

SetMetaAttributionSettings sets MetaAttributionSettings field to given value.


### SetMetaAttributionSettingsNil

`func (o *GetConversionJourneys200ResponseChannelsInner) SetMetaAttributionSettingsNil(b bool)`

 SetMetaAttributionSettingsNil sets the value for MetaAttributionSettings to be an explicit nil

### UnsetMetaAttributionSettings
`func (o *GetConversionJourneys200ResponseChannelsInner) UnsetMetaAttributionSettings()`

UnsetMetaAttributionSettings ensures that no value is present for MetaAttributionSettings, not even an explicit nil
### GetMetaAttributionUnavailableReason

`func (o *GetConversionJourneys200ResponseChannelsInner) GetMetaAttributionUnavailableReason() string`

GetMetaAttributionUnavailableReason returns the MetaAttributionUnavailableReason field if non-nil, zero value otherwise.

### GetMetaAttributionUnavailableReasonOk

`func (o *GetConversionJourneys200ResponseChannelsInner) GetMetaAttributionUnavailableReasonOk() (*string, bool)`

GetMetaAttributionUnavailableReasonOk returns a tuple with the MetaAttributionUnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaAttributionUnavailableReason

`func (o *GetConversionJourneys200ResponseChannelsInner) SetMetaAttributionUnavailableReason(v string)`

SetMetaAttributionUnavailableReason sets MetaAttributionUnavailableReason field to given value.


### SetMetaAttributionUnavailableReasonNil

`func (o *GetConversionJourneys200ResponseChannelsInner) SetMetaAttributionUnavailableReasonNil(b bool)`

 SetMetaAttributionUnavailableReasonNil sets the value for MetaAttributionUnavailableReason to be an explicit nil

### UnsetMetaAttributionUnavailableReason
`func (o *GetConversionJourneys200ResponseChannelsInner) UnsetMetaAttributionUnavailableReason()`

UnsetMetaAttributionUnavailableReason ensures that no value is present for MetaAttributionUnavailableReason, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


