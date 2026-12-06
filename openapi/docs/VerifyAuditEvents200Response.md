# VerifyAuditEvents200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Valid** | **bool** | No verifier issue was found. Legacy hashes remain non-recomputable; this is not an external tail anchor. | 
**Issues** | **[]string** |  | 
**RowCount** | **int32** |  | 
**FirstSequence** | **NullableInt32** |  | 
**LastSequence** | **NullableInt32** |  | 
**HeadHash** | **NullableString** |  | 
**Verification** | [**VerifyAuditEvents200ResponseVerification**](VerifyAuditEvents200ResponseVerification.md) |  | 
**Note** | **string** | hash_version 2 uses SHA-256 of the canonical durable event fields. Null hash_version marks a legacy segment whose original hashes cannot be recomputed. Its single audit.legacy_checkpoint freezes a canonical snapshot digest of that segment. Verification covers the current database snapshot; detecting tail deletion requires comparing a previously saved head hash and sequence. Recognised assignments: name&#x3D;value (also name[]&#x3D; and parent[name]&#x3D;) in URLs, fragments and form bodies; \&quot;name\&quot;: value in JSON, including JSON nested in strings; name: value and name &#x3D;&gt; value for compound names or quoted, bracketed or braced names; payload key names. Names are trimmed and matched case-insensitively: access_token, appsecret_proof, client_secret, refresh_token, signature, token, secret and password. Bare token, signature, secret and password colon/arrow forms require quotes, brackets or braces. The JSON object key code is preserved; code is redacted only as a parameter. Up to six rounds of JSON-escape, percent and HTML-entity decoding are applied. Recognised remaining assignments are exported whole as [redacted]; changed payload keys are renamed without overwriting other entries. Independently, substrings matching /EAA[A-Za-z0-9]{30,}/ are redacted from Meta provider response bodies before storage and hashing, and from exported payloads, actor names and summaries, without requiring a credential name. HTTP(S) URL user-info is redacted from exported payload strings, including JSON strings; an @ in a URL query or fragment does not trigger this user-info rule. This URL user-info rule does not change stored provider response bodies. thumbnail_url query strings are removed. Other encodings of non-Meta secrets are not guaranteed to be caught: the assignment rules do not recognise look-alike names, base64/base64url, name/value pairs, Authorization headers, JS hex escapes or unnamed free text. The EAA backstop covers these only where the matching token text is intact. A changed event includes redacted: true. Clients cannot recompute its event_hash and should use the verify endpoint, which checks the original stored bytes. Member export consent proof: signal.consent_decision_recorded and signal.consent_withdrawal_received payloads include visitor-linked event_id, consent_state and timestamps. event_id is pseudonymous to outsiders but may be a merchant order or Stripe identifier. | 

## Methods

### NewVerifyAuditEvents200Response

`func NewVerifyAuditEvents200Response(valid bool, issues []string, rowCount int32, firstSequence NullableInt32, lastSequence NullableInt32, headHash NullableString, verification VerifyAuditEvents200ResponseVerification, note string, ) *VerifyAuditEvents200Response`

NewVerifyAuditEvents200Response instantiates a new VerifyAuditEvents200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerifyAuditEvents200ResponseWithDefaults

`func NewVerifyAuditEvents200ResponseWithDefaults() *VerifyAuditEvents200Response`

NewVerifyAuditEvents200ResponseWithDefaults instantiates a new VerifyAuditEvents200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValid

`func (o *VerifyAuditEvents200Response) GetValid() bool`

GetValid returns the Valid field if non-nil, zero value otherwise.

### GetValidOk

`func (o *VerifyAuditEvents200Response) GetValidOk() (*bool, bool)`

GetValidOk returns a tuple with the Valid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValid

`func (o *VerifyAuditEvents200Response) SetValid(v bool)`

SetValid sets Valid field to given value.


### GetIssues

`func (o *VerifyAuditEvents200Response) GetIssues() []string`

GetIssues returns the Issues field if non-nil, zero value otherwise.

### GetIssuesOk

`func (o *VerifyAuditEvents200Response) GetIssuesOk() (*[]string, bool)`

