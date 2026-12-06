# CreativeUrlImportReadImportCreative

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Fingerprint** | **string** |  | 
**Type** | **string** |  | 
**MimeType** | **string** |  | 
**ByteSize** | **int32** |  | 
**Width** | **NullableInt32** |  | 
**Height** | **NullableInt32** |  | 
**AspectRatio** | **NullableFloat32** |  | 
**DurationMs** | **NullableInt32** |  | 
**OriginalFilename** | Pointer to **NullableString** |  | [optional] 
**SourceRef** | **NullableString** |  | 
**Tags** | [**LaunchCreativesIndex200ResponseCreativesDataInnerTags**](LaunchCreativesIndex200ResponseCreativesDataInnerTags.md) |  | 
**Status** | **string** |  | 
**CreatedAt** | **NullableString** |  | 
**UpdatedAt** | **NullableString** |  | 

## Methods

### NewCreativeUrlImportReadImportCreative

`func NewCreativeUrlImportReadImportCreative(id string, fingerprint string, type_ string, mimeType string, byteSize int32, width NullableInt32, height NullableInt32, aspectRatio NullableFloat32, durationMs NullableInt32, sourceRef NullableString, tags LaunchCreativesIndex200ResponseCreativesDataInnerTags, status string, createdAt NullableString, updatedAt NullableString, ) *CreativeUrlImportReadImportCreative`

NewCreativeUrlImportReadImportCreative instantiates a new CreativeUrlImportReadImportCreative object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreativeUrlImportReadImportCreativeWithDefaults

`func NewCreativeUrlImportReadImportCreativeWithDefaults() *CreativeUrlImportReadImportCreative`

