import GoLean.Strings.EqualFold

namespace GoLean.Regexp.Syntax.ProgramWalk

structure Inst where
  op : Nat
  out : Nat := 0
  arg : Nat := 0
  runes : Array Int := #[]
deriving Inhabited

private def skip (p : Array Inst) : Nat → Nat → Option Nat
  | 0, _ => none
  | fuel + 1, pc => do
    let i ← p[pc]?
    if i.op == 2 || i.op == 6 then skip p fuel i.out else some pc

def skipNop (p : Array Inst) (pc : Nat) : Option Nat :=
  skip p (p.size + 1) pc

private def runeOp (op : Nat) : Bool :=
  7 ≤ op && op ≤ 10

private def runeChar (rune : Int) : Char :=
  if rune < 0 || 0x10ffff < rune || (0xd800 ≤ rune && rune ≤ 0xdfff) then '�'
  else Char.ofNat rune.toNat

private def collectPrefix (p : Array Inst) :
    Nat → Nat → List Char → Option (String × Bool)
  | 0, _, _ => none
  | fuel + 1, pc, rev => do
    let next ← skipNop p pc
    let i ← p[next]?
    let rune := i.runes[0]?.getD 0
    if runeOp i.op && i.runes.size == 1 && i.arg % 2 == 0 && rune != 0xfffd then
      collectPrefix p fuel i.out (runeChar rune :: rev)
    else some (String.ofList rev.reverse, i.op == 4)

def programPrefix (p : Array Inst) (start : Nat) : Option (String × Bool) :=
  collectPrefix p (p.size + 1) start []

private def conditions (p : Array Inst) : Nat → Nat → Nat → Option Nat
  | 0, _, _ => none
  | fuel + 1, pc, combined => do
    let i ← p[pc]?
    match i.op with
    | 3 => conditions p fuel i.out (combined ||| (i.arg % 256))
    | 5 => some 255
    | 2 | 6 => conditions p fuel i.out combined
    | _ => some combined

def startCond (p : Array Inst) (start : Nat) : Option Nat :=
  conditions p (p.size + 1) start 0

private def foldOrbit (start query : Nat) : Nat → Nat → Bool
  | 0, _ => false
  | fuel + 1, cursor =>
    let next := GoLean.Strings.equalFoldSuccessor cursor
    if next == start then false
    else next == query || foldOrbit start query fuel next

private def linear (runes : Array Int) (query : Int) : Nat → Nat → Int
  | 0, _ => -1
  | fuel + 1, pair =>
    if query < runes[2 * pair]! then -1
    else if query ≤ runes[2 * pair + 1]! then Int.ofNat pair
    else linear runes query fuel (pair + 1)

private def binary (runes : Array Int) (query : Int) : Nat → Nat → Nat → Int
  | 0, _, _ => -1
  | fuel + 1, lo, hi =>
    if lo >= hi then -1 else
      let mid := (lo + hi) / 2
      if runes[2 * mid]! ≤ query then
        if query ≤ runes[2 * mid + 1]! then Int.ofNat mid
        else binary runes query fuel (mid + 1) hi
      else binary runes query fuel lo mid

def matchRunePos (i : Inst) (query : Int) : Int :=
  let size := i.runes.size
  if size == 0 then -1
  else if size == 1 then
    let r := i.runes[0]!
    if r == query || (i.arg % 2 != 0 && r >= 0 && query >= 0 &&
      foldOrbit r.toNat query.toNat 4 r.toNat) then 0 else -1
  else if size == 2 || size == 4 || size == 6 || size == 8 then
    linear i.runes query (size / 2) 0
  else binary i.runes query (size / 2 + 1) 0 (size / 2)

def matchRune (i : Inst) (query : Int) : Bool :=
  matchRunePos i query != -1

theorem skipNop_capture : skipNop #[⟨2,1,0,#[]⟩,⟨4,0,0,#[]⟩] 0 = some 1 := by decide

theorem prefix_singleRune :
    programPrefix #[⟨8,1,0,#[97]⟩,⟨4,0,0,#[]⟩] 0 = some ("a", true) := by decide

theorem startCond_fail : startCond #[⟨5,0,0,#[]⟩] 0 = some 255 := by decide

theorem matchRunePos_closed : matchRunePos ⟨7,0,0,#[10,23,25,43]⟩ 23 = 0 := by decide

theorem matchRune_gap : matchRune ⟨7,0,0,#[10,23,25,43]⟩ 24 = false := by decide

end GoLean.Regexp.Syntax.ProgramWalk
