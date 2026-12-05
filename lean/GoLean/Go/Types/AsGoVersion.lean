import Init.Omega

namespace GoLean.Go.Types.AsGoVersion

def asciiDigit (byte : Nat) : Bool := decide (48 ≤ byte ∧ byte ≤ 57)
def asciiLower (byte : Nat) : Bool := decide (97 ≤ byte ∧ byte ≤ 122)

def decimal (bytes : List Nat) : Bool :=
  match bytes with
  | [] => false
  | first :: rest =>
    bytes.all asciiDigit && (first != 48 || rest.isEmpty)

private def cutDecimal (bytes : List Nat) : Option (List Nat × List Nat) :=
  let digits := bytes.takeWhile asciiDigit
  if decimal digits then some (digits, bytes.dropWhile asciiDigit) else none

/-- After a minor component, the remainder is empty, a dot and a
canonical patch number, or lowercase text with an optional number. -/
def validTail (bytes : List Nat) : Bool :=
  if bytes.isEmpty then true
  else if bytes.head? == some 46 then decimal bytes.tail
  else
    let kind := bytes.takeWhile asciiLower
    let pre := bytes.dropWhile asciiLower
    !kind.isEmpty && (pre.isEmpty || decimal pre)

def parseStem (bytes : List Nat) : Option (List Nat × List Nat) := do
  let (major, rest) ← cutDecimal bytes
  match rest with
  | [] => some (major, [48])
  | 46 :: afterDot =>
    let (minor, tail) ← cutDecimal afterDot
    if validTail tail then some (major, minor) else none
  | _ => none

def languageBytes (major minor : List Nat) : List Nat :=
  [103, 111] ++ major ++ (if major == [49] && minor == [48] then [] else 46 :: minor)

/-- Go 1.27.0, go/types/version.go:23–25, go/version/version.go:18–44
and internal/gover/gover.go:75–176. The suffix after the first hyphen
does not participate in parsing. Decimal components stay as bytes. -/
def asGoVersion (input : List Nat) : List Nat :=
  match input.takeWhile (· != 45) with
  | 103 :: 111 :: stem =>
    match parseStem stem with
    | none => []
    | some (major, minor) => languageBytes major minor
  | _ => []

theorem asGoVersion_partition (stem extension : List Nat) (major minor : List Nat)
    (noHyphen : ∀ b ∈ stem, (b != 45) = true)
    (parsed : parseStem stem = some (major, minor)) :
    asGoVersion (103 :: 111 :: (stem ++ 45 :: extension)) =
      (if major = [49] ∧ minor = [48] then [103, 111, 49]
       else [103, 111] ++ major ++ 46 :: minor) := by
  simp only [asGoVersion, List.takeWhile_cons, show (103 != 45) = true from rfl,
    show (111 != 45) = true from rfl, ite_true,
    List.takeWhile_append_of_pos noHyphen,
    show (45 != 45) = false from rfl, Bool.false_eq_true, ite_false, List.append_nil, parsed]
  simp [languageBytes, Bool.and_eq_true, beq_iff_eq]
  split <;> simp_all

theorem asGoVersion_invalid_stem (stem : List Nat)
    (noHyphen : ∀ b ∈ stem, (b != 45) = true) (invalid : parseStem stem = none) :
    asGoVersion (103 :: 111 :: stem) = [] := by
  have full : stem.takeWhile (· != 45) = stem := by
    simpa using List.takeWhile_append_of_pos (l₂ := []) noHyphen
  simp [asGoVersion, full, invalid]

/-- The grammar uses membership in finite alphabets, separately from
the scanner's inclusive bounds. -/
private def grammarDigit (byte : Nat) : Bool :=
  (List.range 10 |>.map (fun index => '0'.toNat + index)).contains byte

private def grammarLower (byte : Nat) : Bool :=
  (List.range 26 |>.map (fun index => 'a'.toNat + index)).contains byte

