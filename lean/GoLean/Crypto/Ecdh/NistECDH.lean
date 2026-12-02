namespace GoLean.Crypto.Ecdh

inductive NistECDHResult (α : Type) where
  | runtimePanic
  | delegated (outcome : α)

/-- Go 1.27.0 crypto/ecdh/nist.go:146–157. Outer options represent
nil Go pointers. Callback outcomes may include errors, aliasing and panics. -/
def nistECDH (boring : Bool) (backend : Nat → Nat → α)
    (native : Option (Option (Nat → Nat → α)))
    (localKey remoteKey : Option (Nat × Nat)) : NistECDHResult α :=
  if boring then
    match localKey, remoteKey with
    | some l, some r => .delegated (backend l.1 r.1)
    | _, _ => .runtimePanic
  else
    match native, localKey, remoteKey with
    | some (some exchange), some l, some r => .delegated (exchange l.2 r.2)
    | _, _, _ => .runtimePanic

theorem nistECDH_native (backend exchange : Nat → Nat → α) (l r : Nat × Nat) :
    nistECDH false backend (some (some exchange)) (some l) (some r) =
      .delegated (exchange l.2 r.2) := rfl

theorem nistECDH_boring (backend : Nat → Nat → α)
    (native : Option (Option (Nat → Nat → α))) (l r : Nat × Nat) :
    nistECDH true backend native (some l) (some r) =
      .delegated (backend l.1 r.1) := rfl

end GoLean.Crypto.Ecdh
