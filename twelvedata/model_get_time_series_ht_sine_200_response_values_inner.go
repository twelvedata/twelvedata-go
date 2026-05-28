// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesHtSine200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesHtSine200ResponseValuesInner{}

// GetTimeSeriesHtSine200ResponseValuesInner struct for GetTimeSeriesHtSine200ResponseValuesInner
type GetTimeSeriesHtSine200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// ht_sine value
	HtSine string `json:"ht_sine"`
	// ht_leadsine value
	HtLeadsine string `json:"ht_leadsine"`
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

type _GetTimeSeriesHtSine200ResponseValuesInner GetTimeSeriesHtSine200ResponseValuesInner

// NewGetTimeSeriesHtSine200ResponseValuesInner instantiates a new GetTimeSeriesHtSine200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesHtSine200ResponseValuesInner(datetime string, htSine string, htLeadsine string) *GetTimeSeriesHtSine200ResponseValuesInner {
	this := GetTimeSeriesHtSine200ResponseValuesInner{}
	this.Datetime = datetime
	this.HtSine = htSine
	this.HtLeadsine = htLeadsine
	return &this
}

// NewGetTimeSeriesHtSine200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesHtSine200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesHtSine200ResponseValuesInnerWithDefaults() *GetTimeSeriesHtSine200ResponseValuesInner {
	this := GetTimeSeriesHtSine200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetHtSine returns the HtSine field value
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetHtSine() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.HtSine
}

// GetHtSineOk returns a tuple with the HtSine field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetHtSineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HtSine, true
}

// SetHtSine sets field value
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetHtSine(v string) {
	o.HtSine = v
}

// GetHtLeadsine returns the HtLeadsine field value
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetHtLeadsine() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.HtLeadsine
}

// GetHtLeadsineOk returns a tuple with the HtLeadsine field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetHtLeadsineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.HtLeadsine, true
}

// SetHtLeadsine sets field value
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetHtLeadsine(v string) {
	o.HtLeadsine = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesHtSine200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesHtSine200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesHtSine200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["ht_sine"] = o.HtSine
	toSerialize["ht_leadsine"] = o.HtLeadsine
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

func (o *GetTimeSeriesHtSine200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"ht_sine",
		"ht_leadsine",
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

	varGetTimeSeriesHtSine200ResponseValuesInner := _GetTimeSeriesHtSine200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesHtSine200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesHtSine200ResponseValuesInner(varGetTimeSeriesHtSine200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesHtSine200ResponseValuesInner struct {
	value *GetTimeSeriesHtSine200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesHtSine200ResponseValuesInner) Get() *GetTimeSeriesHtSine200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesHtSine200ResponseValuesInner) Set(val *GetTimeSeriesHtSine200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesHtSine200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesHtSine200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesHtSine200ResponseValuesInner(val *GetTimeSeriesHtSine200ResponseValuesInner) *NullableGetTimeSeriesHtSine200ResponseValuesInner {
	return &NullableGetTimeSeriesHtSine200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesHtSine200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesHtSine200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
