# GetTimeSeriesTsf200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Tsf** | **string** | TSF value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesTsf200ResponseValuesInner

`func NewGetTimeSeriesTsf200ResponseValuesInner(datetime string, tsf string, ) *GetTimeSeriesTsf200ResponseValuesInner`

NewGetTimeSeriesTsf200ResponseValuesInner instantiates a new GetTimeSeriesTsf200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesTsf200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesTsf200ResponseValuesInnerWithDefaults() *GetTimeSeriesTsf200ResponseValuesInner`

NewGetTimeSeriesTsf200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesTsf200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetTsf

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetTsf() string`

GetTsf returns the Tsf field if non-nil, zero value otherwise.

### GetTsfOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetTsfOk() (*string, bool)`

GetTsfOk returns a tuple with the Tsf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTsf

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetTsf(v string)`

SetTsf sets Tsf field to given value.


### GetOpen

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesTsf200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesTsf200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesTsf200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesTsf200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesTsf200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesTsf200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesTsf200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


