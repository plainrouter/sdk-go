# CookieDeclarationItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**ProviderDomain** | **string** |  | 
**ProviderName** | Pointer to **NullableString** | Hostname projection only: catalog provider name or Plainrouter; null means use provider_domain. | [optional] 
**Duration** | Pointer to **NullableString** | Hostname projection only: observed session/persistent state wins over catalog retention. Observed session cookies use Session; persistent cookies reject session-only catalog retention. Otherwise catalog retention or documented Plainrouter/storage duration. Null when unknown; expiry remains the observed date or legacy description. | [optional] 
**Type** | Pointer to **string** | Hostname projection only: distinguishes HTTP cookies, local storage and session storage. | [optional] 
**Party** | **string** |  | 
**Expiry** | **string** | Observed UTC expiry date, Session, Until removed, or a documented conditional duration. | 
**Purpose** | **NullableString** | Purpose from the Open Cookie Database, where available. | 
**ConsentPhase** | **string** | Scan observations use before_consent or after_accept; missing or invalid phases default to before_consent. Only documented transmission-gated Plainrouter entries use when_allowed, depending on the applicable consent policy. | 
**Source** | **string** |  | 
**Condition** | **NullableString** | Conditions under which a documented Plainrouter entry is used. | 

## Methods

### NewCookieDeclarationItem

`func NewCookieDeclarationItem(name string, providerDomain string, party string, expiry string, purpose NullableString, consentPhase string, source string, condition NullableString, ) *CookieDeclarationItem`

NewCookieDeclarationItem instantiates a new CookieDeclarationItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCookieDeclarationItemWithDefaults

`func NewCookieDeclarationItemWithDefaults() *CookieDeclarationItem`

NewCookieDeclarationItemWithDefaults instantiates a new CookieDeclarationItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *CookieDeclarationItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CookieDeclarationItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CookieDeclarationItem) SetName(v string)`

SetName sets Name field to given value.


### GetProviderDomain

`func (o *CookieDeclarationItem) GetProviderDomain() string`

GetProviderDomain returns the ProviderDomain field if non-nil, zero value otherwise.

### GetProviderDomainOk

`func (o *CookieDeclarationItem) GetProviderDomainOk() (*string, bool)`

GetProviderDomainOk returns a tuple with the ProviderDomain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderDomain

`func (o *CookieDeclarationItem) SetProviderDomain(v string)`

SetProviderDomain sets ProviderDomain field to given value.


### GetProviderName

`func (o *CookieDeclarationItem) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *CookieDeclarationItem) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *CookieDeclarationItem) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *CookieDeclarationItem) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.

### SetProviderNameNil

`func (o *CookieDeclarationItem) SetProviderNameNil(b bool)`

 SetProviderNameNil sets the value for ProviderName to be an explicit nil

### UnsetProviderName
`func (o *CookieDeclarationItem) UnsetProviderName()`

UnsetProviderName ensures that no value is present for ProviderName, not even an explicit nil
### GetDuration

`func (o *CookieDeclarationItem) GetDuration() string`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *CookieDeclarationItem) GetDurationOk() (*string, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *CookieDeclarationItem) SetDuration(v string)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *CookieDeclarationItem) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### SetDurationNil

`func (o *CookieDeclarationItem) SetDurationNil(b bool)`

 SetDurationNil sets the value for Duration to be an explicit nil

### UnsetDuration
`func (o *CookieDeclarationItem) UnsetDuration()`

UnsetDuration ensures that no value is present for Duration, not even an explicit nil
### GetType

`func (o *CookieDeclarationItem) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CookieDeclarationItem) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CookieDeclarationItem) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *CookieDeclarationItem) HasType() bool`

HasType returns a boolean if a field has been set.

### GetParty

`func (o *CookieDeclarationItem) GetParty() string`

GetParty returns the Party field if non-nil, zero value otherwise.

### GetPartyOk

`func (o *CookieDeclarationItem) GetPartyOk() (*string, bool)`

GetPartyOk returns a tuple with the Party field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParty

`func (o *CookieDeclarationItem) SetParty(v string)`

SetParty sets Party field to given value.


### GetExpiry

`func (o *CookieDeclarationItem) GetExpiry() string`

GetExpiry returns the Expiry field if non-nil, zero value otherwise.

### GetExpiryOk

`func (o *CookieDeclarationItem) GetExpiryOk() (*string, bool)`

GetExpiryOk returns a tuple with the Expiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiry

`func (o *CookieDeclarationItem) SetExpiry(v string)`

SetExpiry sets Expiry field to given value.


### GetPurpose

`func (o *CookieDeclarationItem) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *CookieDeclarationItem) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *CookieDeclarationItem) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.


### SetPurposeNil

`func (o *CookieDeclarationItem) SetPurposeNil(b bool)`

 SetPurposeNil sets the value for Purpose to be an explicit nil

### UnsetPurpose
`func (o *CookieDeclarationItem) UnsetPurpose()`

UnsetPurpose ensures that no value is present for Purpose, not even an explicit nil
### GetConsentPhase

`func (o *CookieDeclarationItem) GetConsentPhase() string`

GetConsentPhase returns the ConsentPhase field if non-nil, zero value otherwise.

### GetConsentPhaseOk

`func (o *CookieDeclarationItem) GetConsentPhaseOk() (*string, bool)`

GetConsentPhaseOk returns a tuple with the ConsentPhase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsentPhase

`func (o *CookieDeclarationItem) SetConsentPhase(v string)`

SetConsentPhase sets ConsentPhase field to given value.


### GetSource

`func (o *CookieDeclarationItem) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *CookieDeclarationItem) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *CookieDeclarationItem) SetSource(v string)`

SetSource sets Source field to given value.


### GetCondition

`func (o *CookieDeclarationItem) GetCondition() string`

GetCondition returns the Condition field if non-nil, zero value otherwise.

### GetConditionOk

`func (o *CookieDeclarationItem) GetConditionOk() (*string, bool)`

GetConditionOk returns a tuple with the Condition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCondition

`func (o *CookieDeclarationItem) SetCondition(v string)`

SetCondition sets Condition field to given value.


### SetConditionNil

`func (o *CookieDeclarationItem) SetConditionNil(b bool)`

 SetConditionNil sets the value for Condition to be an explicit nil

### UnsetCondition
`func (o *CookieDeclarationItem) UnsetCondition()`

UnsetCondition ensures that no value is present for Condition, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


