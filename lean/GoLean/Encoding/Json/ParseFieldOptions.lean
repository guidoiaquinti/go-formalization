import GoLean.Encoding.Json.ConsumeTagOption
import GoLean.Encoding.Json.Wire.Lexical
import GoLean.Encoding.Json.Wire.QuotedText

namespace GoLean.Encoding.Json

structure ParsedFieldOptions where
  name : List Nat := []
  quoted : List Nat := []
  hasName : Bool := false
  escape : Bool := false
  casing : Nat := 0
  flags : Nat := 0
  format : List Nat := []
  ignored : Bool := false
  invalid : Bool := false

private def fieldOptionText (bytes : List Nat) : String :=
  String.fromUTF8! ⟨(bytes.map UInt8.ofNat).toArray⟩

private def parseOptions : Nat → List Nat → List String → ParsedFieldOptions → ParsedFieldOptions
  | 0, _, _, out | _, [], _, out => out
  | fuel + 1, input, seen, out =>
    let comma := input.head? == some 44
    let token := if comma then input.drop 1 else input
    let (key, size, issue) := consumeTagOption token false
    let key := fieldOptionText key
    let rest := token.drop size
    let out := {out with invalid := out.invalid || !comma || issue != "ok" ||
      !out.format.isEmpty || seen.contains key}
    let (rest, out) :=
      if key == "case" || key == "format" then
        if rest.head? != some 58 then (rest, {out with invalid := true})
        else
          let raw := rest.drop 1
          let (value, size, issue) := consumeTagOption raw (key == "format")
          if issue != "ok" then (raw, {out with invalid := true})
          else if key == "format" then
            if value.isEmpty then (raw, {out with invalid := true})
            else (raw.drop size, {out with format := value})
          else
            let flag := match fieldOptionText value with
              | "ignore" => 1
              | "strict" => 2
              | _ => 0
            let casing := out.casing ||| flag
            let invalid := out.invalid || flag == 0 || casing == 3
            (raw.drop size, {out with casing := casing, invalid := invalid})
      else
        let flag : Nat := match key with
          | "embed" => 1
          | "omitzero" => 2
          | "omitempty" => 4
          | "string" => 8
          | _ => 0
        let normalized := String.ofList (key.toLower.toList.filter (· != '_'))
        let reserved := ["case", "format", "embed", "omitzero", "omitempty", "string"]
        let invalid := out.invalid || (flag == 0 && reserved.contains normalized)
        (rest, {out with flags := out.flags ||| flag, invalid := invalid})
    parseOptions fuel rest (key :: seen) out

/-- Go 1.27.0 fields.go:410–574. Uses a supplied JSON tag from reflection.
Names and tag values are valid UTF-8. Diagnostics are collapsed to a bit. -/
def parseFieldOptions (field : List Nat) (exported anonymous : Bool)
    (jsonTag : Option (List Nat)) : ParsedFieldOptions :=
  let tag := jsonTag.getD []
  if tag == [45] then {ignored := true}
  else if !exported && !anonymous then {ignored := true, invalid := jsonTag.isSome}
  else
    let (name, rest, named, invalid) :=
      if tag.isEmpty || tag.head? == some 44 then (field, tag, false, false)
      else
        let plain := tag.takeWhile (fun b => !([44, 92, 39, 34, 96] : List Nat).contains b)
        let rest := tag.drop plain.length
        if rest.isEmpty || rest.head? == some 44 then (plain, rest, true, false)
        else
          let (name, size, issue) := consumeTagOption tag false
          (if issue == "ok" then name else field, tag.drop size, issue == "ok", issue != "ok")
    let quoted := (Wire.QuotedText.appendQuote [] name false false false).1
    parseOptions (rest.length + 1) rest [] {
      name := name, quoted := quoted, hasName := named, escape := Wire.needEscape name, invalid := invalid
    }

theorem parseFieldOptions_ignoredDash (field : List Nat) (exported anonymous : Bool) :
    (parseFieldOptions field exported anonymous (some [45])).ignored = true ∧
      (parseFieldOptions field exported anonymous (some [45])).invalid = false := ⟨rfl, rfl⟩

theorem parseFieldOptions_unexported (field tag : List Nat) (notDash : tag ≠ [45]) :
    (parseFieldOptions field false false (some tag)).invalid = true := by
  simp [parseFieldOptions, notDash]

end GoLean.Encoding.Json
