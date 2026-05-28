// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesPivotPointsHL200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesPivotPointsHL200ResponseValuesInner{}

// GetTimeSeriesPivotPointsHL200ResponseValuesInner struct for GetTimeSeriesPivotPointsHL200ResponseValuesInner
type GetTimeSeriesPivotPointsHL200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// `1` if it is a high pivot point, otherwise `0`
	PivotPointH int64 `json:"pivot_point_h"`
	// `1` if it is a low pivot point, otherwise `0`
	PivotPointL int64 `json:"pivot_point_l"`
	// Price at the opening of current bar. Returned when `include_ohlc` is `true`.
	Open *string `json:"open,omitempty"`
	// Highest price which occurred during the current bar. Returned when `include_ohlc` is `true`.
	High *string `json:"high,omitempty"`
	// Lowest price which occurred during the current bar. Returned when `include_ohlc` is `true`.
	Low *string `json:"low,omitempty"`
	// Close price at the end of the bar. Returned when `include_ohlc` is `true`.
	Close *string `json:"close,omitempty"`
	// Trading volume which occurred during the current bar. Returned when `include_ohlc` is `true`.
	Volume *string `json:"volume,omitempty"`
}

type _GetTimeSeriesPivotPointsHL200ResponseValuesInner GetTimeSeriesPivotPointsHL200ResponseValuesInner

// NewGetTimeSeriesPivotPointsHL200ResponseValuesInner instantiates a new GetTimeSeriesPivotPointsHL200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesPivotPointsHL200ResponseValuesInner(datetime string, pivotPointH int64, pivotPointL int64) *GetTimeSeriesPivotPointsHL200ResponseValuesInner {
	this := GetTimeSeriesPivotPointsHL200ResponseValuesInner{}
	this.Datetime = datetime
	this.PivotPointH = pivotPointH
	this.PivotPointL = pivotPointL
	return &this
}

// NewGetTimeSeriesPivotPointsHL200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesPivotPointsHL200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesPivotPointsHL200ResponseValuesInnerWithDefaults() *GetTimeSeriesPivotPointsHL200ResponseValuesInner {
	this := GetTimeSeriesPivotPointsHL200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetPivotPointH returns the PivotPointH field value
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointH() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.PivotPointH
}

// GetPivotPointHOk returns a tuple with the PivotPointH field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointHOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PivotPointH, true
}

// SetPivotPointH sets field value
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetPivotPointH(v int64) {
	o.PivotPointH = v
}

// GetPivotPointL returns the PivotPointL field value
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointL() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.PivotPointL
}

// GetPivotPointLOk returns a tuple with the PivotPointL field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetPivotPointLOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PivotPointL, true
}

// SetPivotPointL sets field value
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetPivotPointL(v int64) {
	o.PivotPointL = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesPivotPointsHL200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesPivotPointsHL200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["pivot_point_h"] = o.PivotPointH
	toSerialize["pivot_point_l"] = o.PivotPointL
	if !IsNil(o.Open) {
		toSerialize["open"] = o.Open
	}
	if !IsNil(o.High) {
		toSerialize["high"] = o.High
	}
	if !IsNil(o.Low) {
		toSerialize["low"] = o.Low
	}
	if !IsNil(o.Close) {
		toSerialize["close"] = o.Close
	}
	if !IsNil(o.Volume) {
		toSerialize["volume"] = o.Volume
	}
	return toSerialize, nil
}

func (o *GetTimeSeriesPivotPointsHL200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"pivot_point_h",
		"pivot_point_l",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err
	}

	for _, requiredProperty := range requiredProperties {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varGetTimeSeriesPivotPointsHL200ResponseValuesInner := _GetTimeSeriesPivotPointsHL200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesPivotPointsHL200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesPivotPointsHL200ResponseValuesInner(varGetTimeSeriesPivotPointsHL200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner struct {
	value *GetTimeSeriesPivotPointsHL200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner) Get() *GetTimeSeriesPivotPointsHL200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner) Set(val *GetTimeSeriesPivotPointsHL200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesPivotPointsHL200ResponseValuesInner(val *GetTimeSeriesPivotPointsHL200ResponseValuesInner) *NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner {
	return &NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesPivotPointsHL200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
