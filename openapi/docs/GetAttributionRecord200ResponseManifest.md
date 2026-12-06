# GetAttributionRecord200ResponseManifest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Document** | **string** |  | 
**Version** | **int32** |  | 
**GeneratedAt** | **time.Time** |  | 
**WorkspaceId** | **int32** |  | 
**Range** | [**GetAttributionRecord200ResponseManifestRange**](GetAttributionRecord200ResponseManifestRange.md) |  | 
**Basis** | **string** | One sentence on what the sections are and how counted and Meta lines differ. | 
**Hash** | **string** | How each sha256 is computed, so a reader of the file can check it. | 
**Sections** | [**map[string]GetAttributionRecord200ResponseManifestSectionsValue**](GetAttributionRecord200ResponseManifestSectionsValue.md) | One entry for each section that follows, in file order. | 

## Methods

### NewGetAttributionRecord200ResponseManifest

`func NewGetAttributionRecord200ResponseManifest(document string, version int32, generatedAt time.Time, workspaceId int32, range_ GetAttributionRecord200ResponseManifestRange, basis string, hash string, sections map[string]GetAttributionRecord200ResponseManifestSectionsValue, ) *GetAttributionRecord200ResponseManifest`

NewGetAttributionRecord200ResponseManifest instantiates a new GetAttributionRecord200ResponseManifest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAttributionRecord200ResponseManifestWithDefaults

`func NewGetAttributionRecord200ResponseManifestWithDefaults() *GetAttributionRecord200ResponseManifest`

NewGetAttributionRecord200ResponseManifestWithDefaults instantiates a new GetAttributionRecord200ResponseManifest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDocument

`func (o *GetAttributionRecord200ResponseManifest) GetDocument() string`

GetDocument returns the Document field if non-nil, zero value otherwise.

### GetDocumentOk

`func (o *GetAttributionRecord200ResponseManifest) GetDocumentOk() (*string, bool)`

GetDocumentOk returns a tuple with the Document field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocument

`func (o *GetAttributionRecord200ResponseManifest) SetDocument(v string)`

SetDocument sets Document field to given value.


### GetVersion

`func (o *GetAttributionRecord200ResponseManifest) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetAttributionRecord200ResponseManifest) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetAttributionRecord200ResponseManifest) SetVersion(v int32)`

SetVersion sets Version field to given value.


### GetGeneratedAt

`func (o *GetAttributionRecord200ResponseManifest) GetGeneratedAt() time.Time`

GetGeneratedAt returns the GeneratedAt field if non-nil, zero value otherwise.

### GetGeneratedAtOk

`func (o *GetAttributionRecord200ResponseManifest) GetGeneratedAtOk() (*time.Time, bool)`

GetGeneratedAtOk returns a tuple with the GeneratedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratedAt

`func (o *GetAttributionRecord200ResponseManifest) SetGeneratedAt(v time.Time)`

SetGeneratedAt sets GeneratedAt field to given value.


### GetWorkspaceId

`func (o *GetAttributionRecord200ResponseManifest) GetWorkspaceId() int32`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *GetAttributionRecord200ResponseManifest) GetWorkspaceIdOk() (*int32, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *GetAttributionRecord200ResponseManifest) SetWorkspaceId(v int32)`

SetWorkspaceId sets WorkspaceId field to given value.


### GetRange

`func (o *GetAttributionRecord200ResponseManifest) GetRange() GetAttributionRecord200ResponseManifestRange`

GetRange returns the Range field if non-nil, zero value otherwise.

### GetRangeOk

`func (o *GetAttributionRecord200ResponseManifest) GetRangeOk() (*GetAttributionRecord200ResponseManifestRange, bool)`

GetRangeOk returns a tuple with the Range field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRange

`func (o *GetAttributionRecord200ResponseManifest) SetRange(v GetAttributionRecord200ResponseManifestRange)`

SetRange sets Range field to given value.


### GetBasis

`func (o *GetAttributionRecord200ResponseManifest) GetBasis() string`

GetBasis returns the Basis field if non-nil, zero value otherwise.

### GetBasisOk

`func (o *GetAttributionRecord200ResponseManifest) GetBasisOk() (*string, bool)`

GetBasisOk returns a tuple with the Basis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasis

`func (o *GetAttributionRecord200ResponseManifest) SetBasis(v string)`

SetBasis sets Basis field to given value.


### GetHash

`func (o *GetAttributionRecord200ResponseManifest) GetHash() string`

GetHash returns the Hash field if non-nil, zero value otherwise.

### GetHashOk

`func (o *GetAttributionRecord200ResponseManifest) GetHashOk() (*string, bool)`

GetHashOk returns a tuple with the Hash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHash

`func (o *GetAttributionRecord200ResponseManifest) SetHash(v string)`

SetHash sets Hash field to given value.


### GetSections

`func (o *GetAttributionRecord200ResponseManifest) GetSections() map[string]GetAttributionRecord200ResponseManifestSectionsValue`

GetSections returns the Sections field if non-nil, zero value otherwise.

### GetSectionsOk

`func (o *GetAttributionRecord200ResponseManifest) GetSectionsOk() (*map[string]GetAttributionRecord200ResponseManifestSectionsValue, bool)`

GetSectionsOk returns a tuple with the Sections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSections

`func (o *GetAttributionRecord200ResponseManifest) SetSections(v map[string]GetAttributionRecord200ResponseManifestSectionsValue)`

SetSections sets Sections field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


