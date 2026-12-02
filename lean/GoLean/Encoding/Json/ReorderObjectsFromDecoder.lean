import GoLean.Encoding.Json.ReorderObjects

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/value.go:327–407.
The object branch receives member spans after recursive reads. It
advances over the whole object and retains the largest scratch length. -/
def reorderObjectsFromDecoder (offset scratchLength : Nat)
    (members : List ObjectMemberBytes) (trailing : List Nat) : Nat × Nat × List Nat :=
  let original := members.flatMap fun member => member.leadingBytes ++ member.body
  let sorted := (members.zip members.tail).all fun (a, b) => compareObjectMembers a b < 0
  let body := if sorted then original else reorderObjectMembers members
  let value := [123] ++ body ++ trailing ++ [125]
  (offset + original.length + trailing.length + 2,
    if sorted then scratchLength else max scratchLength body.length, value)

theorem reorderObjectsFromDecoder_empty (offset scratch : Nat) (trailing : List Nat) :
    reorderObjectsFromDecoder offset scratch [] trailing =
      (offset + trailing.length + 2, scratch, [123] ++ trailing ++ [125]) := rfl

end GoLean.Encoding.Json
