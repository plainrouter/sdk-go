# GetInventoryMetrics200ResponseActivitiesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EventTime** | **string** |  | 
**Object** | [**GetInventoryMetrics200ResponseActivitiesInnerObject**](GetInventoryMetrics200ResponseActivitiesInnerObject.md) |  | 
**EventType** | **string** |  | 
**TranslatedEventType** | **NullableString** |  | 
**Source** | **string** |  | 
**ApplicationName** | **NullableString** |  | 
**ActorName** | **NullableString** |  | 
**ActionReceiptId** | **NullableString** |  | 
**ReceiptMissing** | **bool** |  | 
**Summary** | [**GetInventoryMetrics200ResponseActivitiesInnerSummary**](GetInventoryMetrics200ResponseActivitiesInnerSummary.md) |  | 

## Methods

### NewGetInventoryMetrics200ResponseActivitiesInner

`func NewGetInventoryMetrics200ResponseActivitiesInner(eventTime string, object GetInventoryMetrics200ResponseActivitiesInnerObject, eventType string, translatedEventType NullableString, source string, applicationName NullableString, actorName NullableString, actionReceiptId NullableString, receiptMissing bool, summary GetInventoryMetrics200ResponseActivitiesInnerSummary, ) *GetInventoryMetrics200ResponseActivitiesInner`

NewGetInventoryMetrics200ResponseActivitiesInner instantiates a new GetInventoryMetrics200ResponseActivitiesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetInventoryMetrics200ResponseActivitiesInnerWithDefaults

`func NewGetInventoryMetrics200ResponseActivitiesInnerWithDefaults() *GetInventoryMetrics200ResponseActivitiesInner`

NewGetInventoryMetrics200ResponseActivitiesInnerWithDefaults instantiates a new GetInventoryMetrics200ResponseActivitiesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEventTime

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetEventTime() string`

GetEventTime returns the EventTime field if non-nil, zero value otherwise.

### GetEventTimeOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetEventTimeOk() (*string, bool)`

GetEventTimeOk returns a tuple with the EventTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventTime

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetEventTime(v string)`

SetEventTime sets EventTime field to given value.


### GetObject

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetObject() GetInventoryMetrics200ResponseActivitiesInnerObject`

GetObject returns the Object field if non-nil, zero value otherwise.

### GetObjectOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetObjectOk() (*GetInventoryMetrics200ResponseActivitiesInnerObject, bool)`

GetObjectOk returns a tuple with the Object field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObject

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetObject(v GetInventoryMetrics200ResponseActivitiesInnerObject)`

SetObject sets Object field to given value.


### GetEventType

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetEventType(v string)`

SetEventType sets EventType field to given value.


### GetTranslatedEventType

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetTranslatedEventType() string`

GetTranslatedEventType returns the TranslatedEventType field if non-nil, zero value otherwise.

### GetTranslatedEventTypeOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetTranslatedEventTypeOk() (*string, bool)`

GetTranslatedEventTypeOk returns a tuple with the TranslatedEventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTranslatedEventType

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetTranslatedEventType(v string)`

SetTranslatedEventType sets TranslatedEventType field to given value.


### SetTranslatedEventTypeNil

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetTranslatedEventTypeNil(b bool)`

 SetTranslatedEventTypeNil sets the value for TranslatedEventType to be an explicit nil

### UnsetTranslatedEventType
`func (o *GetInventoryMetrics200ResponseActivitiesInner) UnsetTranslatedEventType()`

UnsetTranslatedEventType ensures that no value is present for TranslatedEventType, not even an explicit nil
### GetSource

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetSource(v string)`

SetSource sets Source field to given value.


### GetApplicationName

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetApplicationName() string`

GetApplicationName returns the ApplicationName field if non-nil, zero value otherwise.

### GetApplicationNameOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetApplicationNameOk() (*string, bool)`

GetApplicationNameOk returns a tuple with the ApplicationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplicationName

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetApplicationName(v string)`

SetApplicationName sets ApplicationName field to given value.


### SetApplicationNameNil

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetApplicationNameNil(b bool)`

 SetApplicationNameNil sets the value for ApplicationName to be an explicit nil

### UnsetApplicationName
`func (o *GetInventoryMetrics200ResponseActivitiesInner) UnsetApplicationName()`

UnsetApplicationName ensures that no value is present for ApplicationName, not even an explicit nil
### GetActorName

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetActorName() string`

GetActorName returns the ActorName field if non-nil, zero value otherwise.

### GetActorNameOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetActorNameOk() (*string, bool)`

GetActorNameOk returns a tuple with the ActorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActorName

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetActorName(v string)`

SetActorName sets ActorName field to given value.


### SetActorNameNil

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetActorNameNil(b bool)`

 SetActorNameNil sets the value for ActorName to be an explicit nil

### UnsetActorName
`func (o *GetInventoryMetrics200ResponseActivitiesInner) UnsetActorName()`

UnsetActorName ensures that no value is present for ActorName, not even an explicit nil
### GetActionReceiptId

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetActionReceiptId() string`

GetActionReceiptId returns the ActionReceiptId field if non-nil, zero value otherwise.

### GetActionReceiptIdOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetActionReceiptIdOk() (*string, bool)`

GetActionReceiptIdOk returns a tuple with the ActionReceiptId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionReceiptId

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetActionReceiptId(v string)`

SetActionReceiptId sets ActionReceiptId field to given value.


### SetActionReceiptIdNil

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetActionReceiptIdNil(b bool)`

 SetActionReceiptIdNil sets the value for ActionReceiptId to be an explicit nil

### UnsetActionReceiptId
`func (o *GetInventoryMetrics200ResponseActivitiesInner) UnsetActionReceiptId()`

UnsetActionReceiptId ensures that no value is present for ActionReceiptId, not even an explicit nil
### GetReceiptMissing

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetReceiptMissing() bool`

GetReceiptMissing returns the ReceiptMissing field if non-nil, zero value otherwise.

### GetReceiptMissingOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetReceiptMissingOk() (*bool, bool)`

GetReceiptMissingOk returns a tuple with the ReceiptMissing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiptMissing

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetReceiptMissing(v bool)`

SetReceiptMissing sets ReceiptMissing field to given value.


### GetSummary

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetSummary() GetInventoryMetrics200ResponseActivitiesInnerSummary`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *GetInventoryMetrics200ResponseActivitiesInner) GetSummaryOk() (*GetInventoryMetrics200ResponseActivitiesInnerSummary, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *GetInventoryMetrics200ResponseActivitiesInner) SetSummary(v GetInventoryMetrics200ResponseActivitiesInnerSummary)`

SetSummary sets Summary field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


