import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/nist.go:84–118 invokes the parser before
cloning the private encoding. The parser result carries the post-call
input bytes and the backend key. Public extraction is total for a
valid native backend key, whereas BoringSSL extraction can fail. -/
def nistNewPrivateKey (boring : Bool)
    (parse : List (BitVec 8) → Except String (List (BitVec 8) × α))
    (publicKey : α → Except String β) (key : List (BitVec 8)) :
    Except String (List (BitVec 8) × α × β) :=
  match parse key with
  | .error message => .error (if boring then "crypto/ecdh: invalid private key" else message)
  | .ok (after, parsed) =>
    match publicKey parsed with
    | .error message => .error (if boring then "crypto/ecdh: invalid private key" else message)
    | .ok pub => .ok (after, parsed, pub)

theorem nistNewPrivateKey_forwardsParseError
    (parse : List (BitVec 8) → Except String (List (BitVec 8) × α))
    (publicKey : α → Except String β) (key : List (BitVec 8)) (message : String)
    (failed : parse key = .error message) :
    nistNewPrivateKey false parse publicKey key = .error message := by
  simp [nistNewPrivateKey, failed]

theorem nistNewPrivateKey_copiesAfterParsing (boring : Bool)
    (parse : List (BitVec 8) → Except String (List (BitVec 8) × α))
    (publicKey : α → Except String β) (key after : List (BitVec 8)) (parsed : α) (pub : β)
    (accepted : parse key = .ok (after, parsed)) (derived : publicKey parsed = .ok pub) :
    nistNewPrivateKey boring parse publicKey key = .ok (after, parsed, pub) := by
  simp [nistNewPrivateKey, accepted, derived]

end GoLean.Crypto.Ecdh
