# GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Supertrend** | **string** | SuperTrend value | 
**Heikinhighs** | **string** | Heikin-Ashi high values | 
**Heikinopens** | **string** | Heikin-Ashi open values | 
**Heikincloses** | **string** | Heikin-Ashi close values | 
**Heikinlows** | **string** | Heikin-Ashi low values | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner

`func NewGetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner(datetime string, supertrend string, heikinhighs string, heikinopens string, heikincloses string, heikinlows string, ) *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner`

NewGetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner instantiates a new GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInnerWithDefaults() *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner`

NewGetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetSupertrend

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetSupertrend() string`

GetSupertrend returns the Supertrend field if non-nil, zero value otherwise.

### GetSupertrendOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetSupertrendOk() (*string, bool)`

GetSupertrendOk returns a tuple with the Supertrend field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupertrend

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetSupertrend(v string)`

SetSupertrend sets Supertrend field to given value.


### GetHeikinhighs

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinhighs() string`

GetHeikinhighs returns the Heikinhighs field if non-nil, zero value otherwise.

### GetHeikinhighsOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinhighsOk() (*string, bool)`

GetHeikinhighsOk returns a tuple with the Heikinhighs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikinhighs

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetHeikinhighs(v string)`

SetHeikinhighs sets Heikinhighs field to given value.


### GetHeikinopens

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinopens() string`

GetHeikinopens returns the Heikinopens field if non-nil, zero value otherwise.

### GetHeikinopensOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinopensOk() (*string, bool)`

GetHeikinopensOk returns a tuple with the Heikinopens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikinopens

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetHeikinopens(v string)`

SetHeikinopens sets Heikinopens field to given value.


### GetHeikincloses

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikincloses() string`

GetHeikincloses returns the Heikincloses field if non-nil, zero value otherwise.

### GetHeikinclosesOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinclosesOk() (*string, bool)`

GetHeikinclosesOk returns a tuple with the Heikincloses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikincloses

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetHeikincloses(v string)`

SetHeikincloses sets Heikincloses field to given value.


### GetHeikinlows

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinlows() string`

GetHeikinlows returns the Heikinlows field if non-nil, zero value otherwise.

### GetHeikinlowsOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHeikinlowsOk() (*string, bool)`

GetHeikinlowsOk returns a tuple with the Heikinlows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikinlows

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetHeikinlows(v string)`

SetHeikinlows sets Heikinlows field to given value.


### GetOpen

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesSuperTrendHeikinAshiCandles200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


