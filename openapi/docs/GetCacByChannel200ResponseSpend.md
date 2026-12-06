# GetCacByChannel200ResponseSpend

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Basis** | **string** |  | 
**Alignment** | **string** |  | 
**Sources** | **[]string** |  | 
**Accounts** | [**[]GetCacByChannel200ResponseSpendAccountsInner**](GetCacByChannel200ResponseSpendAccountsInner.md) |  | 
**Totals** | [**[]GetCacByChannel200ResponseSpendTotalsInner**](GetCacByChannel200ResponseSpendTotalsInner.md) |  | 

## Methods

### NewGetCacByChannel200ResponseSpend

`func NewGetCacByChannel200ResponseSpend(basis string, alignment string, sources []string, accounts []GetCacByChannel200ResponseSpendAccountsInner, totals []GetCacByChannel200ResponseSpendTotalsInner, ) *GetCacByChannel200ResponseSpend`

NewGetCacByChannel200ResponseSpend instantiates a new GetCacByChannel200ResponseSpend object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetCacByChannel200ResponseSpendWithDefaults

`func NewGetCacByChannel200ResponseSpendWithDefaults() *GetCacByChannel200ResponseSpend`

NewGetCacByChannel200ResponseSpendWithDefaults instantiates a new GetCacByChannel200ResponseSpend object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBasis

`func (o *GetCacByChannel200ResponseSpend) GetBasis() string`

GetBasis returns the Basis field if non-nil, zero value otherwise.

### GetBasisOk

`func (o *GetCacByChannel200ResponseSpend) GetBasisOk() (*string, bool)`

GetBasisOk returns a tuple with the Basis field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasis

`func (o *GetCacByChannel200ResponseSpend) SetBasis(v string)`

SetBasis sets Basis field to given value.


### GetAlignment

`func (o *GetCacByChannel200ResponseSpend) GetAlignment() string`

GetAlignment returns the Alignment field if non-nil, zero value otherwise.

### GetAlignmentOk

`func (o *GetCacByChannel200ResponseSpend) GetAlignmentOk() (*string, bool)`

GetAlignmentOk returns a tuple with the Alignment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlignment

`func (o *GetCacByChannel200ResponseSpend) SetAlignment(v string)`

SetAlignment sets Alignment field to given value.


### GetSources

`func (o *GetCacByChannel200ResponseSpend) GetSources() []string`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *GetCacByChannel200ResponseSpend) GetSourcesOk() (*[]string, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *GetCacByChannel200ResponseSpend) SetSources(v []string)`

SetSources sets Sources field to given value.


### GetAccounts

`func (o *GetCacByChannel200ResponseSpend) GetAccounts() []GetCacByChannel200ResponseSpendAccountsInner`

GetAccounts returns the Accounts field if non-nil, zero value otherwise.

### GetAccountsOk

`func (o *GetCacByChannel200ResponseSpend) GetAccountsOk() (*[]GetCacByChannel200ResponseSpendAccountsInner, bool)`

GetAccountsOk returns a tuple with the Accounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccounts

`func (o *GetCacByChannel200ResponseSpend) SetAccounts(v []GetCacByChannel200ResponseSpendAccountsInner)`

SetAccounts sets Accounts field to given value.


### GetTotals

`func (o *GetCacByChannel200ResponseSpend) GetTotals() []GetCacByChannel200ResponseSpendTotalsInner`

GetTotals returns the Totals field if non-nil, zero value otherwise.

### GetTotalsOk

`func (o *GetCacByChannel200ResponseSpend) GetTotalsOk() (*[]GetCacByChannel200ResponseSpendTotalsInner, bool)`

GetTotalsOk returns a tuple with the Totals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotals

`func (o *GetCacByChannel200ResponseSpend) SetTotals(v []GetCacByChannel200ResponseSpendTotalsInner)`

SetTotals sets Totals field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


