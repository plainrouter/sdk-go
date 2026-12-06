# GetArrivalsComparison200ResponsePurchases

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Label** | **string** |  | 
**BasisNote** | **string** |  | 
**ClaimNotice** | **string** |  | 
**AttributionLabel** | **NullableString** |  | 
**AttributionSettings** | **[]string** |  | 
**WindowStartDate** | **NullableString** |  | 
**WindowEndDate** | **NullableString** |  | 
**MetaReportedPurchases** | **NullableInt32** |  | 
**PlainrouterAcceptedPurchases** | **NullableInt32** |  | 
**Daily** | [**[]GetArrivalsComparison200ResponsePurchasesDailyInner**](GetArrivalsComparison200ResponsePurchasesDailyInner.md) |  | 

## Methods

### NewGetArrivalsComparison200ResponsePurchases

`func NewGetArrivalsComparison200ResponsePurchases(label string, basisNote string, claimNotice string, attributionLabel NullableString, attributionSettings []string, windowStartDate NullableString, windowEndDate NullableString, metaReportedPurchases NullableInt32, plainrouterAcceptedPurchases NullableInt32, daily []GetArrivalsComparison200ResponsePurchasesDailyInner, ) *GetArrivalsComparison200ResponsePurchases`

NewGetArrivalsComparison200ResponsePurchases instantiates a new GetArrivalsComparison200ResponsePurchases object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetArrivalsComparison200ResponsePurchasesWithDefaults

`func NewGetArrivalsComparison200ResponsePurchasesWithDefaults() *GetArrivalsComparison200ResponsePurchases`

NewGetArrivalsComparison200ResponsePurchasesWithDefaults instantiates a new GetArrivalsComparison200ResponsePurchases object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabel

`func (o *GetArrivalsComparison200ResponsePurchases) GetLabel() string`

GetLabel returns the Label field if non-nil, zero value otherwise.

### GetLabelOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetLabelOk() (*string, bool)`

GetLabelOk returns a tuple with the Label field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabel

`func (o *GetArrivalsComparison200ResponsePurchases) SetLabel(v string)`

SetLabel sets Label field to given value.


### GetBasisNote

`func (o *GetArrivalsComparison200ResponsePurchases) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetArrivalsComparison200ResponsePurchases) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetClaimNotice

`func (o *GetArrivalsComparison200ResponsePurchases) GetClaimNotice() string`

GetClaimNotice returns the ClaimNotice field if non-nil, zero value otherwise.

### GetClaimNoticeOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetClaimNoticeOk() (*string, bool)`

GetClaimNoticeOk returns a tuple with the ClaimNotice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClaimNotice

`func (o *GetArrivalsComparison200ResponsePurchases) SetClaimNotice(v string)`

SetClaimNotice sets ClaimNotice field to given value.


### GetAttributionLabel

`func (o *GetArrivalsComparison200ResponsePurchases) GetAttributionLabel() string`

GetAttributionLabel returns the AttributionLabel field if non-nil, zero value otherwise.

### GetAttributionLabelOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetAttributionLabelOk() (*string, bool)`

GetAttributionLabelOk returns a tuple with the AttributionLabel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionLabel

`func (o *GetArrivalsComparison200ResponsePurchases) SetAttributionLabel(v string)`

SetAttributionLabel sets AttributionLabel field to given value.


### SetAttributionLabelNil

`func (o *GetArrivalsComparison200ResponsePurchases) SetAttributionLabelNil(b bool)`

 SetAttributionLabelNil sets the value for AttributionLabel to be an explicit nil

### UnsetAttributionLabel
`func (o *GetArrivalsComparison200ResponsePurchases) UnsetAttributionLabel()`

UnsetAttributionLabel ensures that no value is present for AttributionLabel, not even an explicit nil
### GetAttributionSettings

`func (o *GetArrivalsComparison200ResponsePurchases) GetAttributionSettings() []string`

GetAttributionSettings returns the AttributionSettings field if non-nil, zero value otherwise.

### GetAttributionSettingsOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetAttributionSettingsOk() (*[]string, bool)`

GetAttributionSettingsOk returns a tuple with the AttributionSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributionSettings

`func (o *GetArrivalsComparison200ResponsePurchases) SetAttributionSettings(v []string)`

SetAttributionSettings sets AttributionSettings field to given value.


### GetWindowStartDate

`func (o *GetArrivalsComparison200ResponsePurchases) GetWindowStartDate() string`

GetWindowStartDate returns the WindowStartDate field if non-nil, zero value otherwise.

### GetWindowStartDateOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetWindowStartDateOk() (*string, bool)`

GetWindowStartDateOk returns a tuple with the WindowStartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindowStartDate

`func (o *GetArrivalsComparison200ResponsePurchases) SetWindowStartDate(v string)`

