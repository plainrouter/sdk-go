# ActionAuditExportEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**WorkspaceId** | **int32** |  | 
**ActionBatchId** | **NullableString** |  | 
**ProposedActionId** | **NullableString** |  | 
**EventType** | **string** |  | 
**ActorType** | **string** |  | 
**ActorId** | **NullableString** |  | 
**ActorName** | **string** | Workspace member or principal display name with substrings matching /EAA[A-Za-z0-9]{30,}/ redacted; may contain a member email used as a display name. | 
**Summary** | **string** | Stored audit summary with substrings matching /EAA[A-Za-z0-9]{30,}/ redacted; some decision and policy events include the workspace member name. | 
**Payload** | **interface{}** | Recognised assignments: name&#x3D;value (also name[]&#x3D; and parent[name]&#x3D;) in URLs, fragments and form bodies; \&quot;name\&quot;: value in JSON, including JSON nested in strings; name: value and name &#x3D;&gt; value for compound names or quoted, bracketed or braced names; payload key names. Names are trimmed and matched case-insensitively: access_token, appsecret_proof, client_secret, refresh_token, signature, token, secret and password. Bare token, signature, secret and password colon/arrow forms require quotes, brackets or braces. The JSON object key code is preserved; code is redacted only as a parameter. Up to six rounds of JSON-escape, percent and HTML-entity decoding are applied. Recognised remaining assignments are exported whole as [redacted]; changed payload keys are renamed without overwriting other entries. Independently, substrings matching /EAA[A-Za-z0-9]{30,}/ are redacted from Meta provider response bodies before storage and hashing, and from exported payloads, actor names and summaries, without requiring a credential name. HTTP(S) URL user-info is redacted from exported payload strings, including JSON strings; an @ in a URL query or fragment does not trigger this user-info rule. This URL user-info rule does not change stored provider response bodies. thumbnail_url query strings are removed. Other encodings of non-Meta secrets are not guaranteed to be caught: the assignment rules do not recognise look-alike names, base64/base64url, name/value pairs, Authorization headers, JS hex escapes or unnamed free text. The EAA backstop covers these only where the matching token text is intact. signal.consent_decision_recorded and signal.consent_withdrawal_received include pseudonymous event_id, consent_state (including captured_at and provenance) and event timestamps; withdrawals also include withdrawal_received_at and audience_removal_deadline. event_id can be a merchant order or Stripe identifier; this proof is not anonymous. | 
**Sequence** | **int32** |  | 
**PreviousHash** | **NullableString** |  | 
**EventHash** | **string** |  | 
**HashVersion** | **NullableInt32** |  | 
**CreatedAt** | **time.Time** |  | 
**Redacted** | Pointer to **bool** | Present and true when output redaction changed this payload, actor name or summary. Its event_hash covers the original stored bytes: clients cannot recompute it from this event and should use the verify endpoint. | [optional] 

## Methods

### NewActionAuditExportEvent

`func NewActionAuditExportEvent(id string, workspaceId int32, actionBatchId NullableString, proposedActionId NullableString, eventType string, actorType string, actorId NullableString, actorName string, summary string, payload interface{}, sequence int32, previousHash NullableString, eventHash string, hashVersion NullableInt32, createdAt time.Time, ) *ActionAuditExportEvent`

NewActionAuditExportEvent instantiates a new ActionAuditExportEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionAuditExportEventWithDefaults

`func NewActionAuditExportEventWithDefaults() *ActionAuditExportEvent`

