package main

import (
	"reflect"
	"testing"
)

func TestListedUnits(t *testing.T) {
	out := "device-register.service              loaded inactive dead Cacophony device register service\n" +
		"hostapd.service                      masked inactive dead hostapd.service\n" +
		"● foo.service                        not-found inactive dead foo.service\n" +
		"\n"
	want := []string{"device-register.service", "hostapd.service", "foo.service"}
	if got := listedUnits(out); !reflect.DeepEqual(got, want) {
		t.Errorf("listedUnits() = %q, want %q", got, want)
	}
	if got := listedUnits(""); got != nil {
		t.Errorf("listedUnits(\"\") = %q, want none", got)
	}
}
