// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesKeltner200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesKeltner200ResponseValuesInner{}

// GetTimeSeriesKeltner200ResponseValuesInner struct for GetTimeSeriesKeltner200ResponseValuesInner
type GetTimeSeriesKeltner200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// Upper line value
	UpperLine string `json:"upper_line"`
	// Middle line value
	MiddleLine string `json:"middle_line"`
	// Lower line value
	LowerLine string `json:"lower_line"`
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

type _GetTimeSeriesKeltner200ResponseValuesInner GetTimeSeriesKeltner200ResponseValuesInner

// NewGetTimeSeriesKeltner200ResponseValuesInner instantiates a new GetTimeSeriesKeltner200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesKeltner200ResponseValuesInner(datetime string, upperLine string, middleLine string, lowerLine string) *GetTimeSeriesKeltner200ResponseValuesInner {
	this := GetTimeSeriesKeltner200ResponseValuesInner{}
	this.Datetime = datetime
	this.UpperLine = upperLine
	this.MiddleLine = middleLine
	this.LowerLine = lowerLine
	return &this
}

// NewGetTimeSeriesKeltner200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesKeltner200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesKeltner200ResponseValuesInnerWithDefaults() *GetTimeSeriesKeltner200ResponseValuesInner {
	this := GetTimeSeriesKeltner200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetUpperLine returns the UpperLine field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetUpperLine() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.UpperLine
}

// GetUpperLineOk returns a tuple with the UpperLine field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetUpperLineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpperLine, true
}

// SetUpperLine sets field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetUpperLine(v string) {
	o.UpperLine = v
}

// GetMiddleLine returns the MiddleLine field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetMiddleLine() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.MiddleLine
}

// GetMiddleLineOk returns a tuple with the MiddleLine field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetMiddleLineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MiddleLine, true
}

// SetMiddleLine sets field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetMiddleLine(v string) {
	o.MiddleLine = v
}

// GetLowerLine returns the LowerLine field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetLowerLine() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.LowerLine
}

// GetLowerLineOk returns a tuple with the LowerLine field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetLowerLineOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LowerLine, true
}

// SetLowerLine sets field value
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetLowerLine(v string) {
	o.LowerLine = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesKeltner200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesKeltner200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesKeltner200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["upper_line"] = o.UpperLine
	toSerialize["middle_line"] = o.MiddleLine
	toSerialize["lower_line"] = o.LowerLine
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

func (o *GetTimeSeriesKeltner200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"upper_line",
		"middle_line",
		"lower_line",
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

	varGetTimeSeriesKeltner200ResponseValuesInner := _GetTimeSeriesKeltner200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesKeltner200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesKeltner200ResponseValuesInner(varGetTimeSeriesKeltner200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesKeltner200ResponseValuesInner struct {
	value *GetTimeSeriesKeltner200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesKeltner200ResponseValuesInner) Get() *GetTimeSeriesKeltner200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesKeltner200ResponseValuesInner) Set(val *GetTimeSeriesKeltner200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesKeltner200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesKeltner200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesKeltner200ResponseValuesInner(val *GetTimeSeriesKeltner200ResponseValuesInner) *NullableGetTimeSeriesKeltner200ResponseValuesInner {
	return &NullableGetTimeSeriesKeltner200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesKeltner200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesKeltner200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
