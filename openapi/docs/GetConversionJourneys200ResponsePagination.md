# GetConversionJourneys200ResponsePagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PerPage** | **int32** |  | 
**Total** | **int32** |  | 
**NextCursor** | **NullableString** |  | 

## Methods

### NewGetConversionJourneys200ResponsePagination

`func NewGetConversionJourneys200ResponsePagination(perPage int32, total int32, nextCursor NullableString, ) *GetConversionJourneys200ResponsePagination`

NewGetConversionJourneys200ResponsePagination instantiates a new GetConversionJourneys200ResponsePagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetConversionJourneys200ResponsePaginationWithDefaults

`func NewGetConversionJourneys200ResponsePaginationWithDefaults() *GetConversionJourneys200ResponsePagination`

NewGetConversionJourneys200ResponsePaginationWithDefaults instantiates a new GetConversionJourneys200ResponsePagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPerPage

`func (o *GetConversionJourneys200ResponsePagination) GetPerPage() int32`

GetPerPage returns the PerPage field if non-nil, zero value otherwise.

### GetPerPageOk

`func (o *GetConversionJourneys200ResponsePagination) GetPerPageOk() (*int32, bool)`

GetPerPageOk returns a tuple with the PerPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerPage

`func (o *GetConversionJourneys200ResponsePagination) SetPerPage(v int32)`

SetPerPage sets PerPage field to given value.


### GetTotal

`func (o *GetConversionJourneys200ResponsePagination) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *GetConversionJourneys200ResponsePagination) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *GetConversionJourneys200ResponsePagination) SetTotal(v int32)`

SetTotal sets Total field to given value.


### GetNextCursor

`func (o *GetConversionJourneys200ResponsePagination) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *GetConversionJourneys200ResponsePagination) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *GetConversionJourneys200ResponsePagination) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.


### SetNextCursorNil

`func (o *GetConversionJourneys200ResponsePagination) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *GetConversionJourneys200ResponsePagination) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


