import GoLean.Go.Doc.BaseTypeName
import GoLean.Go.Doc.LookupType
import GoLean.Go.Doc.TypeParam

namespace GoLean.Go.Doc

inductive ReadFuncDestination where
  | ordinary
  | method (receiver : String)
  | factory (owner : String)

inductive ReadFuncReceiver where
  | ordinary
  | empty
  | invalid
  | method (expr : BaseTypeExpr)

structure ReadFuncInput where
  receiver : ReadFuncReceiver
  /-- None projects a panic before inspecting result candidates. -/
  results : Option (List BaseTypeExpr)
  typeParams : List (Option TypeParamIdent)

structure ReadFuncState where
  reader : Option (Option ReaderTypeMap)
  visible : String → Bool
  predeclared : String → Bool
  /-- None is a delegated panic, false retains an existing declaration. -/
  register : ReadFuncDestination → Option Bool

structure ReadFuncResult where
  panicked : Bool := false
  clearedBody : Bool := false
  clearedDoc : Bool := false
  registered : Option ReadFuncDestination := none
  newTypes : List String := []

private def funcKey (name : String) : LookupTypeName := name.toUTF8.data.toList.map UInt8.toNat

private def funcParamKey (name : String) : List UInt8 := name.toUTF8.data.toList

private def registerReadFunc (state : ReadFuncState) (preserve : Bool) (target : ReadFuncDestination)
    (out : ReadFuncResult) : ReadFuncResult :=
  match state.register target with
  | none => {out with panicked := true}
  | some false => out
  | some true => {out with registered := some target, clearedDoc := !preserve}

private def resultOwner (state : ReadFuncState) (params : List (Option TypeParamIdent))
    (name : String) (imported : Bool) (out : ReadFuncResult) : Except Unit Bool :=
  if imported || !state.visible name then .ok false else
  let key := funcKey name
  let present := (((state.reader.getD none).getD fun _ => none) key).join.isSome ||
    out.newTypes.contains name
  if state.predeclared name && !present then .ok false else
    (lookupTypeParam (funcParamKey name) params).map Option.isNone

private def readFuncResults (state : ReadFuncState) (preserve : Bool)
    (params : List (Option TypeParamIdent)) : List BaseTypeExpr → Option String →
    ReadFuncResult → ReadFuncResult
  | [], owner, out =>
    registerReadFunc state preserve (owner.elim .ordinary .factory) out
  | expr :: rest, owner, out =>
    let (name, imported) := baseTypeName expr
    match resultOwner state params name imported out with
    | .error () => {out with panicked := true}
    | .ok false => readFuncResults state preserve params rest owner out
    | .ok true =>
      match lookupType (funcKey name) state.reader with
      | .error () => {out with panicked := true}
      | .ok .nil => readFuncResults state preserve params rest owner out
      | .ok hit =>
        let out := match hit with
          | .inserted _ =>
            if out.newTypes.contains name then out else {out with newTypes := out.newTypes ++ [name]}
          | _ => out
        if owner.isSome then registerReadFunc state preserve .ordinary out
        else readFuncResults state preserve params rest (some name) out

/-- Go 1.27.0, src/go/doc/reader.go:403–471. Results are projected
after removing one outer array/slice wrapper. Registration is a delegate. -/
def readFunc (state : ReadFuncState) (input : Option ReadFuncInput) (preserve : Bool) : ReadFuncResult :=
  match state.reader, input with
  | none, _ | _, none => {panicked := true}
  | _, some input =>
    let out : ReadFuncResult := {clearedBody := !preserve}
    match input.receiver with
    | .invalid => {out with panicked := true}
    | .empty => out
    | .method expr =>
      let (name, imported) := baseTypeName expr
      if imported then out else
        match lookupType (funcKey name) state.reader with
        | .error () => {out with panicked := true}
        | .ok .nil => out
        | .ok (.existing _) => registerReadFunc state preserve (.method name) out
        | .ok (.inserted _) => registerReadFunc state preserve (.method name) {out with newTypes := [name]}
    | .ordinary =>
      match input.results with
      | none => {out with panicked := true}
      | some results => readFuncResults state preserve input.typeParams results none out

theorem readFunc_emptyReceiver (state : ReadFuncState) (input : ReadFuncInput) (preserve : Bool)
    (reader : state.reader.isSome = true) (empty : input.receiver = .empty) :
    readFunc state (some input) preserve = {clearedBody := !preserve} := by
  cases h : state.reader <;> simp [h] at reader
  simp [readFunc, h, empty]

theorem readFunc_noResults (state : ReadFuncState) (input : ReadFuncInput) (preserve : Bool)
    (reader : state.reader.isSome = true) (ordinary : input.receiver = .ordinary)
    (empty : input.results = some []) :
    readFunc state (some input) preserve =
      registerReadFunc state preserve .ordinary {clearedBody := !preserve} := by
  cases h : state.reader <;> simp [h] at reader
  simp [readFunc, h, ordinary, empty, readFuncResults]

theorem readFunc_addedMethod (state : ReadFuncState) (input : ReadFuncInput) (preserve : Bool)
    (reader : state.reader.isSome = true) (expr : BaseTypeExpr) (name : String) (fresh : NewNamedType)
    (method : input.receiver = .method expr) (resolved : baseTypeName expr = (name, false))
    (inserted : lookupType (funcKey name) state.reader = .ok (.inserted fresh)) :
    readFunc state (some input) preserve =
      registerReadFunc state preserve (.method name) {clearedBody := !preserve, newTypes := [name]} := by
  cases h : state.reader <;> simp [h] at reader
  rw [h] at inserted
  simp [readFunc, h, method, resolved, inserted]

end GoLean.Go.Doc
