# ActionPolicyReadDataAccountPolicy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DailyBudgetCeilingMinor** | **NullableString** | Exact non-negative minor-unit amount encoded as a string to preserve integer precision. Null means off. | 
**Currency** | **NullableString** | Currency of the stored policy, or the current account currency when no policy exists. | 
**Revision** | **int32** |  | 
**Note** | **string** | Lifetime budgets are excluded. | 

## Methods

### NewActionPolicyReadDataAccountPolicy

`func NewActionPolicyReadDataAccountPolicy(dailyBudgetCeilingMinor NullableString, currency NullableString, revision int32, note string, ) *ActionPolicyReadDataAccountPolicy`

NewActionPolicyReadDataAccountPolicy instantiates a new ActionPolicyReadDataAccountPolicy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionPolicyReadDataAccountPolicyWithDefaults

`func NewActionPolicyReadDataAccountPolicyWithDefaults() *ActionPolicyReadDataAccountPolicy`

NewActionPolicyReadDataAccountPolicyWithDefaults instantiates a new ActionPolicyReadDataAccountPolicy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDailyBudgetCeilingMinor

`func (o *ActionPolicyReadDataAccountPolicy) GetDailyBudgetCeilingMinor() string`

GetDailyBudgetCeilingMinor returns the DailyBudgetCeilingMinor field if non-nil, zero value otherwise.

### GetDailyBudgetCeilingMinorOk

`func (o *ActionPolicyReadDataAccountPolicy) GetDailyBudgetCeilingMinorOk() (*string, bool)`

GetDailyBudgetCeilingMinorOk returns a tuple with the DailyBudgetCeilingMinor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDailyBudgetCeilingMinor

`func (o *ActionPolicyReadDataAccountPolicy) SetDailyBudgetCeilingMinor(v string)`

SetDailyBudgetCeilingMinor sets DailyBudgetCeilingMinor field to given value.


### SetDailyBudgetCeilingMinorNil

`func (o *ActionPolicyReadDataAccountPolicy) SetDailyBudgetCeilingMinorNil(b bool)`

 SetDailyBudgetCeilingMinorNil sets the value for DailyBudgetCeilingMinor to be an explicit nil

### UnsetDailyBudgetCeilingMinor
`func (o *ActionPolicyReadDataAccountPolicy) UnsetDailyBudgetCeilingMinor()`

UnsetDailyBudgetCeilingMinor ensures that no value is present for DailyBudgetCeilingMinor, not even an explicit nil
### GetCurrency

`func (o *ActionPolicyReadDataAccountPolicy) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *ActionPolicyReadDataAccountPolicy) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *ActionPolicyReadDataAccountPolicy) SetCurrency(v string)`

SetCurrency sets Currency field to given value.


### SetCurrencyNil

`func (o *ActionPolicyReadDataAccountPolicy) SetCurrencyNil(b bool)`

 SetCurrencyNil sets the value for Currency to be an explicit nil

### UnsetCurrency
`func (o *ActionPolicyReadDataAccountPolicy) UnsetCurrency()`

UnsetCurrency ensures that no value is present for Currency, not even an explicit nil
### GetRevision

`func (o *ActionPolicyReadDataAccountPolicy) GetRevision() int32`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *ActionPolicyReadDataAccountPolicy) GetRevisionOk() (*int32, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *ActionPolicyReadDataAccountPolicy) SetRevision(v int32)`

SetRevision sets Revision field to given value.


### GetNote

`func (o *ActionPolicyReadDataAccountPolicy) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *ActionPolicyReadDataAccountPolicy) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *ActionPolicyReadDataAccountPolicy) SetNote(v string)`

SetNote sets Note field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


