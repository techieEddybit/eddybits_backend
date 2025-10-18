package utils

import "time"

func ParseTime(dateStr string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, dateStr)
	if err == nil {
		return t, nil
	}
	return time.Time{}, err
}

func StatusString(running bool) string {
	if running {
		return "Running"
	}
	return "Not Running"
}

func FormatDate(dateStr string) string {
	if dateStr == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, dateStr)
	if err != nil {
		t2, err2 := time.Parse("2006-01-02 15:04:05", dateStr)
		if err2 != nil {
			return dateStr
		}
		t = t2
	}
	return t.Format("02/Jan/06")
}
