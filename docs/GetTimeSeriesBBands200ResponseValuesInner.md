# GetTimeSeriesBBands200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**UpperBand** | **string** | Upper band value | 
**MiddleBand** | **string** | Middle band value | 
**LowerBand** | **string** | Lower band value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesBBands200ResponseValuesInner

`func NewGetTimeSeriesBBands200ResponseValuesInner(datetime string, upperBand string, middleBand string, lowerBand string, ) *GetTimeSeriesBBands200ResponseValuesInner`

NewGetTimeSeriesBBands200ResponseValuesInner instantiates a new GetTimeSeriesBBands200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesBBands200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesBBands200ResponseValuesInnerWithDefaults() *GetTimeSeriesBBands200ResponseValuesInner`

NewGetTimeSeriesBBands200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesBBands200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetUpperBand

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetUpperBand() string`

GetUpperBand returns the UpperBand field if non-nil, zero value otherwise.

### GetUpperBandOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetUpperBandOk() (*string, bool)`

GetUpperBandOk returns a tuple with the UpperBand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpperBand

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetUpperBand(v string)`

SetUpperBand sets UpperBand field to given value.


### GetMiddleBand

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetMiddleBand() string`

GetMiddleBand returns the MiddleBand field if non-nil, zero value otherwise.

### GetMiddleBandOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetMiddleBandOk() (*string, bool)`

GetMiddleBandOk returns a tuple with the MiddleBand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMiddleBand

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetMiddleBand(v string)`

SetMiddleBand sets MiddleBand field to given value.


### GetLowerBand

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLowerBand() string`

GetLowerBand returns the LowerBand field if non-nil, zero value otherwise.

### GetLowerBandOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLowerBandOk() (*string, bool)`

GetLowerBandOk returns a tuple with the LowerBand field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLowerBand

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetLowerBand(v string)`

SetLowerBand sets LowerBand field to given value.


### GetOpen

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesBBands200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesBBands200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesBBands200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesBBands200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesBBands200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesBBands200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesBBands200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


