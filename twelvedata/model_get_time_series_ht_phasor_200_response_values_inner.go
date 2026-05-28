// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesHtPhasor200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesHtPhasor200ResponseValuesInner{}

// GetTimeSeriesHtPhasor200ResponseValuesInner struct for GetTimeSeriesHtPhasor200ResponseValuesInner
type GetTimeSeriesHtPhasor200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// In_phase value
	InPhase string `json:"in_phase"`
	// Quadrature value
	Quadrature string `json:"quadrature"`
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

type _GetTimeSeriesHtPhasor200ResponseValuesInner GetTimeSeriesHtPhasor200ResponseValuesInner

// NewGetTimeSeriesHtPhasor200ResponseValuesInner instantiates a new GetTimeSeriesHtPhasor200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesHtPhasor200ResponseValuesInner(datetime string, inPhase string, quadrature string) *GetTimeSeriesHtPhasor200ResponseValuesInner {
	this := GetTimeSeriesHtPhasor200ResponseValuesInner{}
	this.Datetime = datetime
	this.InPhase = inPhase
	this.Quadrature = quadrature
	return &this
}

// NewGetTimeSeriesHtPhasor200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesHtPhasor200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesHtPhasor200ResponseValuesInnerWithDefaults() *GetTimeSeriesHtPhasor200ResponseValuesInner {
	this := GetTimeSeriesHtPhasor200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetInPhase returns the InPhase field value
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetInPhase() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.InPhase
}

// GetInPhaseOk returns a tuple with the InPhase field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetInPhaseOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InPhase, true
}

// SetInPhase sets field value
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetInPhase(v string) {
	o.InPhase = v
}

// GetQuadrature returns the Quadrature field value
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetQuadrature() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Quadrature
}

// GetQuadratureOk returns a tuple with the Quadrature field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetQuadratureOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Quadrature, true
}

// SetQuadrature sets field value
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetQuadrature(v string) {
	o.Quadrature = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesHtPhasor200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesHtPhasor200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["in_phase"] = o.InPhase
	toSerialize["quadrature"] = o.Quadrature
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

func (o *GetTimeSeriesHtPhasor200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"in_phase",
		"quadrature",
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

	varGetTimeSeriesHtPhasor200ResponseValuesInner := _GetTimeSeriesHtPhasor200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesHtPhasor200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesHtPhasor200ResponseValuesInner(varGetTimeSeriesHtPhasor200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesHtPhasor200ResponseValuesInner struct {
	value *GetTimeSeriesHtPhasor200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesHtPhasor200ResponseValuesInner) Get() *GetTimeSeriesHtPhasor200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesHtPhasor200ResponseValuesInner) Set(val *GetTimeSeriesHtPhasor200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesHtPhasor200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesHtPhasor200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesHtPhasor200ResponseValuesInner(val *GetTimeSeriesHtPhasor200ResponseValuesInner) *NullableGetTimeSeriesHtPhasor200ResponseValuesInner {
	return &NullableGetTimeSeriesHtPhasor200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesHtPhasor200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesHtPhasor200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