private theorem asciiDigit_grammar : asciiDigit = grammarDigit := by
  funext byte
  apply Bool.eq_iff_iff.mpr
  simp only [asciiDigit, grammarDigit, decide_eq_true_eq, List.contains_iff_mem,
    List.mem_map, List.mem_range]
  change (48 ≤ byte ∧ byte ≤ 57) ↔ ∃ index, index < 10 ∧ 48 + index = byte
  constructor
  · intro bounds
    exact ⟨byte - 48, by omega, by omega⟩
  · rintro ⟨index, inside, value⟩
    omega

private theorem asciiLower_grammar : asciiLower = grammarLower := by
  funext byte
  apply Bool.eq_iff_iff.mpr
  simp only [asciiLower, grammarLower, decide_eq_true_eq, List.contains_iff_mem,
    List.mem_map, List.mem_range]
  change (97 ≤ byte ∧ byte ≤ 122) ↔ ∃ index, index < 26 ∧ 97 + index = byte
  constructor
  · intro bounds
    exact ⟨byte - 97, by omega, by omega⟩
  · rintro ⟨index, inside, value⟩
    omega

private def canonicalNumber (bytes : List Nat) : Bool :=
  !bytes.isEmpty && (bytes.head? != some 48 || bytes.length == 1) &&
    bytes.all grammarDigit

private theorem decimal_canonical (bytes : List Nat) :
    decimal bytes = canonicalNumber bytes := by
  cases bytes with
  | nil => rfl
  | cons first rest =>
    cases rest <;> by_cases leading : first = 48 <;>
      simp [decimal, canonicalNumber, asciiDigit_grammar, leading, Bool.and_comm, Bool.and_assoc,
        Bool.and_left_comm, bne]

private def tailGrammar (bytes : List Nat) : Bool :=
  bytes.isEmpty ||
    (if bytes.head? == some 46 then canonicalNumber bytes.tail
     else !(bytes.takeWhile grammarLower).isEmpty &&
       (let number := bytes.dropWhile grammarLower
        number.isEmpty || canonicalNumber number))

private theorem validTail_grammar (bytes : List Nat) :
    validTail bytes = tailGrammar bytes := by
  cases bytes <;> simp [validTail, tailGrammar, asciiLower_grammar, decimal_canonical]

/-- Independently state the stem grammar in terms of maximal decimal
prefixes and the valid forms of the bytes following the minor part. -/
def stemGrammar (bytes : List Nat) : Option (List Nat × List Nat) :=
  let major := bytes.takeWhile grammarDigit
  if canonicalNumber major then
    match bytes.dropWhile grammarDigit with
    | [] => some (major, [48])
    | 46 :: rest =>
      let minor := rest.takeWhile grammarDigit
      if canonicalNumber minor && tailGrammar (rest.dropWhile grammarDigit)
      then some (major, minor) else none
    | _ => none
  else none

private theorem parseStem_grammar (bytes : List Nat) :
    parseStem bytes = stemGrammar bytes := by
  simp only [parseStem, stemGrammar, cutDecimal, decimal_canonical, asciiDigit_grammar]
  split <;> simp_all
  split <;> try rfl
  rename_i rest _
  by_cases minor : canonicalNumber (rest.takeWhile grammarDigit) = true <;>
    simp [minor, validTail_grammar]

theorem asGoVersion_spec (input : List Nat) :
    asGoVersion input =
      match input.takeWhile (· != 45) with
      | 103 :: 111 :: stem =>
        match stemGrammar stem with
        | none => []
        | some (major, minor) =>
          if major = [49] ∧ minor = [48] then [103, 111, 49]
          else [103, 111] ++ major ++ 46 :: minor
      | _ => [] := by
  simp only [asGoVersion, parseStem_grammar]
  split
  next stem =>
    split
    · rfl
    next major minor _ =>
      simp [languageBytes, Bool.and_eq_true, beq_iff_eq]
      split <;> simp_all
  · rfl

end GoLean.Go.Types.AsGoVersion
