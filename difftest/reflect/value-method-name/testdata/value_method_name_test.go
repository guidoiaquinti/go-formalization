package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanValueMethodName(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_VALUE_METHOD_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := bufio.NewWriter(f)
	v := reflect.ValueOf(1)
	const receiver = "reflect.Value."
	for _, fixture := range []struct {
		wants  string
		call   func() string
		frames []string
	}{
		{"unknown method", reflect.GoLeanNameDirect, []string{"reflect.GoLeanNameDirect"}},
		{receiver + "AGoLeanReflectName", v.AGoLeanReflectName, []string{receiver + "AGoLeanReflectName"}},
		{receiver + "ZGoLeanReflectName", v.ZGoLeanReflectName, []string{receiver + "ZGoLeanReflectName"}},
		{"unknown method", v.ÉtageGoLeanReflectName, []string{receiver + "ÉtageGoLeanReflectName"}},
		{receiver + "GoLeanNameViaPrivate", v.GoLeanNameViaPrivate, []string{receiver + "goleanLowerReflectName", receiver + "GoLeanNameViaPrivate"}},
		{receiver + "GoLeanNameViaUnicode", v.GoLeanNameViaUnicode, []string{receiver + "ÉtageGoLeanReflectName", receiver + "GoLeanNameViaUnicode"}},
		{receiver + "ZGoLeanReflectName", v.GoLeanNameViaEligible, []string{receiver + "ZGoLeanReflectName", receiver + "GoLeanNameViaEligible"}},
		{receiver + "GoLeanNameFifth", v.GoLeanNameFifth, []string{"reflect.goleanName1", "reflect.goleanName2", "reflect.goleanName3", receiver + "GoLeanNameFifth"}},
		{"unknown method", v.GoLeanNameSixth, []string{"reflect.goleanName1", "reflect.goleanName2", "reflect.goleanName3", "reflect.goleanName4", receiver + "GoLeanNameSixth"}},
	} {
		got := fixture.call()
		if got != fixture.wants {
			t.Fatalf("route %v returned %q, want %q", fixture.frames, got, fixture.wants)
		}
		frames := append([]string{"reflect.valueMethodName"}, fixture.frames...)
		for i, frame := range frames {
			if i != 0 {
				fmt.Fprint(out, " -1")
			}
			for j, point := range frame {
				if j != 0 || i != 0 {
					fmt.Fprint(out, " ")
				}
				fmt.Fprint(out, point)
			}
		}
		fmt.Fprintf(out, "|%s\n", got)
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
