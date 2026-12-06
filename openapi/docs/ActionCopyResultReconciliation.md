# ActionCopyResultReconciliation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Method** | **string** |  | 
**AttemptedAt** | **NullableTime** |  | 
**CreatedFrom** | **NullableTime** |  | 
**CreatedTo** | **NullableTime** |  | 
**CandidateCount** | **NullableInt32** |  | 
**ListingComplete** | **NullableBool** |  | 

## Methods

### NewActionCopyResultReconciliation

`func NewActionCopyResultReconciliation(method string, attemptedAt NullableTime, createdFrom NullableTime, createdTo NullableTime, candidateCount NullableInt32, listingComplete NullableBool, ) *ActionCopyResultReconciliation`

NewActionCopyResultReconciliation instantiates a new ActionCopyResultReconciliation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionCopyResultReconciliationWithDefaults

`func NewActionCopyResultReconciliationWithDefaults() *ActionCopyResultReconciliation`

NewActionCopyResultReconciliationWithDefaults instantiates a new ActionCopyResultReconciliation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMethod

`func (o *ActionCopyResultReconciliation) GetMethod() string`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *ActionCopyResultReconciliation) GetMethodOk() (*string, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *ActionCopyResultReconciliation) SetMethod(v string)`

SetMethod sets Method field to given value.


### GetAttemptedAt

`func (o *ActionCopyResultReconciliation) GetAttemptedAt() time.Time`

GetAttemptedAt returns the AttemptedAt field if non-nil, zero value otherwise.

### GetAttemptedAtOk

`func (o *ActionCopyResultReconciliation) GetAttemptedAtOk() (*time.Time, bool)`

GetAttemptedAtOk returns a tuple with the AttemptedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttemptedAt

`func (o *ActionCopyResultReconciliation) SetAttemptedAt(v time.Time)`

SetAttemptedAt sets AttemptedAt field to given value.


### SetAttemptedAtNil

`func (o *ActionCopyResultReconciliation) SetAttemptedAtNil(b bool)`

 SetAttemptedAtNil sets the value for AttemptedAt to be an explicit nil

### UnsetAttemptedAt
`func (o *ActionCopyResultReconciliation) UnsetAttemptedAt()`

UnsetAttemptedAt ensures that no value is present for AttemptedAt, not even an explicit nil
### GetCreatedFrom

`func (o *ActionCopyResultReconciliation) GetCreatedFrom() time.Time`

GetCreatedFrom returns the CreatedFrom field if non-nil, zero value otherwise.

### GetCreatedFromOk

`func (o *ActionCopyResultReconciliation) GetCreatedFromOk() (*time.Time, bool)`

GetCreatedFromOk returns a tuple with the CreatedFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedFrom

`func (o *ActionCopyResultReconciliation) SetCreatedFrom(v time.Time)`

SetCreatedFrom sets CreatedFrom field to given value.


### SetCreatedFromNil

`func (o *ActionCopyResultReconciliation) SetCreatedFromNil(b bool)`

 SetCreatedFromNil sets the value for CreatedFrom to be an explicit nil

### UnsetCreatedFrom
`func (o *ActionCopyResultReconciliation) UnsetCreatedFrom()`

UnsetCreatedFrom ensures that no value is present for CreatedFrom, not even an explicit nil
### GetCreatedTo

`func (o *ActionCopyResultReconciliation) GetCreatedTo() time.Time`

GetCreatedTo returns the CreatedTo field if non-nil, zero value otherwise.

### GetCreatedToOk

`func (o *ActionCopyResultReconciliation) GetCreatedToOk() (*time.Time, bool)`

GetCreatedToOk returns a tuple with the CreatedTo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedTo

`func (o *ActionCopyResultReconciliation) SetCreatedTo(v time.Time)`

SetCreatedTo sets CreatedTo field to given value.


### SetCreatedToNil

`func (o *ActionCopyResultReconciliation) SetCreatedToNil(b bool)`

 SetCreatedToNil sets the value for CreatedTo to be an explicit nil

### UnsetCreatedTo
`func (o *ActionCopyResultReconciliation) UnsetCreatedTo()`

UnsetCreatedTo ensures that no value is present for CreatedTo, not even an explicit nil
### GetCandidateCount

`func (o *ActionCopyResultReconciliation) GetCandidateCount() int32`

GetCandidateCount returns the CandidateCount field if non-nil, zero value otherwise.

### GetCandidateCountOk

`func (o *ActionCopyResultReconciliation) GetCandidateCountOk() (*int32, bool)`

GetCandidateCountOk returns a tuple with the CandidateCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCandidateCount

`func (o *ActionCopyResultReconciliation) SetCandidateCount(v int32)`

SetCandidateCount sets CandidateCount field to given value.


### SetCandidateCountNil

`func (o *ActionCopyResultReconciliation) SetCandidateCountNil(b bool)`

 SetCandidateCountNil sets the value for CandidateCount to be an explicit nil

### UnsetCandidateCount
`func (o *ActionCopyResultReconciliation) UnsetCandidateCount()`

UnsetCandidateCount ensures that no value is present for CandidateCount, not even an explicit nil
### GetListingComplete

`func (o *ActionCopyResultReconciliation) GetListingComplete() bool`

GetListingComplete returns the ListingComplete field if non-nil, zero value otherwise.

### GetListingCompleteOk

`func (o *ActionCopyResultReconciliation) GetListingCompleteOk() (*bool, bool)`

GetListingCompleteOk returns a tuple with the ListingComplete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetListingComplete

`func (o *ActionCopyResultReconciliation) SetListingComplete(v bool)`

SetListingComplete sets ListingComplete field to given value.


### SetListingCompleteNil

`func (o *ActionCopyResultReconciliation) SetListingCompleteNil(b bool)`

 SetListingCompleteNil sets the value for ListingComplete to be an explicit nil

### UnsetListingComplete
`func (o *ActionCopyResultReconciliation) UnsetListingComplete()`

UnsetListingComplete ensures that no value is present for ListingComplete, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


