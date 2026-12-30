package moyu

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/FloatTech/zbputils/control"
)

func TestGetHoliday(t *testing.T) {
	h := GetHoliday("元旦")
	t.Fatal(h)
}

func TestSetHoliday(t *testing.T) {
	err := SetHoliday("元旦", 3, 2027, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	err = SetHoliday("春节", 9, 2027, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	err = SetHoliday("清明节", 3, 2027, 4, 3)
	if err != nil {
		t.Fatal(err)
	}
	err = SetHoliday("劳动节", 5, 2027, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	err = SetHoliday("端午节", 1, 2027, 6, 9)
	if err != nil {
		t.Fatal(err)
	}
	err = SetHoliday("中秋节", 1, 2027, 9, 15)
	if err != nil {
		t.Fatal(err)
	}
	err = SetHoliday("国庆节", 8, 2027, 10, 1)
	if err != nil {
		t.Fatal(err)
	}

	data, err := reg.Cat()
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(control.Md5File, data, 0644)
	if err != nil {
		t.Fatal(err)
	}
}

func SetHoliday(name string, dur, year int, month time.Month, day int) error {
	return reg.Set("holiday/"+name, fmt.Sprintf("%d_%d_%d_%d", dur, year, month, day))
}
