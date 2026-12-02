namespace GoLean.Encoding.Json

inductive TimeArshalerType where
  | duration | time | other

inductive TimeArshalerSelection where
  | default | explicit (numeric : Bool) | invalid

inductive TimeArshalerRoute where
  | original | reject (diagnostic : String) | formatted (quoted : Bool)

/-- Constructor dispatch from Go 1.27.0 arshal_time.go:33–215.
The explicit format's validation and numeric classification are supplied. -/
def makeTimeArshaler (kind : TimeArshalerType) (selection : TimeArshalerSelection)
    (legacyNano stringify : Bool) : Bool × TimeArshalerRoute :=
  match kind with
  | .other => (false, .original)
  | .time | .duration =>
    (true, match selection with
      | .invalid => .reject "format"
      | .explicit numeric => .formatted (!numeric || stringify)
      | .default => match kind with
        | .duration => if legacyNano then .original else .reject "default"
        | _ => .formatted true)

theorem makeTimeArshaler_durationDefault (stringify : Bool) :
    makeTimeArshaler .duration .default false stringify = (true, .reject "default") ∧
      makeTimeArshaler .duration .default true stringify = (true, .original) :=
  ⟨rfl, rfl⟩

theorem makeTimeArshaler_explicitOverridesNano (numeric quoted legacyNano : Bool) :
    makeTimeArshaler .duration (.explicit numeric) legacyNano quoted =
      (true, .formatted (!numeric || quoted)) := rfl

end GoLean.Encoding.Json
