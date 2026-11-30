import GoLean.Runtime.PageBits

namespace GoLean.Runtime.ScavengeBitmap

open GoLean.Runtime.PageBits (Bitmap block64)

private def valid (n : Nat) : Bool :=
  n == 1 || n == 2 || n == 4 || n == 8 || n == 16 || n == 32 || n == 64

private def groupMask (size start : Nat) : UInt64 :=
  (((2 ^ size) - 1) <<< start).toUInt64

/-- Mark every aligned group that contains any marked bit. -/
def fillAligned (word : UInt64) (n : Nat) : Option UInt64 :=
  if valid n then some ((List.range (64 / n)).foldl (fun out group =>
    let mask := groupMask n (group * n)
    if word &&& mask == 0 then out else out ||| mask) 0)
  else none

inductive Failure where
  | invalidMinimum | excessiveMinimum

private def alignUp (n : UInt64) (a : UInt64) : UInt64 :=
  (n + a - 1) &&& ~~~(a - 1)

/-- Select the highest eligible run in the containing word or a lower word.
    The huge-page adjustment uses the active page count supplied by the replay. -/
def findScavengeCandidate (allocated scavenged : Bitmap)
    (search minimum : Nat) (maxHint : UInt64) (huge : Nat) : Except Failure (Nat × Nat) :=
  if minimum == 0 || minimum &&& (minimum - 1) != 0 then .error .invalidMinimum
  else if !valid minimum then .error .excessiveMinimum
  else
    let groups := (search / 64 + 1) * 64 / minimum
    let free := fun group =>
      let idx := group * minimum
      let word := block64 allocated idx ||| block64 scavenged idx
      (word &&& groupMask minimum (idx % 64)) == 0
    match (List.range groups).reverse.dropWhile (fun g => !free g) with
    | [] => .ok (0, 0)
    | g :: lower =>
      let endPage := (g + 1) * minimum
      let run := ((lower.takeWhile free).length + 1) * minimum
      let maxSize := if maxHint == 0 then minimum else (alignUp maxHint minimum.toUInt64).toNat
      let start := endPage - min run maxSize
      let above := ((start + huge - 1) / huge) * huge
      let below := (start / huge) * huge
      let begin := if huge > 0 && above <= endPage && below >= endPage - run then below else start
      .ok (begin, endPage - begin)

theorem fillAligned_two : fillAligned 1 2 = some 3 := rfl
theorem scavenge_highest :
    findScavengeCandidate [0] [0] 0 8 9 0 = .ok (48, 16) := rfl
theorem scavenge_huge_page :
    findScavengeCandidate [0, 0] [0, 0] 127 8 24 64 = .ok (64, 64) := rfl
theorem scavenge_invalid :
    findScavengeCandidate [] [] 0 3 0 0 = .error .invalidMinimum := rfl

end GoLean.Runtime.ScavengeBitmap
