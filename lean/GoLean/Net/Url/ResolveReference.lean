import GoLean.Net.Url.ParseUrl
import GoLean.Net.Url.ResolvePath

namespace GoLean.Net.Url

private def resolvedPath (base ref : URLBytes) (u : URLRender) : URLRender :=
  match setPath (some u.path) (resolvePath base ref) with
  | some (.ok (), some updated) => { u with path := updated }
  | _ => u

private def escaped (u : URLRender) : URLBytes := (escapedPath (some u.path)).getD []

private def opaqueCopy (u : URLRender) (value : URLBytes) : URLRender :=
  { u with opaquePart := value, credentials := none, host := [], path := { u.path with decoded := [] } }

/-- Go 1.27.0 src/net/url/url.go:1122–1159. Missing output means a nil
    access, including a nil base only when the source actually reads it. -/
def urlResolveReference (base ref : Option URLRender) : Option URLRender := do
  let r ← ref
  let copy ← if r.scheme.isEmpty then
      base.map fun b => { r with scheme := b.scheme }
    else some r
  if !r.scheme.isEmpty || !r.host.isEmpty || r.credentials.isSome then
    return resolvedPath (escaped r) [] copy
  if !r.opaquePart.isEmpty then return opaqueCopy copy r.opaquePart
  let b ← base
  let copy :=
    if r.path.decoded.isEmpty && !r.forceQuery && r.query.isEmpty then
      { copy with query := b.query, fragment := if r.fragment.decoded.isEmpty then b.fragment else r.fragment }
    else copy
  if r.path.decoded.isEmpty && !b.opaquePart.isEmpty then return opaqueCopy copy b.opaquePart
  return resolvedPath (escaped b) (escaped r)
    { copy with host := b.host, credentials := b.credentials }

inductive URLMethodParseResult where
  | parsed (url : URLRender)
  | rejected (failure : URLParseDiagnostic)
  | nilReceiver

/-- Go 1.27.0 src/net/url/url.go:1108–1114. Parse before resolving. -/
def urlMethodParse (setting : Bool) (base : Option URLRender) (raw : URLBytes) : URLMethodParseResult :=
  match urlParseReference setting raw with
  | .error err => .rejected err
  | .ok ref =>
    match urlResolveReference base (some ref) with
    | none => .nilReceiver
    | some url => .parsed url

theorem urlResolveReference_nilRef (base : Option URLRender) :
    urlResolveReference base none = none := rfl

theorem urlResolveReference_absolute (base other : Option URLRender) (r : URLRender)
    (absolute : r.scheme.isEmpty = false) :
    urlResolveReference base (some r) = urlResolveReference other (some r) := by
  have nonempty : r.scheme ≠ [] := by
    intro h
    simp [h] at absolute
  simp [urlResolveReference, nonempty]

theorem urlResolveReference_emptyRelative (base : Option URLRender) :
    urlResolveReference base (some { : URLRender }) =
      base.map (fun b =>
        let p : URLRender := {scheme := b.scheme, query := b.query, fragment := b.fragment}
        if b.opaquePart.isEmpty then
          resolvedPath (escaped b) [] {p with host := b.host, credentials := b.credentials}
        else opaqueCopy p b.opaquePart) := by
  have emptyEscaped : escaped ({} : URLRender) = [] := rfl
  cases base <;> simp [urlResolveReference, emptyEscaped]
  split <;> rfl

theorem urlMethodParse_reject (setting : Bool) (base : Option URLRender) (raw : URLBytes)
    (err : URLParseDiagnostic) (parsed : urlParseReference setting raw = .error err) :
    urlMethodParse setting base raw = .rejected err := by simp [urlMethodParse, parsed]

theorem urlMethodParse_resolve (setting : Bool) (base : Option URLRender) (raw : URLBytes)
    (ref resolved : URLRender) (parsed : urlParseReference setting raw = .ok ref)
    (resolution : urlResolveReference base (some ref) = some resolved) :
    urlMethodParse setting base raw = .parsed resolved := by simp [urlMethodParse, parsed, resolution]

end GoLean.Net.Url
