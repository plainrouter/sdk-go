# GetReportRowsArrivalsWindow200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Table** | **string** |  | 
**GeneratedAt** | **string** | When these rows were read. A repeat read within the cache time can return the same rows until new data lands. | 
**Rows** | [**[]GetReportRowsArrivalsWindow200ResponseRowsInner**](GetReportRowsArrivalsWindow200ResponseRowsInner.md) |  | 

## Methods

### NewGetReportRowsArrivalsWindow200Response

`func NewGetReportRowsArrivalsWindow200Response(table string, generatedAt string, rows []GetReportRowsArrivalsWindow200ResponseRowsInner, ) *GetReportRowsArrivalsWindow200Response`

NewGetReportRowsArrivalsWindow200Response instantiates a new GetReportRowsArrivalsWindow200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetReportRowsArrivalsWindow200ResponseWithDefaults

`func NewGetReportRowsArrivalsWindow200ResponseWithDefaults() *GetReportRowsArrivalsWindow200Response`

NewGetReportRowsArrivalsWindow200ResponseWithDefaults instantiates a new GetReportRowsArrivalsWindow200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTable

`func (o *GetReportRowsArrivalsWindow200Response) GetTable() string`

GetTable returns the Table field if non-nil, zero value otherwise.

### GetTableOk

`func (o *GetReportRowsArrivalsWindow200Response) GetTableOk() (*string, bool)`

GetTableOk returns a tuple with the Table field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTable

`func (o *GetReportRowsArrivalsWindow200Response) SetTable(v string)`

SetTable sets Table field to given value.


### GetGeneratedAt

`func (o *GetReportRowsArrivalsWindow200Response) GetGeneratedAt() string`

GetGeneratedAt returns the GeneratedAt field if non-nil, zero value otherwise.

### GetGeneratedAtOk

`func (o *GetReportRowsArrivalsWindow200Response) GetGeneratedAtOk() (*string, bool)`

GetGeneratedAtOk returns a tuple with the GeneratedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratedAt

`func (o *GetReportRowsArrivalsWindow200Response) SetGeneratedAt(v string)`

SetGeneratedAt sets GeneratedAt field to given value.


### GetRows

`func (o *GetReportRowsArrivalsWindow200Response) GetRows() []GetReportRowsArrivalsWindow200ResponseRowsInner`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *GetReportRowsArrivalsWindow200Response) GetRowsOk() (*[]GetReportRowsArrivalsWindow200ResponseRowsInner, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *GetReportRowsArrivalsWindow200Response) SetRows(v []GetReportRowsArrivalsWindow200ResponseRowsInner)`

SetRows sets Rows field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


