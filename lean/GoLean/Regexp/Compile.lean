import GoLean.Regexp.Syntax.Parse
import GoLean.Regexp.Syntax.SimplifyTree
import GoLean.Regexp.Syntax.CompileTree
import GoLean.Regexp.CompileOnePass
import GoLean.Regexp.Support
import GoLean.Regexp.BitState

namespace GoLean.Regexp.Compilation

open Syntax.UnicodeClasses (Catalog initAliases)

abbrev Bytes := List Nat

private def bytes (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

structure Result where
  expression : Bytes
  instructionCount : Nat
  start : Int
  programCaptures : Int
  onePass : Bool
  captureCount : Int
  names : Array Bytes
  conditions : Nat
  longest : Bool
  matchCaptures : Int
  minimumInput : Int
  literalPrefix : Bytes
  prefixComplete : Bool
  prefixEnd : Nat
  prefixRune : Nat
  backtrackingLimit : Nat
  pool : Nat
  deriving Inhabited

private def poolIndex (size : Nat) : Nat :=
  [128,512,2048,16384].countP (· < size)

private def internalFailure {α : Type} (x : Except String α) : Except Bytes α :=
  x.mapError bytes

/-- Go 1.27.0 src/regexp/regexp.go:166–215. Parse and annotate captures
before simplifying, then compile and derive execution and prefix metadata. -/
def compile (catalog : Catalog) (expression : Bytes) (mode : Nat) (longest : Bool) :
    Except Bytes Result := do
  let parsed ← (Syntax.Parse.parse catalog (initAliases catalog) expression (BitVec.ofNat 16 mode)).mapError
    (fun (code, context) => bytes "error parsing regexp: " ++ bytes code ++ bytes ": `" ++ context ++ [96])
  let root : Int := parsed.root
  let maxCap ← internalFailure (Syntax.TreeMetadata.maxCap parsed.nodes root)
  let names ← internalFailure (Syntax.TreeMetadata.capNames parsed.nodes root)
  let simplified ← internalFailure (Syntax.SimplifyTree.simplify parsed.nodes root)
  let program ← internalFailure (Syntax.CompileTree.compile simplified.nodes 64 simplified.root)
  let code := program.instructions
  let start := program.start.toNat
  let onePass := (OnePass.compileOnePass code start).isSome
  let (prefixBytes, complete, endPC) := if onePass then OnePass.onePassPrefix code start
    else
      let (p, complete) := (Syntax.ProgramWalk.programPrefix code start).getD ("", false)
      (bytes p, complete, 0)
  return ⟨expression, code.size, program.start, program.numCap, onePass, maxCap, names,
    (Syntax.ProgramWalk.startCond code start).getD 0, longest, max 2 program.numCap,
    minInputLenFrom simplified.nodes simplified.root.toNat, prefixBytes, complete, endPC,
    if prefixBytes.isEmpty then 0 else (GoLean.Unicode.Utf8.decodeRuneInString prefixBytes).1,
    if onePass then 0 else (BitState.maxBitStateLen code.size).getD 0, poolIndex code.size⟩

theorem compile_error (catalog : Catalog) (expression : Bytes) (mode : Nat) (longest : Bool)
    (code : String) (context : Bytes)
    (parseError : Syntax.Parse.parse catalog (initAliases catalog) expression (BitVec.ofNat 16 mode) =
      .error (code, context)) :
    compile catalog expression mode longest =
      .error (bytes "error parsing regexp: " ++ bytes code ++ bytes ": `" ++ context ++ [96]) := by
  unfold compile
  rw [parseError] <;> rfl

/-- Go 1.27.0 src/regexp/regexp.go:129–131. -/
def regexpCompile (catalog : Catalog) (expression : Bytes) : Except Bytes Result :=
  compile catalog expression 212 false

theorem regexpCompile_mode (catalog : Catalog) (expression : Bytes) :
    regexpCompile catalog expression = compile catalog expression 212 false := rfl

/-- Go 1.27.0 src/regexp/regexp.go:152–154. -/
def regexpCompilePOSIX (catalog : Catalog) (expression : Bytes) : Except Bytes Result :=
  compile catalog expression 0 true

theorem regexpCompilePOSIX_mode (catalog : Catalog) (expression : Bytes) :
    regexpCompilePOSIX catalog expression = compile catalog expression 0 true := rfl

private def panicText (name : String) (expression why : Bytes) : Bytes :=
  bytes ("regexp: " ++ name ++ "(") ++ OnePassSupport.quote expression ++ bytes "): " ++ why

/-- Go 1.27.0 src/regexp/regexp.go:309–315. The error branch represents a panic string. -/
def mustCompile (catalog : Catalog) (expression : Bytes) : Except Bytes Result :=
  (regexpCompile catalog expression).mapError (panicText "Compile" expression)

theorem mustCompile_success (catalog : Catalog) (expression : Bytes) (result : Result)
    (h : regexpCompile catalog expression = .ok result) :
    mustCompile catalog expression = .ok result := by
  unfold mustCompile
  rw [h] <;> rfl

/-- Go 1.27.0 src/regexp/regexp.go:320–326. -/
def mustCompilePOSIX (catalog : Catalog) (expression : Bytes) : Except Bytes Result :=
  (regexpCompilePOSIX catalog expression).mapError (panicText "CompilePOSIX" expression)

theorem mustCompilePOSIX_success (catalog : Catalog) (expression : Bytes) (result : Result)
    (h : regexpCompilePOSIX catalog expression = .ok result) :
    mustCompilePOSIX catalog expression = .ok result := by
  unfold mustCompilePOSIX
  rw [h] <;> rfl

/-- Go 1.27.0 src/regexp/regexp.go:1343–1350. Assign the receiver only
after successful compilation. -/
def unmarshalText (catalog : Catalog) (expression : Bytes) (old : Result) : Option Bytes × Result :=
  match regexpCompile catalog expression with
  | .error e => (some e, old)
  | .ok next => (none, next)

theorem unmarshalText_error (catalog : Catalog) (expression : Bytes) (old : Result) (error : Bytes)
    (failed : regexpCompile catalog expression = .error error) :
    unmarshalText catalog expression old = (some error, old) := by simp [unmarshalText, failed]

end GoLean.Regexp.Compilation
