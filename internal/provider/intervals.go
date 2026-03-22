package provider

import "fmt"

var intervalMap = map[string]int{
	"1m":  60,
	"2m":  120,
	"5m":  300,
	"10m": 600,
	"15m": 900,
	"30m": 1800,
	"1h":  3600,
	"2h":  7200,
	"6h":  21600,
	"12h": 43200,
	"1d":  86400,
	"1w":  604800,
}

// reverseIntervalMap maps seconds back to human-readable interval strings.
// Built deterministically from intervalMap.
var reverseIntervalMap map[int]string

func init() {
	reverseIntervalMap = make(map[int]string, len(intervalMap))
	for k, v := range intervalMap {
		reverseIntervalMap[v] = k
	}
}

// IntervalToSeconds converts a human-readable interval string (e.g. "5m", "1h")
// to its equivalent in seconds. Returns an error if the interval is not recognized.
func IntervalToSeconds(s string) (int, error) {
	v, ok := intervalMap[s]
	if !ok {
		return 0, fmt.Errorf("unknown interval %q: valid values are 1m, 2m, 5m, 10m, 15m, 30m, 1h, 2h, 6h, 12h, 1d, 1w", s)
	}
	return v, nil
}

// SecondsToInterval converts a duration in seconds to its human-readable interval
// string (e.g. 300 -> "5m"). Returns an error if no matching interval exists.
func SecondsToInterval(s int) (string, error) {
	v, ok := reverseIntervalMap[s]
	if !ok {
		return "", fmt.Errorf("no known interval for %d seconds", s)
	}
	return v, nil
}
