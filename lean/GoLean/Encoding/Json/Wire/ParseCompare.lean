import GoLean.Unicode.Utf8.DecodeLastRuneInString

namespace GoLean.Encoding.Json.Wire

open GoLean.Unicode.Utf8

def isInvalidUTF8 (rune : Int) (size : Nat) : Bool :=
  rune == 0xfffd && size == 1

private def compareNat (a b : Nat) : Int :=
  if a < b then -1 else if b < a then 1 else 0

private def highSurrogate (rune : Nat) : Nat := 0xd800 + (rune - 0x10000) / 1024

def compareUTF16 (x y : List Nat) : Int := scan (x.length + y.length) x y
where
  scan : Nat → List Nat → List Nat → Int
    | fuel + 1, a :: xs, b :: ys =>
      if a < 128 || b < 128 then
        if a != b then compareNat a b else scan fuel xs ys
      else
        let (rx, nx) := decodeRuneInString (a :: xs)
        let (ry, ny) := decodeRuneInString (b :: ys)
        let ax := if ry < 0x10000 && rx ≥ 0x10000 then highSurrogate rx else rx
        let by' := if rx < 0x10000 && ry ≥ 0x10000 then highSurrogate ry else ry
        if ax != by' then compareNat ax by'
        else if (isInvalidUTF8 ax nx || isInvalidUTF8 by' ny) && a != b then compareNat a b
        else scan fuel ((a :: xs).drop nx) ((b :: ys).drop ny)
    | _, x, y => compareNat x.length y.length

def parseUint (bytes : List Nat) : Nat × Bool :=
  if bytes.isEmpty || !bytes.all (fun b => 48 ≤ b && b ≤ 57) ||
      (bytes.head? == some 48 && bytes.length > 1) then (0, false)
  else
    let value := bytes.foldl (fun n b => n * 10 + b - 48) 0
    let max := 0xffffffffffffffff
    if value > max then (max, false) else (value, true)

private def trimHead (bytes : List Nat) : Nat → Nat → Nat
  | 0, j => j
  | fuel + 1, j =>
    let (r, n) := decodeRuneInString (bytes.drop j)
    if j < bytes.length && isInvalidUTF8 r n then trimHead bytes fuel (j + 1) else j

private def trimTail (bytes : List Nat) : Nat → Nat
  | 0 => 0
  | i + 1 =>
    let (r, n) := decodeLastRuneInString (bytes.take (i + 1))
    if isInvalidUTF8 r n then trimTail bytes i else i + 1

private def ellipsis : List Nat := [226, 128, 166]

def truncatePointer (bytes : List Nat) (limit : Nat) : List Nat :=
  if bytes.length ≤ limit then bytes else
    let i := limit / 2
    let j := bytes.length - limit / 2
    let i := match (bytes.take i).zipIdx.reverse.find? (fun (b, _) => b == 47) with
      | some (_, k) => if k > 0 then k else i
      | none => i
    let j := match (bytes.drop j).idxOf? 47 with
      | some k => j + k + 1
      | none => j
    let i := trimTail bytes i
    let j := trimHead bytes bytes.length j
    let removed := (bytes.drop i).take (j - i)
    let count := (removed.filter (· == 47)).length
    let middle := if count == 0 then ellipsis
      else
        let start := if removed.head? == some 47 then [] else ellipsis
        let middle := if count == 1 then [47] else [47] ++ ellipsis ++ [47]
        let tail := if removed.getLast? == some 47 then [] else ellipsis
        start ++ middle ++ tail
    bytes.take i ++ middle ++ bytes.drop j

theorem isInvalidUTF8_literalReplacement : isInvalidUTF8 0xfffd 3 = false := rfl
theorem compareUTF16_ascii_before_high : compareUTF16 [97] [255] = -1 := rfl
theorem parseUint_leadingZero : parseUint [48, 49] = (0, false) := rfl
theorem truncatePointer_keepsShort (s : List Nat) (n : Nat) (fits : s.length ≤ n) :
    truncatePointer s n = s := by simp [truncatePointer, fits]

end GoLean.Encoding.Json.Wire
