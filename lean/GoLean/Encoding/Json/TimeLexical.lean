namespace GoLean.Encoding.Json.TimeLexical

private def signed (value : Int) : Int :=
  (value + 2^63) % 2^64 - 2^63

def mayAppendDurationSign (out : List Nat) (duration : Int) : List Nat × Nat :=
  (if duration < 0 then out ++ [45] else out, duration.natAbs)

def mayApplyDurationSign (magnitude : Nat) (negative : Bool) : Int :=
  signed (if negative then -(Int.ofNat magnitude) else Int.ofNat magnitude)

def negateSecNano (sec nsec : Int) : Int × Int :=
  (signed (-sec - 1 + (1000000000 - nsec) / 1000000000), (1000000000 - nsec) % 1000000000)

private def decimal (n : Nat) : List Nat := (toString n).toList.map Char.toNat

def appendPaddedBase10 (out : List Nat) (n width : Nat) : List Nat :=
  let power := 10 ^ (width - 1)
  if 0 < width && n < power then out ++ 48 :: (decimal (n + power)).drop 1
  else out ++ decimal n

def appendFracBase10 (out : List Nat) (n width : Nat) : List Nat :=
  if n == 0 then out
  else ((appendPaddedBase10 (out ++ [46]) n width).reverse.dropWhile (· == 48)).reverse

private def digit (b : Nat) : Bool := 48 ≤ b && b ≤ 57

private def parsePadded : Nat → Nat → List Nat → Nat × Bool
  | 0, n, tail => (n, tail.all digit)
  | width + 1, n, [] => parsePadded width (10 * n) []
  | width + 1, n, b :: tail =>
    if digit b then parsePadded width (10 * n + b - 48) tail else (10 * n, false)

def parsePaddedBase10 (input : List Nat) (width : Nat) := parsePadded width 0 input

def parseFracBase10 (input : List Nat) (width : Nat) : Nat × Bool :=
  match input with
  | [] => (0, true)
  | 46 :: first :: tail => parsePaddedBase10 (first :: tail) width
  | _ => (0, false)

def consumeSign (input : List Nat) (allowPlus : Bool) : List Nat × Bool :=
  match input with
  | 45 :: tail => (tail, true)
  | 43 :: tail => (if allowPlus then tail else input, false)
  | _ => (input, false)

def bytesCutByte (input : List Nat) (target : Nat) (includeByte : Bool) : List Nat × Option (List Nat) :=
  let before := input.takeWhile (· != target)
  match input.drop before.length with
  | [] => (before, none)
  | b :: tail => (before, some (if includeByte then b :: tail else tail))

def parseDec2 (input : List Nat) : Nat :=
  match input with
  | a :: b :: _ => ((10 * Int.ofNat a + Int.ofNat b - 528) % 256).toNat
  | _ => 0

theorem duration_append_min : mayAppendDurationSign [] (-(2^63)) = ([45], 2^63) := by decide
theorem duration_apply_wrap : mayApplyDurationSign (2^63) true = -(2^63) := by decide
theorem negateSecNano_fraction : negateSecNano 4 1 = (-5, 999999999) := by decide
theorem appendPaddedBase10_short : appendPaddedBase10 [] 7 3 = [48,48,55] := by decide
theorem appendFracBase10_trim : appendFracBase10 [] 1200 4 = [46,49,50] := by decide
theorem parsePaddedBase10_partial : parsePaddedBase10 [49,50,0] 3 = (120,false) := rfl
theorem parseFracBase10_bareDot : parseFracBase10 [46] 9 = (0,false) := rfl
theorem consumeSign_plusDisabled (tail : List Nat) : consumeSign (43 :: tail) false = (43 :: tail, false) := rfl
theorem bytesCutByte_emptySuffix : bytesCutByte [97,46] 46 false = ([97],some []) := rfl
theorem parseDec2_short : parseDec2 [49] = 0 := rfl

end GoLean.Encoding.Json.TimeLexical
