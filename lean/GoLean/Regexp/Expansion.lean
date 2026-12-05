import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Regexp

structure ExtractedCapture where
  name : List Nat
  number : Int
  rest : List Nat
  valid : Bool
  deriving DecidableEq

private def nameWidth (unicodeName : Nat → Bool) : List Nat → Nat → Nat
  | _, 0 => 0
  | bytes, fuel + 1 =>
    if bytes.isEmpty then 0 else
      let (rune, width) := GoLean.Unicode.Utf8.decodeRune bytes
      if rune = 95 || unicodeName rune then width + nameWidth unicodeName (bytes.drop width) fuel
      else 0

private def parseNumber : List Nat → Nat → Int
  | [], n => n
  | b :: rest, n =>
    if b < 48 || 57 < b || n ≥ 100000000 then -1
    else parseNumber rest (n * 10 + b - 48)

/-- Go 1.27.0 src/regexp/regexp.go:1226–1273. Decode a maximal
letter/digit/underscore prefix and parse the optional numeric index.
The Unicode classifier supplies the pinned letter and digit tables. -/
def extract (unicodeName : Nat → Bool) (input : List Nat) : ExtractedCapture :=
  let braced := input.head? = some 123
  let body := if braced then input.drop 1 else input
  let width := nameWidth unicodeName body body.length
  if width = 0 then ⟨[], 0, [], false⟩
  else
    let name := body.take width
    let rest := body.drop width
    if braced && rest.head? != some 125 then ⟨name, 0, [], false⟩
    else
      let number := if name.head? = some 48 && name.length > 1 then -1 else parseNumber name 0
      ⟨name, number, if braced then rest.drop 1 else rest, true⟩

theorem extract_empty (unicodeName : Nat → Bool) :
    extract unicodeName [] = ⟨[], 0, [], false⟩ := rfl

structure Expansion where
  names : List (List Nat)
  captures : List (Int × Int)
  byteSource : Option (List Nat)
  stringSource : List Nat

private def captureBytes (e : Expansion) (i : Nat) : Option (List Nat) := do
  let (start, finish) ← e.captures[i]?
  if start < 0 then none
  else
    let source := e.byteSource.getD e.stringSource
    some ((source.drop start.toNat).take (finish.toNat - start.toNat))

private def namedCapture (e : Expansion) (name : List Nat) :
    List (List Nat) → Nat → List Nat
  | [], _ => []
  | candidate :: names, i =>
    if candidate = name then
      match captureBytes e i with
      | some bytes => bytes
      | none => namedCapture e name names (i+1)
    else namedCapture e name names (i+1)

private def expandLoop (unicodeName : Nat → Bool) (e : Expansion)
    (template : List Nat) : Nat → List Nat
  | 0 => template
  | fuel + 1 =>
    match template.findIdx? (· == 36) with
    | none => template
    | some i =>
      let before := template.take i
      let after := template.drop (i+1)
      if after.head? = some 36 then
        before ++ (36 :: expandLoop unicodeName e (after.drop 1) fuel)
      else
        let parsed := extract unicodeName after
        if !parsed.valid then before ++ (36 :: expandLoop unicodeName e after fuel)
        else
          let bytes := if parsed.number ≥ 0 then (captureBytes e parsed.number.toNat).getD []
            else namedCapture e parsed.name e.names 0
          before ++ bytes ++ expandLoop unicodeName e parsed.rest fuel

/-- Go 1.27.0 src/regexp/regexp.go:1177–1221. Append template literals
and capture substitutions. Capture coordinates are valid byte ranges. -/
def expand (unicodeName : Nat → Bool) (e : Expansion) (destination template : List Nat) : List Nat :=
  destination ++ expandLoop unicodeName e template template.length

theorem expand_empty (unicodeName : Nat → Bool) (e : Expansion) (destination : List Nat) :
    expand unicodeName e destination [] = destination := by simp [expand, expandLoop]

/-- Go 1.27.0 src/regexp/regexp.go:1166–1168. Use the byte source. -/
def regexpExpand (unicodeName : Nat → Bool) (names : List (List Nat)) (captures : List (Int × Int))
    (destination template : List Nat) (source : Option (List Nat)) : List Nat :=
  expand unicodeName ⟨names, captures, source, []⟩ destination template

theorem regexpExpand_empty (unicodeName : Nat → Bool) (names : List (List Nat))
    (captures : List (Int × Int)) (destination : List Nat) (source : Option (List Nat)) :
    regexpExpand unicodeName names captures destination [] source = destination :=
  expand_empty _ _ _

/-- Go 1.27.0 src/regexp/regexp.go:1173–1175. Use the string source bytes. -/
def regexpExpandString (unicodeName : Nat → Bool) (names : List (List Nat)) (captures : List (Int × Int))
    (destination template source : List Nat) : List Nat :=
  expand unicodeName ⟨names, captures, none, source⟩ destination template

theorem regexpExpandString_empty (unicodeName : Nat → Bool) (names : List (List Nat))
    (captures : List (Int × Int)) (destination source : List Nat) :
    regexpExpandString unicodeName names captures destination [] source = destination :=
  expand_empty _ _ _

end GoLean.Regexp
