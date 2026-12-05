import GoLean.Go.Doc.MethodSetAdd

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

inductive EmbeddedReceiver where
  | unchanged
  | rewrite (originalPointer : Bool)
  | invalid

structure EmbeddedMethod where
  doc : AddMethod
  receiver : EmbeddedReceiver

structure EmbeddedNode where
  methods : List (Option EmbeddedMethod)
  edges : List (Nat × Bool)

structure EmbeddedMethodState where
  methods : Option AddMethods
  visited : Option (Nat → Option Bool)
  fresh : Nat

structure EmbeddedMethodResult where
  panicked : Bool
  state : EmbeddedMethodState

private def following (r : EmbeddedMethodResult)
    (run : EmbeddedMethodState → EmbeddedMethodResult) : EmbeddedMethodResult :=
  if r.panicked then r else run r.state

private def setVisited (state : EmbeddedMethodState) (key : Nat) (value : Option Bool) :
    EmbeddedMethodState :=
  {state with visited := state.visited.map fun old id => if id = key then value else old id}

private def seen (state : EmbeddedMethodState) (id : Nat) : Bool :=
  ((state.visited.bind (· id)).getD false)

private def customizeEmbedded (method : EmbeddedMethod) (name : Bytes)
    (pointer : Bool) (level : Int) (fresh : Nat) : Option (AddMethod × Nat) :=
  match method.receiver with
  | .invalid => none
  | .unchanged => some (method.doc, fresh)
  | .rewrite original =>
    let recv := if !pointer && original then 42 :: name else name
    let updated := {method.doc.method with recv := recv, level := level}
    some ({method.doc with identity := fresh, method := updated}, fresh + 1)

private def promoteOne (name : Bytes) (pointer : Bool) (level : Int)
    (r : EmbeddedMethodResult) (incoming : Option EmbeddedMethod) : EmbeddedMethodResult :=
  following r fun state =>
    match incoming with
    | none => ⟨true, state⟩
    | some method =>
      if method.doc.method.level != 0 then ⟨false, state⟩ else
      match customizeEmbedded method name pointer level state.fresh with
      | none => ⟨true, state⟩
      | some (customized, fresh) =>
        match methodSetAdd state.methods (some customized) fresh with
        | .error () => ⟨true, state⟩
        | .ok none => ⟨false, {state with fresh := fresh}⟩
        | .ok (some (key, entry)) =>
          ⟨false, {state with
            fresh := if entry.identity == fresh then fresh + 1 else fresh
            methods := state.methods.map fun old id =>
              if id = key then some (some entry) else old id}⟩

private def walkMethods (graph : Array EmbeddedNode) (name : Bytes)
    (remaining : List Nat) (id : Nat) (_inside : id ∈ remaining)
    (pointer : Bool) (level : Int) (state : EmbeddedMethodState) : EmbeddedMethodResult :=
  match state.visited, graph[id]? with
  | none, _ => ⟨true, state⟩
  | some _, none => ⟨true, setVisited state id (some true)⟩
  | some _, some node =>
    let childChoices := remaining.erase id
    let walked := node.edges.foldl (fun running (child, viaPointer) =>
      following running fun state =>
        match graph[child]? with
        | none => ⟨true, state⟩
        | some embedded =>
          let inherited := pointer || viaPointer
          let promoted := embedded.methods.foldl (promoteOne name inherited level) ⟨false, state⟩
          following promoted fun state =>
            if seen state child then ⟨false, state⟩
            else if allowed : child ∈ childChoices then
              walkMethods graph name childChoices child allowed inherited (level + 1) state
            else ⟨true, state⟩) ⟨false, setVisited state id (some true)⟩
    following walked (fun final => ⟨false, setVisited final id none⟩)
termination_by remaining.length
decreasing_by
  simp only [List.length_erase_of_mem _inside]
  have positive : 0 < remaining.length := List.length_pos_iff.mpr (List.ne_nil_of_mem _inside)
  omega

/-- Go 1.27.0, src/go/doc/reader.go:733–753. Each graph row preserves
    the observed iteration order of one Go map range. Receiver copying
    projects the new receiver text, level, retained declaration origin
    and allocation identity. The recursion measure removes the current
    graph identity from the set of possible descendants. -/
def collectEmbeddedMethods (graph : Array EmbeddedNode) (root : Nat)
    (name : Bytes) (pointer : Bool) (level : Int) (state : EmbeddedMethodState) :
    EmbeddedMethodResult :=
  if valid : root ∈ List.range graph.size then
    walkMethods graph name (List.range graph.size) root valid pointer level state
  else if state.visited.isNone then ⟨true, state⟩
  else ⟨true, setVisited state root (some true)⟩

theorem collectEmbeddedMethods_leaf (graph : Array EmbeddedNode) (root : Nat)
    (name : Bytes) (pointer : Bool) (level : Int) (state : EmbeddedMethodState)
    (valid : root ∈ List.range graph.size) (node : EmbeddedNode)
    (lookup : graph[root]? = some node) (noEdges : node.edges = [])
    (markable : state.visited.isSome = true) :
    collectEmbeddedMethods graph root name pointer level state =
      ⟨false, setVisited (setVisited state root (some true)) root none⟩ := by
  simp only [collectEmbeddedMethods, dite_eq_left valid]
  rw [walkMethods, lookup]
  cases h : state.visited <;> simp [h, noEdges, following] at *

