# GetMonthlyStatements200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BasisNote** | **string** | Explains the different counting bases; returned verbatim from the MCP read. | 
**Note** | **string** |  | 
**Statements** | [**[]GetMonthlyStatements200ResponseStatementsInner**](GetMonthlyStatements200ResponseStatementsInner.md) |  | 
**HasMore** | **bool** |  | 

## Methods

### NewGetMonthlyStatements200Response

`func NewGetMonthlyStatements200Response(basisNote string, note string, statements []GetMonthlyStatements200ResponseStatementsInner, hasMore bool, ) *GetMonthlyStatements200Response`

NewGetMonthlyStatements200Response instantiates a new GetMonthlyStatements200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetMonthlyStatements200ResponseWithDefaults

`func NewGetMonthlyStatements200ResponseWithDefaults() *GetMonthlyStatements200Response`

NewGetMonthlyStatements200ResponseWithDefaults instantiates a new GetMonthlyStatements200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBasisNote

`func (o *GetMonthlyStatements200Response) GetBasisNote() string`

GetBasisNote returns the BasisNote field if non-nil, zero value otherwise.

### GetBasisNoteOk

`func (o *GetMonthlyStatements200Response) GetBasisNoteOk() (*string, bool)`

GetBasisNoteOk returns a tuple with the BasisNote field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasisNote

`func (o *GetMonthlyStatements200Response) SetBasisNote(v string)`

SetBasisNote sets BasisNote field to given value.


### GetNote

`func (o *GetMonthlyStatements200Response) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *GetMonthlyStatements200Response) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *GetMonthlyStatements200Response) SetNote(v string)`

SetNote sets Note field to given value.


### GetStatements

`func (o *GetMonthlyStatements200Response) GetStatements() []GetMonthlyStatements200ResponseStatementsInner`

GetStatements returns the Statements field if non-nil, zero value otherwise.

### GetStatementsOk

`func (o *GetMonthlyStatements200Response) GetStatementsOk() (*[]GetMonthlyStatements200ResponseStatementsInner, bool)`

GetStatementsOk returns a tuple with the Statements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatements

`func (o *GetMonthlyStatements200Response) SetStatements(v []GetMonthlyStatements200ResponseStatementsInner)`

SetStatements sets Statements field to given value.


### GetHasMore

`func (o *GetMonthlyStatements200Response) GetHasMore() bool`

GetHasMore returns the HasMore field if non-nil, zero value otherwise.

### GetHasMoreOk

`func (o *GetMonthlyStatements200Response) GetHasMoreOk() (*bool, bool)`

GetHasMoreOk returns a tuple with the HasMore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasMore

`func (o *GetMonthlyStatements200Response) SetHasMore(v bool)`

SetHasMore sets HasMore field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


