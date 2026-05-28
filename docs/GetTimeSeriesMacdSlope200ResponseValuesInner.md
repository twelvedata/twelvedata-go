# GetTimeSeriesMacdSlope200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**MacdSlope** | **string** | MACD slope value | 
**MacdSignalSlope** | **string** | MACD signal slope value | 
**MacdHistSlope** | **string** | MACD histogram slope value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesMacdSlope200ResponseValuesInner

`func NewGetTimeSeriesMacdSlope200ResponseValuesInner(datetime string, macdSlope string, macdSignalSlope string, macdHistSlope string, ) *GetTimeSeriesMacdSlope200ResponseValuesInner`

NewGetTimeSeriesMacdSlope200ResponseValuesInner instantiates a new GetTimeSeriesMacdSlope200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesMacdSlope200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesMacdSlope200ResponseValuesInnerWithDefaults() *GetTimeSeriesMacdSlope200ResponseValuesInner`

NewGetTimeSeriesMacdSlope200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesMacdSlope200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetMacdSlope

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetMacdSlope() string`

GetMacdSlope returns the MacdSlope field if non-nil, zero value otherwise.

### GetMacdSlopeOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetMacdSlopeOk() (*string, bool)`

GetMacdSlopeOk returns a tuple with the MacdSlope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacdSlope

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetMacdSlope(v string)`

SetMacdSlope sets MacdSlope field to given value.


### GetMacdSignalSlope

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetMacdSignalSlope() string`

GetMacdSignalSlope returns the MacdSignalSlope field if non-nil, zero value otherwise.

### GetMacdSignalSlopeOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetMacdSignalSlopeOk() (*string, bool)`

GetMacdSignalSlopeOk returns a tuple with the MacdSignalSlope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacdSignalSlope

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetMacdSignalSlope(v string)`

SetMacdSignalSlope sets MacdSignalSlope field to given value.


### GetMacdHistSlope

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetMacdHistSlope() string`

GetMacdHistSlope returns the MacdHistSlope field if non-nil, zero value otherwise.

### GetMacdHistSlopeOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetMacdHistSlopeOk() (*string, bool)`

GetMacdHistSlopeOk returns a tuple with the MacdHistSlope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacdHistSlope

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetMacdHistSlope(v string)`

SetMacdHistSlope sets MacdHistSlope field to given value.


### GetOpen

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesMacdSlope200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


