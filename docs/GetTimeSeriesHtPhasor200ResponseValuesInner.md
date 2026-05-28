# GetTimeSeriesHtPhasor200ResponseValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**InPhase** | **string** | In_phase value | 
**Quadrature** | **string** | Quadrature value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewGetTimeSeriesHtPhasor200ResponseValuesInner

`func NewGetTimeSeriesHtPhasor200ResponseValuesInner(datetime string, inPhase string, quadrature string, ) *GetTimeSeriesHtPhasor200ResponseValuesInner`

NewGetTimeSeriesHtPhasor200ResponseValuesInner instantiates a new GetTimeSeriesHtPhasor200ResponseValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetTimeSeriesHtPhasor200ResponseValuesInnerWithDefaults

`func NewGetTimeSeriesHtPhasor200ResponseValuesInnerWithDefaults() *GetTimeSeriesHtPhasor200ResponseValuesInner`

NewGetTimeSeriesHtPhasor200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesHtPhasor200ResponseValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetInPhase

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetInPhase() string`

GetInPhase returns the InPhase field if non-nil, zero value otherwise.

### GetInPhaseOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetInPhaseOk() (*string, bool)`

GetInPhaseOk returns a tuple with the InPhase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInPhase

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetInPhase(v string)`

SetInPhase sets InPhase field to given value.


### GetQuadrature

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetQuadrature() string`

GetQuadrature returns the Quadrature field if non-nil, zero value otherwise.

### GetQuadratureOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetQuadratureOk() (*string, bool)`

GetQuadratureOk returns a tuple with the Quadrature field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuadrature

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetQuadrature(v string)`

SetQuadrature sets Quadrature field to given value.


### GetOpen

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


