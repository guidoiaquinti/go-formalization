import GoLean.Unicode.Utf8.RuneCount
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Fmt

structure TextOptions where
  width : Option Int
  precision : Option Int
  left : Bool
  zero : Bool

private def padding (opts : TextOptions) (n : Int) : List Nat :=
  List.replicate n.toNat (if opts.zero && !opts.left then 48 else 32)

/-- Go 1.27.0 fmt/format.go:66–90. Capacity is the logical slice capacity,
not the allocator's allocation size. -/
def writePadding (opts : TextOptions) (existing : List Nat) (capacity : Nat) (n : Int) :
    List Nat × Nat :=
  let newLength := existing.length+n.toNat
  let next := if newLength > capacity then 2*capacity+n.toNat else capacity
  (existing ++ padding opts n,next)

private def applyPadding (opts : TextOptions) (data : List Nat) (runes : Nat) : List Nat :=
  match opts.width with
  | none => data
  | some width =>
    let bytes := padding opts (width-runes)
    if opts.left then data ++ bytes else bytes ++ data

/-- Go 1.27.0 fmt/format.go:93–127. Invalid bytes each count as one rune. -/
def pad (opts : TextOptions) (data : List Nat) : List Nat :=
  applyPadding opts data (GoLean.Unicode.Utf8.runeCount data)

def padString (opts : TextOptions) (data : List Nat) : List Nat :=
  applyPadding opts data (GoLean.Unicode.Utf8.runeCountInString data)

def fmtBoolean (opts : TextOptions) (value : Bool) : List Nat :=
  padString opts ((if value then "true" else "false").toUTF8.data.toList.map UInt8.toNat)

private def takeRunes (data : List Nat) : Nat → List Nat
  | 0 => []
  | n+1 =>
    if data.isEmpty then []
    else
      let (_,width) := GoLean.Unicode.Utf8.decodeRune data
      data.take width ++ takeRunes (data.drop width) n

/-- Go 1.27.0 fmt/format.go:327–354. Both string ranging and byte decoding
advance over a malformed byte as one rune of width one. -/
def truncateString (opts : TextOptions) (data : List Nat) : List Nat :=
  match opts.precision with
  | none => data
  | some n => takeRunes data n.toNat

def truncate (opts : TextOptions) (data : List Nat) : List Nat := truncateString opts data

def fmtS (opts : TextOptions) (data : List Nat) : List Nat := padString opts (truncateString opts data)

def fmtBs (opts : TextOptions) (data : List Nat) : List Nat := pad opts (truncate opts data)

theorem writePadding_zero (opts : TextOptions) (data : List Nat) (capacity : Nat) :
    (writePadding opts data capacity 0).1 = data := by simp [writePadding,padding]
theorem pad_noWidth (opts : TextOptions) (data : List Nat) :
    pad { opts with width := none } data = data := rfl
theorem padString_noWidth (opts : TextOptions) (data : List Nat) :
    padString { opts with width := none } data = data := rfl
theorem fmtBoolean_noWidth (opts : TextOptions) :
    fmtBoolean { opts with width := none } true = [116,114,117,101] := rfl
theorem truncate_noPrecision (opts : TextOptions) (data : List Nat) :
    truncate { opts with precision := none } data = data := rfl
theorem truncateString_zero (opts : TextOptions) (data : List Nat) :
    truncateString { opts with precision := some 0 } data = [] := rfl
theorem fmtS_noOptions (data : List Nat) : fmtS ⟨none,none,false,false⟩ data = data := rfl
theorem fmtBs_noOptions (data : List Nat) : fmtBs ⟨none,none,false,false⟩ data = data := rfl

end GoLean.Fmt
