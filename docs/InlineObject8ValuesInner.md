# InlineObject8ValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Acos** | **string** | ACOS value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewInlineObject8ValuesInner

`func NewInlineObject8ValuesInner(datetime string, acos string, ) *InlineObject8ValuesInner`

NewInlineObject8ValuesInner instantiates a new InlineObject8ValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInlineObject8ValuesInnerWithDefaults

`func NewInlineObject8ValuesInnerWithDefaults() *InlineObject8ValuesInner`

NewInlineObject8ValuesInnerWithDefaults instantiates a new InlineObject8ValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *InlineObject8ValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *InlineObject8ValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *InlineObject8ValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetAcos

`func (o *InlineObject8ValuesInner) GetAcos() string`

GetAcos returns the Acos field if non-nil, zero value otherwise.

### GetAcosOk

`func (o *InlineObject8ValuesInner) GetAcosOk() (*string, bool)`

GetAcosOk returns a tuple with the Acos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcos

`func (o *InlineObject8ValuesInner) SetAcos(v string)`

SetAcos sets Acos field to given value.


### GetOpen

`func (o *InlineObject8ValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *InlineObject8ValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *InlineObject8ValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *InlineObject8ValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *InlineObject8ValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *InlineObject8ValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *InlineObject8ValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *InlineObject8ValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *InlineObject8ValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *InlineObject8ValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *InlineObject8ValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *InlineObject8ValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *InlineObject8ValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *InlineObject8ValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *InlineObject8ValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *InlineObject8ValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *InlineObject8ValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *InlineObject8ValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *InlineObject8ValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *InlineObject8ValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


