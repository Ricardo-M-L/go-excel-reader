package numfmt

import (
	"fmt"
	"testing"
	"time"
)

func TestTimeToSerialAcrossSupportedCalendar(t *testing.T) {
	cases := []struct {
		year                   int
		month                  time.Month
		day                    int
		serial1900, serial1904 float64
	}{
		{100, time.January, 1, -657435, -658896},
		{1600, time.February, 29, -109513, -110974},
		{1900, time.February, 28, 59, -1402},
		{1900, time.March, 1, 61, -1401},
		{2023, time.January, 1, 44927, 43465},
		{2193, time.January, 1, 107019, 105557},
		{2400, time.February, 29, 182682, 181220},
		{9999, time.December, 31, 2958465, 2957003},
	}
	for _, c := range cases {
		for _, date1904 := range []bool{false, true} {
			t.Run(fmt.Sprintf("%04d-%02d-%02d/1904=%v", c.year, c.month, c.day, date1904), func(t *testing.T) {
				want := c.serial1900
				if date1904 {
					want = c.serial1904
				}
				for _, hour := range []int{0, 12} {
					date := time.Date(c.year, c.month, c.day, hour, 0, 0, 0, time.UTC)
					serial := TimeToSerial(date, date1904)
					if expected := want + float64(hour)/24; serial != expected {
						t.Fatalf("TimeToSerial(%v, %v) = %v, want %v", date, date1904, serial, expected)
					}
					if got := SerialToTime(serial, date1904); !got.Equal(date) {
						t.Fatalf("round trip = %v, want %v", got, date)
					}
				}
			})
		}
	}
}
