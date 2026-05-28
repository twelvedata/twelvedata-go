# GetTimeSeriesHeikinashiCandles200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Heikinhighs** | **string** | Heikin-Ashi highs value | 
**Heikinopens** | **string** | Heikin-Ashi opens value | 
**Heikincloses** | **string** | Heikin-Ashi closes value | 
**Heikinlows** | **string** | Heikin-Ashi lows value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesHeikinashiCandles200ResponseValuesInner

`func NewGetTimeSeriesHeikinashiCandles200ResponseValuesInner(datetime string, heikinhighs string, heikinopens string, heikincloses string, heikinlows string, ) *GetTimeSeriesHeikinashiCandles200ResponseValuesInner`

NewGetTimeSeriesHeikinashiCandles200ResponseValuesInner instantiates a new GetTimeSeriesHeikinashiCandles200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesHeikinashiCandles200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesHeikinashiCandles200ResponseValuesInnerWithDefaults() *GetTimeSeriesHeikinashiCandles200ResponseValuesInner`

NewGetTimeSeriesHeikinashiCandles200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesHeikinashiCandles200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetHeikinhighs

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinhighs() string`

GetHeikinhighs returns the Heikinhighs field if non-nil, zero value otherwise.

### GetHeikinhighsOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinhighsOk() (*string, bool)`

GetHeikinhighsOk returns a tuple with the Heikinhighs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikinhighs

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetHeikinhighs(v string)`

SetHeikinhighs sets Heikinhighs field to given value.


### GetHeikinopens

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinopens() string`

GetHeikinopens returns the Heikinopens field if non-nil, zero value otherwise.

### GetHeikinopensOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinopensOk() (*string, bool)`

GetHeikinopensOk returns a tuple with the Heikinopens field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikinopens

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetHeikinopens(v string)`

SetHeikinopens sets Heikinopens field to given value.


### GetHeikincloses

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikincloses() string`

GetHeikincloses returns the Heikincloses field if non-nil, zero value otherwise.

### GetHeikinclosesOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinclosesOk() (*string, bool)`

GetHeikinclosesOk returns a tuple with the Heikincloses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikincloses

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetHeikincloses(v string)`

SetHeikincloses sets Heikincloses field to given value.


### GetHeikinlows

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinlows() string`

GetHeikinlows returns the Heikinlows field if non-nil, zero value otherwise.

### GetHeikinlowsOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHeikinlowsOk() (*string, bool)`

GetHeikinlowsOk returns a tuple with the Heikinlows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeikinlows

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetHeikinlows(v string)`

SetHeikinlows sets Heikinlows field to given value.


### GetOpen

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesHeikinashiCandles200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


