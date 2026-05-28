# GetTimeSeriesLn200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Ln** | **string** | Natural logarithm value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesLn200ResponseValuesInner

`func NewGetTimeSeriesLn200ResponseValuesInner(datetime string, ln string, ) *GetTimeSeriesLn200ResponseValuesInner`

NewGetTimeSeriesLn200ResponseValuesInner instantiates a new GetTimeSeriesLn200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesLn200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesLn200ResponseValuesInnerWithDefaults() *GetTimeSeriesLn200ResponseValuesInner`

NewGetTimeSeriesLn200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesLn200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetLn

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetLn() string`

GetLn returns the Ln field if non-nil, zero value otherwise.

### GetLnOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetLnOk() (*string, bool)`

GetLnOk returns a tuple with the Ln field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLn

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetLn(v string)`

SetLn sets Ln field to given value.


### GetOpen

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesLn200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesLn200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesLn200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesLn200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesLn200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesLn200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesLn200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


