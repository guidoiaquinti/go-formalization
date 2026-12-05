import GoLean.Sort.SearchInterval
import GoLean.Strings.Compare

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

/-- Go 1.27.0, src/go/doc/comment/std.go:10–52. The stored entries are
single-element standard-library imports, in Go bytewise order. -/
def stdPackagePaths : Array Bytes :=
  (#[
  "bufio", "bytes", "cmp", "context", "crypto", "embed", "encoding",
  "errors", "expvar", "flag", "fmt", "hash", "html", "image",
  "io", "iter", "log", "maps", "math", "mime", "net",
  "os", "path", "plugin", "reflect", "regexp", "runtime", "slices",
  "sort", "strconv", "strings", "structs", "sync", "syscall", "testing",
  "time", "unicode", "unique", "unsafe", "uuid", "weak"
  ] : Array String).map fun path => path.toUTF8.data.toList.map UInt8.toBitVec

/-- Go 1.27.0, src/go/doc/comment/parse.go:262–279. The half-open search
locates the first entry at least as large as name and checks equality there. -/
def defaultLookupPackage (name : Bytes) : Option Bytes :=
  let index := GoLean.Sort.searchInterval
    (fun i => GoLean.Strings.compare stdPackagePaths[i]! name != -1) 0 stdPackagePaths.size
  match stdPackagePaths[index]? with
  | none => none
  | some candidate => if candidate = name then some name else none

private theorem defaultLookupPackage_noFalseHit (name path : Bytes)
    (found : defaultLookupPackage name = some path) :
    name ∈ stdPackagePaths.toList ∧ path = name := by
  let index := GoLean.Sort.searchInterval
    (fun i => GoLean.Strings.compare stdPackagePaths[i]! name != -1) 0 stdPackagePaths.size
  change (match stdPackagePaths[index]? with
    | none => none
    | some candidate => if candidate = name then some name else none) = some path at found
  cases looked : stdPackagePaths[index]? with
  | none => simp [looked] at found
  | some candidate =>
    simp only [looked] at found
    split at found
    · rename_i equal
      subst candidate
      obtain ⟨bounds, entry⟩ := Array.getElem?_eq_some_iff.mp looked
      have member := Array.getElem_mem_toList bounds
      rw [entry] at member
      exact ⟨member, (Option.some.inj found).symm⟩
    · simp at found

set_option maxRecDepth 8192 in
private theorem stdPackagePaths_allFound :
    stdPackagePaths.toList.all (fun name => defaultLookupPackage name == some name) = true := by
  decide +kernel

theorem defaultLookupPackage_hit (name : Bytes) (member : name ∈ stdPackagePaths.toList) :
    defaultLookupPackage name = some name := by
  exact beq_iff_eq.mp (List.all_eq_true.mp stdPackagePaths_allFound name member)

theorem defaultLookupPackage_miss (name : Bytes) (absent : name ∉ stdPackagePaths.toList) :
    defaultLookupPackage name = none := by
  cases found : defaultLookupPackage name with
  | none => rfl
  | some path => exact False.elim (absent (defaultLookupPackage_noFalseHit name path found).1)

private theorem stdPackagePaths_noSlash :
    stdPackagePaths.toList.all (fun name => !(name.contains 47)) = true := by
  decide +kernel

theorem defaultLookupPackage_slash (name : Bytes) (slash : 47 ∈ name) :
    defaultLookupPackage name = none := by
  apply defaultLookupPackage_miss
  intro member
  have clean := List.all_eq_true.mp stdPackagePaths_noSlash name member
  simp at clean
  exact clean slash

end GoLean.Go.Doc.Comment
