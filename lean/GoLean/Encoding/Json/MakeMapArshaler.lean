namespace GoLean.Encoding.Json

inductive MapMember where
  | badKey
  | entry (key : Int) (value : Option Int)

inductive MapArshalerInput where
  | null
  | object (members : List MapMember)

private def decodeMapMembers (merge legacyErrors allowDuplicates : Bool)
    (current : List (Int × Int)) (seen : List Int) (prior : Option String) :
    List MapMember → List (Int × Int) × String
  | [] => (current, prior.getD "ok")
  | .badKey :: rest =>
    if legacyErrors then
      decodeMapMembers merge legacyErrors allowDuplicates current seen (prior.or (some "key")) rest
    else (current, "key")
  | .entry key value :: rest =>
    if !allowDuplicates && seen.contains key then (current, "duplicate")
    else
      let old := (current.find? (fun entry => entry.1 == key)).map Prod.snd
      let decoded := value.getD (if merge then 0 else old.getD 0)
      let next := (key, decoded) :: current.filter (fun entry => entry.1 != key)
      if value.isNone && !legacyErrors then (next, "value")
      else
        decodeMapMembers merge legacyErrors allowDuplicates next (key :: seen)
          (prior.or (if value.isNone then some "value" else none)) rest

/-- Map decode path in Go 1.27.0 arshal_default.go:953–1077.
Uses decoded integer keys and supplied integer value results. Token reads
and skips succeed. The optional result distinguishes nil and empty maps. -/
def makeMapArshaler (merge legacyErrors allowDuplicates : Bool)
    (current : List (Int × Int)) (input : MapArshalerInput) :
    Option (List (Int × Int)) × String :=
  match input with
  | .null => (none, "ok")
  | .object members =>
    let (next, status) := decodeMapMembers merge legacyErrors allowDuplicates current [] none members
    (some next, status)

theorem makeMapArshaler_duplicate (current : List (Int × Int)) (first second : Int)
    (merge legacy : Bool) :
    makeMapArshaler merge legacy false current
      (.object [.entry 0 (some first), .entry 0 (some second)]) =
      (some ((0, first) :: current.filter (fun entry => entry.1 != 0)), "duplicate") := rfl

theorem makeMapArshaler_legacyErrorStoresZero (old : Int) (allow : Bool) :
    makeMapArshaler true true allow [(0, old)] (.object [.entry 0 none]) =
      (some [(0, 0)], "value") := by cases allow <;> rfl

end GoLean.Encoding.Json
