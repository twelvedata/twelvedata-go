// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesMinMaxIndex200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesMinMaxIndex200ResponseValuesInner{}

// GetTimeSeriesMinMaxIndex200ResponseValuesInner struct for GetTimeSeriesMinMaxIndex200ResponseValuesInner
type GetTimeSeriesMinMaxIndex200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// Index of the lowest value over the specified period
	Minidx string `json:"minidx"`
	// Index of the highest value over the specified period
	Maxidx string `json:"maxidx"`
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

type _GetTimeSeriesMinMaxIndex200ResponseValuesInner GetTimeSeriesMinMaxIndex200ResponseValuesInner

// NewGetTimeSeriesMinMaxIndex200ResponseValuesInner instantiates a new GetTimeSeriesMinMaxIndex200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesMinMaxIndex200ResponseValuesInner(datetime string, minidx string, maxidx string) *GetTimeSeriesMinMaxIndex200ResponseValuesInner {
	this := GetTimeSeriesMinMaxIndex200ResponseValuesInner{}
	this.Datetime = datetime
	this.Minidx = minidx
	this.Maxidx = maxidx
	return &this
}

// NewGetTimeSeriesMinMaxIndex200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesMinMaxIndex200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesMinMaxIndex200ResponseValuesInnerWithDefaults() *GetTimeSeriesMinMaxIndex200ResponseValuesInner {
	this := GetTimeSeriesMinMaxIndex200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetMinidx returns the Minidx field value
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetMinidx() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Minidx
}

// GetMinidxOk returns a tuple with the Minidx field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetMinidxOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Minidx, true
}

// SetMinidx sets field value
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetMinidx(v string) {
	o.Minidx = v
}

// GetMaxidx returns the Maxidx field value
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetMaxidx() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Maxidx
}

// GetMaxidxOk returns a tuple with the Maxidx field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetMaxidxOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Maxidx, true
}

// SetMaxidx sets field value
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetMaxidx(v string) {
	o.Maxidx = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesMinMaxIndex200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesMinMaxIndex200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["minidx"] = o.Minidx
	toSerialize["maxidx"] = o.Maxidx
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

func (o *GetTimeSeriesMinMaxIndex200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"minidx",
		"maxidx",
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

	varGetTimeSeriesMinMaxIndex200ResponseValuesInner := _GetTimeSeriesMinMaxIndex200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesMinMaxIndex200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesMinMaxIndex200ResponseValuesInner(varGetTimeSeriesMinMaxIndex200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner struct {
	value *GetTimeSeriesMinMaxIndex200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner) Get() *GetTimeSeriesMinMaxIndex200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner) Set(val *GetTimeSeriesMinMaxIndex200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesMinMaxIndex200ResponseValuesInner(val *GetTimeSeriesMinMaxIndex200ResponseValuesInner) *NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner {
	return &NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesMinMaxIndex200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
