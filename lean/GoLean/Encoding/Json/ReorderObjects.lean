import GoLean.Encoding.Json.Wire.ParseCompare
import Init.Data.List.Sort.Lemmas

namespace GoLean.Encoding.Json

structure ObjectMemberBytes where
  name : List Nat
  leadingBytes : List Nat
  body : List Nat

def compareObjectMembers (a b : ObjectMemberBytes) : Int :=
  let order := Wire.compareUTF16 a.name b.name
  if order == 0 then Wire.compareUTF16 a.body b.body else order

/-- Go 1.27.0 encoding/json/jsontext/value.go:300–404.
The scanner supplies decoded names and member byte spans. A caller can
apply this at each object after ordering its children. -/
def reorderObjectMembers (members : List ObjectMemberBytes) : List Nat :=
  let indexed := members.zipIdx
  let sorted := indexed.mergeSort (fun a b => compareObjectMembers a.1 b.1 ≤ 0)
  let firstBefore := members.head?.map (·.leadingBytes) |>.getD []
  let firstAfter := sorted.head?.map (fun entry => entry.1.leadingBytes) |>.getD []
  (sorted.zipIdx).flatMap fun ((member, originalIndex), newIndex) =>
    let leadingBytes := if newIndex == 0 then firstBefore
      else if originalIndex == 0 then firstAfter
      else member.leadingBytes
    leadingBytes ++ member.body

theorem reorderObjectMembers_swap (first second : List Nat) :
    reorderObjectMembers [⟨[98], [32], first⟩, ⟨[97], [44, 9], second⟩] =
      ([32] ++ second) ++ ([44, 9] ++ first) := by
  have cmp : Wire.compareUTF16 [98] [97] = 1 := by decide
  simp [reorderObjectMembers, compareObjectMembers, cmp]

end GoLean.Encoding.Json
