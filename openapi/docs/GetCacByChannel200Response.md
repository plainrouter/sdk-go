# GetCacByChannel200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Coverage** | [**GetConversionJourneys200ResponseCoverage**](GetConversionJourneys200ResponseCoverage.md) |  | 
**BasisNote** | **string** | Explains the different counting bases; returned verbatim from the MCP read. | 
**RangeUsed** | [**GetInventoryMetrics200ResponseCoverageMetaRevisable**](GetInventoryMetrics200ResponseCoverageMetaRevisable.md) |  | 
**Model** | **string** |  | 
**Lookback** | **int32** |  | 
**Level** | **string** |  | 
**ConversionKind** | **string** |  | 
**ConversionDateBasis** | **string** |  | 
**SpendDateBasis** | **string** |  | 
**DateAlignment** | **string** |  | 
**Channels** | [**[]GetCacByChannel200ResponseChannelsInner**](GetCacByChannel200ResponseChannelsInner.md) |  | 
**Totals** | [**GetCacByChannel200ResponseTotals**](GetCacByChannel200ResponseTotals.md) |  | 
**Spend** | [**GetCacByChannel200ResponseSpend**](GetCacByChannel200ResponseSpend.md) |  | 
**MetaClaims** | [**GetConversionJourneys200ResponseMetaClaims**](GetConversionJourneys200ResponseMetaClaims.md) |  | 

## Methods

### NewGetCacByChannel200Response

`func NewGetCacByChannel200Response(coverage GetConversionJourneys200ResponseCoverage, basisNote string, rangeUsed GetInventoryMetrics200ResponseCoverageMetaRevisable, model string, lookback int32, level string, conversionKind string, conversionDateBasis string, spendDateBasis string, dateAlignment string, channels []GetCacByChannel200ResponseChannelsInner, totals GetCacByChannel200ResponseTotals, spend GetCacByChannel200ResponseSpend, metaClaims GetConversionJourneys200ResponseMetaClaims, ) *GetCacByChannel200Response`

NewGetCacByChannel200Response instantiates a new GetCacByChannel200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCacByChannel200ResponseWithDefaults

`func NewGetCacByChannel200ResponseWithDefaults() *GetCacByChannel200Response`

NewGetCacByChannel200ResponseWithDefaults instantiates a new GetCacByChannel200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCoverage

`func (o *GetCacByChannel200Response) GetCoverage() GetConversionJourneys200ResponseCoverage`

GetCoverage returns the Coverage field if non-nil, zero value otherwise.

### GetCoverageOk

`func (o *GetCacByChannel200Response) GetCoverageOk() (*GetConversionJourneys200ResponseCoverage, bool)`

GetCoverageOk returns a tuple with the Coverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverage

`func (o *GetCacByChannel200Response) SetCoverage(v GetConversionJourneys200ResponseCoverage)`

SetCoverage sets Coverage field to given value.


### GetBasisNote

`func (o *GetCacByChannel200Response) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetCacByChannel200Response) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetCacByChannel200Response) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetRangeUsed

`func (o *GetCacByChannel200Response) GetRangeUsed() GetInventoryMetrics200ResponseCoverageMetaRevisable`

GetRangeUsed returns the RangeUsed field if non-nil, zero value otherwise.

### GetRangeUsedOk

`func (o *GetCacByChannel200Response) GetRangeUsedOk() (*GetInventoryMetrics200ResponseCoverageMetaRevisable, bool)`

GetRangeUsedOk returns a tuple with the RangeUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRangeUsed

`func (o *GetCacByChannel200Response) SetRangeUsed(v GetInventoryMetrics200ResponseCoverageMetaRevisable)`

SetRangeUsed sets RangeUsed field to given value.


### GetModel

`func (o *GetCacByChannel200Response) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *GetCacByChannel200Response) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *GetCacByChannel200Response) SetModel(v string)`

SetModel sets Model field to given value.


### GetLookback

`func (o *GetCacByChannel200Response) GetLookback() int32`

GetLookback returns the Lookback field if non-nil, zero value otherwise.

### GetLookbackOk

`func (o *GetCacByChannel200Response) GetLookbackOk() (*int32, bool)`

GetLookbackOk returns a tuple with the Lookback field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLookback

`func (o *GetCacByChannel200Response) SetLookback(v int32)`

SetLookback sets Lookback field to given value.


### GetLevel

`func (o *GetCacByChannel200Response) GetLevel() string`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *GetCacByChannel200Response) GetLevelOk() (*string, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *GetCacByChannel200Response) SetLevel(v string)`

