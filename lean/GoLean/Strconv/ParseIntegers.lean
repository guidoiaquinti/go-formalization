import GoLean.Strconv.NumberErrors

namespace GoLean.Strconv.ParseIntegers

inductive Status where
  | ok | range | syntax | base | size
  deriving DecidableEq

private def sign (input : List Nat) : Bool × List Nat :=
  match input with
  | 43 :: rest => (false, rest)
  | 45 :: rest => (true, rest)
  | _ => (false, input)

private def lower (b : Nat) : Nat := b ||| 32

private def digit (b : Nat) : Nat :=
  if 48 ≤ b && b ≤ 57 then b - 48
  else if 97 ≤ lower b && lower b ≤ 122 then lower b - 87
  else 36

private inductive Previous where
  | other | digit | underscore
  deriving DecidableEq

private def separators (hex : Bool) : Previous → List Nat → Bool
  | prev, [] => prev != .underscore
  | prev, b :: bs =>
    let d := digit b
    if d < (if hex then 16 else 10) then separators hex .digit bs
    else if b == 95 then prev == .digit && separators hex .underscore bs
    else prev != .underscore && separators hex .other bs

/-- Go 1.27.0 internal/strconv/atoi.go:252–296. -/
def underscoreOK (input : List Nat) : Bool :=
  let rest := (sign input).2
  match rest with
  | 48 :: b :: more =>
    if [98, 111, 120].contains (lower b) then separators (lower b == 120) .digit more
    else separators false .other rest
  | _ => separators false .other rest

private def inferBase (base : Nat) (input : List Nat) : Nat × List Nat :=
  if base != 0 then (base, input)
  else match input with
    | 48 :: b :: c :: rest =>
      match lower b with
      | 98 => (2, c :: rest)
      | 111 => (8, c :: rest)
      | 120 => (16, c :: rest)
      | _ => (8, b :: c :: rest)
    | 48 :: rest => (8, rest)
    | _ => (10, input)

private def accumulate (base limit : Nat) (auto : Bool) :
    Nat → Bool → List Nat → Nat × Status × Bool
  | acc, seen, [] => (acc, .ok, seen)
  | acc, seen, b :: bs =>
    if auto && b == 95 then accumulate base limit auto acc true bs
    else
      let d := digit b
      if base ≤ d then (0, .syntax, seen)
      else if (2^64 - 1) / base < acc then (limit, .range, seen)
      else
        let next := acc * base + d
        if limit < next then (limit, .range, seen)
        else accumulate base limit auto next seen bs

/-- Go 1.27.0 internal/strconv/atoi.go:47–145. -/
def parseUint (width : Nat) (input : List Nat) (requestedBase requestedSize : Int) : Nat × Status :=
  if input.isEmpty then (0, .syntax)
  else if requestedBase != 0 && (requestedBase < 2 || requestedBase > 36) then (0, .base)
  else if requestedSize < 0 || requestedSize > 64 then (0, .size)
  else
    let (base, rest) := inferBase requestedBase.toNat input
    let size := if requestedSize == 0 then width else requestedSize.toNat
    let (value, status, seen) := accumulate base (2^size - 1) (requestedBase == 0) 0 false rest
    if status == .ok && seen && !underscoreOK input then (0, .syntax) else (value, status)

/-- Go 1.27.0 internal/strconv/atoi.go:172–212. -/
def parseInt (width : Nat) (input : List Nat) (base size : Int) : Int × Status :=
  let (negative, rest) := sign input
  let (magnitude, status) := parseUint width rest base size
  if status != .ok && status != .range then (0, status)
  else
    let cutoff := 2 ^ ((if size == 0 then width else size.toNat) - 1)
    if negative then
      if magnitude > cutoff then (-Int.ofNat cutoff, .range) else (-Int.ofNat magnitude, .ok)
    else if magnitude >= cutoff then (Int.ofNat (cutoff - 1), .range) else (Int.ofNat magnitude, .ok)

private def smallDecimal : Nat → List Nat → Option Nat
  | acc, [] => some acc
  | acc, b :: bs =>
    if 48 ≤ b && b ≤ 57 then smallDecimal (10 * acc + b - 48) bs else none

/-- Go 1.27.0 internal/strconv/atoi.go:215–247, for 32-bit and 64-bit int. -/
def atoi (width : Nat) (input : List Nat) : Int × Status :=
  if !input.isEmpty && input.length < (if width == 32 then 10 else 19) then
    let (negative, rest) := sign input
    if rest.isEmpty then (0, .syntax)
    else match smallDecimal 0 rest with
    | none => (0, .syntax)
    | some v => (if negative then -Int.ofNat v else Int.ofNat v, .ok)
  else parseInt width input 10 0

private def wrapped {α : Type} (width : Nat) (fn : String) (input : List Nat)
    (base size : Int) (result : α × Status) : α × Option (NumError NumberErrors.Cause) :=
  let incoming := match result.2 with
    | .ok => none
    | .range => some NumberErrors.Incoming.range
    | .syntax => some NumberErrors.Incoming.syntax
    | .base => some NumberErrors.Incoming.base
    | .size => some NumberErrors.Incoming.bitSize
  (result.1, incoming.bind fun reason =>
    match NumberErrors.toError width fn.toUTF8.data.toList (input.map UInt8.ofNat) base size reason with
    | .inl _ => none
    | .inr err => some err)

