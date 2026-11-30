namespace GoLean.Html.Template.DiagnosticsAndTruth

abbrev Bytes := List Nat

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

structure Location where
  parseName : Bytes
  before : Bytes

structure Diagnostic where
  code : Int
  node : Option Location
  name : Bytes
  line : Int
  description : Bytes

private def digits (n : Int) : Bytes := ascii (toString n)

private def nodeLocation (node : Location) : Bytes :=
  let line := 1 + (node.before.filter (· == 10)).length
  let column := (node.before.reverse.takeWhile (· != 10)).length
  node.parseName ++ [58] ++ digits line ++ [58] ++ digits column

/-- Go 1.27.0 html/template/error.go:234.
Tree locations are byte-based and take priority over the explicit fields. -/
def errorString (e : Diagnostic) : Bytes :=
  let head := ascii "html/template:"
  let tail := [32] ++ e.description
  match e.node with
  | some location => head ++ nodeLocation location ++ [58] ++ tail
  | none =>
    if e.line != 0 then head ++ e.name ++ [58] ++ digits e.line ++ [58] ++ tail
    else if !e.name.isEmpty then head ++ e.name ++ [58] ++ tail
    else head ++ tail

inductive FormatChunk where
  | literal (bytes : Bytes)
  | string (bytes : Bytes)
  | decimal (value : Int)
  | percent

/-- For the formatting grammar represented by FormatChunk. -/
def errorf (code : Int) (node : Option Location) (line : Int) (format : List FormatChunk) : Diagnostic :=
  let description := format.flatMap fun
    | .literal bytes | .string bytes => bytes
    | .decimal value => digits value
    | .percent => [37]
  ⟨code, node, [], line, description⟩

inductive TruthValue where
  | absent
  | collection (length : Nat)
  | boolean (value : Bool)
  | numeric (isZero : Bool)
  | pointer (isNil : Bool)
  | structureValue

/-- Go 1.27.0 html/template/template.go:486 through text/template/exec.go. -/
def isTrue : TruthValue → Bool × Bool
  | .absent => (false, true)
  | .collection length => (length > 0, true)
  | .boolean b => (b, true)
  | .numeric zero | .pointer zero => (!zero, true)
  | .structureValue => (true, true)

theorem errorString_plain (code : Int) (description : Bytes) :
    errorString ⟨code, none, [], 0, description⟩ = ascii "html/template: " ++ description := rfl

theorem errorf_emptyName (code line : Int) (node : Option Location) (format : List FormatChunk) :
    (errorf code node line format).name = [] := rfl

theorem isTrue_emptyCollection : isTrue (.collection 0) = (false, true) := rfl

end GoLean.Html.Template.DiagnosticsAndTruth
