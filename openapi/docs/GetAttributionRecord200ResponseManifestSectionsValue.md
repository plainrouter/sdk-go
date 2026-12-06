# GetAttributionRecord200ResponseManifestSectionsValue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Timezone** | **string** | The time zone the section used for the range. | 
**Rows** | **map[string]int32** | Row counts by list name. | 
**Sha256** | **string** | SHA-256 of the section as compact JSON with object keys sorted, lists kept in order, slashes unescaped and non-ASCII characters escaped. | 
**Covers** | Pointer to [**NullableGetAttributionRecord200ResponseManifestSectionsValueCovers**](GetAttributionRecord200ResponseManifestSectionsValueCovers.md) |  | [optional] 

## Methods

### NewGetAttributionRecord200ResponseManifestSectionsValue

`func NewGetAttributionRecord200ResponseManifestSectionsValue(timezone string, rows map[string]int32, sha256 string, ) *GetAttributionRecord200ResponseManifestSectionsValue`

NewGetAttributionRecord200ResponseManifestSectionsValue instantiates a new GetAttributionRecord200ResponseManifestSectionsValue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAttributionRecord200ResponseManifestSectionsValueWithDefaults

`func NewGetAttributionRecord200ResponseManifestSectionsValueWithDefaults() *GetAttributionRecord200ResponseManifestSectionsValue`

NewGetAttributionRecord200ResponseManifestSectionsValueWithDefaults instantiates a new GetAttributionRecord200ResponseManifestSectionsValue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimezone

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetRows

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetRows() map[string]int32`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetRowsOk() (*map[string]int32, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) SetRows(v map[string]int32)`

SetRows sets Rows field to given value.


### GetSha256

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.


### GetCovers

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetCovers() GetAttributionRecord200ResponseManifestSectionsValueCovers`

GetCovers returns the Covers field if non-nil, zero value otherwise.

### GetCoversOk

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) GetCoversOk() (*GetAttributionRecord200ResponseManifestSectionsValueCovers, bool)`

GetCoversOk returns a tuple with the Covers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCovers

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) SetCovers(v GetAttributionRecord200ResponseManifestSectionsValueCovers)`

SetCovers sets Covers field to given value.

### HasCovers

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) HasCovers() bool`

HasCovers returns a boolean if a field has been set.

### SetCoversNil

`func (o *GetAttributionRecord200ResponseManifestSectionsValue) SetCoversNil(b bool)`

 SetCoversNil sets the value for Covers to be an explicit nil

### UnsetCovers
`func (o *GetAttributionRecord200ResponseManifestSectionsValue) UnsetCovers()`

UnsetCovers ensures that no value is present for Covers, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


