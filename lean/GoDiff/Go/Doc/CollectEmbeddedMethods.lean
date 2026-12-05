import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CollectEmbeddedMethods

open GoLean.Go.Doc

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def string (s : List Nat) : String := String.ofList (s.map Char.ofNat)

private def method (id key code : Nat) : Option EmbeddedMethod :=
  if code == 0 then none else
    let name := if key == 0 then [88] else [89]
    let declaration := 1 + key + 2 * id
    let orig := bytes (if code == 2 then "*T" else "T")
    let entry : MethodEntry := ⟨bytes (toString declaration), name, declaration, orig, orig,
      if code == 3 then 2 else 0⟩
    some ⟨⟨declaration, entry, none⟩, .rewrite (code == 2)⟩

private def node (count id : Nat) (r : List Int) : IO EmbeddedNode := do
  let mask :: x :: y :: extra := r | throw (IO.userError "incomplete graph node")
  if !extra.isEmpty then throw (IO.userError "extra graph node values")
  return {
    methods := ([method id 0 x.toNat, method id 1 y.toNat].filterMap idFn).map some
    edges := (List.range count).filterMap fun child =>
      let code := (mask.toNat / 4^child) % 4
      if code == 0 then none else some (child, code == 2)
  }
where
  idFn (value : Option EmbeddedMethod) := value

private def addEntry (entries : List (Option EmbeddedMethod)) (name : List Nat) :
    Option (Option AddMethod) :=
  entries.findSome? fun entry =>
    entry.bind fun method => if method.doc.method.name == name then some (some method.doc) else none

private def wire (methods : Option AddMethods) (name : List Nat) : String :=
  match (methods.bind (· name)).join with
  | none => "-"
  | some entry => let m := entry.method
    String.intercalate "," [string m.doc, string m.recv, string m.orig, toString m.level]

def main : IO Unit := runTuple fun row => do
  let count :: alias :: pointer :: level :: visited :: mapMode :: root :: raw := row |
    throw (IO.userError "missing method collection profile")
  let n := count.toNat
  let nodes ← (((raw.splitOn (-9)).drop 1).zipIdx).mapM fun (values, id) => node n id values
  let graph := nodes.toArray
  let initial : AddMethods := if alias == 1 then addEntry (nodes.head?.map EmbeddedNode.methods |>.getD [])
    else fun _ => none
  let initialVisited := fun id =>
    let code := (visited.toNat / 4^id) % 4
    if code == 0 then none else some (code == 2)
  let state : EmbeddedMethodState := ⟨if mapMode == 1 then none else some initial,
    if mapMode == 2 then none else some initialVisited, 100⟩
  let result := collectEmbeddedMethods graph root.toNat (bytes "Root") (pointer == 1) level state
  let visited := match result.state.visited with
    | none => "-"
    | some lookup => String.intercalate "," ((List.range (n+1)).map fun id =>
      match lookup id with | none => "0" | some false => "1" | some true => "2")
  return String.intercalate ":" [if result.panicked then "panic" else "ok",
    wire result.state.methods [88], wire result.state.methods [89], visited]
