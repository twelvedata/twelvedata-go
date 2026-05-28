// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesBBands200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesBBands200ResponseValuesInner{}

// GetTimeSeriesBBands200ResponseValuesInner struct for GetTimeSeriesBBands200ResponseValuesInner
type GetTimeSeriesBBands200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// Upper band value
	UpperBand string `json:"upper_band"`
	// Middle band value
	MiddleBand string `json:"middle_band"`
	// Lower band value
	LowerBand string `json:"lower_band"`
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

type _GetTimeSeriesBBands200ResponseValuesInner GetTimeSeriesBBands200ResponseValuesInner

// NewGetTimeSeriesBBands200ResponseValuesInner instantiates a new GetTimeSeriesBBands200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesBBands200ResponseValuesInner(datetime string, upperBand string, middleBand string, lowerBand string) *GetTimeSeriesBBands200ResponseValuesInner {
	this := GetTimeSeriesBBands200ResponseValuesInner{}
	this.Datetime = datetime
	this.UpperBand = upperBand
	this.MiddleBand = middleBand
	this.LowerBand = lowerBand
	return &this
}

// NewGetTimeSeriesBBands200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesBBands200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesBBands200ResponseValuesInnerWithDefaults() *GetTimeSeriesBBands200ResponseValuesInner {
	this := GetTimeSeriesBBands200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetUpperBand returns the UpperBand field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetUpperBand() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.UpperBand
}

// GetUpperBandOk returns a tuple with the UpperBand field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetUpperBandOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpperBand, true
}

// SetUpperBand sets field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetUpperBand(v string) {
	o.UpperBand = v
}

// GetMiddleBand returns the MiddleBand field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetMiddleBand() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.MiddleBand
}

// GetMiddleBandOk returns a tuple with the MiddleBand field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetMiddleBandOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MiddleBand, true
}

// SetMiddleBand sets field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetMiddleBand(v string) {
	o.MiddleBand = v
}

// GetLowerBand returns the LowerBand field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLowerBand() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.LowerBand
}

// GetLowerBandOk returns a tuple with the LowerBand field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLowerBandOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LowerBand, true
}

// SetLowerBand sets field value
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetLowerBand(v string) {
	o.LowerBand = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesBBands200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesBBands200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesBBands200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesBBands200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["upper_band"] = o.UpperBand
	toSerialize["middle_band"] = o.MiddleBand
	toSerialize["lower_band"] = o.LowerBand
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

func (o *GetTimeSeriesBBands200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"upper_band",
		"middle_band",
		"lower_band",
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

	varGetTimeSeriesBBands200ResponseValuesInner := _GetTimeSeriesBBands200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesBBands200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesBBands200ResponseValuesInner(varGetTimeSeriesBBands200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesBBands200ResponseValuesInner struct {
	value *GetTimeSeriesBBands200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesBBands200ResponseValuesInner) Get() *GetTimeSeriesBBands200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesBBands200ResponseValuesInner) Set(val *GetTimeSeriesBBands200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesBBands200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesBBands200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesBBands200ResponseValuesInner(val *GetTimeSeriesBBands200ResponseValuesInner) *NullableGetTimeSeriesBBands200ResponseValuesInner {
	return &NullableGetTimeSeriesBBands200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesBBands200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesBBands200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