NewActionAuditExportEventWithDefaults instantiates a new ActionAuditExportEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ActionAuditExportEvent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActionAuditExportEvent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActionAuditExportEvent) SetId(v string)`

SetId sets Id field to given value.


### GetWorkspaceId

`func (o *ActionAuditExportEvent) GetWorkspaceId() int32`

GetWorkspaceId returns the WorkspaceId field if non-nil, zero value otherwise.

### GetWorkspaceIdOk

`func (o *ActionAuditExportEvent) GetWorkspaceIdOk() (*int32, bool)`

GetWorkspaceIdOk returns a tuple with the WorkspaceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWorkspaceId

`func (o *ActionAuditExportEvent) SetWorkspaceId(v int32)`

SetWorkspaceId sets WorkspaceId field to given value.


### GetActionBatchId

`func (o *ActionAuditExportEvent) GetActionBatchId() string`

GetActionBatchId returns the ActionBatchId field if non-nil, zero value otherwise.

### GetActionBatchIdOk

`func (o *ActionAuditExportEvent) GetActionBatchIdOk() (*string, bool)`

GetActionBatchIdOk returns a tuple with the ActionBatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionBatchId

`func (o *ActionAuditExportEvent) SetActionBatchId(v string)`

SetActionBatchId sets ActionBatchId field to given value.


### SetActionBatchIdNil

`func (o *ActionAuditExportEvent) SetActionBatchIdNil(b bool)`

 SetActionBatchIdNil sets the value for ActionBatchId to be an explicit nil

### UnsetActionBatchId
`func (o *ActionAuditExportEvent) UnsetActionBatchId()`

UnsetActionBatchId ensures that no value is present for ActionBatchId, not even an explicit nil
### GetProposedActionId

`func (o *ActionAuditExportEvent) GetProposedActionId() string`

GetProposedActionId returns the ProposedActionId field if non-nil, zero value otherwise.

### GetProposedActionIdOk

`func (o *ActionAuditExportEvent) GetProposedActionIdOk() (*string, bool)`

GetProposedActionIdOk returns a tuple with the ProposedActionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProposedActionId

`func (o *ActionAuditExportEvent) SetProposedActionId(v string)`

SetProposedActionId sets ProposedActionId field to given value.


### SetProposedActionIdNil

`func (o *ActionAuditExportEvent) SetProposedActionIdNil(b bool)`

 SetProposedActionIdNil sets the value for ProposedActionId to be an explicit nil

### UnsetProposedActionId
`func (o *ActionAuditExportEvent) UnsetProposedActionId()`

UnsetProposedActionId ensures that no value is present for ProposedActionId, not even an explicit nil
### GetEventType

`func (o *ActionAuditExportEvent) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *ActionAuditExportEvent) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *ActionAuditExportEvent) SetEventType(v string)`

SetEventType sets EventType field to given value.


### GetActorType

`func (o *ActionAuditExportEvent) GetActorType() string`

GetActorType returns the ActorType field if non-nil, zero value otherwise.

### GetActorTypeOk

`func (o *ActionAuditExportEvent) GetActorTypeOk() (*string, bool)`

GetActorTypeOk returns a tuple with the ActorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActorType

`func (o *ActionAuditExportEvent) SetActorType(v string)`

SetActorType sets ActorType field to given value.


### GetActorId

`func (o *ActionAuditExportEvent) GetActorId() string`

GetActorId returns the ActorId field if non-nil, zero value otherwise.

### GetActorIdOk

`func (o *ActionAuditExportEvent) GetActorIdOk() (*string, bool)`

GetActorIdOk returns a tuple with the ActorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActorId

`func (o *ActionAuditExportEvent) SetActorId(v string)`

SetActorId sets ActorId field to given value.


### SetActorIdNil

`func (o *ActionAuditExportEvent) SetActorIdNil(b bool)`

 SetActorIdNil sets the value for ActorId to be an explicit nil

### UnsetActorId
`func (o *ActionAuditExportEvent) UnsetActorId()`

UnsetActorId ensures that no value is present for ActorId, not even an explicit nil
### GetActorName

`func (o *ActionAuditExportEvent) GetActorName() string`

GetActorName returns the ActorName field if non-nil, zero value otherwise.

### GetActorNameOk

`func (o *ActionAuditExportEvent) GetActorNameOk() (*string, bool)`

GetActorNameOk returns a tuple with the ActorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActorName

`func (o *ActionAuditExportEvent) SetActorName(v string)`

SetActorName sets ActorName field to given value.


### GetSummary

`func (o *ActionAuditExportEvent) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *ActionAuditExportEvent) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *ActionAuditExportEvent) SetSummary(v string)`

SetSummary sets Summary field to given value.


### GetPayload

`func (o *ActionAuditExportEvent) GetPayload() interface{}`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *ActionAuditExportEvent) GetPayloadOk() (*interface{}, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *ActionAuditExportEvent) SetPayload(v interface{})`