theorem collectEmbeddedMethods_noVisited (graph : Array EmbeddedNode) (root : Nat)
    (name : Bytes) (pointer : Bool) (level : Int) (state : EmbeddedMethodState)
    (missing : state.visited = none) :
    collectEmbeddedMethods graph root name pointer level state = ⟨true, state⟩ := by
  unfold collectEmbeddedMethods
  split
  · rw [walkMethods, missing]
  · simp [missing]

private theorem promotion_keeps_visited (name : Bytes) (pointer : Bool) (level : Int)
    (r : EmbeddedMethodResult) (incoming : Option EmbeddedMethod) :
    (promoteOne name pointer level r incoming).state.visited = r.state.visited := by
  cases failed : r.panicked with
  | true => simp [promoteOne, following, failed]
  | false =>
    cases incoming with
    | none => simp [promoteOne, following, failed]
    | some method =>
      by_cases direct : method.doc.method.level = 0
      · cases customize : customizeEmbedded method name pointer level r.state.fresh with
        | none => simp [promoteOne, following, failed, direct, customize]
        | some update =>
          rcases update with ⟨entry, fresh⟩
          cases add : methodSetAdd r.state.methods (some entry) fresh with
          | error => simp [promoteOne, following, failed, direct, customize, add]
          | ok result =>
            rcases result with _ | ⟨key, value⟩ <;>
              simp [promoteOne, following, failed, direct, customize, add]
      · simp [promoteOne, following, failed, direct]

private theorem promotions_keep_visited (name : Bytes) (pointer : Bool) (level : Int)
    (incoming : List (Option EmbeddedMethod)) (r : EmbeddedMethodResult) :
    (incoming.foldl (promoteOne name pointer level) r).state.visited = r.state.visited := by
  induction incoming generalizing r with
  | nil => rfl
  | cons method rest ih => rw [List.foldl_cons, ih, promotion_keeps_visited]

private theorem walkMethods_edge (graph : Array EmbeddedNode) (root child : Nat)
    (name : Bytes) (pointer viaPointer : Bool) (level : Int) (state : EmbeddedMethodState)
    (remaining : List Nat) (valid : root ∈ remaining) (node embedded : EmbeddedNode)
    (rootNode : graph[root]? = some node) (childNode : graph[child]? = some embedded)
    (edge : node.edges = [(child, viaPointer)]) (markable : state.visited.isSome = true) :
    let marked := setVisited state root (some true)
    let promoted := embedded.methods.foldl (promoteOne name (pointer || viaPointer) level)
      ⟨false, marked⟩
    walkMethods graph name remaining root valid pointer level state =
      following (following promoted fun next =>
        if seen marked child then ⟨false, next⟩
        else if available : child ∈ remaining.erase root then
          walkMethods graph name (remaining.erase root) child available
            (pointer || viaPointer) (level + 1) next
        else ⟨true, next⟩)
        (fun final => ⟨false, setVisited final root none⟩) := by
  rw [walkMethods, rootNode]
  cases h : state.visited with
  | none => simp [h] at markable
  | some lookup =>
    simp only [edge, List.foldl_cons, List.foldl_nil, following, Bool.false_eq_true, ↓reduceIte,
      childNode]
    generalize promotedEq : embedded.methods.foldl (promoteOne name (pointer || viaPointer) level)
      ⟨false, setVisited state root (some true)⟩ = promoted
    have same := promotions_keep_visited name (pointer || viaPointer) level embedded.methods
      ⟨false, setVisited state root (some true)⟩
    rw [promotedEq] at same
    have visit : seen promoted.state child = seen (setVisited state root (some true)) child := by
      unfold seen
      rw [same]
    rw [visit]

/-- On an already-visited edge, even if the embedded node has further
    edges, its direct methods run before the traversal suppresses recursion. -/
theorem collectEmbeddedMethods_visitedEdge (graph : Array EmbeddedNode) (root child : Nat)
    (name : Bytes) (pointer viaPointer : Bool) (level : Int) (state : EmbeddedMethodState)
    (valid : root ∈ List.range graph.size) (node embedded : EmbeddedNode)
    (rootNode : graph[root]? = some node) (childNode : graph[child]? = some embedded)
    (edge : node.edges = [(child, viaPointer)]) (markable : state.visited.isSome = true)
    (visited : seen (setVisited state root (some true)) child = true) :
    let promoted := embedded.methods.foldl (promoteOne name (pointer || viaPointer) level)
      ⟨false, setVisited state root (some true)⟩
    collectEmbeddedMethods graph root name pointer level state =
      if promoted.panicked then promoted
      else ⟨false, setVisited promoted.state root none⟩ := by
  simp only [collectEmbeddedMethods, dite_eq_left valid]
  rw [walkMethods_edge graph root child name pointer viaPointer level state _ valid node embedded
    rootNode childNode edge markable]
  simp only [visited, ↓reduceIte, following]
  split <;> rfl

