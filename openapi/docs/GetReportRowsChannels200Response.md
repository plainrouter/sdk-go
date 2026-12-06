# GetReportRowsChannels200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Table** | **string** |  | 
**GeneratedAt** | **string** | When these rows were read. A repeat read within the cache time can return the same rows until new data lands. | 
**Rows** | [**[]GetReportRowsChannels200ResponseRowsInner**](GetReportRowsChannels200ResponseRowsInner.md) |  | 

## Methods

### NewGetReportRowsChannels200Response

`func NewGetReportRowsChannels200Response(table string, generatedAt string, rows []GetReportRowsChannels200ResponseRowsInner, ) *GetReportRowsChannels200Response`

NewGetReportRowsChannels200Response instantiates a new GetReportRowsChannels200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetReportRowsChannels200ResponseWithDefaults

`func NewGetReportRowsChannels200ResponseWithDefaults() *GetReportRowsChannels200Response`

NewGetReportRowsChannels200ResponseWithDefaults instantiates a new GetReportRowsChannels200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTable

`func (o *GetReportRowsChannels200Response) GetTable() string`

GetTable returns the Table field if non-nil, zero value otherwise.

### GetTableOk

`func (o *GetReportRowsChannels200Response) GetTableOk() (*string, bool)`

GetTableOk returns a tuple with the Table field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTable

`func (o *GetReportRowsChannels200Response) SetTable(v string)`

SetTable sets Table field to given value.


### GetGeneratedAt

`func (o *GetReportRowsChannels200Response) GetGeneratedAt() string`

GetGeneratedAt returns the GeneratedAt field if non-nil, zero value otherwise.

### GetGeneratedAtOk

`func (o *GetReportRowsChannels200Response) GetGeneratedAtOk() (*string, bool)`

GetGeneratedAtOk returns a tuple with the GeneratedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratedAt

`func (o *GetReportRowsChannels200Response) SetGeneratedAt(v string)`

SetGeneratedAt sets GeneratedAt field to given value.


### GetRows

`func (o *GetReportRowsChannels200Response) GetRows() []GetReportRowsChannels200ResponseRowsInner`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *GetReportRowsChannels200Response) GetRowsOk() (*[]GetReportRowsChannels200ResponseRowsInner, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *GetReportRowsChannels200Response) SetRows(v []GetReportRowsChannels200ResponseRowsInner)`

SetRows sets Rows field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


