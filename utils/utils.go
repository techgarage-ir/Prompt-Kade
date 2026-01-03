package utils

import (
	"encoding/json"
	"reflect"
	"time"

	"github.com/cmatthias/mapstructure"
)

func Mapper(input, output any) error {
	const customLayout = "2006-01-02 15:04:05"

	decodeHook := mapstructure.ComposeDecodeHookFunc(
		// Hook 1: Time parsing (as you had it)
		func(f reflect.Type, t reflect.Type, data any) (any, error) {
			if f.Kind() != reflect.String || t != reflect.TypeOf(time.Time{}) {
				return data, nil
			}
			return time.Parse(customLayout, data.(string))
		},
		// Hook 2: JSON String to Slice/Struct
		func(f reflect.Type, t reflect.Type, data any) (any, error) {
			if f.Kind() != reflect.String {
				return data, nil
			}

			// Only attempt JSON unmarshal if destination is a Slice or Map/Struct
			// and the string actually looks like JSON
			rawStr := data.(string)
			if len(rawStr) < 2 || (rawStr[0] != '[' && rawStr[0] != '{') {
				return data, nil
			}

			// Create a new instance of the target type
			result := reflect.New(t).Interface()
			if err := json.Unmarshal([]byte(rawStr), result); err != nil {
				return data, nil // Return original if not valid JSON
			}
			return reflect.ValueOf(result).Elem().Interface(), nil
		},
	)

	config := &mapstructure.DecoderConfig{
		DecodeHook: decodeHook,
		Result:     output,
		// This is important: mapstructure uses "mapstructure" tag by default,
		// but adding WeaklyTypedInput helps with numeric conversions from DBs.
		WeaklyTypedInput: true,
	}

	decoder, err := mapstructure.NewDecoder(config)
	if err != nil {
		return err
	}

	return decoder.Decode(input)
}
