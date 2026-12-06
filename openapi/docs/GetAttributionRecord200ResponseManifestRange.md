# GetAttributionRecord200ResponseManifestRange

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**From** | **string** |  | 
**To** | **string** |  | 
**Timezone** | **string** |  | 
**FromUtc** | **time.Time** |  | 
**UntilUtc** | **time.Time** | The first instant after the range. | 

## Methods

### NewGetAttributionRecord200ResponseManifestRange

`func NewGetAttributionRecord200ResponseManifestRange(from string, to string, timezone string, fromUtc time.Time, untilUtc time.Time, ) *GetAttributionRecord200ResponseManifestRange`

NewGetAttributionRecord200ResponseManifestRange instantiates a new GetAttributionRecord200ResponseManifestRange object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAttributionRecord200ResponseManifestRangeWithDefaults

`func NewGetAttributionRecord200ResponseManifestRangeWithDefaults() *GetAttributionRecord200ResponseManifestRange`

NewGetAttributionRecord200ResponseManifestRangeWithDefaults instantiates a new GetAttributionRecord200ResponseManifestRange object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrom

`func (o *GetAttributionRecord200ResponseManifestRange) GetFrom() string`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *GetAttributionRecord200ResponseManifestRange) GetFromOk() (*string, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *GetAttributionRecord200ResponseManifestRange) SetFrom(v string)`

SetFrom sets From field to given value.


### GetTo

`func (o *GetAttributionRecord200ResponseManifestRange) GetTo() string`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *GetAttributionRecord200ResponseManifestRange) GetToOk() (*string, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *GetAttributionRecord200ResponseManifestRange) SetTo(v string)`

SetTo sets To field to given value.


### GetTimezone

`func (o *GetAttributionRecord200ResponseManifestRange) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GetAttributionRecord200ResponseManifestRange) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GetAttributionRecord200ResponseManifestRange) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.


### GetFromUtc

`func (o *GetAttributionRecord200ResponseManifestRange) GetFromUtc() time.Time`

GetFromUtc returns the FromUtc field if non-nil, zero value otherwise.

### GetFromUtcOk

`func (o *GetAttributionRecord200ResponseManifestRange) GetFromUtcOk() (*time.Time, bool)`

GetFromUtcOk returns a tuple with the FromUtc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromUtc

`func (o *GetAttributionRecord200ResponseManifestRange) SetFromUtc(v time.Time)`

SetFromUtc sets FromUtc field to given value.


### GetUntilUtc

`func (o *GetAttributionRecord200ResponseManifestRange) GetUntilUtc() time.Time`

GetUntilUtc returns the UntilUtc field if non-nil, zero value otherwise.

### GetUntilUtcOk

`func (o *GetAttributionRecord200ResponseManifestRange) GetUntilUtcOk() (*time.Time, bool)`

GetUntilUtcOk returns a tuple with the UntilUtc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUntilUtc

`func (o *GetAttributionRecord200ResponseManifestRange) SetUntilUtc(v time.Time)`

SetUntilUtc sets UntilUtc field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


