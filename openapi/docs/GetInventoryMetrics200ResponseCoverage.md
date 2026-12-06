# GetInventoryMetrics200ResponseCoverage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**KeptFrom** | **string** |  | 
**Timezone** | **string** |  | 
**RecordStarts** | [**GetInventoryMetrics200ResponseCoverageRecordStarts**](GetInventoryMetrics200ResponseCoverageRecordStarts.md) |  | 
**Meta** | [**NullableGetInventoryMetrics200ResponseCoverageMeta**](GetInventoryMetrics200ResponseCoverageMeta.md) |  | 
**MetaReason** | **NullableString** |  | 
**NotRecorded** | **[]string** |  | 
**Note** | **string** |  | 

## Methods

### NewGetInventoryMetrics200ResponseCoverage

`func NewGetInventoryMetrics200ResponseCoverage(keptFrom string, timezone string, recordStarts GetInventoryMetrics200ResponseCoverageRecordStarts, meta NullableGetInventoryMetrics200ResponseCoverageMeta, metaReason NullableString, notRecorded []string, note string, ) *GetInventoryMetrics200ResponseCoverage`

NewGetInventoryMetrics200ResponseCoverage instantiates a new GetInventoryMetrics200ResponseCoverage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInventoryMetrics200ResponseCoverageWithDefaults

`func NewGetInventoryMetrics200ResponseCoverageWithDefaults() *GetInventoryMetrics200ResponseCoverage`

NewGetInventoryMetrics200ResponseCoverageWithDefaults instantiates a new GetInventoryMetrics200ResponseCoverage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeptFrom

`func (o *GetInventoryMetrics200ResponseCoverage) GetKeptFrom() string`

GetKeptFrom returns the KeptFrom field if non-nil, zero value otherwise.

### GetKeptFromOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetKeptFromOk() (*string, bool)`

GetKeptFromOk returns a tuple with the KeptFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeptFrom

`func (o *GetInventoryMetrics200ResponseCoverage) SetKeptFrom(v string)`

SetKeptFrom sets KeptFrom field to given value.


### GetTimezone

`func (o *GetInventoryMetrics200ResponseCoverage) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetInventoryMetrics200ResponseCoverage) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetRecordStarts

`func (o *GetInventoryMetrics200ResponseCoverage) GetRecordStarts() GetInventoryMetrics200ResponseCoverageRecordStarts`

GetRecordStarts returns the RecordStarts field if non-nil, zero value otherwise.

### GetRecordStartsOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetRecordStartsOk() (*GetInventoryMetrics200ResponseCoverageRecordStarts, bool)`

GetRecordStartsOk returns a tuple with the RecordStarts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordStarts

`func (o *GetInventoryMetrics200ResponseCoverage) SetRecordStarts(v GetInventoryMetrics200ResponseCoverageRecordStarts)`

SetRecordStarts sets RecordStarts field to given value.


### GetMeta

`func (o *GetInventoryMetrics200ResponseCoverage) GetMeta() GetInventoryMetrics200ResponseCoverageMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetMetaOk() (*GetInventoryMetrics200ResponseCoverageMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetInventoryMetrics200ResponseCoverage) SetMeta(v GetInventoryMetrics200ResponseCoverageMeta)`

SetMeta sets Meta field to given value.


### SetMetaNil

`func (o *GetInventoryMetrics200ResponseCoverage) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *GetInventoryMetrics200ResponseCoverage) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil
### GetMetaReason

`func (o *GetInventoryMetrics200ResponseCoverage) GetMetaReason() string`

GetMetaReason returns the MetaReason field if non-nil, zero value otherwise.

### GetMetaReasonOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetMetaReasonOk() (*string, bool)`

GetMetaReasonOk returns a tuple with the MetaReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaReason

`func (o *GetInventoryMetrics200ResponseCoverage) SetMetaReason(v string)`

SetMetaReason sets MetaReason field to given value.


### SetMetaReasonNil

`func (o *GetInventoryMetrics200ResponseCoverage) SetMetaReasonNil(b bool)`

 SetMetaReasonNil sets the value for MetaReason to be an explicit nil

### UnsetMetaReason
`func (o *GetInventoryMetrics200ResponseCoverage) UnsetMetaReason()`

UnsetMetaReason ensures that no value is present for MetaReason, not even an explicit nil
### GetNotRecorded

`func (o *GetInventoryMetrics200ResponseCoverage) GetNotRecorded() []string`

GetNotRecorded returns the NotRecorded field if non-nil, zero value otherwise.

### GetNotRecordedOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetNotRecordedOk() (*[]string, bool)`

GetNotRecordedOk returns a tuple with the NotRecorded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotRecorded

`func (o *GetInventoryMetrics200ResponseCoverage) SetNotRecorded(v []string)`

SetNotRecorded sets NotRecorded field to given value.


### GetNote

`func (o *GetInventoryMetrics200ResponseCoverage) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *GetInventoryMetrics200ResponseCoverage) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *GetInventoryMetrics200ResponseCoverage) SetNote(v string)`

SetNote sets Note field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


