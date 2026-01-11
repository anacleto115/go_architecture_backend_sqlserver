package convert;

import (
	"fmt";
	"time";
	"strconv";
	"reflect";
)

func IntToString(data int64) string {
	return strconv.Itoa(int(data));
}

func BoolToString(data bool) string {
	return strconv.FormatBool(data);
}

func DateToString(data time.Time) string {
	return fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d", data.Year(), data.Month(), data.Day(), data.Hour(), data.Minute(), data.Second());
}

func ToInt(data any) int64 {
	if reflect.TypeOf(data).String() == "float64" {
		return floatToInt(data.(float64));
	}
	if reflect.TypeOf(data).String() == "string" {
		return stringToInt(data.(string));
	}
	return data.(int64);
}

func floatToInt(data float64) int64 {
	return int64(data);
}

func stringToInt(data string) int64 {
	response, _ := strconv.ParseInt(data, 10, 64);
	return response;
}

func ToDate(data any) time.Time {
	if reflect.TypeOf(data).String() == "string" {
		return stringToDate(data.(string));
	}
	return data.(time.Time);
}

func stringToDate(data string) time.Time {
	var date time.Time;
	date, _ = time.Parse("2006-01-02 15:04:05", data);
	if !date.IsZero() {
		return date;
	}
	date, _ = time.Parse("2006-01-02T15:04:05.000Z", data);
	if !date.IsZero() {
		return date;
	}
	return date;
}

func ToBool(data any) bool {
	if reflect.TypeOf(data).String() == "string" {
		if data.(string) == "false" {
			return false;
		}
		return true;
	}
	return data.(bool);
}