/-- Go 1.27.0 strconv/number.go:104–110. -/
def publicParseUint (width : Nat) (input : List Nat) (base size : Int) :=
  wrapped width "ParseUint" input base size (parseUint width input base size)

/-- Go 1.27.0 strconv/number.go:137–143. -/
def publicParseInt (width : Nat) (input : List Nat) (base size : Int) :=
  wrapped width "ParseInt" input base size (parseInt width input base size)

/-- Go 1.27.0 strconv/number.go:146–152. -/
def publicAtoi (width : Nat) (input : List Nat) :=
  wrapped width "Atoi" input 0 0 (atoi width input)

theorem underscoreOK_initial (rest : List Nat) : underscoreOK (95 :: rest) = false := rfl

theorem parseUint_empty (width : Nat) (base size : Int) :
    parseUint width [] base size = (0, .syntax) := rfl

theorem parseInt_oneBit (width : Nat) :
    parseInt width [49] 10 1 = (0, .range) ∧ parseInt width [45, 49] 10 1 = (-1, .ok) := by
  constructor <;> rfl

theorem atoi_signOnly (width : Nat) : atoi width [43] = (0, .syntax) := by
  by_cases narrow : width = 32 <;> simp [atoi, narrow, sign]

theorem publicParseUint_success (width : Nat) (input : List Nat) (base size : Int)
    (h : (parseUint width input base size).2 = .ok) :
    (publicParseUint width input base size).2 = none := by
  simp [publicParseUint, wrapped, h]

theorem publicParseInt_success (width : Nat) (input : List Nat) (base size : Int)
    (h : (parseInt width input base size).2 = .ok) :
    (publicParseInt width input base size).2 = none := by
  simp [publicParseInt, wrapped, h]

theorem publicAtoi_success (width : Nat) (input : List Nat)
    (h : (atoi width input).2 = .ok) : (publicAtoi width input).2 = none := by
  simp [publicAtoi, wrapped, h]

theorem parseUint_radixAndOverflow :
    parseUint 64 [48, 120, 70] 0 8 = (15, .ok) ∧
    parseUint 64 [50, 53, 54, 120] 10 8 = (255, .range) ∧
    parseUint 64 [49, 95] 0 8 = (0, .syntax) ∧
    parseUint 64 [49] 1 65 = (0, .base) := by
  decide

theorem parseInt_signedLimits :
    parseInt 64 [45, 49, 50, 56] 10 8 = (-128, .ok) ∧
    parseInt 64 [45, 49, 50, 57] 10 8 = (-128, .range) ∧
    parseInt 64 [49, 50, 56] 10 8 = (127, .range) := by
  decide

theorem atoi_decimalPaths :
    atoi 64 [45, 52, 50] = (-42, .ok) ∧
    atoi 64 [52, 95, 50] = (0, .syntax) ∧
    atoi 32 [50, 49, 52, 55, 52, 56, 51, 54, 52, 56] = (2147483647, .range) := by
  decide

theorem publicParseUint_outcome (width : Nat) (input : List Nat) (base size : Int) :
    publicParseUint width input base size =
      let (value, status) := parseUint width input base size
      let error (reason : NumberErrors.Incoming) :=
        match NumberErrors.toError width "ParseUint".toUTF8.data.toList
          (input.map UInt8.ofNat) base size reason with
        | .inl _ => none
        | .inr err => some err
      (value, match status with
        | .ok => none
        | .range => error .range
        | .syntax => error .syntax
        | .base => error .base
        | .size => error .bitSize) := by
  rcases h : parseUint width input base size with ⟨value, status⟩
  cases status <;> simp [publicParseUint, wrapped, h]

theorem publicParseInt_outcome (width : Nat) (input : List Nat) (base size : Int) :
    publicParseInt width input base size =
      let (value, status) := parseInt width input base size
      let error (reason : NumberErrors.Incoming) :=
        match NumberErrors.toError width "ParseInt".toUTF8.data.toList
          (input.map UInt8.ofNat) base size reason with
        | .inl _ => none
        | .inr err => some err
      (value, match status with
        | .ok => none
        | .range => error .range
        | .syntax => error .syntax
        | .base => error .base
        | .size => error .bitSize) := by
  rcases h : parseInt width input base size with ⟨value, status⟩
  cases status <;> simp [publicParseInt, wrapped, h]

theorem publicAtoi_outcome (width : Nat) (input : List Nat) :
    publicAtoi width input =
      let (value, status) := atoi width input
      let error (reason : NumberErrors.Incoming) :=
        match NumberErrors.toError width "Atoi".toUTF8.data.toList
          (input.map UInt8.ofNat) 0 0 reason with
        | .inl _ => none
        | .inr err => some err
      (value, match status with
        | .ok => none
        | .range => error .range
        | .syntax => error .syntax
        | .base => error .base
        | .size => error .bitSize) := by
  rcases h : atoi width input with ⟨value, status⟩
  cases status <;> simp [publicAtoi, wrapped, h]

end GoLean.Strconv.ParseIntegers
