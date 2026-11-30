namespace GoLean.Crypto.Internal.ImplementationRegistry

abbrev Name := List Nat

structure Entry where
  packageName : Name
  implName : Name
  available : Bool
  toggle : Nat
  deriving DecidableEq

structure Registry where
  entries : List Entry
  toggles : Array Bool
  deriving DecidableEq

/-- Go 1.27.0 crypto/internal/impl/impl.go:29–39.
A toggle identity stands for a mutable Boolean storage cell. -/
def register (r : Registry) (pkg name : Name) (toggle : Option Nat) : Except String Registry :=
  if pkg.contains 47 then .error "impl: package name must not contain slashes"
  else match toggle.bind (fun index => r.toggles[index]?.map ((index, ·))) with
  | none => .error "nil toggle"
  | some (index, value) =>
    .ok { r with entries := r.entries ++ [⟨pkg, name, value, index⟩] }

/-- Go 1.27.0 crypto/internal/impl/impl.go:43–53. -/
def packages (r : Registry) : List Name :=
  r.entries.foldl (fun seen i =>
    if seen.contains i.packageName then seen else seen ++ [i.packageName]) []

/-- Go 1.27.0 crypto/internal/impl/impl.go:58–66. -/
def names (r : Registry) (pkg : Name) : List Name :=
  (r.entries.filter fun entry => entry.packageName == pkg).map Entry.implName

/-- Go 1.27.0 crypto/internal/impl/impl.go:68–75. -/
def available (r : Registry) (pkg name : Name) : Except String Bool :=
  match r.entries.find? (fun i => i.packageName == pkg && i.implName == name) with
  | some entry => .ok entry.available
  | none => .error "unknown implementation"

private def setForPackage (r : Registry) (pkg : Name) (value : Entry → Bool) : Registry :=
  { r with toggles := r.entries.foldl (fun toggles i =>
      if i.packageName == pkg then toggles.set! i.toggle (value i) else toggles) r.toggles }

/-- Go 1.27.0 crypto/internal/impl/impl.go:80–98. -/
def select (r : Registry) (pkg name : Name) : Except String (Bool × Registry) := do
  if name.isEmpty then return (true, setForPackage r pkg (fun _ => false))
  let supported ← available r pkg name
  if supported then return (true, setForPackage r pkg (fun i => i.implName == name))
  else return (false, r)

/-- Go 1.27.0 crypto/internal/impl/impl.go:100–107. -/
def reset (r : Registry) (pkg : Name) : Registry :=
  match r.entries.find? (fun i => i.packageName == pkg) with
  | some entry => { r with toggles := r.toggles.set! entry.toggle entry.available }
  | none => r

theorem register_slash (r : Registry) (name : Name) (toggle : Option Nat) :
    register r [120, 47, 121] name toggle = .error "impl: package name must not contain slashes" := rfl

theorem packages_empty (toggles : Array Bool) : packages ⟨[], toggles⟩ = [] := rfl

theorem names_empty (toggles : Array Bool) (pkg : Name) :
    names ⟨[], toggles⟩ pkg = [] := rfl

theorem available_empty (toggles : Array Bool) (pkg name : Name) :
    available ⟨[], toggles⟩ pkg name = .error "unknown implementation" := rfl

theorem select_base (toggles : Array Bool) (pkg : Name) :
    select ⟨[], toggles⟩ pkg [] = .ok (true, ⟨[], toggles⟩) := rfl

theorem reset_empty (toggles : Array Bool) (pkg : Name) :
    reset ⟨[], toggles⟩ pkg = ⟨[], toggles⟩ := rfl

end GoLean.Crypto.Internal.ImplementationRegistry
