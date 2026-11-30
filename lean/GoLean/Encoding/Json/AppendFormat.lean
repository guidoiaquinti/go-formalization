import GoLean.Encoding.Json.ValueFormat

namespace GoLean.Encoding.Json

open ComposeOptions

/-- With valid options, append the formatter output on success and the original bytes on error.
The destination and source are their byte sequences at entry, including when slices overlap.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L39-L54 -/
def appendFormat (dst src : List Nat) (opts : List Source)
    (write : Options → List Nat → Except String (List Nat)) : List Nat × Option String :=
  match formatPublicValue opts src write with
  | .ok (out, _) => (dst ++ out, none)
  | .error err => (dst ++ src, some err)

theorem appendFormat_onError (dst src : List Nat) (opts : List Source)
    (write : Options → List Nat → Except String (List Nat)) (err : String)
    (failed : formatPublicValue opts src write = .error err) :
    appendFormat dst src opts write = (dst ++ src, some err) := by
  simp [appendFormat, failed]

end GoLean.Encoding.Json
