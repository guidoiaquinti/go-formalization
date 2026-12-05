package cmplxprofile

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// Native selects the pinned scalar runtime and compiler profiles.
func Native() (arm, exponential, trig bool, err error) {
	switch runtime.GOARCH {
	case "arm64":
		return true, true, true, nil
	case "amd64":
		info, ok := debug.ReadBuildInfo()
		if !ok {
			return false, false, false, fmt.Errorf("cannot determine Sincos build profile")
		}
		for _, setting := range info.Settings {
			if setting.Key == "GOAMD64" && (setting.Value == "v3" || setting.Value == "v4") {
				trig = true
			}
		}

		// Exp dispatches to FMA at runtime on capable AMD64 CPUs.
		tmp, err := os.MkdirTemp("", "golean-cmplx-exp-profile-")
		if err != nil {
			return false, false, false, err
		}
		defer os.RemoveAll(tmp)
		path := filepath.Join(tmp, "profile")
		if err := os.Setenv("GOLEAN_MATH_EXP_PROFILE", path); err != nil {
			return false, false, false, err
		}
		const dir = "difftest/math/cmplx/rect-exp/testdata/"
		if err := check.TestInPackage("math", "TestGoLeanExpProfile", dir+"profile_amd64_test.go", dir+"observe_profile_amd64_test.go"); err != nil {
			return false, false, false, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return false, false, false, err
		}
		exponential, err = strconv.ParseBool(string(data))
		return false, exponential, trig, err
	default:
		return false, false, false, fmt.Errorf("unmodeled Exp and Sincos architecture %s", runtime.GOARCH)
	}
}
