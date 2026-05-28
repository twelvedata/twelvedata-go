// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesMcGinleyDynamic200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesMcGinleyDynamic200ResponseValuesInner{}

// GetTimeSeriesMcGinleyDynamic200ResponseValuesInner struct for GetTimeSeriesMcGinleyDynamic200ResponseValuesInner
type GetTimeSeriesMcGinleyDynamic200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// McGinley Dynamic value
	McginleyDynamic string `json:"mcginley_dynamic"`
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

type _GetTimeSeriesMcGinleyDynamic200ResponseValuesInner GetTimeSeriesMcGinleyDynamic200ResponseValuesInner

// NewGetTimeSeriesMcGinleyDynamic200ResponseValuesInner instantiates a new GetTimeSeriesMcGinleyDynamic200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesMcGinleyDynamic200ResponseValuesInner(datetime string, mcginleyDynamic string) *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner {
	this := GetTimeSeriesMcGinleyDynamic200ResponseValuesInner{}
	this.Datetime = datetime
	this.McginleyDynamic = mcginleyDynamic
	return &this
}

// NewGetTimeSeriesMcGinleyDynamic200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesMcGinleyDynamic200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesMcGinleyDynamic200ResponseValuesInnerWithDefaults() *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner {
	this := GetTimeSeriesMcGinleyDynamic200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetMcginleyDynamic returns the McginleyDynamic field value
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetMcginleyDynamic() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.McginleyDynamic
}

// GetMcginleyDynamicOk returns a tuple with the McginleyDynamic field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetMcginleyDynamicOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.McginleyDynamic, true
}

// SetMcginleyDynamic sets field value
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetMcginleyDynamic(v string) {
	o.McginleyDynamic = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["mcginley_dynamic"] = o.McginleyDynamic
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

func (o *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"mcginley_dynamic",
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

	varGetTimeSeriesMcGinleyDynamic200ResponseValuesInner := _GetTimeSeriesMcGinleyDynamic200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesMcGinleyDynamic200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesMcGinleyDynamic200ResponseValuesInner(varGetTimeSeriesMcGinleyDynamic200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner struct {
	value *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner) Get() *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner) Set(val *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner(val *GetTimeSeriesMcGinleyDynamic200ResponseValuesInner) *NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner {
	return &NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesMcGinleyDynamic200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
