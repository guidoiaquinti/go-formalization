import GoLean.Strconv.QuoteString

namespace GoLean.Cmd.Go.Internal.Mvs

structure ErrorModule where
  path : String
  version : String
  deriving BEq, DecidableEq

def ErrorModule.display (m : ErrorModule) : String :=
  if m.version.isEmpty then m.path else m.path ++ "@" ++ m.version

inductive BuildCause where
  | plain (message : String)
  | invalid (version : String) (pseudo : Bool) (message : String)
  | module (m : ErrorModule) (inner : BuildCause)
  | wrapped (label : String) (inner : BuildCause)

private def versionKind (pseudo : Bool) : String :=
  if pseudo then "pseudo-version" else "version"

private def quoteVersion (version : String) : String :=
  let encoded := GoLean.Strconv.QuoteString.quote (version.toUTF8.data.toList.map UInt8.toNat)
  String.fromUTF8! ⟨encoded.toArray.map UInt8.ofNat⟩

def BuildCause.display : BuildCause → String
  | .plain message => message
  | .invalid version pseudo message => s!"{versionKind pseudo} {quoteVersion version} invalid: {message}"
  | .wrapped label inner => s!"{label}: {inner.display}"
  | .module m (.invalid version pseudo message) =>
    s!"{m.path}@{version}: invalid {versionKind pseudo}: {message}"
  | .module m inner =>
    if m.version.isEmpty then s!"module {m.path}: {inner.display}"
    else s!"{m.display}: {inner.display}"

private def BuildCause.firstModule : BuildCause → Option ErrorModule
  | .module m _ => some m
  | .wrapped _ inner => inner.firstModule
  | _ => none

structure BuildErrorState where
  cause : Option BuildCause
  stack : List (ErrorModule × String)

private def decorate (choose : Nat → ErrorModule → ErrorModule → Bool) (index : Nat) :
    List ErrorModule → List (ErrorModule × String)
  | a :: b :: rest =>
    let reason := if choose index a b then "updating to" else "requires"
    (a, reason) :: decorate choose (index + 1) (b :: rest)
  | [last] => [(last, "")]
  | [] => []

/-- Go 1.27.0 cmd/go/internal/mvs/errors.go:38–57. Empty paths panic in Go. -/
def newBuildListError (cause : Option BuildCause) (path : List ErrorModule)
    (change : Nat → ErrorModule → ErrorModule → Bool) : Option BuildErrorState :=
  if path.isEmpty then none else some ⟨cause, decorate change 0 path⟩

def buildListErrorModule (state : BuildErrorState) : ErrorModule :=
  (state.stack.getLast?.map Prod.fst).getD ⟨"", ""⟩

def buildListErrorUnwrap (state : BuildErrorState) : Option BuildCause :=
  state.cause

private def finalError (m : ErrorModule) (cause : BuildCause) : String :=
  match cause with
  | .module actual inner =>
    let actual := match inner with
      | .invalid version _ _ => {actual with version := version}
      | _ => actual
    if actual == m then cause.display else s!"{m.display} (replaced by {actual.display}): {inner.display}"
  | .wrapped _ _ =>
    if cause.firstModule == some m then cause.display else (BuildCause.module m cause).display
  | _ => (BuildCause.module m cause).display

/-- Go 1.27.0 cmd/go/internal/mvs/errors.go:68–103. A nil cause without
a visible stack is represented as a panic. -/
def buildListErrorError (state : BuildErrorState) : Option String :=
  let visible := state.stack.dropWhile (fun step => step.1.version.isEmpty)
  match visible.getLast?, state.cause with
  | none, cause => cause.map BuildCause.display
  | some (last, _), cause =>
    let chain := String.join (visible.dropLast.map fun (m, reason) => s!"{m.display} {reason}\n\t")
    some (chain ++ finalError last (cause.getD (.plain "<nil>")))

def overrideRequired (target query : ErrorModule) (list : Option (List ErrorModule))
    (provider : ErrorModule → Option (List ErrorModule) × Bool) :
    (Option (List ErrorModule) × Bool) × Bool :=
  if query = target then ((list, false), false)
  else (provider query, true)

theorem newBuildListError_empty (cause : Option BuildCause) (change) :
    newBuildListError cause [] change = none := rfl
theorem buildListErrorModule_empty (cause : Option BuildCause) :
    buildListErrorModule ⟨cause, []⟩ = ⟨"", ""⟩ := rfl
theorem buildListErrorUnwrap_cause (state : BuildErrorState) :
    buildListErrorUnwrap state = state.cause := rfl
theorem buildListErrorError_empty (cause : BuildCause) :
    buildListErrorError ⟨some cause, []⟩ = some cause.display := rfl
theorem overrideRequired_target (target : ErrorModule) (list : Option (List ErrorModule)) (provider) :
    overrideRequired target target list provider = ((list, false), false) := by
  simp [overrideRequired]

end GoLean.Cmd.Go.Internal.Mvs
