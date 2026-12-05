import GoLean.Bufio.ScanLines
import GoLean.Unicode.Utf8.DecodeRune
import GoLean.Unicode.Utf8.FullRune

namespace GoLean.Bufio

/-- Go 1.27.0 src/bufio/scan.go:377–397. The split function uses the
explicit Unicode White_Space ranges and isolated code points. -/
def scanIsSpace (r : Int) : Bool :=
  if r ≤ 255 then (9 ≤ r && r ≤ 13) || r == 32 || r == 133 || r == 160
  else (8192 ≤ r && r ≤ 8202) || [5760, 8232, 8233, 8239, 8287, 12288].contains r

theorem scanIsSpace_ascii (r : Int) (ascii : r ≤ 127) :
    scanIsSpace r = ((9 ≤ r && r ≤ 13) || r == 32) := by
  have latin : r ≤ 255 := by omega
  have nel : (r == 133) = false := by simp; omega
  have nbsp : (r == 160) = false := by simp; omega
  simp [scanIsSpace, latin, nel, nbsp]

inductive UnicodeToken where
  | none
  | borrowed (offset width : Nat)
  | replacement
  deriving DecidableEq

abbrev UnicodeSplit := Except Unit (Nat × UnicodeToken)

/-- Go 1.27.0 src/bufio/scan.go:312–342. Incomplete UTF-8 before
EOF asks for bytes. An invalid byte yields the shared replacement token. -/
def scanRunes (data : ScanSlice) (eof : Bool) : UnicodeSplit :=
  match data.bytes with
  | [] => if eof then .ok (0, .none) else .error ()
  | head :: tail =>
    if head < 128 then .ok (1, .borrowed 0 1)
    else
      let bytes := head :: tail
      let (_, width) := GoLean.Unicode.Utf8.decodeRune bytes
      if width > 1 then .ok (width, .borrowed 0 width)
      else if !eof && !GoLean.Unicode.Utf8.fullRune bytes then .ok (0, .none)
      else .ok (1, .replacement)

theorem scanRunes_ascii (data : ScanSlice) (eof : Bool) (head : Nat) (tail : List Nat)
    (bytes : data.bytes = head :: tail) (ascii : head < 128) :
    scanRunes data eof = .ok (1, .borrowed 0 1) := by
  simp [scanRunes, bytes, ascii]

private def leadingSpaces (data : List Nat) (start : Nat) : Nat → Nat
  | 0 => start
  | fuel + 1 =>
    if start < data.length then
      let (rune, width) := GoLean.Unicode.Utf8.decodeRune (data.drop start)
      if scanIsSpace rune then leadingSpaces data (start + width) fuel else start
    else start

private def wordEnd (data : List Nat) (offset : Nat) : Nat → Option (Nat × Nat)
  | 0 => none
  | fuel + 1 =>
    if offset < data.length then
      let (rune, width) := GoLean.Unicode.Utf8.decodeRune (data.drop offset)
      if scanIsSpace rune then some (offset, width) else wordEnd data (offset + width) fuel
    else none

/-- Go 1.27.0 src/bufio/scan.go:403–426. Skip leading Unicode
spaces and return a nonempty borrowed word when its end is known. -/
def scanWords (input : ScanSlice) (eof : Bool) : UnicodeSplit :=
  let data := input.bytes
  let start := leadingSpaces data 0 data.length
  match wordEnd data start data.length with
  | some (offset, width) => .ok (offset + width, .borrowed start (offset - start))
  | none =>
    if eof && start < data.length then .ok (data.length, .borrowed start (data.length - start))
    else .ok (start, .none)

theorem scanWords_empty (input : ScanSlice) (eof : Bool) (empty : input.bytes = []) :
    scanWords input eof = .ok (0, .none) := by
  simp [scanWords, empty, leadingSpaces, wordEnd]

end GoLean.Bufio