NewCreativeUrlImportReadImportCreativeWithDefaults instantiates a new CreativeUrlImportReadImportCreative object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CreativeUrlImportReadImportCreative) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CreativeUrlImportReadImportCreative) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CreativeUrlImportReadImportCreative) SetId(v string)`

SetId sets Id field to given value.


### GetFingerprint

`func (o *CreativeUrlImportReadImportCreative) GetFingerprint() string`

GetFingerprint returns the Fingerprint field if non-nil, zero value otherwise.

### GetFingerprintOk

`func (o *CreativeUrlImportReadImportCreative) GetFingerprintOk() (*string, bool)`

GetFingerprintOk returns a tuple with the Fingerprint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFingerprint

`func (o *CreativeUrlImportReadImportCreative) SetFingerprint(v string)`

SetFingerprint sets Fingerprint field to given value.


### GetType

`func (o *CreativeUrlImportReadImportCreative) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CreativeUrlImportReadImportCreative) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CreativeUrlImportReadImportCreative) SetType(v string)`

SetType sets Type field to given value.


### GetMimeType

`func (o *CreativeUrlImportReadImportCreative) GetMimeType() string`

GetMimeType returns the MimeType field if non-nil, zero value otherwise.

### GetMimeTypeOk

`func (o *CreativeUrlImportReadImportCreative) GetMimeTypeOk() (*string, bool)`

GetMimeTypeOk returns a tuple with the MimeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMimeType

`func (o *CreativeUrlImportReadImportCreative) SetMimeType(v string)`

SetMimeType sets MimeType field to given value.


### GetByteSize

`func (o *CreativeUrlImportReadImportCreative) GetByteSize() int32`

GetByteSize returns the ByteSize field if non-nil, zero value otherwise.

### GetByteSizeOk

`func (o *CreativeUrlImportReadImportCreative) GetByteSizeOk() (*int32, bool)`

GetByteSizeOk returns a tuple with the ByteSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetByteSize

`func (o *CreativeUrlImportReadImportCreative) SetByteSize(v int32)`

SetByteSize sets ByteSize field to given value.


### GetWidth

`func (o *CreativeUrlImportReadImportCreative) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *CreativeUrlImportReadImportCreative) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *CreativeUrlImportReadImportCreative) SetWidth(v int32)`

SetWidth sets Width field to given value.


### SetWidthNil

`func (o *CreativeUrlImportReadImportCreative) SetWidthNil(b bool)`

 SetWidthNil sets the value for Width to be an explicit nil

### UnsetWidth
`func (o *CreativeUrlImportReadImportCreative) UnsetWidth()`

UnsetWidth ensures that no value is present for Width, not even an explicit nil
### GetHeight

`func (o *CreativeUrlImportReadImportCreative) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *CreativeUrlImportReadImportCreative) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *CreativeUrlImportReadImportCreative) SetHeight(v int32)`

SetHeight sets Height field to given value.


### SetHeightNil

`func (o *CreativeUrlImportReadImportCreative) SetHeightNil(b bool)`

 SetHeightNil sets the value for Height to be an explicit nil

### UnsetHeight
`func (o *CreativeUrlImportReadImportCreative) UnsetHeight()`

UnsetHeight ensures that no value is present for Height, not even an explicit nil
### GetAspectRatio

`func (o *CreativeUrlImportReadImportCreative) GetAspectRatio() float32`

GetAspectRatio returns the AspectRatio field if non-nil, zero value otherwise.

### GetAspectRatioOk

`func (o *CreativeUrlImportReadImportCreative) GetAspectRatioOk() (*float32, bool)`

GetAspectRatioOk returns a tuple with the AspectRatio field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAspectRatio

`func (o *CreativeUrlImportReadImportCreative) SetAspectRatio(v float32)`

SetAspectRatio sets AspectRatio field to given value.


### SetAspectRatioNil

`func (o *CreativeUrlImportReadImportCreative) SetAspectRatioNil(b bool)`

 SetAspectRatioNil sets the value for AspectRatio to be an explicit nil

### UnsetAspectRatio
`func (o *CreativeUrlImportReadImportCreative) UnsetAspectRatio()`

UnsetAspectRatio ensures that no value is present for AspectRatio, not even an explicit nil
### GetDurationMs

`func (o *CreativeUrlImportReadImportCreative) GetDurationMs() int32`

GetDurationMs returns the DurationMs field if non-nil, zero value otherwise.

### GetDurationMsOk

`func (o *CreativeUrlImportReadImportCreative) GetDurationMsOk() (*int32, bool)`

GetDurationMsOk returns a tuple with the DurationMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationMs

`func (o *CreativeUrlImportReadImportCreative) SetDurationMs(v int32)`

SetDurationMs sets DurationMs field to given value.


### SetDurationMsNil

`func (o *CreativeUrlImportReadImportCreative) SetDurationMsNil(b bool)`

 SetDurationMsNil sets the value for DurationMs to be an explicit nil

### UnsetDurationMs
`func (o *CreativeUrlImportReadImportCreative) UnsetDurationMs()`

UnsetDurationMs ensures that no value is present for DurationMs, not even an explicit nil
### GetOriginalFilename

`func (o *CreativeUrlImportReadImportCreative) GetOriginalFilename() string`

GetOriginalFilename returns the OriginalFilename field if non-nil, zero value otherwise.

### GetOriginalFilenameOk

`func (o *CreativeUrlImportReadImportCreative) GetOriginalFilenameOk() (*string, bool)`

GetOriginalFilenameOk returns a tuple with the OriginalFilename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalFilename

`func (o *CreativeUrlImportReadImportCreative) SetOriginalFilename(v string)`

SetOriginalFilename sets OriginalFilename field to given value.

### HasOriginalFilename

`func (o *CreativeUrlImportReadImportCreative) HasOriginalFilename() bool`

HasOriginalFilename returns a boolean if a field has been set.

### SetOriginalFilenameNil

`func (o *CreativeUrlImportReadImportCreative) SetOriginalFilenameNil(b bool)`

 SetOriginalFilenameNil sets the value for OriginalFilename to be an explicit nil

### UnsetOriginalFilename
`func (o *CreativeUrlImportReadImportCreative) UnsetOriginalFilename()`

UnsetOriginalFilename ensures that no value is present for OriginalFilename, not even an explicit nil
### GetSourceRef

`func (o *CreativeUrlImportReadImportCreative) GetSourceRef() string`

GetSourceRef returns the SourceRef field if non-nil, zero value otherwise.

### GetSourceRefOk

`func (o *CreativeUrlImportReadImportCreative) GetSourceRefOk() (*string, bool)`

GetSourceRefOk returns a tuple with the SourceRef field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceRef

`func (o *CreativeUrlImportReadImportCreative) SetSourceRef(v string)`

SetSourceRef sets SourceRef field to given value.


### SetSourceRefNil

`func (o *CreativeUrlImportReadImportCreative) SetSourceRefNil(b bool)`

 SetSourceRefNil sets the value for SourceRef to be an explicit nil

### UnsetSourceRef
`func (o *CreativeUrlImportReadImportCreative) UnsetSourceRef()`

UnsetSourceRef ensures that no value is present for SourceRef, not even an explicit nil
### GetTags

`func (o *CreativeUrlImportReadImportCreative) GetTags() LaunchCreativesIndex200ResponseCreativesDataInnerTags`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CreativeUrlImportReadImportCreative) GetTagsOk() (*LaunchCreativesIndex200ResponseCreativesDataInnerTags, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CreativeUrlImportReadImportCreative) SetTags(v LaunchCreativesIndex200ResponseCreativesDataInnerTags)`

SetTags sets Tags field to given value.


### GetStatus

`func (o *CreativeUrlImportReadImportCreative) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CreativeUrlImportReadImportCreative) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CreativeUrlImportReadImportCreative) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetCreatedAt

`func (o *CreativeUrlImportReadImportCreative) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *CreativeUrlImportReadImportCreative) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *CreativeUrlImportReadImportCreative) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### SetCreatedAtNil

`func (o *CreativeUrlImportReadImportCreative) SetCreatedAtNil(b bool)`

 SetCreatedAtNil sets the value for CreatedAt to be an explicit nil

### UnsetCreatedAt
`func (o *CreativeUrlImportReadImportCreative) UnsetCreatedAt()`

UnsetCreatedAt ensures that no value is present for CreatedAt, not even an explicit nil
### GetUpdatedAt

`func (o *CreativeUrlImportReadImportCreative) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *CreativeUrlImportReadImportCreative) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *CreativeUrlImportReadImportCreative) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### SetUpdatedAtNil

`func (o *CreativeUrlImportReadImportCreative) SetUpdatedAtNil(b bool)`

 SetUpdatedAtNil sets the value for UpdatedAt to be an explicit nil

### UnsetUpdatedAt
`func (o *CreativeUrlImportReadImportCreative) UnsetUpdatedAt()`

UnsetUpdatedAt ensures that no value is present for UpdatedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


