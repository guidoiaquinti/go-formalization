import GoLean.Regexp.Syntax.TreeMetadata
import GoLean.Unicode.Utf8.RuneLen

namespace GoLean.Regexp

private def metacharacters : List Nat :=
  [92,46,43,42,63,40,41,124,91,93,123,125,94,36]

/-- Go 1.27.0 src/regexp/regexp.go:692–696. The initializer sets the
ASCII metacharacters in a 16-byte transposed bitmap. -/
def specialInit : List Nat :=
  metacharacters.foldl (fun bitmap b =>
    let slot := b % 16
    bitmap.set slot (bitmap[slot]!.lor (2^(b/16)))) (List.replicate 16 0)

theorem specialInit_length : specialInit.length = 16 := rfl

/-- Go 1.27.0 src/regexp/regexp.go:688–690. Classify ASCII bytes by
their initialized bitmap positions. -/
def special (b : Nat) : Bool :=
  if b < 128 then (specialInit[b%16]!).testBit (b/16) else false

theorem special_nonASCII (b : Nat) (outside : 128 ≤ b) : special b = false := by
  simp [special, Nat.not_lt.mpr outside]

/-- Go 1.27.0 src/regexp/exec.go:124–126. Pack two rune bit patterns,
with the earlier rune in the high word. -/
def newLazyFlag (before after : Int) : Nat :=
  (before % 4294967296).toNat * 2^32 + (after % 4294967296).toNat

theorem newLazyFlag_bothEnds : newLazyFlag (-1) (-1) = 0xffffffffffffffff := rfl

/-- Go 1.27.0 src/regexp/regexp.go:733–743. Preserve a nil match
and pad a short nonnil capture list with unmatched markers. -/
def regexpPad (captures : Nat) (indices : Option (List Int)) : Option (List Int) :=
  indices.map fun existing => existing ++ List.replicate ((captures+1)*2-existing.length) (-1)

theorem regexpPad_nil (captures : Nat) : regexpPad captures none = none := rfl

open Syntax.TreeMetadata (Node)

private def minInputAt (nodes : Array Node) : Nat → Nat → Int
  | 0, _ => 0
  | fuel + 1, index =>
    let n := nodes[index]!
    let recur := fun child : Int => minInputAt nodes fuel child.toNat
    match n.op with
    | 4 | 5 | 6 => 1
    | 3 => n.runes.foldl (fun total r =>
      total + if r = 0xfffd then 1 else GoLean.Unicode.Utf8.runeLen r) 0
    | 13 | 15 => recur (n.children.headD 0)
    | 17 => n.minimum * recur (n.children.headD 0)
    | 18 => n.children.foldl (fun total child => total + recur child) 0
    | 19 =>
      let initial := recur (n.children.headD 0)
      n.children.tail.foldl (fun best child => min best (recur child)) initial
    | _ => 0

/-- Go 1.27.0 src/regexp/regexp.go:267–303. Walk a valid acyclic
syntax tree using literal byte widths, repetition and concatenation. -/
def minInputLenFrom (nodes : Array Node) (root : Nat) : Int := minInputAt nodes (nodes.size+1) root

def minInputLen (nodes : Array Node) : Int := minInputLenFrom nodes 0

theorem minInputLen_any : minInputLen #[{ op := 5 }] = 1 := rfl

end GoLean.Regexp
