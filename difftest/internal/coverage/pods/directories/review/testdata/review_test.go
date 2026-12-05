package pods

import (
	"errors"
	"io/fs"
	"os"
	"reflect"
	"testing"
)

func TestGoLeanPodsDirectoriesReview(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"z", "a", "z/covmeta.ignored"} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"z/covmeta.x", "a/covmeta.x", "z/covcounters.x.7.0", "a/covcounters.x.3.0", "regular"} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	want := []Pod{{MetaFile: "z/covmeta.x",
		CounterDataFiles: []string{"z/covcounters.x.7.0", "a/covcounters.x.3.0"},
		Origins:          []int{0, 1},
		ProcessIDs:       []int{7, 3}}}
	if got, err := CollectPods([]string{"z", "a"}, false); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("directory traversal returned %+v, %v, want %+v", got, err, want)
	}
	dirs := []string{"z", "missing", "regular"}
	checkError := func(call func([]string, bool) ([]Pod, error)) bool {
		got, err := call(dirs, false)
		var pathError *fs.PathError
		return got == nil && errors.As(err, &pathError) && pathError.Path == "missing"
	}
	if !checkError(CollectPods) {
		t.Fatal("CollectPods did not discard earlier discoveries at the first directory error")
	}
	if checkError(func(dirs []string, warn bool) ([]Pod, error) {
		_, err := CollectPods(dirs, warn)
		partial, _ := CollectPods(dirs[:1], warn)
		return partial, err
	}) {
		t.Fatal("control accepted preserving pods discovered before an error")
	}
}
