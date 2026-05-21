// Twelve Data API client for Go
//
// NOTE: This code is auto generated, please do not edit it manually.

package twelvedata

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// checks if the GetTimeSeriesHtDcPeriod200ResponseMeta type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &GetTimeSeriesHtDcPeriod200ResponseMeta{}

// GetTimeSeriesHtDcPeriod200ResponseMeta Json object with request general information
type GetTimeSeriesHtDcPeriod200ResponseMeta struct {
	// The ticker symbol of an instrument for which data was requested.
	Symbol string `json:"symbol"`
	// The time gap between consecutive data points.
	Interval string `json:"interval"`
	// The currency of a traded instrument.
	Currency *string `json:"currency,omitempty"`
	// The timezone of the exchange where the instrument is traded.
	ExchangeTimezone *string `json:"exchange_timezone,omitempty"`
	// The exchange name where the instrument is traded.
	Exchange *string `json:"exchange,omitempty"`
	// The Market Identifier Code (MIC) of the exchange where the instrument is traded.
	MicCode *string `json:"mic_code,omitempty"`
	// The asset class to which the instrument belongs.
	Type      string                                          `json:"type"`
	Indicator GetTimeSeriesHtDcPeriod200ResponseMetaIndicator `json:"indicator"`
}

type _GetTimeSeriesHtDcPeriod200ResponseMeta GetTimeSeriesHtDcPeriod200ResponseMeta

// NewGetTimeSeriesHtDcPeriod200ResponseMeta instantiates a new GetTimeSeriesHtDcPeriod200ResponseMeta object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewGetTimeSeriesHtDcPeriod200ResponseMeta(symbol string, interval string, type_ string, indicator GetTimeSeriesHtDcPeriod200ResponseMetaIndicator) *GetTimeSeriesHtDcPeriod200ResponseMeta {
	this := GetTimeSeriesHtDcPeriod200ResponseMeta{}
	this.Symbol = symbol
	this.Interval = interval
	this.Type = type_
	this.Indicator = indicator
	return &this
}

// NewGetTimeSeriesHtDcPeriod200ResponseMetaWithDefaults instantiates a new GetTimeSeriesHtDcPeriod200ResponseMeta object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewGetTimeSeriesHtDcPeriod200ResponseMetaWithDefaults() *GetTimeSeriesHtDcPeriod200ResponseMeta {
	this := GetTimeSeriesHtDcPeriod200ResponseMeta{}
	return &this
}

// GetSymbol returns the Symbol field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetSymbol() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Symbol
}

// GetSymbolOk returns a tuple with the Symbol field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetSymbolOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Symbol, true
}

// SetSymbol sets field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetSymbol(v string) {
	o.Symbol = v
}

// GetInterval returns the Interval field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetInterval() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Interval
}

// GetIntervalOk returns a tuple with the Interval field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetIntervalOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Interval, true
}

// SetInterval sets field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetInterval(v string) {
	o.Interval = v
}

// GetCurrency returns the Currency field value if set, zero value otherwise.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetCurrency() string {
	if o == nil || IsNil(o.Currency) {
		var ret string
		return ret
	}
	return *o.Currency
}

// GetCurrencyOk returns a tuple with the Currency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetCurrencyOk() (*string, bool) {
	if o == nil || IsNil(o.Currency) {
		return nil, false
	}
	return o.Currency, true
}

// HasCurrency returns a boolean if a field has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) HasCurrency() bool {
	if o != nil && !IsNil(o.Currency) {
		return true
	}

	return false
}

// SetCurrency gets a reference to the given string and assigns it to the Currency field.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetCurrency(v string) {
	o.Currency = &v
}

// GetExchangeTimezone returns the ExchangeTimezone field value if set, zero value otherwise.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetExchangeTimezone() string {
	if o == nil || IsNil(o.ExchangeTimezone) {
		var ret string
		return ret
	}
	return *o.ExchangeTimezone
}

// GetExchangeTimezoneOk returns a tuple with the ExchangeTimezone field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetExchangeTimezoneOk() (*string, bool) {
	if o == nil || IsNil(o.ExchangeTimezone) {
		return nil, false
	}
	return o.ExchangeTimezone, true
}

// HasExchangeTimezone returns a boolean if a field has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) HasExchangeTimezone() bool {
	if o != nil && !IsNil(o.ExchangeTimezone) {
		return true
	}

	return false
}

// SetExchangeTimezone gets a reference to the given string and assigns it to the ExchangeTimezone field.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetExchangeTimezone(v string) {
	o.ExchangeTimezone = &v
}

// GetExchange returns the Exchange field value if set, zero value otherwise.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetExchange() string {
	if o == nil || IsNil(o.Exchange) {
		var ret string
		return ret
	}
	return *o.Exchange
}

