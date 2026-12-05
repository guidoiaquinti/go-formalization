import GoLean.Go.Doc.BaseTypeName
import GoLean.Go.Doc.LookupType
import GoLean.Go.Doc.ReaderHelpers
import GoLean.Go.Doc.SpecNames

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

inductive ReadValueSpec where
  | value (typ : Option BaseTypeExpr) (hasValues : Bool) (names : List (Option Bytes))
  | invalid
  | nilValue

structure ReadValueScan where
  dominant : String
  frequency : Nat
  previous : String
  count : Nat

private def scanType (constant : Bool) (state : ReadValueScan)
    (typ : Option BaseTypeExpr) (hasValues : Bool) : String :=
  match typ with
  | some expr => let (name, imported) := baseTypeName expr; if imported then "" else name
  | none => if constant && !hasValues then state.previous else ""

private def scanValues (constant : Bool) (state : ReadValueScan) :
    List ReadValueSpec → Except Unit ReadValueScan
  | [] => .ok state
  | .invalid :: rest => scanValues constant state rest
  | .nilValue :: _ => .error ()
  | .value typ hasValues _ :: rest =>
    let name := scanType constant state typ hasValues
    if name != "" && state.dominant != "" && state.dominant != name then
      .ok {state with dominant := ""}
    else
      scanValues constant
        ⟨if name == "" then state.dominant else name,
          state.frequency + (if name == "" then 0 else 1), name, state.count + 1⟩ rest

private def projectNames : ReadValueSpec → NameSpec Bytes
  | .value _ _ names => .value names
  | _ => .invalid

inductive ReadValueDestination where
  | package
  | named (identity : Nat)
  deriving DecidableEq

structure ReadValueEntry (width : Nat) where
  doc : Bytes
  names : List Bytes
  destination : ReadValueDestination
  order : BitVec width

structure ReadValueReader (width : Nat) where
  mode : Int
  types : Option ReaderTypeMap
  fresh : Nat
  order : BitVec width

structure ReadValueResult (width : Nat) where
  panicked : Bool
  inserted : Option (Nat × NewNamedType)
  entry : Option (ReadValueEntry width)
  clearDoc : Bool
  order : Option (BitVec width)

private def unchanged (reader : Option (ReadValueReader width))
    (panicked : Bool) : ReadValueResult width :=
  ⟨panicked, none, none, false, reader.map (·.order)⟩

private def readValueDestination (r : ReadValueReader width) (scanned : ReadValueScan)
    (total : Nat) : Except Unit (ReadValueDestination × Option (Nat × NewNamedType)) :=
  let name := scanned.dominant.toList.map Char.toNat
  if !name.isEmpty && readerIsVisible r.mode name && scanned.frequency ≥ 3 * total / 4 then
    match lookupType name (some r.types) with
    | .error () => .error ()
    | .ok .nil => .ok (.package, none)
    | .ok (.existing id) => .ok (.named id, none)
    | .ok (.inserted entry) => .ok (.named r.fresh, some (r.fresh, entry))
  else .ok (.package, none)

private def finishReadValue (r : ReadValueReader width) (destination : ReadValueDestination)
    (inserted : Option (Nat × NewNamedType)) (doc : Except Unit Bytes)
    (specs : List ReadValueSpec) : ReadValueResult width :=
  match doc with
  | .error () => ⟨true, inserted, none, false, some r.order⟩
  | .ok text =>
    match specNames (specs.map projectNames) with
    | .error () => ⟨true, inserted, none, false, some r.order⟩
    | .ok names =>
      ⟨false, inserted, some ⟨text, names, destination, r.order⟩,
        ((r.mode / 4) % 2 == 0), some (r.order + 1)⟩

/-- Go 1.27.0, src/go/doc/reader.go:274–344. Models the scan, type
    association, and observable updates as a single inserted type and
    append operation. The threshold is exact on lengths ≤ 2^51, where
    float64 represents length and its three-quarter product exactly.
    CommentGroup.Text is supplied as a projection. AST names use a
    character-per-byte representation. -/
def readValue (reader : Option (ReadValueReader width))
    (decl : Option (Bool × List ReadValueSpec × Except Unit Bytes)) : ReadValueResult width :=
  match decl with
  | none => unchanged reader true
  | some (constant, specs, doc) =>
    match scanValues constant ⟨"", 0, "", 0⟩ specs with
    | .error () => unchanged reader true
    | .ok scanned =>
      if scanned.count == 0 then unchanged reader false else
      match reader with
      | none => unchanged reader true
      | some r =>
        match readValueDestination r scanned specs.length with
        | .error () => unchanged reader true
        | .ok (destination, inserted) => finishReadValue r destination inserted doc specs

