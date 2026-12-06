# GetConversionJourneys200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Coverage** | [**GetConversionJourneys200ResponseCoverage**](GetConversionJourneys200ResponseCoverage.md) |  | 
**BasisNote** | **string** | Explains the different counting bases; returned verbatim from the MCP read. | 
**RangeUsed** | [**GetInventoryMetrics200ResponseCoverageMetaRevisable**](GetInventoryMetrics200ResponseCoverageMetaRevisable.md) |  | 
**Level** | **string** |  | 
**Channels** | [**[]GetConversionJourneys200ResponseChannelsInner**](GetConversionJourneys200ResponseChannelsInner.md) |  | 
**MetaClaims** | [**GetConversionJourneys200ResponseMetaClaims**](GetConversionJourneys200ResponseMetaClaims.md) |  | 
**Journeys** | [**[]GetConversionJourneys200ResponseJourneysInner**](GetConversionJourneys200ResponseJourneysInner.md) |  | 
**Unattributed** | **int32** |  | 
**Pagination** | [**GetConversionJourneys200ResponsePagination**](GetConversionJourneys200ResponsePagination.md) |  | 

## Methods

### NewGetConversionJourneys200Response

`func NewGetConversionJourneys200Response(coverage GetConversionJourneys200ResponseCoverage, basisNote string, rangeUsed GetInventoryMetrics200ResponseCoverageMetaRevisable, level string, channels []GetConversionJourneys200ResponseChannelsInner, metaClaims GetConversionJourneys200ResponseMetaClaims, journeys []GetConversionJourneys200ResponseJourneysInner, unattributed int32, pagination GetConversionJourneys200ResponsePagination, ) *GetConversionJourneys200Response`

NewGetConversionJourneys200Response instantiates a new GetConversionJourneys200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetConversionJourneys200ResponseWithDefaults

`func NewGetConversionJourneys200ResponseWithDefaults() *GetConversionJourneys200Response`

NewGetConversionJourneys200ResponseWithDefaults instantiates a new GetConversionJourneys200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCoverage

`func (o *GetConversionJourneys200Response) GetCoverage() GetConversionJourneys200ResponseCoverage`

GetCoverage returns the Coverage field if non-nil, zero value otherwise.

### GetCoverageOk

`func (o *GetConversionJourneys200Response) GetCoverageOk() (*GetConversionJourneys200ResponseCoverage, bool)`

GetCoverageOk returns a tuple with the Coverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverage

`func (o *GetConversionJourneys200Response) SetCoverage(v GetConversionJourneys200ResponseCoverage)`

SetCoverage sets Coverage field to given value.


### GetBasisNote

`func (o *GetConversionJourneys200Response) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetConversionJourneys200Response) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetConversionJourneys200Response) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetRangeUsed

`func (o *GetConversionJourneys200Response) GetRangeUsed() GetInventoryMetrics200ResponseCoverageMetaRevisable`

GetRangeUsed returns the RangeUsed field if non-nil, zero value otherwise.

### GetRangeUsedOk

`func (o *GetConversionJourneys200Response) GetRangeUsedOk() (*GetInventoryMetrics200ResponseCoverageMetaRevisable, bool)`

GetRangeUsedOk returns a tuple with the RangeUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRangeUsed

`func (o *GetConversionJourneys200Response) SetRangeUsed(v GetInventoryMetrics200ResponseCoverageMetaRevisable)`

SetRangeUsed sets RangeUsed field to given value.


### GetLevel

`func (o *GetConversionJourneys200Response) GetLevel() string`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *GetConversionJourneys200Response) GetLevelOk() (*string, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *GetConversionJourneys200Response) SetLevel(v string)`

SetLevel sets Level field to given value.


### GetChannels

`func (o *GetConversionJourneys200Response) GetChannels() []GetConversionJourneys200ResponseChannelsInner`

GetChannels returns the Channels field if non-nil, zero value otherwise.

### GetChannelsOk

`func (o *GetConversionJourneys200Response) GetChannelsOk() (*[]GetConversionJourneys200ResponseChannelsInner, bool)`

GetChannelsOk returns a tuple with the Channels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannels

`func (o *GetConversionJourneys200Response) SetChannels(v []GetConversionJourneys200ResponseChannelsInner)`

SetChannels sets Channels field to given value.


### GetMetaClaims

`func (o *GetConversionJourneys200Response) GetMetaClaims() GetConversionJourneys200ResponseMetaClaims`

GetMetaClaims returns the MetaClaims field if non-nil, zero value otherwise.

### GetMetaClaimsOk

`func (o *GetConversionJourneys200Response) GetMetaClaimsOk() (*GetConversionJourneys200ResponseMetaClaims, bool)`

GetMetaClaimsOk returns a tuple with the MetaClaims field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaClaims

`func (o *GetConversionJourneys200Response) SetMetaClaims(v GetConversionJourneys200ResponseMetaClaims)`

SetMetaClaims sets MetaClaims field to given value.


### GetJourneys

`func (o *GetConversionJourneys200Response) GetJourneys() []GetConversionJourneys200ResponseJourneysInner`

GetJourneys returns the Journeys field if non-nil, zero value otherwise.

### GetJourneysOk

`func (o *GetConversionJourneys200Response) GetJourneysOk() (*[]GetConversionJourneys200ResponseJourneysInner, bool)`

GetJourneysOk returns a tuple with the Journeys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJourneys

`func (o *GetConversionJourneys200Response) SetJourneys(v []GetConversionJourneys200ResponseJourneysInner)`

SetJourneys sets Journeys field to given value.


### GetUnattributed

`func (o *GetConversionJourneys200Response) GetUnattributed() int32`

GetUnattributed returns the Unattributed field if non-nil, zero value otherwise.

### GetUnattributedOk

`func (o *GetConversionJourneys200Response) GetUnattributedOk() (*int32, bool)`

GetUnattributedOk returns a tuple with the Unattributed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnattributed

`func (o *GetConversionJourneys200Response) SetUnattributed(v int32)`

SetUnattributed sets Unattributed field to given value.


### GetPagination

`func (o *GetConversionJourneys200Response) GetPagination() GetConversionJourneys200ResponsePagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *GetConversionJourneys200Response) GetPaginationOk() (*GetConversionJourneys200ResponsePagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *GetConversionJourneys200Response) SetPagination(v GetConversionJourneys200ResponsePagination)`

SetPagination sets Pagination field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


