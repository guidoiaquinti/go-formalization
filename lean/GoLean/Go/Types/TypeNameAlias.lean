namespace GoLean.Go.Types.TypeNameAlias

inductive Package where
  | universe
  | unsafeSingleton
  | ordinary

inductive Referent where
  | nil
  | basic (sameSpelling specialAlias : Bool)
  | nilBasic
  | nilNamed
  | nilParameter
  | nilReceiver
  | named (ownObject : Bool)
  | parameter (ownObject : Bool)
  | other

/-- Go 1.27.0 src/go/types/object.go:267. The unsafe package test compares identity.
    None denotes the relevant nil dereference. -/
def isAlias (pkg : Package) (typ : Referent) : Option Bool :=
  match typ with
  | .nil => some false
  | .basic same special =>
    match pkg with
    | .unsafeSingleton => some false
    | .ordinary => some true
    | .universe => some (!same || special)
  | .nilBasic =>
    match pkg with
    | .unsafeSingleton => some false
    | .ordinary => some true
    | .universe => none
  | .nilNamed | .nilParameter | .nilReceiver => none
  | .named owner | .parameter owner => some (!owner)
  | .other => some true

theorem isAlias_basicUnsafe (same special : Bool) :
    isAlias .unsafeSingleton (.basic same special) = some false := rfl

theorem isAlias_basicUniverse (same special : Bool) :
    isAlias .universe (.basic same special) = some (!same || special) := rfl

theorem isAlias_namedOwner (pkg : Package) :
    isAlias pkg (.named true) = some false := rfl

theorem isAlias_parameterOwner (pkg : Package) :
    isAlias pkg (.parameter true) = some false := rfl

end GoLean.Go.Types.TypeNameAlias
