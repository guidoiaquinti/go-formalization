import Init

namespace GoLean.Math.Big.ExponentScanner

structure Stream where
  input : Array Nat
  faultAt : Option Nat
  failUnread : Bool
  position : Nat := 0
  reads : Nat := 0
  unreads : Nat := 0
deriving Repr

inductive Read where
  | byte (value : Nat)
  | eof
  | fault

private def read (s : Stream) : Read × Stream :=
  let s := {s with reads := s.reads + 1}
  if s.faultAt == some s.position then (.fault, s)
  else
    match s.input[s.position]? with
    | none => (.eof, s)
    | some value => (.byte value, {s with position := s.position + 1})

private def unread (s : Stream) : Stream :=
  {s with unreads := s.unreads + 1, position := if s.failUnread then s.position else s.position - 1}

structure Receipt where
  exponent : Int
  base : Nat
  error : Nat
  position : Nat
  reads : Nat
  unreads : Nat
deriving Repr, DecidableEq

private def result (s : Stream) (value : Int) (base error : Nat) : Receipt :=
  ⟨value, base, error, s.position, s.reads, s.unreads⟩

private structure Digits where
  value : Nat := 0
  seen : Bool := false
  previousDigit : Bool := false
  badSeparator : Bool := false

private def finish (s : Stream) (d : Digits) (neg : Bool) (base : Nat) : Receipt :=
  let limit := if neg then 2 ^ 63 else 2 ^ 63 - 1
  if !d.seen then result s 0 base 1
  else if limit < d.value then result s (if neg then -Int.ofNat limit else Int.ofNat limit) base 3
  else
    let n := Int.ofNat d.value
    result s (if neg then -n else n) base (if d.badSeparator || !d.previousDigit then 2 else 0)

private def digits (base : Nat) (sep neg : Bool) :
    Nat → Read → Stream → Digits → Receipt
  | 0, _, s, d => finish s d neg base
  | fuel + 1, outcome, s, d =>
    match outcome with
    | .fault => result s 0 base 4
    | .eof => finish s d neg base
    | .byte b =>
      if 48 ≤ b && b ≤ 57 then
        let (next, s) := read s
        digits base sep neg fuel next s
          {d with value := d.value * 10 + (b - 48), seen := true, previousDigit := true}
      else if b == 95 && sep then
        let (next, s) := read s
        digits base sep neg fuel next s
          {d with badSeparator := d.badSeparator || !d.previousDigit, previousDigit := false}
      else finish (unread s) d neg base

def scanExponent (s : Stream) (base2 sep : Bool) : Receipt :=
  let (first, s) := read s
  match first with
  | .eof => result s 0 10 0
  | .fault => result s 0 10 4
  | .byte b =>
    let base := if b == 101 || b == 69 then 10 else if base2 && (b == 112 || b == 80) then 2 else 0
    if base == 0 then result (unread s) 0 10 0
    else
      let (next, s) := read s
      let fuel := s.input.size + 1
      match next with
      | .byte 43 | .byte 45 =>
        let neg := match next with | .byte 45 => true | _ => false
        let (next, s) := read s
        digits base sep neg fuel next s {}
      | _ => digits base sep false fuel next s {}

def ratTok (rune : Int) : Bool :=
  (43 ≤ rune && rune ≤ 47 && (rune != 44)) ||
  (48 ≤ rune && rune ≤ 57) || rune == 101 || rune == 69

theorem scanExponent_disabledBinary :
    scanExponent ⟨#[112, 49], none, false, 0, 0, 0⟩ false true = ⟨0, 10, 0, 0, 1, 1⟩ := rfl

theorem ratTok_comma : ratTok 44 = false := rfl

end GoLean.Math.Big.ExponentScanner
