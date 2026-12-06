# CookieDeclarationScansInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hostname** | **string** |  | 
**ScanDate** | **NullableTime** |  | 
**ScanStatus** | **string** | Unknown if any hostname lacks a successful scan; stale after one month or a newer unsuccessful attempt. | 
**LastAttemptStatus** | **NullableString** |  | 
**Truncated** | **bool** |  | 
**Passes** | [**CookieDeclarationScansInnerPasses**](CookieDeclarationScansInnerPasses.md) |  | 

## Methods

### NewCookieDeclarationScansInner

`func NewCookieDeclarationScansInner(hostname string, scanDate NullableTime, scanStatus string, lastAttemptStatus NullableString, truncated bool, passes CookieDeclarationScansInnerPasses, ) *CookieDeclarationScansInner`

NewCookieDeclarationScansInner instantiates a new CookieDeclarationScansInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCookieDeclarationScansInnerWithDefaults

`func NewCookieDeclarationScansInnerWithDefaults() *CookieDeclarationScansInner`

NewCookieDeclarationScansInnerWithDefaults instantiates a new CookieDeclarationScansInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHostname

`func (o *CookieDeclarationScansInner) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *CookieDeclarationScansInner) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *CookieDeclarationScansInner) SetHostname(v string)`

SetHostname sets Hostname field to given value.


### GetScanDate

`func (o *CookieDeclarationScansInner) GetScanDate() time.Time`

GetScanDate returns the ScanDate field if non-nil, zero value otherwise.

### GetScanDateOk

`func (o *CookieDeclarationScansInner) GetScanDateOk() (*time.Time, bool)`

GetScanDateOk returns a tuple with the ScanDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanDate

`func (o *CookieDeclarationScansInner) SetScanDate(v time.Time)`

SetScanDate sets ScanDate field to given value.


### SetScanDateNil

`func (o *CookieDeclarationScansInner) SetScanDateNil(b bool)`

 SetScanDateNil sets the value for ScanDate to be an explicit nil

### UnsetScanDate
`func (o *CookieDeclarationScansInner) UnsetScanDate()`

UnsetScanDate ensures that no value is present for ScanDate, not even an explicit nil
### GetScanStatus

`func (o *CookieDeclarationScansInner) GetScanStatus() string`

GetScanStatus returns the ScanStatus field if non-nil, zero value otherwise.

### GetScanStatusOk

`func (o *CookieDeclarationScansInner) GetScanStatusOk() (*string, bool)`

GetScanStatusOk returns a tuple with the ScanStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScanStatus

`func (o *CookieDeclarationScansInner) SetScanStatus(v string)`

SetScanStatus sets ScanStatus field to given value.


### GetLastAttemptStatus

`func (o *CookieDeclarationScansInner) GetLastAttemptStatus() string`

GetLastAttemptStatus returns the LastAttemptStatus field if non-nil, zero value otherwise.

### GetLastAttemptStatusOk

`func (o *CookieDeclarationScansInner) GetLastAttemptStatusOk() (*string, bool)`

GetLastAttemptStatusOk returns a tuple with the LastAttemptStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastAttemptStatus

`func (o *CookieDeclarationScansInner) SetLastAttemptStatus(v string)`

SetLastAttemptStatus sets LastAttemptStatus field to given value.


### SetLastAttemptStatusNil

`func (o *CookieDeclarationScansInner) SetLastAttemptStatusNil(b bool)`

 SetLastAttemptStatusNil sets the value for LastAttemptStatus to be an explicit nil

### UnsetLastAttemptStatus
`func (o *CookieDeclarationScansInner) UnsetLastAttemptStatus()`

UnsetLastAttemptStatus ensures that no value is present for LastAttemptStatus, not even an explicit nil
### GetTruncated

`func (o *CookieDeclarationScansInner) GetTruncated() bool`

GetTruncated returns the Truncated field if non-nil, zero value otherwise.

### GetTruncatedOk

`func (o *CookieDeclarationScansInner) GetTruncatedOk() (*bool, bool)`

GetTruncatedOk returns a tuple with the Truncated field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTruncated

`func (o *CookieDeclarationScansInner) SetTruncated(v bool)`

SetTruncated sets Truncated field to given value.


### GetPasses

`func (o *CookieDeclarationScansInner) GetPasses() CookieDeclarationScansInnerPasses`

GetPasses returns the Passes field if non-nil, zero value otherwise.

### GetPassesOk

`func (o *CookieDeclarationScansInner) GetPassesOk() (*CookieDeclarationScansInnerPasses, bool)`

GetPassesOk returns a tuple with the Passes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPasses

`func (o *CookieDeclarationScansInner) SetPasses(v CookieDeclarationScansInnerPasses)`

SetPasses sets Passes field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


