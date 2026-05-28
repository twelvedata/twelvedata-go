# GetTimeSeriesPivotPointsHL200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**PivotPointH** | **int64** | &#x60;1&#x60; if it is a high pivot point, otherwise &#x60;0&#x60; | 
**PivotPointL** | **int64** | &#x60;1&#x60; if it is a low pivot point, otherwise &#x60;0&#x60; | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesPivotPointsHL200ResponseValuesInner

`func NewGetTimeSeriesPivotPointsHL200ResponseValuesInner(datetime string, pivotPointH int64, pivotPointL int64, ) *GetTimeSeriesPivotPointsHL200ResponseValuesInner`

NewGetTimeSeriesPivotPointsHL200ResponseValuesInner instantiates a new GetTimeSeriesPivotPointsHL200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesPivotPointsHL200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesPivotPointsHL200ResponseValuesInnerWithDefaults() *GetTimeSeriesPivotPointsHL200ResponseValuesInner`

NewGetTimeSeriesPivotPointsHL200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesPivotPointsHL200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetPivotPointH

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointH() int64`

GetPivotPointH returns the PivotPointH field if non-nil, zero value otherwise.

### GetPivotPointHOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointHOk() (*int64, bool)`

GetPivotPointHOk returns a tuple with the PivotPointH field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPivotPointH

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetPivotPointH(v int64)`

SetPivotPointH sets PivotPointH field to given value.


### GetPivotPointL

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointL() int64`

GetPivotPointL returns the PivotPointL field if non-nil, zero value otherwise.

### GetPivotPointLOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointLOk() (*int64, bool)`

GetPivotPointLOk returns a tuple with the PivotPointL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPivotPointL

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetPivotPointL(v int64)`

SetPivotPointL sets PivotPointL field to given value.


### GetOpen

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


