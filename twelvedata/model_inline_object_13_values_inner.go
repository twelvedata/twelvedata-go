// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"encoding/json"
)

// checks if the InlineObject13ValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &InlineObject13ValuesInner{}

// InlineObject13ValuesInner struct for InlineObject13ValuesInner
type InlineObject13ValuesInner struct {
	// Price at the opening of current bar. Returned when `include_ohlc` is `true`.
	Open *string `json:"open,omitempty"`
	// Highest price which occurred during the current bar. Returned when `include_ohlc` is `true`.
	High *string `json:"high,omitempty"`
	// Lowest price which occurred during the current bar. Returned when `include_ohlc` is `true`.
	Low *string `json:"low,omitempty"`
	// Close price at the end of the bar. Returned when `include_ohlc` is `true`.
	Close *string `json:"close,omitempty"`
	// Trading volume which occurred during the current bar. Returned when `include_ohlc` is `true`.
	Volume   *string `json:"volume,omitempty"`
	Datetime *string `json:"datetime,omitempty"`
	Mavp     *string `json:"mavp,omitempty"`
}

// NewInlineObject13ValuesInner instantiates a new InlineObject13ValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewInlineObject13ValuesInner() *InlineObject13ValuesInner {
	this := InlineObject13ValuesInner{}
	return &this
}

// NewInlineObject13ValuesInnerWithDefaults instantiates a new InlineObject13ValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewInlineObject13ValuesInnerWithDefaults() *InlineObject13ValuesInner {
	this := InlineObject13ValuesInner{}
	return &this
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *InlineObject13ValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *InlineObject13ValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *InlineObject13ValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *InlineObject13ValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *InlineObject13ValuesInner) SetVolume(v string) {
	o.Volume = &v
}

// GetDatetime returns the Datetime field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetDatetime() string {
	if o == nil || IsNil(o.Datetime) {
		var ret string
		return ret
	}
	return *o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil || IsNil(o.Datetime) {
		return nil, false
	}
	return o.Datetime, true
}

// HasDatetime returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasDatetime() bool {
	if o != nil && !IsNil(o.Datetime) {
		return true
	}

	return false
}

// SetDatetime gets a reference to the given string and assigns it to the Datetime field.
func (o *InlineObject13ValuesInner) SetDatetime(v string) {
	o.Datetime = &v
}

// GetMavp returns the Mavp field value if set, zero value otherwise.
func (o *InlineObject13ValuesInner) GetMavp() string {
	if o == nil || IsNil(o.Mavp) {
		var ret string
		return ret
	}
	return *o.Mavp
}

// GetMavpOk returns a tuple with the Mavp field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *InlineObject13ValuesInner) GetMavpOk() (*string, bool) {
	if o == nil || IsNil(o.Mavp) {
		return nil, false
	}
	return o.Mavp, true
}

// HasMavp returns a boolean if a field has been set.
func (o *InlineObject13ValuesInner) HasMavp() bool {
	if o != nil && !IsNil(o.Mavp) {
		return true
	}

	return false
}

// SetMavp gets a reference to the given string and assigns it to the Mavp field.
func (o *InlineObject13ValuesInner) SetMavp(v string) {
	o.Mavp = &v
}

func (o InlineObject13ValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o InlineObject13ValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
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
	if !IsNil(o.Datetime) {
		toSerialize["datetime"] = o.Datetime
	}
	if !IsNil(o.Mavp) {
		toSerialize["mavp"] = o.Mavp
	}
	return toSerialize, nil
}

type NullableInlineObject13ValuesInner struct {
	value *InlineObject13ValuesInner
	isSet bool
}

func (v NullableInlineObject13ValuesInner) Get() *InlineObject13ValuesInner {
	return v.value
}

func (v *NullableInlineObject13ValuesInner) Set(val *InlineObject13ValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableInlineObject13ValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableInlineObject13ValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableInlineObject13ValuesInner(val *InlineObject13ValuesInner) *NullableInlineObject13ValuesInner {
	return &NullableInlineObject13ValuesInner{value: val, isSet: true}
}

func (v NullableInlineObject13ValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableInlineObject13ValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
