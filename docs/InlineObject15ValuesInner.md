# InlineObject15ValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Sinh** | **string** | SINH value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewInlineObject15ValuesInner

`func NewInlineObject15ValuesInner(datetime string, sinh string, ) *InlineObject15ValuesInner`

NewInlineObject15ValuesInner instantiates a new InlineObject15ValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInlineObject15ValuesInnerWithDefaults

`func NewInlineObject15ValuesInnerWithDefaults() *InlineObject15ValuesInner`

NewInlineObject15ValuesInnerWithDefaults instantiates a new InlineObject15ValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *InlineObject15ValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *InlineObject15ValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *InlineObject15ValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetSinh

`func (o *InlineObject15ValuesInner) GetSinh() string`

GetSinh returns the Sinh field if non-nil, zero value otherwise.

### GetSinhOk

`func (o *InlineObject15ValuesInner) GetSinhOk() (*string, bool)`

GetSinhOk returns a tuple with the Sinh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSinh

`func (o *InlineObject15ValuesInner) SetSinh(v string)`

SetSinh sets Sinh field to given value.


### GetOpen

`func (o *InlineObject15ValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *InlineObject15ValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *InlineObject15ValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *InlineObject15ValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *InlineObject15ValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *InlineObject15ValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *InlineObject15ValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *InlineObject15ValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *InlineObject15ValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *InlineObject15ValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *InlineObject15ValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *InlineObject15ValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *InlineObject15ValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *InlineObject15ValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *InlineObject15ValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *InlineObject15ValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *InlineObject15ValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *InlineObject15ValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *InlineObject15ValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *InlineObject15ValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


