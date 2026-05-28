// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesAroon200ResponseValuesInner type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesAroon200ResponseValuesInner{}

// GetTimeSeriesAroon200ResponseValuesInner struct for GetTimeSeriesAroon200ResponseValuesInner
type GetTimeSeriesAroon200ResponseValuesInner struct {
	// Datetime in local market time for equities and in UTC for forex and cryptocurrencies referring to when the bar with specified interval was opened
	Datetime string `json:"datetime"`
	// Aroon down value
	AroonDown string `json:"aroon_down"`
	// Aroon up value
	AroonUp string `json:"aroon_up"`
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

type _GetTimeSeriesAroon200ResponseValuesInner GetTimeSeriesAroon200ResponseValuesInner

// NewGetTimeSeriesAroon200ResponseValuesInner instantiates a new GetTimeSeriesAroon200ResponseValuesInner object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesAroon200ResponseValuesInner(datetime string, aroonDown string, aroonUp string) *GetTimeSeriesAroon200ResponseValuesInner {
	this := GetTimeSeriesAroon200ResponseValuesInner{}
	this.Datetime = datetime
	this.AroonDown = aroonDown
	this.AroonUp = aroonUp
	return &this
}

// NewGetTimeSeriesAroon200ResponseValuesInnerWithDefaults instantiates a new GetTimeSeriesAroon200ResponseValuesInner object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesAroon200ResponseValuesInnerWithDefaults() *GetTimeSeriesAroon200ResponseValuesInner {
	this := GetTimeSeriesAroon200ResponseValuesInner{}
	return &this
}

// GetDatetime returns the Datetime field value
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetDatetime() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Datetime
}

// GetDatetimeOk returns a tuple with the Datetime field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetDatetimeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Datetime, true
}

// SetDatetime sets field value
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetDatetime(v string) {
	o.Datetime = v
}

// GetAroonDown returns the AroonDown field value
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetAroonDown() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AroonDown
}

// GetAroonDownOk returns a tuple with the AroonDown field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetAroonDownOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AroonDown, true
}

// SetAroonDown sets field value
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetAroonDown(v string) {
	o.AroonDown = v
}

// GetAroonUp returns the AroonUp field value
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetAroonUp() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AroonUp
}

// GetAroonUpOk returns a tuple with the AroonUp field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetAroonUpOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AroonUp, true
}

// SetAroonUp sets field value
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetAroonUp(v string) {
	o.AroonUp = v
}

// GetOpen returns the Open field value if set, zero value otherwise.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetOpen() string {
	if o == nil || IsNil(o.Open) {
		var ret string
		return ret
	}
	return *o.Open
}

// GetOpenOk returns a tuple with the Open field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetOpenOk() (*string, bool) {
	if o == nil || IsNil(o.Open) {
		return nil, false
	}
	return o.Open, true
}

// HasOpen returns a boolean if a field has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) HasOpen() bool {
	if o != nil && !IsNil(o.Open) {
		return true
	}

	return false
}

// SetOpen gets a reference to the given string and assigns it to the Open field.
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetOpen(v string) {
	o.Open = &v
}

// GetHigh returns the High field value if set, zero value otherwise.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetHigh() string {
	if o == nil || IsNil(o.High) {
		var ret string
		return ret
	}
	return *o.High
}

// GetHighOk returns a tuple with the High field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetHighOk() (*string, bool) {
	if o == nil || IsNil(o.High) {
		return nil, false
	}
	return o.High, true
}

// HasHigh returns a boolean if a field has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) HasHigh() bool {
	if o != nil && !IsNil(o.High) {
		return true
	}

	return false
}

// SetHigh gets a reference to the given string and assigns it to the High field.
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetHigh(v string) {
	o.High = &v
}

// GetLow returns the Low field value if set, zero value otherwise.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetLow() string {
	if o == nil || IsNil(o.Low) {
		var ret string
		return ret
	}
	return *o.Low
}

// GetLowOk returns a tuple with the Low field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetLowOk() (*string, bool) {
	if o == nil || IsNil(o.Low) {
		return nil, false
	}
	return o.Low, true
}

// HasLow returns a boolean if a field has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) HasLow() bool {
	if o != nil && !IsNil(o.Low) {
		return true
	}

	return false
}

// SetLow gets a reference to the given string and assigns it to the Low field.
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetLow(v string) {
	o.Low = &v
}

// GetClose returns the Close field value if set, zero value otherwise.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetClose() string {
	if o == nil || IsNil(o.Close) {
		var ret string
		return ret
	}
	return *o.Close
}

// GetCloseOk returns a tuple with the Close field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetCloseOk() (*string, bool) {
	if o == nil || IsNil(o.Close) {
		return nil, false
	}
	return o.Close, true
}

// HasClose returns a boolean if a field has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) HasClose() bool {
	if o != nil && !IsNil(o.Close) {
		return true
	}

	return false
}

// SetClose gets a reference to the given string and assigns it to the Close field.
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetClose(v string) {
	o.Close = &v
}

// GetVolume returns the Volume field value if set, zero value otherwise.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetVolume() string {
	if o == nil || IsNil(o.Volume) {
		var ret string
		return ret
	}
	return *o.Volume
}

// GetVolumeOk returns a tuple with the Volume field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) GetVolumeOk() (*string, bool) {
	if o == nil || IsNil(o.Volume) {
		return nil, false
	}
	return o.Volume, true
}

// HasVolume returns a boolean if a field has been set.
func (o *GetTimeSeriesAroon200ResponseValuesInner) HasVolume() bool {
	if o != nil && !IsNil(o.Volume) {
		return true
	}

	return false
}

// SetVolume gets a reference to the given string and assigns it to the Volume field.
func (o *GetTimeSeriesAroon200ResponseValuesInner) SetVolume(v string) {
	o.Volume = &v
}

func (o GetTimeSeriesAroon200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesAroon200ResponseValuesInner) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["datetime"] = o.Datetime
	toSerialize["aroon_down"] = o.AroonDown
	toSerialize["aroon_up"] = o.AroonUp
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

func (o *GetTimeSeriesAroon200ResponseValuesInner) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"datetime",
		"aroon_down",
		"aroon_up",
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

	varGetTimeSeriesAroon200ResponseValuesInner := _GetTimeSeriesAroon200ResponseValuesInner{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesAroon200ResponseValuesInner)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesAroon200ResponseValuesInner(varGetTimeSeriesAroon200ResponseValuesInner)

	return err
}

type NullableGetTimeSeriesAroon200ResponseValuesInner struct {
	value *GetTimeSeriesAroon200ResponseValuesInner
	isSet bool
}

func (v NullableGetTimeSeriesAroon200ResponseValuesInner) Get() *GetTimeSeriesAroon200ResponseValuesInner {
	return v.value
}

func (v *NullableGetTimeSeriesAroon200ResponseValuesInner) Set(val *GetTimeSeriesAroon200ResponseValuesInner) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesAroon200ResponseValuesInner) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesAroon200ResponseValuesInner) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesAroon200ResponseValuesInner(val *GetTimeSeriesAroon200ResponseValuesInner) *NullableGetTimeSeriesAroon200ResponseValuesInner {
	return &NullableGetTimeSeriesAroon200ResponseValuesInner{value: val, isSet: true}
}

func (v NullableGetTimeSeriesAroon200ResponseValuesInner) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesAroon200ResponseValuesInner) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
