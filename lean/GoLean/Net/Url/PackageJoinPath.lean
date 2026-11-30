import GoLean.Net.Url.JoinPath
import GoLean.Net.Url.Serialize

namespace GoLean.Net.Url

inductive PackageJoinError where
  | parse (detail : URLBytes)
  | join (detail : UnescapeError)

/-- Go 1.27.0 src/net/url/url.go:1330–1340. Parse is supplied as a
    delegated outcome. Join the path fields and serialize only on success. -/
def packageJoinPath (parsed : Except URLBytes URLRender) (elements : List URLBytes) :
    Option (Except PackageJoinError URLBytes) :=
  match parsed with
  | .error detail => some (.error (.parse detail))
  | .ok receiver => do
    let (result, joined) ← urlJoinPathResult (some receiver.path) elements
    match result with
    | .error detail => some (.error (.join detail))
    | .ok () => do
      let joined ← joined
      let output ← urlString (some { receiver with path := joined })
      some (.ok output)

theorem packageJoinPath_parseError (detail : URLBytes) (elements : List URLBytes) :
    packageJoinPath (.error detail) elements = some (.error (.parse detail)) := rfl

theorem packageJoinPath_joinError (u : URLRender) (elements : List URLBytes)
    (detail : UnescapeError) (part : Option URLPart)
    (failure : urlJoinPathResult (some u.path) elements = some (.error detail, part)) :
    packageJoinPath (.ok u) elements = some (.error (.join detail)) := by
  simp [packageJoinPath, failure]

theorem packageJoinPath_render (u : URLRender) (elements : List URLBytes) (part : URLPart)
    (success : urlJoinPathResult (some u.path) elements = some (.ok (), some part)) :
    packageJoinPath (.ok u) elements = (urlString (some { u with path := part })).map Except.ok := by
  simp [packageJoinPath, success, urlString]

end GoLean.Net.Url
