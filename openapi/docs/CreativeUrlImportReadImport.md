# CreativeUrlImportReadImport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Status** | **string** | pending while the download is queued or running, then done or failed. A finished import does not change again. | 
**Outcome** | **NullableString** | Set when status is done: created for a new creative, duplicate when the workspace already held the same bytes. | 
**Creative** | [**NullableCreativeUrlImportReadImportCreative**](CreativeUrlImportReadImportCreative.md) |  | 
**Error** | [**NullableCreativeUrlImportReadImportError**](CreativeUrlImportReadImportError.md) |  | 
**CreatedAt** | **NullableString** |  | 
**UpdatedAt** | **NullableString** |  | 

## Methods

### NewCreativeUrlImportReadImport

`func NewCreativeUrlImportReadImport(id string, status string, outcome NullableString, creative NullableCreativeUrlImportReadImportCreative, error_ NullableCreativeUrlImportReadImportError, createdAt NullableString, updatedAt NullableString, ) *CreativeUrlImportReadImport`

NewCreativeUrlImportReadImport instantiates a new CreativeUrlImportReadImport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreativeUrlImportReadImportWithDefaults

`func NewCreativeUrlImportReadImportWithDefaults() *CreativeUrlImportReadImport`

NewCreativeUrlImportReadImportWithDefaults instantiates a new CreativeUrlImportReadImport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreativeUrlImportReadImport) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreativeUrlImportReadImport) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreativeUrlImportReadImport) SetId(v string)`

SetId sets Id field to given value.


### GetStatus

`func (o *CreativeUrlImportReadImport) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreativeUrlImportReadImport) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreativeUrlImportReadImport) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetOutcome

`func (o *CreativeUrlImportReadImport) GetOutcome() string`

GetOutcome returns the Outcome field if non-nil, zero value otherwise.

### GetOutcomeOk

`func (o *CreativeUrlImportReadImport) GetOutcomeOk() (*string, bool)`

GetOutcomeOk returns a tuple with the Outcome field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutcome

`func (o *CreativeUrlImportReadImport) SetOutcome(v string)`

SetOutcome sets Outcome field to given value.


### SetOutcomeNil

`func (o *CreativeUrlImportReadImport) SetOutcomeNil(b bool)`

 SetOutcomeNil sets the value for Outcome to be an explicit nil

### UnsetOutcome
`func (o *CreativeUrlImportReadImport) UnsetOutcome()`

UnsetOutcome ensures that no value is present for Outcome, not even an explicit nil
### GetCreative

`func (o *CreativeUrlImportReadImport) GetCreative() CreativeUrlImportReadImportCreative`

GetCreative returns the Creative field if non-nil, zero value otherwise.

### GetCreativeOk

`func (o *CreativeUrlImportReadImport) GetCreativeOk() (*CreativeUrlImportReadImportCreative, bool)`

GetCreativeOk returns a tuple with the Creative field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreative

`func (o *CreativeUrlImportReadImport) SetCreative(v CreativeUrlImportReadImportCreative)`

SetCreative sets Creative field to given value.


### SetCreativeNil

`func (o *CreativeUrlImportReadImport) SetCreativeNil(b bool)`

 SetCreativeNil sets the value for Creative to be an explicit nil

### UnsetCreative
`func (o *CreativeUrlImportReadImport) UnsetCreative()`

UnsetCreative ensures that no value is present for Creative, not even an explicit nil
### GetError

`func (o *CreativeUrlImportReadImport) GetError() CreativeUrlImportReadImportError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CreativeUrlImportReadImport) GetErrorOk() (*CreativeUrlImportReadImportError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CreativeUrlImportReadImport) SetError(v CreativeUrlImportReadImportError)`

SetError sets Error field to given value.


### SetErrorNil

`func (o *CreativeUrlImportReadImport) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CreativeUrlImportReadImport) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetCreatedAt

`func (o *CreativeUrlImportReadImport) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *CreativeUrlImportReadImport) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *CreativeUrlImportReadImport) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### SetCreatedAtNil

`func (o *CreativeUrlImportReadImport) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *CreativeUrlImportReadImport) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetUpdatedAt

`func (o *CreativeUrlImportReadImport) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CreativeUrlImportReadImport) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CreativeUrlImportReadImport) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### SetUpdatedAtNil

`func (o *CreativeUrlImportReadImport) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *CreativeUrlImportReadImport) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


