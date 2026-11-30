import GoLean.Encoding.Json.ComposeOptions

namespace GoLean.Encoding.Json

open ComposeOptions

private def initFormatOptions (opts : Options) : Options :=
  if flagsGet opts.flags 2048 then
    let flags := if flagsHas opts.flags 4096 then opts.flags else flagsSet opts.flags 4097
    let flags := if flagsHas flags 8192 then flags else flagsSet flags 8192
    if flagsHas flags 16384 then { opts with flags := flags }
    else { opts with flags := flagsSet flags 16385, indent := [9] }
  else opts

/-- Resolves the two option stages and commits bytes only after a successful write.
The Boolean in a successful result indicates whether the value needs rewriting.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L137-L150 -/
def formatTextValue (first second : List Source) (input : List Nat)
    (write : Options → List Nat → Except String (List Nat)) :
    Except String (List Nat × Bool) := do
  let initial := join (some {}) first
  if initial.status != "ok" then throw initial.status
  let merged := join (initial.state.map initFormatOptions) second
  if merged.status != "ok" then throw merged.status
  let some opts := merged.state | throw "nil"
  let output ← write { opts with flags := flagsSet opts.flags 17 } input
  return (output, output != input)

theorem formatTextValue_writeError (input : List Nat) (err : String) :
    formatTextValue [] [] input (fun _ _ => .error err) = .error err := rfl

theorem formatTextValue_keepsIdentical (input : List Nat) :
    formatTextValue [] [] input (fun _ bytes => .ok bytes) = .ok (input, false) := by
  change Except.ok (input, input != input) = _
  simp

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L130-L133 -/
def formatPublicValue (opts : List Source) (input : List Nat)
    (write : Options → List Nat → Except String (List Nat)) :
    Except String (List Nat × Bool) :=
  formatTextValue opts [] input write

theorem formatPublicValue_forwards (opts : List Source) (input : List Nat)
    (write : Options → List Nat → Except String (List Nat)) :
    formatPublicValue opts input write = formatTextValue opts [] input write := rfl

end GoLean.Encoding.Json