GetIssuesOk returns a tuple with the Issues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssues

`func (o *VerifyAuditEvents200Response) SetIssues(v []string)`

SetIssues sets Issues field to given value.


### GetRowCount

`func (o *VerifyAuditEvents200Response) GetRowCount() int32`

GetRowCount returns the RowCount field if non-nil, zero value otherwise.

### GetRowCountOk

`func (o *VerifyAuditEvents200Response) GetRowCountOk() (*int32, bool)`

GetRowCountOk returns a tuple with the RowCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRowCount

`func (o *VerifyAuditEvents200Response) SetRowCount(v int32)`

SetRowCount sets RowCount field to given value.


### GetFirstSequence

`func (o *VerifyAuditEvents200Response) GetFirstSequence() int32`

GetFirstSequence returns the FirstSequence field if non-nil, zero value otherwise.

### GetFirstSequenceOk

`func (o *VerifyAuditEvents200Response) GetFirstSequenceOk() (*int32, bool)`

GetFirstSequenceOk returns a tuple with the FirstSequence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstSequence

`func (o *VerifyAuditEvents200Response) SetFirstSequence(v int32)`

SetFirstSequence sets FirstSequence field to given value.


### SetFirstSequenceNil

`func (o *VerifyAuditEvents200Response) SetFirstSequenceNil(b bool)`

 SetFirstSequenceNil sets the value for FirstSequence to be an explicit nil

### UnsetFirstSequence
`func (o *VerifyAuditEvents200Response) UnsetFirstSequence()`

UnsetFirstSequence ensures that no value is present for FirstSequence, not even an explicit nil
### GetLastSequence

`func (o *VerifyAuditEvents200Response) GetLastSequence() int32`

GetLastSequence returns the LastSequence field if non-nil, zero value otherwise.

### GetLastSequenceOk

`func (o *VerifyAuditEvents200Response) GetLastSequenceOk() (*int32, bool)`

GetLastSequenceOk returns a tuple with the LastSequence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSequence

`func (o *VerifyAuditEvents200Response) SetLastSequence(v int32)`

SetLastSequence sets LastSequence field to given value.


### SetLastSequenceNil

`func (o *VerifyAuditEvents200Response) SetLastSequenceNil(b bool)`

 SetLastSequenceNil sets the value for LastSequence to be an explicit nil

### UnsetLastSequence
`func (o *VerifyAuditEvents200Response) UnsetLastSequence()`

UnsetLastSequence ensures that no value is present for LastSequence, not even an explicit nil
### GetHeadHash

`func (o *VerifyAuditEvents200Response) GetHeadHash() string`

GetHeadHash returns the HeadHash field if non-nil, zero value otherwise.

### GetHeadHashOk

`func (o *VerifyAuditEvents200Response) GetHeadHashOk() (*string, bool)`

GetHeadHashOk returns a tuple with the HeadHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadHash

`func (o *VerifyAuditEvents200Response) SetHeadHash(v string)`

SetHeadHash sets HeadHash field to given value.


### SetHeadHashNil

`func (o *VerifyAuditEvents200Response) SetHeadHashNil(b bool)`

 SetHeadHashNil sets the value for HeadHash to be an explicit nil

### UnsetHeadHash
`func (o *VerifyAuditEvents200Response) UnsetHeadHash()`

UnsetHeadHash ensures that no value is present for HeadHash, not even an explicit nil
### GetVerification

`func (o *VerifyAuditEvents200Response) GetVerification() VerifyAuditEvents200ResponseVerification`

GetVerification returns the Verification field if non-nil, zero value otherwise.

### GetVerificationOk

`func (o *VerifyAuditEvents200Response) GetVerificationOk() (*VerifyAuditEvents200ResponseVerification, bool)`

GetVerificationOk returns a tuple with the Verification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerification

`func (o *VerifyAuditEvents200Response) SetVerification(v VerifyAuditEvents200ResponseVerification)`

SetVerification sets Verification field to given value.


### GetNote

`func (o *VerifyAuditEvents200Response) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *VerifyAuditEvents200Response) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *VerifyAuditEvents200Response) SetNote(v string)`

SetNote sets Note field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


