import GoLean.Net.Url.Serialize

namespace GoLean.Net.Url

inductive URLUnmarshalResult where
  | applied (state : URLRender)
  | rejected (detail : URLBytes) (state : Option URLRender)
  | nilReceiver

/-- Go 1.27.0 src/net/url/url.go:1235–1242. The parser outcome is an
    input. An error precedes receiver access, while success assigns the
    complete parsed state through the receiver pointer. -/
def urlUnmarshalBinary (prior : Option URLRender) (parsed : Except URLBytes URLRender) :
    URLUnmarshalResult :=
  match parsed with
  | .error detail => .rejected detail prior
  | .ok state =>
    if prior.isSome then .applied state else .nilReceiver

theorem urlUnmarshalBinary_rejected (prior : Option URLRender) (detail : URLBytes) :
    urlUnmarshalBinary prior (.error detail) = .rejected detail prior := rfl

theorem urlUnmarshalBinary_applied (prior parsed : URLRender) :
    urlUnmarshalBinary (some prior) (.ok parsed) = .applied parsed := rfl

theorem urlUnmarshalBinary_nil (parsed : URLRender) :
    urlUnmarshalBinary none (.ok parsed) = .nilReceiver := rfl

end GoLean.Net.Url
