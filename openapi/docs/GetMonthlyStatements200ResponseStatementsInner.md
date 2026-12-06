# GetMonthlyStatements200ResponseStatementsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Month** | **string** |  | 
**Version** | **int32** |  | 
**Timezone** | **string** |  | 
**FrozenAt** | **string** |  | 
**DefinitionVersion** | **string** |  | 
**ConversionEvents** | **[]string** |  | 
**Counted** | [**GetMonthlyStatements200ResponseStatementsInnerCounted**](GetMonthlyStatements200ResponseStatementsInnerCounted.md) |  | 
**Meta** | [**NullableGetMonthlyStatements200ResponseStatementsInnerMeta**](GetMonthlyStatements200ResponseStatementsInnerMeta.md) |  | 
**MetaNote** | **NullableString** |  | 
**MetaBlankedAt** | **NullableString** |  | 
**MetaBlankedReason** | **NullableString** |  | 
**Coverage** | [**GetMonthlyStatements200ResponseStatementsInnerCoverage**](GetMonthlyStatements200ResponseStatementsInnerCoverage.md) |  | 
**CountedHash** | **string** |  | 
**MetaHash** | **NullableString** |  | 

## Methods

### NewGetMonthlyStatements200ResponseStatementsInner

`func NewGetMonthlyStatements200ResponseStatementsInner(month string, version int32, timezone string, frozenAt string, definitionVersion string, conversionEvents []string, counted GetMonthlyStatements200ResponseStatementsInnerCounted, meta NullableGetMonthlyStatements200ResponseStatementsInnerMeta, metaNote NullableString, metaBlankedAt NullableString, metaBlankedReason NullableString, coverage GetMonthlyStatements200ResponseStatementsInnerCoverage, countedHash string, metaHash NullableString, ) *GetMonthlyStatements200ResponseStatementsInner`

NewGetMonthlyStatements200ResponseStatementsInner instantiates a new GetMonthlyStatements200ResponseStatementsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMonthlyStatements200ResponseStatementsInnerWithDefaults

`func NewGetMonthlyStatements200ResponseStatementsInnerWithDefaults() *GetMonthlyStatements200ResponseStatementsInner`

NewGetMonthlyStatements200ResponseStatementsInnerWithDefaults instantiates a new GetMonthlyStatements200ResponseStatementsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonth

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMonth() string`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMonthOk() (*string, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMonth(v string)`

SetMonth sets Month field to given value.


### GetVersion

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetVersion(v int32)`

SetVersion sets Version field to given value.


### GetTimezone

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetFrozenAt

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetFrozenAt() string`

GetFrozenAt returns the FrozenAt field if non-nil, zero value otherwise.

### GetFrozenAtOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetFrozenAtOk() (*string, bool)`

GetFrozenAtOk returns a tuple with the FrozenAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrozenAt

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetFrozenAt(v string)`

SetFrozenAt sets FrozenAt field to given value.


### GetDefinitionVersion

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetDefinitionVersion() string`

GetDefinitionVersion returns the DefinitionVersion field if non-nil, zero value otherwise.

### GetDefinitionVersionOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetDefinitionVersionOk() (*string, bool)`

GetDefinitionVersionOk returns a tuple with the DefinitionVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinitionVersion

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetDefinitionVersion(v string)`

SetDefinitionVersion sets DefinitionVersion field to given value.


### GetConversionEvents

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetConversionEvents() []string`

GetConversionEvents returns the ConversionEvents field if non-nil, zero value otherwise.

### GetConversionEventsOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetConversionEventsOk() (*[]string, bool)`

GetConversionEventsOk returns a tuple with the ConversionEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversionEvents

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetConversionEvents(v []string)`

SetConversionEvents sets ConversionEvents field to given value.


### GetCounted

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetCounted() GetMonthlyStatements200ResponseStatementsInnerCounted`

GetCounted returns the Counted field if non-nil, zero value otherwise.

### GetCountedOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetCountedOk() (*GetMonthlyStatements200ResponseStatementsInnerCounted, bool)`

GetCountedOk returns a tuple with the Counted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCounted

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetCounted(v GetMonthlyStatements200ResponseStatementsInnerCounted)`

SetCounted sets Counted field to given value.


### GetMeta

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMeta() GetMonthlyStatements200ResponseStatementsInnerMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaOk() (*GetMonthlyStatements200ResponseStatementsInnerMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMeta(v GetMonthlyStatements200ResponseStatementsInnerMeta)`

