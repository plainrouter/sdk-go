# GetMonthlyStatements200ResponseStatementsInnerCoverage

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
**CountedRecord** | [**GetMonthlyStatements200ResponseStatementsInnerCoverageCountedRecord**](GetMonthlyStatements200ResponseStatementsInnerCoverageCountedRecord.md) |  | 

## Methods

### NewGetMonthlyStatements200ResponseStatementsInnerCoverage

`func NewGetMonthlyStatements200ResponseStatementsInnerCoverage(keptFrom string, timezone string, recordStarts GetInventoryMetrics200ResponseCoverageRecordStarts, meta NullableGetInventoryMetrics200ResponseCoverageMeta, metaReason NullableString, notRecorded []string, note string, countedRecord GetMonthlyStatements200ResponseStatementsInnerCoverageCountedRecord, ) *GetMonthlyStatements200ResponseStatementsInnerCoverage`

NewGetMonthlyStatements200ResponseStatementsInnerCoverage instantiates a new GetMonthlyStatements200ResponseStatementsInnerCoverage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMonthlyStatements200ResponseStatementsInnerCoverageWithDefaults

`func NewGetMonthlyStatements200ResponseStatementsInnerCoverageWithDefaults() *GetMonthlyStatements200ResponseStatementsInnerCoverage`

NewGetMonthlyStatements200ResponseStatementsInnerCoverageWithDefaults instantiates a new GetMonthlyStatements200ResponseStatementsInnerCoverage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKeptFrom

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetKeptFrom() string`

GetKeptFrom returns the KeptFrom field if non-nil, zero value otherwise.

### GetKeptFromOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetKeptFromOk() (*string, bool)`

GetKeptFromOk returns a tuple with the KeptFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeptFrom

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetKeptFrom(v string)`

SetKeptFrom sets KeptFrom field to given value.


### GetTimezone

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetRecordStarts

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetRecordStarts() GetInventoryMetrics200ResponseCoverageRecordStarts`

GetRecordStarts returns the RecordStarts field if non-nil, zero value otherwise.

### GetRecordStartsOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetRecordStartsOk() (*GetInventoryMetrics200ResponseCoverageRecordStarts, bool)`

GetRecordStartsOk returns a tuple with the RecordStarts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecordStarts

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetRecordStarts(v GetInventoryMetrics200ResponseCoverageRecordStarts)`

SetRecordStarts sets RecordStarts field to given value.


### GetMeta

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetMeta() GetInventoryMetrics200ResponseCoverageMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetMetaOk() (*GetInventoryMetrics200ResponseCoverageMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetMeta(v GetInventoryMetrics200ResponseCoverageMeta)`

SetMeta sets Meta field to given value.


### SetMetaNil

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetMetaNil(b bool)`

 SetMetaNil sets the value for Meta to be an explicit nil

### UnsetMeta
`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) UnsetMeta()`

UnsetMeta ensures that no value is present for Meta, not even an explicit nil
### GetMetaReason

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetMetaReason() string`

GetMetaReason returns the MetaReason field if non-nil, zero value otherwise.

### GetMetaReasonOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetMetaReasonOk() (*string, bool)`

GetMetaReasonOk returns a tuple with the MetaReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetaReason

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetMetaReason(v string)`

SetMetaReason sets MetaReason field to given value.


### SetMetaReasonNil

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetMetaReasonNil(b bool)`

 SetMetaReasonNil sets the value for MetaReason to be an explicit nil

### UnsetMetaReason
`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) UnsetMetaReason()`

UnsetMetaReason ensures that no value is present for MetaReason, not even an explicit nil
### GetNotRecorded

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetNotRecorded() []string`

GetNotRecorded returns the NotRecorded field if non-nil, zero value otherwise.

### GetNotRecordedOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetNotRecordedOk() (*[]string, bool)`

GetNotRecordedOk returns a tuple with the NotRecorded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotRecorded

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetNotRecorded(v []string)`

SetNotRecorded sets NotRecorded field to given value.


### GetNote

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetNote(v string)`

SetNote sets Note field to given value.


### GetCountedRecord

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetCountedRecord() GetMonthlyStatements200ResponseStatementsInnerCoverageCountedRecord`

GetCountedRecord returns the CountedRecord field if non-nil, zero value otherwise.

### GetCountedRecordOk

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) GetCountedRecordOk() (*GetMonthlyStatements200ResponseStatementsInnerCoverageCountedRecord, bool)`

GetCountedRecordOk returns a tuple with the CountedRecord field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountedRecord

`func (o *GetMonthlyStatements200ResponseStatementsInnerCoverage) SetCountedRecord(v GetMonthlyStatements200ResponseStatementsInnerCoverageCountedRecord)`

SetCountedRecord sets CountedRecord field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


