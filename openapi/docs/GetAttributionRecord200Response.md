# GetAttributionRecord200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Manifest** | [**GetAttributionRecord200ResponseManifest**](GetAttributionRecord200ResponseManifest.md) |  | 
**MonthlyStatements** | **map[string]interface{}** | The monthly statements read for the months the range touches, with limit 24. | 
**Arrivals** | **map[string]interface{}** | The arrivals comparison read. That read keeps fixed trailing windows, so window names the one used: the shortest that reaches the first day, or the longest this workspace may read. | 
**ConversionJourneys** | **map[string]interface{}** | The conversion journeys read for the range and all three conversion kinds, with every journey instead of one page. | 
**CacByChannel** | **map[string]interface{}** | reads holds the CAC by channel read for the range, once for each conversion kind: subscribed, trial_started, purchase. | 
**Meta** | **map[string]interface{}** | windows holds the inventory metrics read with changes and revisions, seven account-local days at a time, for the one advertising account the key may read; otherwise unavailable_reason says why. Change rows name the people who made them, as that read does. | 
**Receipts** | **map[string]interface{}** | Receipts created in the range for the same account, each with the decision receipt read of its action, or null before one is issued. | 
**AuditEvents** | **map[string]interface{}** | The audit export read for the range, redacted as that read is, with every event instead of one page. | 
**AuditVerification** | **map[string]interface{}** | The audit verify read for the whole stored chain. | 

## Methods

### NewGetAttributionRecord200Response

`func NewGetAttributionRecord200Response(manifest GetAttributionRecord200ResponseManifest, monthlyStatements map[string]*interface{}, arrivals map[string]*interface{}, conversionJourneys map[string]*interface{}, cacByChannel map[string]*interface{}, meta map[string]*interface{}, receipts map[string]*interface{}, auditEvents map[string]*interface{}, auditVerification map[string]*interface{}, ) *GetAttributionRecord200Response`

NewGetAttributionRecord200Response instantiates a new GetAttributionRecord200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetAttributionRecord200ResponseWithDefaults

`func NewGetAttributionRecord200ResponseWithDefaults() *GetAttributionRecord200Response`

NewGetAttributionRecord200ResponseWithDefaults instantiates a new GetAttributionRecord200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetManifest

`func (o *GetAttributionRecord200Response) GetManifest() GetAttributionRecord200ResponseManifest`

GetManifest returns the Manifest field if non-nil, zero value otherwise.

### GetManifestOk

`func (o *GetAttributionRecord200Response) GetManifestOk() (*GetAttributionRecord200ResponseManifest, bool)`

GetManifestOk returns a tuple with the Manifest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManifest

`func (o *GetAttributionRecord200Response) SetManifest(v GetAttributionRecord200ResponseManifest)`

SetManifest sets Manifest field to given value.


### GetMonthlyStatements

`func (o *GetAttributionRecord200Response) GetMonthlyStatements() map[string]*interface{}`

GetMonthlyStatements returns the MonthlyStatements field if non-nil, zero value otherwise.

### GetMonthlyStatementsOk

`func (o *GetAttributionRecord200Response) GetMonthlyStatementsOk() (*map[string]*interface{}, bool)`

GetMonthlyStatementsOk returns a tuple with the MonthlyStatements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthlyStatements

`func (o *GetAttributionRecord200Response) SetMonthlyStatements(v map[string]*interface{})`

SetMonthlyStatements sets MonthlyStatements field to given value.


### GetArrivals

`func (o *GetAttributionRecord200Response) GetArrivals() map[string]*interface{}`

GetArrivals returns the Arrivals field if non-nil, zero value otherwise.

### GetArrivalsOk

`func (o *GetAttributionRecord200Response) GetArrivalsOk() (*map[string]*interface{}, bool)`

GetArrivalsOk returns a tuple with the Arrivals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArrivals

`func (o *GetAttributionRecord200Response) SetArrivals(v map[string]*interface{})`

SetArrivals sets Arrivals field to given value.


### GetConversionJourneys

`func (o *GetAttributionRecord200Response) GetConversionJourneys() map[string]*interface{}`

GetConversionJourneys returns the ConversionJourneys field if non-nil, zero value otherwise.

### GetConversionJourneysOk

`func (o *GetAttributionRecord200Response) GetConversionJourneysOk() (*map[string]*interface{}, bool)`

GetConversionJourneysOk returns a tuple with the ConversionJourneys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConversionJourneys

`func (o *GetAttributionRecord200Response) SetConversionJourneys(v map[string]*interface{})`

SetConversionJourneys sets ConversionJourneys field to given value.


### GetCacByChannel

`func (o *GetAttributionRecord200Response) GetCacByChannel() map[string]*interface{}`

GetCacByChannel returns the CacByChannel field if non-nil, zero value otherwise.

### GetCacByChannelOk

`func (o *GetAttributionRecord200Response) GetCacByChannelOk() (*map[string]*interface{}, bool)`

GetCacByChannelOk returns a tuple with the CacByChannel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCacByChannel

`func (o *GetAttributionRecord200Response) SetCacByChannel(v map[string]*interface{})`

SetCacByChannel sets CacByChannel field to given value.


### GetMeta

`func (o *GetAttributionRecord200Response) GetMeta() map[string]*interface{}`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetAttributionRecord200Response) GetMetaOk() (*map[string]*interface{}, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetAttributionRecord200Response) SetMeta(v map[string]*interface{})`

SetMeta sets Meta field to given value.


### GetReceipts

`func (o *GetAttributionRecord200Response) GetReceipts() map[string]*interface{}`

GetReceipts returns the Receipts field if non-nil, zero value otherwise.

### GetReceiptsOk

`func (o *GetAttributionRecord200Response) GetReceiptsOk() (*map[string]*interface{}, bool)`

GetReceiptsOk returns a tuple with the Receipts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceipts

`func (o *GetAttributionRecord200Response) SetReceipts(v map[string]*interface{})`

SetReceipts sets Receipts field to given value.


### GetAuditEvents

`func (o *GetAttributionRecord200Response) GetAuditEvents() map[string]*interface{}`

GetAuditEvents returns the AuditEvents field if non-nil, zero value otherwise.

### GetAuditEventsOk

`func (o *GetAttributionRecord200Response) GetAuditEventsOk() (*map[string]*interface{}, bool)`

GetAuditEventsOk returns a tuple with the AuditEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuditEvents

`func (o *GetAttributionRecord200Response) SetAuditEvents(v map[string]*interface{})`

SetAuditEvents sets AuditEvents field to given value.


### GetAuditVerification

`func (o *GetAttributionRecord200Response) GetAuditVerification() map[string]*interface{}`

GetAuditVerification returns the AuditVerification field if non-nil, zero value otherwise.

### GetAuditVerificationOk

`func (o *GetAttributionRecord200Response) GetAuditVerificationOk() (*map[string]*interface{}, bool)`

GetAuditVerificationOk returns a tuple with the AuditVerification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuditVerification

`func (o *GetAttributionRecord200Response) SetAuditVerification(v map[string]*interface{})`

SetAuditVerification sets AuditVerification field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


