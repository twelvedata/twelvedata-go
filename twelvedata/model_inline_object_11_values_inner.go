// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the InlineObject11ValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &InlineObject11ValuesInner{}

// InlineObject11ValuesInner struct for InlineObject11ValuesInner
type InlineObject11ValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// COS value
	Cos string `json:"cos"`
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

type _InlineObject11ValuesInner InlineObject11ValuesInner

// NewInlineObject11ValuesInner instantiates a new InlineObject11ValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewInlineObject11ValuesInner(datetime string, cos string) *InlineObject11ValuesInner {
	this := InlineObject11ValuesInner{}
	this.Datetime = datetime
	this.Cos = cos
	return &this
}

// NewInlineObject11ValuesInnerWithDefaults instantiates a new InlineObject11ValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewInlineObject11ValuesInnerWithDefaults() *InlineObject11ValuesInner {
	this := InlineObject11ValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *InlineObject11ValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *InlineObject11ValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetCos returns the Cos field value
func (o *InlineObject11ValuesInner) GetCos() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Cos
}

// GetCosOk returns a tuple with the Cos field value
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetCosOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Cos, true
}

// SetCos sets field value
func (o *InlineObject11ValuesInner) SetCos(v string) {
	o.Cos = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *InlineObject11ValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *InlineObject11ValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *InlineObject11ValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *InlineObject11ValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *InlineObject11ValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *InlineObject11ValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *InlineObject11ValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *InlineObject11ValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *InlineObject11ValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *InlineObject11ValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *InlineObject11ValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *InlineObject11ValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *InlineObject11ValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject11ValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *InlineObject11ValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *InlineObject11ValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o InlineObject11ValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InlineObject11ValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["cos"] = o.Cos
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

func (o *InlineObject11ValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"cos",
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

	varInlineObject11ValuesInner := _InlineObject11ValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varInlineObject11ValuesInner)

	if err != nil {
		return err
	}

	*o = InlineObject11ValuesInner(varInlineObject11ValuesInner)

	return err
}

type NullableInlineObject11ValuesInner struct {
	value *InlineObject11ValuesInner
	isSet bool
}

func (v NullableInlineObject11ValuesInner) Get() *InlineObject11ValuesInner {
	return v.value
}

func (v *NullableInlineObject11ValuesInner) Set(val *InlineObject11ValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableInlineObject11ValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableInlineObject11ValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableInlineObject11ValuesInner(val *InlineObject11ValuesInner) *NullableInlineObject11ValuesInner {
	return &NullableInlineObject11ValuesInner{value: val, isSet: true}
}

func (v NullableInlineObject11ValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableInlineObject11ValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
