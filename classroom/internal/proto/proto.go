// Package proto is the wire protocol between khoj-classroom-teacher and khoj-classroom-agent.
//
// Every message that changes what a lab PC does is a signed envelope: the JSON payload is base64-encoded and
// signed with Ed25519 over a domain-separated prefix. The teacher signs with the class key, which each agent pins
// when it pairs; each agent signs its reports with its own device key, which the teacher records at pairing.
// Replays are refused with strictly increasing sequence numbers kept on both sides.
package proto

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"strings"
)

// Version 1 of the protocol. The prefix keeps signatures from one message kind valid only for that kind.
const (
	ctxSync   = "khoj-classroom/1 sync\n"
	ctxReport = "khoj-classroom/1 report\n"
	ctxPair   = "khoj-classroom/1 pair\n"
)

var (
	ErrBadSignature = errors.New("bad_signature")
	ErrBadEnvelope  = errors.New("bad_envelope")
)

// Envelope is a signed message. Payload is standard base64 of the JSON bytes that were signed.
type Envelope struct {
	Payload string `json:"payload"`
	Sig     string `json:"sig"`
}

func sign(ctx string, priv ed25519.PrivateKey, v any) (Envelope, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return Envelope{}, err
	}
	sig := ed25519.Sign(priv, append([]byte(ctx), b...))
	return Envelope{Payload: base64.StdEncoding.EncodeToString(b), Sig: base64.StdEncoding.EncodeToString(sig)}, nil
}

func open(ctx string, pub ed25519.PublicKey, e Envelope, into any) error {
	if len(pub) != ed25519.PublicKeySize {
		return ErrBadSignature
	}
	b, err := base64.StdEncoding.DecodeString(e.Payload)
	if err != nil || len(b) == 0 {
		return ErrBadEnvelope
	}
	sig, err := base64.StdEncoding.DecodeString(e.Sig)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return ErrBadSignature
	}
	if !ed25519.Verify(pub, append([]byte(ctx), b...), sig) {
		return ErrBadSignature
	}
	if err := json.Unmarshal(b, into); err != nil {
		return ErrBadEnvelope
	}
	return nil
}

// SignSync signs a teacher-to-agent message with the class key.
func SignSync(priv ed25519.PrivateKey, s Sync) (Envelope, error) { return sign(ctxSync, priv, s) }

// OpenSync checks a teacher-to-agent message against the pinned class key.
func OpenSync(pub ed25519.PublicKey, e Envelope) (Sync, error) {
	var s Sync
	err := open(ctxSync, pub, e, &s)
	return s, err
}

// SignReport signs an agent-to-teacher message with the device key.
func SignReport(priv ed25519.PrivateKey, r Report) (Envelope, error) { return sign(ctxReport, priv, r) }

// OpenReport checks an agent-to-teacher message against the device key recorded at pairing.
func OpenReport(pub ed25519.PublicKey, e Envelope) (Report, error) {
	var r Report
	err := open(ctxReport, pub, e, &r)
	return r, err
}

// PeekReport reads the payload without checking the signature, only to find which device key to check it with.
func PeekReport(e Envelope) (Report, error) {
	var r Report
	b, err := base64.StdEncoding.DecodeString(e.Payload)
	if err != nil {
		return r, ErrBadEnvelope
	}
	if json.Unmarshal(b, &r) != nil {
		return r, ErrBadEnvelope
	}
	return r, nil
}

// Sync is the only teacher-to-agent command: the whole desired state of one lab PC.
// It is pushed when the teacher acts, and returned as the answer to every agent report.
type Sync struct {
	Type      string      `json:"type"` // "sync" or "unpair"
	Class     string      `json:"class"`
	Seq       uint64      `json:"seq"`
	To        string      `json:"to"` // the device id this is for
	ClassName string      `json:"class_name"`
	State     DeviceState `json:"state"`
	// The class register's names, only sent when the agent's roster_version is out of date.
	RosterVersion int       `json:"roster_version"`
	Roster        []Student `json:"roster,omitempty"`
}

