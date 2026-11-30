import GoLean.Encoding.Json.Wire.ParseCompare

namespace GoLean.Encoding.Json

private def trimMember (buffer : List Nat) : List Nat :=
  buffer.dropWhile fun b => ([44, 32, 10, 13, 9] : List Nat).contains b

/-- Compare unquoted names first and break ties on the trimmed raw member.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L261-L282 -/
def compareObjectMember (xName xBuffer yName yBuffer : List Nat) : Int :=
  let c := Wire.compareUTF16 xName yName
  if c != 0 then c else Wire.compareUTF16 (trimMember xBuffer) (trimMember yBuffer)

theorem compareObjectMember_prefersName (xName xBuffer yName yBuffer : List Nat)
    (h : Wire.compareUTF16 xName yName ≠ 0) :
    compareObjectMember xName xBuffer yName yBuffer = Wire.compareUTF16 xName yName := by
  simp [compareObjectMember, h]

theorem compareObjectMember_ignoresLeadingSeparators :
    compareObjectMember [97] [44, 32, 10, 13, 9, 34, 97, 34, 58, 49]
      [97] [34, 97, 34, 58, 49] = 0 := rfl

end GoLean.Encoding.Json
