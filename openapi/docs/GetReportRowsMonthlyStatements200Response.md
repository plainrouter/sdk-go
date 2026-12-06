# GetReportRowsMonthlyStatements200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Table** | **string** |  | 
**GeneratedAt** | **string** | When these rows were read. A repeat read within the cache time can return the same rows until new data lands. | 
**HasMore** | **bool** |  | 
**Rows** | [**[]GetReportRowsMonthlyStatements200ResponseRowsInner**](GetReportRowsMonthlyStatements200ResponseRowsInner.md) |  | 

## Methods

### NewGetReportRowsMonthlyStatements200Response

`func NewGetReportRowsMonthlyStatements200Response(table string, generatedAt string, hasMore bool, rows []GetReportRowsMonthlyStatements200ResponseRowsInner, ) *GetReportRowsMonthlyStatements200Response`

NewGetReportRowsMonthlyStatements200Response instantiates a new GetReportRowsMonthlyStatements200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetReportRowsMonthlyStatements200ResponseWithDefaults

`func NewGetReportRowsMonthlyStatements200ResponseWithDefaults() *GetReportRowsMonthlyStatements200Response`

NewGetReportRowsMonthlyStatements200ResponseWithDefaults instantiates a new GetReportRowsMonthlyStatements200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTable

`func (o *GetReportRowsMonthlyStatements200Response) GetTable() string`

GetTable returns the Table field if non-nil, zero value otherwise.

### GetTableOk

`func (o *GetReportRowsMonthlyStatements200Response) GetTableOk() (*string, bool)`

GetTableOk returns a tuple with the Table field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTable

`func (o *GetReportRowsMonthlyStatements200Response) SetTable(v string)`

SetTable sets Table field to given value.


### GetGeneratedAt

`func (o *GetReportRowsMonthlyStatements200Response) GetGeneratedAt() string`

GetGeneratedAt returns the GeneratedAt field if non-nil, zero value otherwise.

### GetGeneratedAtOk

`func (o *GetReportRowsMonthlyStatements200Response) GetGeneratedAtOk() (*string, bool)`

GetGeneratedAtOk returns a tuple with the GeneratedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeneratedAt

`func (o *GetReportRowsMonthlyStatements200Response) SetGeneratedAt(v string)`

SetGeneratedAt sets GeneratedAt field to given value.


### GetHasMore

`func (o *GetReportRowsMonthlyStatements200Response) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *GetReportRowsMonthlyStatements200Response) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *GetReportRowsMonthlyStatements200Response) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.


### GetRows

`func (o *GetReportRowsMonthlyStatements200Response) GetRows() []GetReportRowsMonthlyStatements200ResponseRowsInner`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *GetReportRowsMonthlyStatements200Response) GetRowsOk() (*[]GetReportRowsMonthlyStatements200ResponseRowsInner, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *GetReportRowsMonthlyStatements200Response) SetRows(v []GetReportRowsMonthlyStatements200ResponseRowsInner)`

SetRows sets Rows field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