SetLevel sets Level field to given value.


### GetConversionKind

`func (o *GetCacByChannel200Response) GetConversionKind() string`

GetConversionKind returns the ConversionKind field if non-nil, zero value otherwise.

### GetConversionKindOk

`func (o *GetCacByChannel200Response) GetConversionKindOk() (*string, bool)`

GetConversionKindOk returns a tuple with the ConversionKind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversionKind

`func (o *GetCacByChannel200Response) SetConversionKind(v string)`

SetConversionKind sets ConversionKind field to given value.


### GetConversionDateBasis

`func (o *GetCacByChannel200Response) GetConversionDateBasis() string`

GetConversionDateBasis returns the ConversionDateBasis field if non-nil, zero value otherwise.

### GetConversionDateBasisOk

`func (o *GetCacByChannel200Response) GetConversionDateBasisOk() (*string, bool)`

GetConversionDateBasisOk returns a tuple with the ConversionDateBasis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversionDateBasis

`func (o *GetCacByChannel200Response) SetConversionDateBasis(v string)`

SetConversionDateBasis sets ConversionDateBasis field to given value.


### GetSpendDateBasis

`func (o *GetCacByChannel200Response) GetSpendDateBasis() string`

GetSpendDateBasis returns the SpendDateBasis field if non-nil, zero value otherwise.

### GetSpendDateBasisOk

`func (o *GetCacByChannel200Response) GetSpendDateBasisOk() (*string, bool)`

GetSpendDateBasisOk returns a tuple with the SpendDateBasis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpendDateBasis

`func (o *GetCacByChannel200Response) SetSpendDateBasis(v string)`

SetSpendDateBasis sets SpendDateBasis field to given value.


### GetDateAlignment

`func (o *GetCacByChannel200Response) GetDateAlignment() string`

GetDateAlignment returns the DateAlignment field if non-nil, zero value otherwise.

### GetDateAlignmentOk

`func (o *GetCacByChannel200Response) GetDateAlignmentOk() (*string, bool)`

GetDateAlignmentOk returns a tuple with the DateAlignment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateAlignment

`func (o *GetCacByChannel200Response) SetDateAlignment(v string)`

SetDateAlignment sets DateAlignment field to given value.


### GetChannels

`func (o *GetCacByChannel200Response) GetChannels() []GetCacByChannel200ResponseChannelsInner`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *GetCacByChannel200Response) GetChannelsOk() (*[]GetCacByChannel200ResponseChannelsInner, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *GetCacByChannel200Response) SetChannels(v []GetCacByChannel200ResponseChannelsInner)`

SetChannels sets Channels field to given value.


### GetTotals

`func (o *GetCacByChannel200Response) GetTotals() GetCacByChannel200ResponseTotals`

GetTotals returns the Totals field if non-nil, zero value otherwise.

### GetTotalsOk

`func (o *GetCacByChannel200Response) GetTotalsOk() (*GetCacByChannel200ResponseTotals, bool)`

GetTotalsOk returns a tuple with the Totals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotals

`func (o *GetCacByChannel200Response) SetTotals(v GetCacByChannel200ResponseTotals)`

SetTotals sets Totals field to given value.


### GetSpend

`func (o *GetCacByChannel200Response) GetSpend() GetCacByChannel200ResponseSpend`

GetSpend returns the Spend field if non-nil, zero value otherwise.

### GetSpendOk

`func (o *GetCacByChannel200Response) GetSpendOk() (*GetCacByChannel200ResponseSpend, bool)`

GetSpendOk returns a tuple with the Spend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpend

`func (o *GetCacByChannel200Response) SetSpend(v GetCacByChannel200ResponseSpend)`

SetSpend sets Spend field to given value.


### GetMetaClaims

`func (o *GetCacByChannel200Response) GetMetaClaims() GetConversionJourneys200ResponseMetaClaims`

GetMetaClaims returns the MetaClaims field if non-nil, zero value otherwise.

### GetMetaClaimsOk

`func (o *GetCacByChannel200Response) GetMetaClaimsOk() (*GetConversionJourneys200ResponseMetaClaims, bool)`

GetMetaClaimsOk returns a tuple with the MetaClaims field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaims

`func (o *GetCacByChannel200Response) SetMetaClaims(v GetConversionJourneys200ResponseMetaClaims)`

SetMetaClaims sets MetaClaims field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