theorem readValue_noValue (reader : Option (ReadValueReader width))
    (constant : Bool) (count : Nat) (doc : Except Unit Bytes) :
    readValue reader (some (constant, List.replicate count .invalid, doc)) =
      ⟨false, none, none, false, reader.map (·.order)⟩ := by
  have unchangedScan (s : ReadValueScan) :
      scanValues constant s (List.replicate count .invalid) = .ok s := by
    induction count with
    | zero => rfl
    | succ n ih => simpa [List.replicate_succ, scanValues] using ih
  simp [readValue, unchangedScan, unchanged]

theorem readValue_association (r : ReadValueReader width) (constant : Bool)
    (specs : List ReadValueSpec) (doc : Except Unit Bytes)
    (scan : ReadValueScan)
    (processed : scanValues constant ⟨"", 0, "", 0⟩ specs = .ok scan)
    (nonzero : scan.count ≠ 0) :
    let name := scan.dominant.toList.map Char.toNat
    readValue (some r) (some (constant, specs, doc)) =
      if name ≠ [] ∧ readerIsVisible r.mode name = true ∧ 3 * specs.length / 4 ≤ scan.frequency then
        match lookupType name (some r.types) with
        | .error () => ⟨true, none, none, false, some r.order⟩
        | .ok .nil => finishReadValue r .package none doc specs
        | .ok (.existing id) => finishReadValue r (.named id) none doc specs
        | .ok (.inserted entry) => finishReadValue r (.named r.fresh) (some (r.fresh, entry)) doc specs
      else finishReadValue r .package none doc specs := by
  let name := scan.dominant.toList.map Char.toNat
  have cond : ((!name.isEmpty && readerIsVisible r.mode name &&
      decide (3 * specs.length / 4 ≤ scan.frequency)) = true) ↔
      (name ≠ [] ∧ readerIsVisible r.mode name = true ∧ 3 * specs.length / 4 ≤ scan.frequency) := by
    simp [Bool.and_assoc]
  simp only [readValue, processed, nonzero, beq_iff_eq, ↓reduceIte, readValueDestination]
  dsimp [name] at cond
  simp only [cond]
  by_cases eligible : scan.dominant.toList.map Char.toNat ≠ [] ∧
      readerIsVisible r.mode (scan.dominant.toList.map Char.toNat) = true ∧
      3 * specs.length / 4 ≤ scan.frequency
  · simp only [ite_eq_left eligible]
    cases lookupType name (some r.types) with
    | error => rfl
    | ok found => cases found <;> rfl
  · simp only [ite_eq_right eligible]

theorem readValue_append (r : ReadValueReader width) (constant : Bool)
    (specs : List ReadValueSpec) (text : Bytes) (scan : ReadValueScan)
    (destination : ReadValueDestination) (inserted : Option (Nat × NewNamedType))
    (names : List Bytes)
    (processed : scanValues constant ⟨"", 0, "", 0⟩ specs = .ok scan)
    (nonzero : scan.count ≠ 0)
    (route : readValueDestination r scan specs.length = .ok (destination, inserted))
    (validNames : specNames (specs.map projectNames) = .ok names) :
    readValue (some r) (some (constant, specs, .ok text)) =
      ⟨false, inserted, some ⟨text, names, destination, r.order⟩,
        ((r.mode / 4) % 2 == 0), some (r.order + 1)⟩ := by
  simp [readValue, processed, nonzero, route, finishReadValue, validNames]

theorem readValue_failedNames (r : ReadValueReader width) (constant : Bool)
    (specs : List ReadValueSpec) (text : Bytes) (scan : ReadValueScan)
    (destination : ReadValueDestination) (inserted : Option (Nat × NewNamedType))
    (processed : scanValues constant ⟨"", 0, "", 0⟩ specs = .ok scan)
    (nonzero : scan.count ≠ 0)
    (route : readValueDestination r scan specs.length = .ok (destination, inserted))
    (invalidNames : specNames (specs.map projectNames) = .error ()) :
    readValue (some r) (some (constant, specs, .ok text)) =
      ⟨true, inserted, none, false, some r.order⟩ := by
  simp [readValue, processed, nonzero, route, finishReadValue, invalidNames]

end GoLean.Go.Doc