/-- On an unvisited edge, the child walk starts only after the direct
    method scan and inherits pointer status and one greater depth. A
    failed method scan or child walk prevents removal of the root mark. -/
theorem collectEmbeddedMethods_unvisitedEdge (graph : Array EmbeddedNode) (root child : Nat)
    (name : Bytes) (pointer viaPointer : Bool) (level : Int) (state : EmbeddedMethodState)
    (valid : root ∈ List.range graph.size) (node embedded : EmbeddedNode)
    (rootNode : graph[root]? = some node) (childNode : graph[child]? = some embedded)
    (edge : node.edges = [(child, viaPointer)]) (markable : state.visited.isSome = true)
    (unvisited : seen (setVisited state root (some true)) child = false)
    (available : child ∈ (List.range graph.size).erase root) :
    let inherited := pointer || viaPointer
    let promoted := embedded.methods.foldl (promoteOne name inherited level)
      ⟨false, setVisited state root (some true)⟩
    collectEmbeddedMethods graph root name pointer level state =
      if promoted.panicked then promoted
      else
        let childResult := walkMethods graph name ((List.range graph.size).erase root)
          child available inherited (level + 1) promoted.state
        if childResult.panicked then childResult
        else ⟨false, setVisited childResult.state root none⟩ := by
  simp only [collectEmbeddedMethods, dite_eq_left valid]
  rw [walkMethods_edge graph root child name pointer viaPointer level state _ valid node embedded
    rootNode childNode edge markable]
  simp only [unvisited, Bool.false_eq_true, ↓reduceIte, dite_eq_left available, following]
  split <;> rfl

private theorem promoteOne_fresh (name : Bytes) (pointer original : Bool) (level : Int)
    (state : EmbeddedMethodState) (methods : AddMethods) (method : EmbeddedMethod)
    (hasMap : state.methods = some methods) (absent : (methods method.doc.method.name).join = none)
    (direct : method.doc.method.level = 0) (receiver : method.receiver = .rewrite original) :
    let key := method.doc.method.name
    let recv := if pointer then name else if original then 42 :: name else name
    let update := {method.doc.method with recv := recv, level := level}
    let entry : AddMethod := {method.doc with identity := state.fresh, method := update}
    let table := fun name => if name = key then some (some entry) else methods name
    promoteOne name pointer level ⟨false, state⟩ (some method) =
      ⟨false, ⟨some table, state.visited, state.fresh + 1⟩⟩ := by
  cases pointer <;> cases original <;>
    simp [promoteOne, following, direct, customizeEmbedded, receiver, hasMap, methodSetAdd, absent]

/-- A direct method on a visited edge still enters an empty destination
    slot at this depth. A star is kept only if the original receiver is
    a pointer and neither embedding level has acquired pointer status.
    Only the root visit marker is removed; the child is not traversed. -/
theorem collectEmbeddedMethods_directPromotion (graph : Array EmbeddedNode) (root child : Nat)
    (name : Bytes) (pointer viaPointer original : Bool) (level : Int)
    (state : EmbeddedMethodState) (methods : AddMethods)
    (valid : root ∈ List.range graph.size) (node embedded : EmbeddedNode)
    (rootNode : graph[root]? = some node) (childNode : graph[child]? = some embedded)
    (edge : node.edges = [(child, viaPointer)]) (markable : state.visited.isSome = true)
    (visited : seen (setVisited state root (some true)) child = true)
    (method : EmbeddedMethod) (sole : embedded.methods = [some method])
    (hasMap : state.methods = some methods) (absent : (methods method.doc.method.name).join = none)
    (direct : method.doc.method.level = 0) (receiver : method.receiver = .rewrite original) :
    let recv := if pointer || viaPointer then name else if original then 42 :: name else name
    let update := {method.doc.method with recv := recv, level := level}
    let entry : AddMethod := {method.doc with identity := state.fresh, method := update}
    let table := fun key => if key = method.doc.method.name then some (some entry) else methods key
    let updated : EmbeddedMethodState := ⟨some table, state.visited, state.fresh + 1⟩
    collectEmbeddedMethods graph root name pointer level state =
      ⟨false, setVisited updated root none⟩ := by
  rw [collectEmbeddedMethods_visitedEdge graph root child name pointer viaPointer level
    state valid node embedded rootNode childNode edge markable visited]
  have promoted := promoteOne_fresh name (pointer || viaPointer) original level
    (setVisited state root (some true)) methods method hasMap absent direct receiver
  simp only [sole, List.foldl_cons, List.foldl_nil, promoted, Bool.false_eq_true, ↓reduceIte]
  simp only [setVisited, Option.map_map]
  have removeMark :
      (fun old : Nat → Option Bool => (fun id => if id = root then none
        else (if id = root then some true else old id))) =
      (fun old : Nat → Option Bool => (fun id => if id = root then none else old id)) := by
    funext old key
    by_cases eq : key = root <;> simp [eq]
  simp only [Function.comp_def, removeMark]

end GoLean.Go.Doc