// DeviceState is what one lab PC should be showing.
type DeviceState struct {
	Lock *Lock    `json:"lock"`
	Show *Show    `json:"show"`
	Quiz *QuizRun `json:"quiz"`
}

type Lock struct {
	Message string `json:"message"`
}

// Show asks the PC to open a page once. ID changes with every push, so the same page can be pushed again.
type Show struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"` // "book" or "url"
	URL   string `json:"url"`  // a khoj-web path ("/books/page?...") or an http(s) URL
	Title string `json:"title"`
}

// QuizRun is a running or just-finished quiz, without the answers while it is open.
type QuizRun struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Open      bool           `json:"open"`
	Questions []QuizQuestion `json:"questions"`
	// After the quiz closes: this seat's result and the correct answers.
	Score   *int     `json:"score,omitempty"`
	Total   int      `json:"total,omitempty"`
	Answers []string `json:"answers,omitempty"`
}

type QuizQuestion struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // "mcq", "tf" or "num"
	Text    string   `json:"text"`
	TextHi  string   `json:"text_hi,omitempty"`
	Options []Option `json:"options,omitempty"`
}

type Option struct {
	Text   string `json:"text"`
	TextHi string `json:"text_hi,omitempty"`
}

type Student struct {
	ID   string `json:"id"`
	Roll string `json:"roll"`
	Name string `json:"name"`
}

// Report is an agent-to-teacher message: a heartbeat, or a quiz answer.
type Report struct {
	Type          string   `json:"type"` // "report" or "answer"
	Class         string   `json:"class"`
	Device        string   `json:"device"`
	Seq           uint64   `json:"seq"`
	Name          string   `json:"name"`
	Port          int      `json:"port"`
	Students      []string `json:"students"`
	Locked        bool     `json:"locked"`
	ShowApplied   string   `json:"show_applied"`
	Exam          bool     `json:"exam"`
	RosterVersion int      `json:"roster_version"`
	Answer        *Answer  `json:"answer,omitempty"`
}

type Answer struct {
	Quiz     string   `json:"quiz"`
	Question string   `json:"question"`
	Choice   string   `json:"choice"`
	Students []string `json:"students"`
}

// ClassID is a short, stable name for a class key.
func ClassID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(h[:])[:12])
}

// RandomHex returns n random bytes as hex.
func RandomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	const hexd = "0123456789abcdef"
	out := make([]byte, 2*n)
	for i, c := range b {
		out[2*i], out[2*i+1] = hexd[c>>4], hexd[c&15]
	}
	return string(out)
}

// RandomDigits returns n random decimal digits (unbiased).
func RandomDigits(n int) string {
	out := make([]byte, n)
	var b [1]byte
	for i := 0; i < n; {
		if _, err := rand.Read(b[:]); err != nil {
			panic(err)
		}
		if b[0] >= 250 {
			continue
		}
		out[i] = '0' + b[0]%10
		i++
	}
	return string(out)
}

// ---- Pairing ----
//
// The teacher shows a 6-digit class code. An agent that is told the code pairs like this:
//   1. agent -> teacher  PairHello{device_id, device_name, agent_pub, agent_nonce}
//      teacher -> agent  PairChallenge{class_id, class_name, class_pub, teacher_nonce, salt}
//   2. both derive K = PBKDF2-HMAC-SHA256(code, salt || class_id, PairIterations, 32)
//      and the transcript T = SHA-256(ctxPair || every field above).
//      agent -> teacher  PairConfirm{..., proof = HMAC(K, "agent" || T)}
//      teacher -> agent  PairDone{proof = HMAC(K, "teacher" || T)}
// The agent pins class_pub only if the teacher's proof checks, and the teacher records agent_pub only if the
// agent's does. Someone without the code can't do either. The teacher accepts pairing only while the teacher
// has it open (10 minutes), and closes it and makes a new code after 10 wrong proofs. The PBKDF2 cost makes an
// offline guess of the code from an overheard pairing take hours, far longer than the pairing window.

const PairIterations = 100_000

type PairHello struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	AgentPub   string `json:"agent_pub"` // base64
	AgentNonce string `json:"agent_nonce"`
}

