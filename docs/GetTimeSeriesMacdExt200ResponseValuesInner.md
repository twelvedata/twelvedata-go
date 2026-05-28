# GetTimeSeriesMacdExt200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Macd** | **string** | MACD value | 
**MacdSignal** | **string** | MACD signal line value | 
**MacdHist** | **string** | MACD histogram value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesMacdExt200ResponseValuesInner

`func NewGetTimeSeriesMacdExt200ResponseValuesInner(datetime string, macd string, macdSignal string, macdHist string, ) *GetTimeSeriesMacdExt200ResponseValuesInner`

NewGetTimeSeriesMacdExt200ResponseValuesInner instantiates a new GetTimeSeriesMacdExt200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesMacdExt200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesMacdExt200ResponseValuesInnerWithDefaults() *GetTimeSeriesMacdExt200ResponseValuesInner`

NewGetTimeSeriesMacdExt200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesMacdExt200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetMacd

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetMacd() string`

GetMacd returns the Macd field if non-nil, zero value otherwise.

### GetMacdOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetMacdOk() (*string, bool)`

GetMacdOk returns a tuple with the Macd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacd

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetMacd(v string)`

SetMacd sets Macd field to given value.


### GetMacdSignal

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetMacdSignal() string`

GetMacdSignal returns the MacdSignal field if non-nil, zero value otherwise.

### GetMacdSignalOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetMacdSignalOk() (*string, bool)`

GetMacdSignalOk returns a tuple with the MacdSignal field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacdSignal

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetMacdSignal(v string)`

SetMacdSignal sets MacdSignal field to given value.


### GetMacdHist

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetMacdHist() string`

GetMacdHist returns the MacdHist field if non-nil, zero value otherwise.

### GetMacdHistOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetMacdHistOk() (*string, bool)`

GetMacdHistOk returns a tuple with the MacdHist field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacdHist

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetMacdHist(v string)`

SetMacdHist sets MacdHist field to given value.


### GetOpen

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesMacdExt200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


