# ActionProposalInputEvidenceInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SourceTool** | **string** | Evidence source name. staged-asset-manifest is the server-held manifest of a staged upload. Cite it with action_index set to the upload_asset action whose staged_asset_id and content_sha256 it matches. It is not a callable tool. | 
**FieldsUsed** | **[]string** |  | 
**ActionIndex** | Pointer to **int32** |  | [optional] 

## Methods

### NewActionProposalInputEvidenceInner

`func NewActionProposalInputEvidenceInner(sourceTool string, fieldsUsed []string, ) *ActionProposalInputEvidenceInner`

NewActionProposalInputEvidenceInner instantiates a new ActionProposalInputEvidenceInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionProposalInputEvidenceInnerWithDefaults

`func NewActionProposalInputEvidenceInnerWithDefaults() *ActionProposalInputEvidenceInner`

NewActionProposalInputEvidenceInnerWithDefaults instantiates a new ActionProposalInputEvidenceInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSourceTool

`func (o *ActionProposalInputEvidenceInner) GetSourceTool() string`

GetSourceTool returns the SourceTool field if non-nil, zero value otherwise.

### GetSourceToolOk

`func (o *ActionProposalInputEvidenceInner) GetSourceToolOk() (*string, bool)`

GetSourceToolOk returns a tuple with the SourceTool field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTool

`func (o *ActionProposalInputEvidenceInner) SetSourceTool(v string)`

SetSourceTool sets SourceTool field to given value.


### GetFieldsUsed

`func (o *ActionProposalInputEvidenceInner) GetFieldsUsed() []string`

GetFieldsUsed returns the FieldsUsed field if non-nil, zero value otherwise.

### GetFieldsUsedOk

`func (o *ActionProposalInputEvidenceInner) GetFieldsUsedOk() (*[]string, bool)`

GetFieldsUsedOk returns a tuple with the FieldsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFieldsUsed

`func (o *ActionProposalInputEvidenceInner) SetFieldsUsed(v []string)`

SetFieldsUsed sets FieldsUsed field to given value.


### GetActionIndex

`func (o *ActionProposalInputEvidenceInner) GetActionIndex() int32`

GetActionIndex returns the ActionIndex field if non-nil, zero value otherwise.

### GetActionIndexOk

`func (o *ActionProposalInputEvidenceInner) GetActionIndexOk() (*int32, bool)`

GetActionIndexOk returns a tuple with the ActionIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionIndex

`func (o *ActionProposalInputEvidenceInner) SetActionIndex(v int32)`

SetActionIndex sets ActionIndex field to given value.

### HasActionIndex

`func (o *ActionProposalInputEvidenceInner) HasActionIndex() bool`

HasActionIndex returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