SetWindowStartDate sets WindowStartDate field to given value.


### SetWindowStartDateNil

`func (o *GetArrivalsComparison200ResponsePurchases) SetWindowStartDateNil(b bool)`

 SetWindowStartDateNil sets the value for WindowStartDate to be an explicit nil

### UnsetWindowStartDate
`func (o *GetArrivalsComparison200ResponsePurchases) UnsetWindowStartDate()`

UnsetWindowStartDate ensures that no value is present for WindowStartDate, not even an explicit nil
### GetWindowEndDate

`func (o *GetArrivalsComparison200ResponsePurchases) GetWindowEndDate() string`

GetWindowEndDate returns the WindowEndDate field if non-nil, zero value otherwise.

### GetWindowEndDateOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetWindowEndDateOk() (*string, bool)`

GetWindowEndDateOk returns a tuple with the WindowEndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindowEndDate

`func (o *GetArrivalsComparison200ResponsePurchases) SetWindowEndDate(v string)`

SetWindowEndDate sets WindowEndDate field to given value.


### SetWindowEndDateNil

`func (o *GetArrivalsComparison200ResponsePurchases) SetWindowEndDateNil(b bool)`

 SetWindowEndDateNil sets the value for WindowEndDate to be an explicit nil

### UnsetWindowEndDate
`func (o *GetArrivalsComparison200ResponsePurchases) UnsetWindowEndDate()`

UnsetWindowEndDate ensures that no value is present for WindowEndDate, not even an explicit nil
### GetMetaReportedPurchases

`func (o *GetArrivalsComparison200ResponsePurchases) GetMetaReportedPurchases() int32`

GetMetaReportedPurchases returns the MetaReportedPurchases field if non-nil, zero value otherwise.

### GetMetaReportedPurchasesOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetMetaReportedPurchasesOk() (*int32, bool)`

GetMetaReportedPurchasesOk returns a tuple with the MetaReportedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaReportedPurchases

`func (o *GetArrivalsComparison200ResponsePurchases) SetMetaReportedPurchases(v int32)`

SetMetaReportedPurchases sets MetaReportedPurchases field to given value.


### SetMetaReportedPurchasesNil

`func (o *GetArrivalsComparison200ResponsePurchases) SetMetaReportedPurchasesNil(b bool)`

 SetMetaReportedPurchasesNil sets the value for MetaReportedPurchases to be an explicit nil

### UnsetMetaReportedPurchases
`func (o *GetArrivalsComparison200ResponsePurchases) UnsetMetaReportedPurchases()`

UnsetMetaReportedPurchases ensures that no value is present for MetaReportedPurchases, not even an explicit nil
### GetPlainrouterAcceptedPurchases

`func (o *GetArrivalsComparison200ResponsePurchases) GetPlainrouterAcceptedPurchases() int32`

GetPlainrouterAcceptedPurchases returns the PlainrouterAcceptedPurchases field if non-nil, zero value otherwise.

### GetPlainrouterAcceptedPurchasesOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetPlainrouterAcceptedPurchasesOk() (*int32, bool)`

GetPlainrouterAcceptedPurchasesOk returns a tuple with the PlainrouterAcceptedPurchases field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlainrouterAcceptedPurchases

`func (o *GetArrivalsComparison200ResponsePurchases) SetPlainrouterAcceptedPurchases(v int32)`

SetPlainrouterAcceptedPurchases sets PlainrouterAcceptedPurchases field to given value.


### SetPlainrouterAcceptedPurchasesNil

`func (o *GetArrivalsComparison200ResponsePurchases) SetPlainrouterAcceptedPurchasesNil(b bool)`

 SetPlainrouterAcceptedPurchasesNil sets the value for PlainrouterAcceptedPurchases to be an explicit nil

### UnsetPlainrouterAcceptedPurchases
`func (o *GetArrivalsComparison200ResponsePurchases) UnsetPlainrouterAcceptedPurchases()`

UnsetPlainrouterAcceptedPurchases ensures that no value is present for PlainrouterAcceptedPurchases, not even an explicit nil
### GetDaily

`func (o *GetArrivalsComparison200ResponsePurchases) GetDaily() []GetArrivalsComparison200ResponsePurchasesDailyInner`

GetDaily returns the Daily field if non-nil, zero value otherwise.

### GetDailyOk

`func (o *GetArrivalsComparison200ResponsePurchases) GetDailyOk() (*[]GetArrivalsComparison200ResponsePurchasesDailyInner, bool)`

GetDailyOk returns a tuple with the Daily field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaily

`func (o *GetArrivalsComparison200ResponsePurchases) SetDaily(v []GetArrivalsComparison200ResponsePurchasesDailyInner)`

SetDaily sets Daily field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


