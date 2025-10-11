package main

import (
	"fmt"
	"strconv"
)

func ConvertToDigitalFormat(hour, minute, second int) string {
	
	var str_hour string
	var str_minute string
	var str_second string

	if hour <= 9 {
		str_hour = strconv.Itoa(hour)
		str_hour = "0" + str_hour
	} else {
		str_hour = strconv.Itoa(hour)}

	if minute <= 9 {
		str_minute = strconv.Itoa(minute)
		str_minute = "0" + str_minute
	} else {
		str_minute = strconv.Itoa(minute)}

	if second <= 9 {
		str_second = strconv.Itoa(second)
		str_second = "0" + str_second
	} else {
		str_second = strconv.Itoa(second)}

	time := str_hour + ":" + str_minute + ":" + str_second
	return time}

func ExtractTimeUnits(seconds int) (int, int, int) {
	hours := seconds/3600
	seconds = seconds%3600
	minutes := seconds/60
	seconds = seconds%60
	return hours, minutes, seconds
}