import GoLean.Net.Url.ParseHost
import GoLean.Net.Url.Userinfo

namespace GoLean.Net.Url

inductive ParseAuthorityError where
  | host (fault : ParseHostError)
  | userinfo
  | escape (fault : UnescapeError)

/-- Go 1.27.0 src/net/url/url.go:512–545. Host validation precedes
    userinfo, and the first colon separates the username and password. -/
def parseAuthority (strictColons : Bool) (scheme authority : URLBytes) :
    Except ParseAuthorityError (Option Userinfo × URLBytes) := do
  let delimiter := (authority.reverse.findIdx? (· == 64#8)).map fun i => authority.length - i - 1
  let rawHost := delimiter.map (fun i => authority.drop (i + 1)) |>.getD authority
  let host ← (parseHost strictColons scheme rawHost).mapError ParseAuthorityError.host
  let some atSign := delimiter | return (none, host)
  let rawUser := authority.take atSign
  if !validUserinfo rawUser then throw .userinfo
  let decode := fun s => (unescape s encodeUserPassword).mapError ParseAuthorityError.escape
  match rawUser.findIdx? (· == 58) with
  | none =>
    let name ← decode rawUser
    return (some (user name), host)
  | some i =>
    let name ← decode (rawUser.take i)
    let password ← decode (rawUser.drop (i + 1))
    return (some (userPassword name password), host)

theorem parseAuthority_noUser (strict : Bool) (scheme authority : URLBytes)
    (noUser : authority.reverse.findIdx? (· == 64#8) = none) :
    parseAuthority strict scheme authority =
      ((parseHost strict scheme authority).mapError ParseAuthorityError.host).map (none, ·) := by
  unfold parseAuthority
  rw [noUser]
  simp
  cases parseHost strict scheme authority <;> rfl

theorem parseAuthority_hostBeforeUser (strict : Bool) :
    parseAuthority strict [104, 116, 116, 112] [63, 64, 97, 58, 120] =
      .error (.host (.port [58, 120])) := by
  cases strict <;> rfl

theorem parseAuthority_emptyPassword (strict : Bool) :
    parseAuthority strict [104, 116, 116, 112] [97, 58, 64, 104] =
      .ok (some ⟨[97], [], true⟩, [104]) := by cases strict <;> rfl

theorem parseAuthority_firstColon (strict : Bool) :
    parseAuthority strict [104, 116, 116, 112] [97, 58, 98, 58, 99, 64, 104] =
      .ok (some ⟨[97], [98, 58, 99], true⟩, [104]) := by cases strict <;> rfl

end GoLean.Net.Url
