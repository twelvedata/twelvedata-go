# InlineObject12ValuesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Datetime** | **string** | Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened | 
**Cosh** | **string** | COSH value | 
**Open** | Pointer to **string** | Price at the opening of current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**High** | Pointer to **string** | Highest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Low** | Pointer to **string** | Lowest price which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Close** | Pointer to **string** | Close price at the end of the bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 
**Volume** | Pointer to **string** | Trading volume which occurred during the current bar. Returned when &#x60;include_ohlc&#x60; is &#x60;true&#x60;. | [optional] 

## Methods

### NewInlineObject12ValuesInner

`func NewInlineObject12ValuesInner(datetime string, cosh string, ) *InlineObject12ValuesInner`

NewInlineObject12ValuesInner instantiates a new InlineObject12ValuesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInlineObject12ValuesInnerWithDefaults

`func NewInlineObject12ValuesInnerWithDefaults() *InlineObject12ValuesInner`

NewInlineObject12ValuesInnerWithDefaults instantiates a new InlineObject12ValuesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDatetime

`func (o *InlineObject12ValuesInner) GetDatetime() string`

GetDatetime returns the Datetime field if non-nil, zero value otherwise.

### GetDatetimeOk

`func (o *InlineObject12ValuesInner) GetDatetimeOk() (*string, bool)`

GetDatetimeOk returns a tuple with the Datetime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatetime

`func (o *InlineObject12ValuesInner) SetDatetime(v string)`

SetDatetime sets Datetime field to given value.


### GetCosh

`func (o *InlineObject12ValuesInner) GetCosh() string`

GetCosh returns the Cosh field if non-nil, zero value otherwise.

### GetCoshOk

`func (o *InlineObject12ValuesInner) GetCoshOk() (*string, bool)`

GetCoshOk returns a tuple with the Cosh field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCosh

`func (o *InlineObject12ValuesInner) SetCosh(v string)`

SetCosh sets Cosh field to given value.


### GetOpen

`func (o *InlineObject12ValuesInner) GetOpen() string`

GetOpen returns the Open field if non-nil, zero value otherwise.

### GetOpenOk

`func (o *InlineObject12ValuesInner) GetOpenOk() (*string, bool)`

GetOpenOk returns a tuple with the Open field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpen

`func (o *InlineObject12ValuesInner) SetOpen(v string)`

SetOpen sets Open field to given value.

### HasOpen

`func (o *InlineObject12ValuesInner) HasOpen() bool`

HasOpen returns a boolean if a field has been set.

### GetHigh

`func (o *InlineObject12ValuesInner) GetHigh() string`

GetHigh returns the High field if non-nil, zero value otherwise.

### GetHighOk

`func (o *InlineObject12ValuesInner) GetHighOk() (*string, bool)`

GetHighOk returns a tuple with the High field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHigh

`func (o *InlineObject12ValuesInner) SetHigh(v string)`

SetHigh sets High field to given value.

### HasHigh

`func (o *InlineObject12ValuesInner) HasHigh() bool`

HasHigh returns a boolean if a field has been set.

### GetLow

`func (o *InlineObject12ValuesInner) GetLow() string`

GetLow returns the Low field if non-nil, zero value otherwise.

### GetLowOk

`func (o *InlineObject12ValuesInner) GetLowOk() (*string, bool)`

GetLowOk returns a tuple with the Low field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLow

`func (o *InlineObject12ValuesInner) SetLow(v string)`

SetLow sets Low field to given value.

### HasLow

`func (o *InlineObject12ValuesInner) HasLow() bool`

HasLow returns a boolean if a field has been set.

### GetClose

`func (o *InlineObject12ValuesInner) GetClose() string`

GetClose returns the Close field if non-nil, zero value otherwise.

### GetCloseOk

`func (o *InlineObject12ValuesInner) GetCloseOk() (*string, bool)`

GetCloseOk returns a tuple with the Close field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClose

`func (o *InlineObject12ValuesInner) SetClose(v string)`

SetClose sets Close field to given value.

### HasClose

`func (o *InlineObject12ValuesInner) HasClose() bool`

HasClose returns a boolean if a field has been set.

### GetVolume

`func (o *InlineObject12ValuesInner) GetVolume() string`

GetVolume returns the Volume field if non-nil, zero value otherwise.

### GetVolumeOk

`func (o *InlineObject12ValuesInner) GetVolumeOk() (*string, bool)`

GetVolumeOk returns a tuple with the Volume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolume

`func (o *InlineObject12ValuesInner) SetVolume(v string)`

SetVolume sets Volume field to given value.

### HasVolume

`func (o *InlineObject12ValuesInner) HasVolume() bool`

HasVolume returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


