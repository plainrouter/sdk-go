# GetInventoryMetrics200ResponseRevisionsRowsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | **string** |  | 
**RevisedAt** | **string** |  | 
**PreviousReadAt** | **string** |  | 
**AccountCurrency** | **NullableString** |  | 
**Old** | [**GetInventoryMetrics200ResponseRevisionsRowsInnerOld**](GetInventoryMetrics200ResponseRevisionsRowsInnerOld.md) |  | 
**New** | [**GetInventoryMetrics200ResponseRevisionsRowsInnerOld**](GetInventoryMetrics200ResponseRevisionsRowsInnerOld.md) |  | 

## Methods

### NewGetInventoryMetrics200ResponseRevisionsRowsInner

`func NewGetInventoryMetrics200ResponseRevisionsRowsInner(date string, revisedAt string, previousReadAt string, accountCurrency NullableString, old GetInventoryMetrics200ResponseRevisionsRowsInnerOld, new GetInventoryMetrics200ResponseRevisionsRowsInnerOld, ) *GetInventoryMetrics200ResponseRevisionsRowsInner`

NewGetInventoryMetrics200ResponseRevisionsRowsInner instantiates a new GetInventoryMetrics200ResponseRevisionsRowsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInventoryMetrics200ResponseRevisionsRowsInnerWithDefaults

`func NewGetInventoryMetrics200ResponseRevisionsRowsInnerWithDefaults() *GetInventoryMetrics200ResponseRevisionsRowsInner`

NewGetInventoryMetrics200ResponseRevisionsRowsInnerWithDefaults instantiates a new GetInventoryMetrics200ResponseRevisionsRowsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetDate(v string)`

SetDate sets Date field to given value.


### GetRevisedAt

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetRevisedAt() string`

GetRevisedAt returns the RevisedAt field if non-nil, zero value otherwise.

### GetRevisedAtOk

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetRevisedAtOk() (*string, bool)`

GetRevisedAtOk returns a tuple with the RevisedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevisedAt

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetRevisedAt(v string)`

SetRevisedAt sets RevisedAt field to given value.


### GetPreviousReadAt

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetPreviousReadAt() string`

GetPreviousReadAt returns the PreviousReadAt field if non-nil, zero value otherwise.

### GetPreviousReadAtOk

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetPreviousReadAtOk() (*string, bool)`

GetPreviousReadAtOk returns a tuple with the PreviousReadAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousReadAt

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetPreviousReadAt(v string)`

SetPreviousReadAt sets PreviousReadAt field to given value.


### GetAccountCurrency

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetAccountCurrency() string`

GetAccountCurrency returns the AccountCurrency field if non-nil, zero value otherwise.

### GetAccountCurrencyOk

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetAccountCurrencyOk() (*string, bool)`

GetAccountCurrencyOk returns a tuple with the AccountCurrency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountCurrency

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetAccountCurrency(v string)`

SetAccountCurrency sets AccountCurrency field to given value.


### SetAccountCurrencyNil

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetAccountCurrencyNil(b bool)`

 SetAccountCurrencyNil sets the value for AccountCurrency to be an explicit nil

### UnsetAccountCurrency
`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) UnsetAccountCurrency()`

UnsetAccountCurrency ensures that no value is present for AccountCurrency, not even an explicit nil
### GetOld

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetOld() GetInventoryMetrics200ResponseRevisionsRowsInnerOld`

GetOld returns the Old field if non-nil, zero value otherwise.

### GetOldOk

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetOldOk() (*GetInventoryMetrics200ResponseRevisionsRowsInnerOld, bool)`

GetOldOk returns a tuple with the Old field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOld

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetOld(v GetInventoryMetrics200ResponseRevisionsRowsInnerOld)`

SetOld sets Old field to given value.


### GetNew

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetNew() GetInventoryMetrics200ResponseRevisionsRowsInnerOld`

GetNew returns the New field if non-nil, zero value otherwise.

### GetNewOk

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) GetNewOk() (*GetInventoryMetrics200ResponseRevisionsRowsInnerOld, bool)`

GetNewOk returns a tuple with the New field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNew

`func (o *GetInventoryMetrics200ResponseRevisionsRowsInner) SetNew(v GetInventoryMetrics200ResponseRevisionsRowsInnerOld)`

SetNew sets New field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