SetPayload sets Payload field to given value.


### SetPayloadNil

`func (o *ActionAuditExportEvent) SetPayloadNil(b bool)`

 SetPayloadNil sets the value for Payload to be an explicit nil

### UnsetPayload
`func (o *ActionAuditExportEvent) UnsetPayload()`

UnsetPayload ensures that no value is present for Payload, not even an explicit nil
### GetSequence

`func (o *ActionAuditExportEvent) GetSequence() int32`

GetSequence returns the Sequence field if non-nil, zero value otherwise.

### GetSequenceOk

`func (o *ActionAuditExportEvent) GetSequenceOk() (*int32, bool)`

GetSequenceOk returns a tuple with the Sequence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSequence

`func (o *ActionAuditExportEvent) SetSequence(v int32)`

SetSequence sets Sequence field to given value.


### GetPreviousHash

`func (o *ActionAuditExportEvent) GetPreviousHash() string`

GetPreviousHash returns the PreviousHash field if non-nil, zero value otherwise.

### GetPreviousHashOk

`func (o *ActionAuditExportEvent) GetPreviousHashOk() (*string, bool)`

GetPreviousHashOk returns a tuple with the PreviousHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousHash

`func (o *ActionAuditExportEvent) SetPreviousHash(v string)`

SetPreviousHash sets PreviousHash field to given value.


### SetPreviousHashNil

`func (o *ActionAuditExportEvent) SetPreviousHashNil(b bool)`

 SetPreviousHashNil sets the value for PreviousHash to be an explicit nil

### UnsetPreviousHash
`func (o *ActionAuditExportEvent) UnsetPreviousHash()`

UnsetPreviousHash ensures that no value is present for PreviousHash, not even an explicit nil
### GetEventHash

`func (o *ActionAuditExportEvent) GetEventHash() string`

GetEventHash returns the EventHash field if non-nil, zero value otherwise.

### GetEventHashOk

`func (o *ActionAuditExportEvent) GetEventHashOk() (*string, bool)`

GetEventHashOk returns a tuple with the EventHash field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventHash

`func (o *ActionAuditExportEvent) SetEventHash(v string)`

SetEventHash sets EventHash field to given value.


### GetHashVersion

`func (o *ActionAuditExportEvent) GetHashVersion() int32`

GetHashVersion returns the HashVersion field if non-nil, zero value otherwise.

### GetHashVersionOk

`func (o *ActionAuditExportEvent) GetHashVersionOk() (*int32, bool)`

GetHashVersionOk returns a tuple with the HashVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHashVersion

`func (o *ActionAuditExportEvent) SetHashVersion(v int32)`

SetHashVersion sets HashVersion field to given value.


### SetHashVersionNil

`func (o *ActionAuditExportEvent) SetHashVersionNil(b bool)`

 SetHashVersionNil sets the value for HashVersion to be an explicit nil

### UnsetHashVersion
`func (o *ActionAuditExportEvent) UnsetHashVersion()`

UnsetHashVersion ensures that no value is present for HashVersion, not even an explicit nil
### GetCreatedAt

`func (o *ActionAuditExportEvent) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ActionAuditExportEvent) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ActionAuditExportEvent) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.


### GetRedacted

`func (o *ActionAuditExportEvent) GetRedacted() bool`

GetRedacted returns the Redacted field if non-nil, zero value otherwise.

### GetRedactedOk

`func (o *ActionAuditExportEvent) GetRedactedOk() (*bool, bool)`

GetRedactedOk returns a tuple with the Redacted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedacted

`func (o *ActionAuditExportEvent) SetRedacted(v bool)`

SetRedacted sets Redacted field to given value.

### HasRedacted

`func (o *ActionAuditExportEvent) HasRedacted() bool`

HasRedacted returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