SetMeta sets Meta field to given value.


### SetMetaNil

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *GetMonthlyStatements200ResponseStatementsInner) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil
### GetMetaNote

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaNote() string`

GetMetaNote returns the MetaNote field if non-nil, zero value otherwise.

### GetMetaNoteOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaNoteOk() (*string, bool)`

GetMetaNoteOk returns a tuple with the MetaNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaNote

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaNote(v string)`

SetMetaNote sets MetaNote field to given value.


### SetMetaNoteNil

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaNoteNil(b bool)`

 SetMetaNoteNil sets the value for MetaNote to be an explicit nil

### UnsetMetaNote
`func (o *GetMonthlyStatements200ResponseStatementsInner) UnsetMetaNote()`

UnsetMetaNote ensures that no value is present for MetaNote, not even an explicit nil
### GetMetaBlankedAt

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaBlankedAt() string`

GetMetaBlankedAt returns the MetaBlankedAt field if non-nil, zero value otherwise.

### GetMetaBlankedAtOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaBlankedAtOk() (*string, bool)`

GetMetaBlankedAtOk returns a tuple with the MetaBlankedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaBlankedAt

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaBlankedAt(v string)`

SetMetaBlankedAt sets MetaBlankedAt field to given value.


### SetMetaBlankedAtNil

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaBlankedAtNil(b bool)`

 SetMetaBlankedAtNil sets the value for MetaBlankedAt to be an explicit nil

### UnsetMetaBlankedAt
`func (o *GetMonthlyStatements200ResponseStatementsInner) UnsetMetaBlankedAt()`

UnsetMetaBlankedAt ensures that no value is present for MetaBlankedAt, not even an explicit nil
### GetMetaBlankedReason

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaBlankedReason() string`

GetMetaBlankedReason returns the MetaBlankedReason field if non-nil, zero value otherwise.

### GetMetaBlankedReasonOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaBlankedReasonOk() (*string, bool)`

GetMetaBlankedReasonOk returns a tuple with the MetaBlankedReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaBlankedReason

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaBlankedReason(v string)`

SetMetaBlankedReason sets MetaBlankedReason field to given value.


### SetMetaBlankedReasonNil

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaBlankedReasonNil(b bool)`

 SetMetaBlankedReasonNil sets the value for MetaBlankedReason to be an explicit nil

### UnsetMetaBlankedReason
`func (o *GetMonthlyStatements200ResponseStatementsInner) UnsetMetaBlankedReason()`

UnsetMetaBlankedReason ensures that no value is present for MetaBlankedReason, not even an explicit nil
### GetCoverage

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetCoverage() GetMonthlyStatements200ResponseStatementsInnerCoverage`

GetCoverage returns the Coverage field if non-nil, zero value otherwise.

### GetCoverageOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetCoverageOk() (*GetMonthlyStatements200ResponseStatementsInnerCoverage, bool)`

GetCoverageOk returns a tuple with the Coverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverage

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetCoverage(v GetMonthlyStatements200ResponseStatementsInnerCoverage)`

SetCoverage sets Coverage field to given value.


### GetCountedHash

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetCountedHash() string`

GetCountedHash returns the CountedHash field if non-nil, zero value otherwise.

### GetCountedHashOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetCountedHashOk() (*string, bool)`

GetCountedHashOk returns a tuple with the CountedHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedHash

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetCountedHash(v string)`

SetCountedHash sets CountedHash field to given value.


### GetMetaHash

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaHash() string`

GetMetaHash returns the MetaHash field if non-nil, zero value otherwise.

### GetMetaHashOk

`func (o *GetMonthlyStatements200ResponseStatementsInner) GetMetaHashOk() (*string, bool)`

GetMetaHashOk returns a tuple with the MetaHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaHash

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaHash(v string)`

SetMetaHash sets MetaHash field to given value.


### SetMetaHashNil

`func (o *GetMonthlyStatements200ResponseStatementsInner) SetMetaHashNil(b bool)`

 SetMetaHashNil sets the value for MetaHash to be an explicit nil

### UnsetMetaHash
`func (o *GetMonthlyStatements200ResponseStatementsInner) UnsetMetaHash()`

UnsetMetaHash ensures that no value is present for MetaHash, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