// GetExchangeOk returns a tuple with the Exchange field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetExchangeOk() (*string, bool) {
	if o == nil || IsNil(o.Exchange) {
		return nil, false
	}
	return o.Exchange, true
}

// HasExchange returns a boolean if a field has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) HasExchange() bool {
	if o != nil && !IsNil(o.Exchange) {
		return true
	}

	return false
}

// SetExchange gets a reference to the given string and assigns it to the Exchange field.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetExchange(v string) {
	o.Exchange = &v
}

// GetMicCode returns the MicCode field value if set, zero value otherwise.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetMicCode() string {
	if o == nil || IsNil(o.MicCode) {
		var ret string
		return ret
	}
	return *o.MicCode
}

// GetMicCodeOk returns a tuple with the MicCode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetMicCodeOk() (*string, bool) {
	if o == nil || IsNil(o.MicCode) {
		return nil, false
	}
	return o.MicCode, true
}

// HasMicCode returns a boolean if a field has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) HasMicCode() bool {
	if o != nil && !IsNil(o.MicCode) {
		return true
	}

	return false
}

// SetMicCode gets a reference to the given string and assigns it to the MicCode field.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetMicCode(v string) {
	o.MicCode = &v
}

// GetType returns the Type field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetType(v string) {
	o.Type = v
}

// GetIndicator returns the Indicator field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetIndicator() GetTimeSeriesHtDcPeriod200ResponseMetaIndicator {
	if o == nil {
		var ret GetTimeSeriesHtDcPeriod200ResponseMetaIndicator
		return ret
	}

	return o.Indicator
}

// GetIndicatorOk returns a tuple with the Indicator field value
// and a boolean to check if the value has been set.
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) GetIndicatorOk() (*GetTimeSeriesHtDcPeriod200ResponseMetaIndicator, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Indicator, true
}

// SetIndicator sets field value
func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) SetIndicator(v GetTimeSeriesHtDcPeriod200ResponseMetaIndicator) {
	o.Indicator = v
}

func (o GetTimeSeriesHtDcPeriod200ResponseMeta) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GetTimeSeriesHtDcPeriod200ResponseMeta) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["symbol"] = o.Symbol
	toSerialize["interval"] = o.Interval
	if !IsNil(o.Currency) {
		toSerialize["currency"] = o.Currency
	}
	if !IsNil(o.ExchangeTimezone) {
		toSerialize["exchange_timezone"] = o.ExchangeTimezone
	}
	if !IsNil(o.Exchange) {
		toSerialize["exchange"] = o.Exchange
	}
	if !IsNil(o.MicCode) {
		toSerialize["mic_code"] = o.MicCode
	}
	toSerialize["type"] = o.Type
	toSerialize["indicator"] = o.Indicator
	return toSerialize, nil
}

func (o *GetTimeSeriesHtDcPeriod200ResponseMeta) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"symbol",
		"interval",
		"type",
		"indicator",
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

	varGetTimeSeriesHtDcPeriod200ResponseMeta := _GetTimeSeriesHtDcPeriod200ResponseMeta{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varGetTimeSeriesHtDcPeriod200ResponseMeta)

	if err != nil {
		return err
	}

	*o = GetTimeSeriesHtDcPeriod200ResponseMeta(varGetTimeSeriesHtDcPeriod200ResponseMeta)

	return err
}

type NullableGetTimeSeriesHtDcPeriod200ResponseMeta struct {
	value *GetTimeSeriesHtDcPeriod200ResponseMeta
	isSet bool
}

func (v NullableGetTimeSeriesHtDcPeriod200ResponseMeta) Get() *GetTimeSeriesHtDcPeriod200ResponseMeta {
	return v.value
}

func (v *NullableGetTimeSeriesHtDcPeriod200ResponseMeta) Set(val *GetTimeSeriesHtDcPeriod200ResponseMeta) {
	v.value = val
	v.isSet = true
}

func (v NullableGetTimeSeriesHtDcPeriod200ResponseMeta) IsSet() bool {
	return v.isSet
}

func (v *NullableGetTimeSeriesHtDcPeriod200ResponseMeta) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableGetTimeSeriesHtDcPeriod200ResponseMeta(val *GetTimeSeriesHtDcPeriod200ResponseMeta) *NullableGetTimeSeriesHtDcPeriod200ResponseMeta {
	return &NullableGetTimeSeriesHtDcPeriod200ResponseMeta{value: val, isSet: true}
}

func (v NullableGetTimeSeriesHtDcPeriod200ResponseMeta) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableGetTimeSeriesHtDcPeriod200ResponseMeta) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
