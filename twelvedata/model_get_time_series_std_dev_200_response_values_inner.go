// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesStdDev200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesStdDev200ResponseValuesInner{}

// GetTimeSeriesStdDev200ResponseValuesInner struct for GetTimeSeriesStdDev200ResponseValuesInner
type GetTimeSeriesStdDev200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// Standard Deviation value
	Stddev string `json:"stddev"`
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

type _GetTimeSeriesStdDev200ResponseValuesInner GetTimeSeriesStdDev200ResponseValuesInner

// NewGetTimeSeriesStdDev200ResponseValuesInner instantiates a new GetTimeSeriesStdDev200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesStdDev200ResponseValuesInner(datetime string, stddev string) *GetTimeSeriesStdDev200ResponseValuesInner {
	this := GetTimeSeriesStdDev200ResponseValuesInner{}
	this.Datetime = datetime
	this.Stddev = stddev
	return &this
}

// NewGetTimeSeriesStdDev200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesStdDev200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesStdDev200ResponseValuesInnerWithDefaults() *GetTimeSeriesStdDev200ResponseValuesInner {
	this := GetTimeSeriesStdDev200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetStddev returns the Stddev field value
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetStddev() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Stddev
}

// GetStddevOk returns a tuple with the Stddev field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetStddevOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Stddev, true
}

// SetStddev sets field value
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetStddev(v string) {
	o.Stddev = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesStdDev200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesStdDev200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesStdDev200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["stddev"] = o.Stddev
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

func (o *GetTimeSeriesStdDev200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"stddev",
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

	varGetTimeSeriesStdDev200ResponseValuesInner := _GetTimeSeriesStdDev200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesStdDev200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesStdDev200ResponseValuesInner(varGetTimeSeriesStdDev200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesStdDev200ResponseValuesInner struct {
	value *GetTimeSeriesStdDev200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesStdDev200ResponseValuesInner) Get() *GetTimeSeriesStdDev200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesStdDev200ResponseValuesInner) Set(val *GetTimeSeriesStdDev200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesStdDev200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesStdDev200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesStdDev200ResponseValuesInner(val *GetTimeSeriesStdDev200ResponseValuesInner) *NullableGetTimeSeriesStdDev200ResponseValuesInner {
	return &NullableGetTimeSeriesStdDev200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesStdDev200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesStdDev200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