type PairChallenge struct {
	ClassID      string `json:"class_id"`
	ClassName    string `json:"class_name"`
	ClassPub     string `json:"class_pub"` // base64
	TeacherNonce string `json:"teacher_nonce"`
	Salt         string `json:"salt"`
}

type PairConfirm struct {
	DeviceID     string `json:"device_id"`
	AgentPub     string `json:"agent_pub"`
	AgentNonce   string `json:"agent_nonce"`
	TeacherNonce string `json:"teacher_nonce"`
	Proof        string `json:"proof"` // base64
}

type PairDone struct {
	Proof         string    `json:"proof"`
	RosterVersion int       `json:"roster_version"`
	Roster        []Student `json:"roster"`
}

// PairKey derives the pairing key from the class code.
func PairKey(code, salt, classID string) []byte {
	return PBKDF2([]byte(code), []byte(salt+"|"+classID), PairIterations, 32)
}

// PairTranscript binds every pairing field, so neither side's proof can be moved to another pairing.
func PairTranscript(h PairHello, c PairChallenge) []byte {
	t := sha256.New()
	for _, s := range []string{ctxPair, c.ClassID, c.ClassPub, c.Salt, c.TeacherNonce, h.DeviceID, h.AgentPub, h.AgentNonce} {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(s)))
		t.Write(n[:])
		t.Write([]byte(s))
	}
	return t.Sum(nil)
}

// PairProof is HMAC(K, role || T).
func PairProof(key []byte, role string, transcript []byte) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(role))
	m.Write(transcript)
	return m.Sum(nil)
}

// PBKDF2 with HMAC-SHA256 (RFC 8018), so the module needs nothing beyond the standard library.
func PBKDF2(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hLen := prf.Size()
	n := (keyLen + hLen - 1) / hLen
	out := make([]byte, 0, n*hLen)
	buf := make([]byte, 4)
	u := make([]byte, hLen)
	t := make([]byte, hLen)
	for block := 1; block <= n; block++ {
		prf.Reset()
		prf.Write(salt)
		binary.BigEndian.PutUint32(buf, uint32(block))
		prf.Write(buf)
		u = prf.Sum(u[:0])
		copy(t, u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

// ---- Teacher phone ("remote") authentication ----
//
// The teacher screen shows a QR code holding a one-time claim secret S (it never crosses the network).
// The phone makes its own random key P, and claims the session with
//   wrapped = P XOR HMAC(S, "wrap|" + sid)[:16],  mac = HMAC(S, "claim|" + sid + "|" + hex(wrapped)).
// After that every request carries X-Khoj-Sid, X-Khoj-Ctr (strictly increasing) and
//   X-Khoj-Mac = hex(HMAC(P, method \n path?query \n sid \n ctr \n hex(SHA-256(body)))).
// A phone page on plain http has no WebCrypto, so the page computes these in its own small SHA-256 (lib/sha256.js).

// RemoteMAC computes the request MAC for a phone session.
func RemoteMAC(key []byte, method, pathQuery, sid, ctr string, body []byte) []byte {
	bh := sha256.Sum256(body)
	m := hmac.New(sha256.New, key)
	m.Write([]byte(method + "\n" + pathQuery + "\n" + sid + "\n" + ctr + "\n" + hexs(bh[:])))
	return m.Sum(nil)
}

// ClaimMAC and ClaimWrap are the two HMACs of a claim.
func ClaimMAC(secret []byte, sid string, wrappedHex string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("claim|" + sid + "|" + wrappedHex))
	return m.Sum(nil)
}

func ClaimWrap(secret []byte, sid string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("wrap|" + sid))
	return m.Sum(nil)[:16]
}

func hexs(b []byte) string {
	const hexd = "0123456789abcdef"
	out := make([]byte, 2*len(b))
	for i, c := range b {
		out[2*i], out[2*i+1] = hexd[c>>4], hexd[c&15]
	}
	return string(out)
}

// Hex encodes bytes as lower-case hex.
func Hex(b []byte) string { return hexs(b) }
