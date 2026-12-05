package pods

import (
	"reflect"
	"slices"
	"testing"
)

func TestGoLeanPodsCollectReview(t *testing.T) {
	const first = "z/covmeta.tag"
	const second = "a/covmeta.tag"
	const one = "a/covcounters.tag.007.0"
	const two = "z/covcounters.tag.12.0"
	files := []string{first, second, one, two, one, "covcounters.orphan.8.0"}
	origins := []int{9, 0, 3, 1, 3, 0}
	explicit := []Pod{{MetaFile: first, CounterDataFiles: []string{one, one, two},
		Origins: []int{-1, -1, -1}, ProcessIDs: []int{7, 7, 12}}}
	annotated := []Pod{{MetaFile: first, CounterDataFiles: []string{two, one, one},
		Origins: []int{1, 3, 3}, ProcessIDs: []int{12, 7, 7}}}
	if got := CollectPodsFromFiles(files, false); !reflect.DeepEqual(got, explicit) {
		t.Fatalf("explicit file results: got %+v, want %+v", got, explicit)
	}
	if got := collectPodsImpl(files, origins, false); !reflect.DeepEqual(got, annotated) {
		t.Fatalf("annotated file results: got %+v, want %+v", got, annotated)
	}
	lastMetadata := slices.Clone(files)
	lastMetadata[0], lastMetadata[1] = lastMetadata[1], lastMetadata[0]
	if got := CollectPodsFromFiles(lastMetadata, false); reflect.DeepEqual(got, explicit) {
		t.Fatal("control failed to distinguish selecting the last metadata path")
	}
}
