namespace GoLean.Go.Types.PackageFormat

structure Package where
  name : String
  path : String
  imports : List Nat

structure ImportCache where
  seen : List Nat := []
  paths : List (String × String) := []

private def visit (graph : Array Package) : Nat → List Nat → ImportCache → ImportCache
  | 0, _, cache => cache
  | _ + 1, [], cache => cache
  | fuel + 1, id :: rest, cache =>
    if cache.seen.contains id then visit graph fuel rest cache
    else match graph[id]? with
    | none => visit graph fuel rest cache
    | some p =>
      let entry := (p.name, p.path)
      let paths := if cache.paths.contains entry then cache.paths else entry :: cache.paths
      visit graph fuel (p.imports ++ rest) ⟨id :: cache.seen, paths⟩

/-- Go 1.27.0 go/types/format.go:154–170 on bounded import graphs. -/
def markImports (graph : Array Package) (root : Nat) (cache : ImportCache) : ImportCache :=
  visit graph (Nat.succ (graph.foldl (fun total p => total + p.imports.length) 0)) [root] cache

theorem markImports_seen (g : Array Package) (root : Nat) (cache : ImportCache)
    (seen : cache.seen.contains root = true) : markImports g root cache = cache := by
  simp only [markImports, visit, seen, ite_true]
  generalize (g.foldl (fun total p => total + p.imports.length) 0) = fuel
  cases fuel <;> rfl

/-- Go 1.27.0 go/types/format.go:135–150. The fixture paths do not require escaping. -/
def qualifier (graph : Array Package) (root query : Nat) (cache : Option ImportCache) :
    String × Option ImportCache :=
  if root == query then ("", cache)
  else match graph[query]? with
  | none => ("", cache)
  | some pkg =>
    let ready := cache.getD (markImports graph root {})
    let n := (ready.paths.filter (fun p => p.1 == pkg.name)).length
    (if n > 1 then "\"" ++ pkg.path ++ "\"" else pkg.name, some ready)

theorem qualifier_root (g : Array Package) (root : Nat) (cache : Option ImportCache) :
    qualifier g root root cache = ("",cache) := by simp [qualifier]

/-- Go 1.27.0 go/types/object.go:622–636. Callback text is projected. -/
def packagePrefix (pkg : Option Package) (qualified : Option String) : String × Nat :=
  match pkg with
  | none => ("",0)
  | some p =>
    let s := qualified.getD p.path
    (if s.isEmpty then "" else s ++ ".", if qualified.isSome then 1 else 0)

theorem packagePrefix_nil (qualified : Option String) :
    packagePrefix none qualified = ("",0) := rfl

/-- Go 1.27.0 go/types/lookup.go:571–577, given the type predicate and spelling. -/
def interfacePtrError (valid typeParameter : Bool) (rendered : String) : Option String :=
  if !valid then none
  else if typeParameter then some ("type " ++ rendered ++ " is pointer to type parameter, not type parameter")
  else some ("type " ++ rendered ++ " is pointer to interface, not interface")

theorem interfacePtrError_non_pointer (t : Bool) (name : String) :
    interfacePtrError false t name = none := rfl

end GoLean.Go.Types.PackageFormat
