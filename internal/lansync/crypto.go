package lansync

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultPairingTTL is the active duration of a temporary 6-digit pairing window.
	DefaultPairingTTL = 60 * time.Second

	replayWindow       = 5 * time.Minute
	nonceCacheTTL      = 10 * time.Minute
	nonceCacheMaxSize  = 4096
	maxPairingFailures = 5
	gcmNonceSize       = 12
	aes256KeySize      = 32

	headerVersion   = "X-MyTieZ-Version"
	headerDeviceID  = "X-MyTieZ-Device-ID"
	headerTimestamp = "X-MyTieZ-Timestamp"
	headerNonce     = "X-MyTieZ-Nonce"
	headerSignature = "X-MyTieZ-Sig"
)

var (
	// ErrPayloadTooLarge is returned when an encoded payload exceeds maxPayloadBytes.
	ErrPayloadTooLarge = errors.New("payload exceeds 16 MiB limit")
	// ErrUnauthorized is returned when a request lacks valid peer authentication.
	ErrUnauthorized = errors.New("unauthorized peer")
	// ErrPairingClosed is returned when the remote peer has no active pairing window.
	ErrPairingClosed = errors.New("pairing window is closed")
	// ErrInvalidCode is returned when the 6-digit pairing code does not match.
	ErrInvalidCode = errors.New("invalid pairing code")
)

type binaryPayloadMeta struct {
	Seq            int64  `json:"seq,omitempty"`
	OriginDeviceID string `json:"origin_device_id"`
	OriginName     string `json:"origin_name"`
	Kind           string `json:"kind"`
	CreatedAt      int64  `json:"created_at"`
	TextLen        int    `json:"text_len,omitempty"`
	HTMLLen        int    `json:"html_len,omitempty"`
	ImageLen       int    `json:"image_len,omitempty"`
}

// encodePayloadBinary encodes Payload into a compact binary frame without base64 overhead:
// [4-byte big-endian metaLen][metaJSON][textBytes][htmlBytes][imageBytes]
func encodePayloadBinary(p Payload) ([]byte, error) {
	textBytes := []byte(NormalizeText(p.Content))
	htmlBytes := []byte(NormalizeText(p.HTMLContent))
	imgBytes := p.ImageBytes
	if len(imgBytes) == 0 && p.ImageBase64 != "" {
		dec, err := base64.StdEncoding.DecodeString(p.ImageBase64)
		if err != nil {
			return nil, fmt.Errorf("decode legacy base64 image: %w", err)
		}
		imgBytes = dec
	}
	meta := binaryPayloadMeta{
		Seq:            p.Seq,
		OriginDeviceID: p.OriginDeviceID,
		OriginName:     p.OriginName,
		Kind:           p.Kind,
		CreatedAt:      p.CreatedAt,
		TextLen:        len(textBytes),
		HTMLLen:        len(htmlBytes),
		ImageLen:       len(imgBytes),
	}
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	total := 4 + len(metaBytes) + len(textBytes) + len(htmlBytes) + len(imgBytes)
	if total > maxPayloadBytes {
		return nil, ErrPayloadTooLarge
	}
	buf := make([]byte, total)
	binary.BigEndian.PutUint32(buf[0:4], uint32(len(metaBytes)))
	off := 4
	off += copy(buf[off:], metaBytes)
	off += copy(buf[off:], textBytes)
	off += copy(buf[off:], htmlBytes)
	copy(buf[off:], imgBytes)
	return buf, nil
}

func decodePayloadBinary(raw []byte) (Payload, error) {
	if len(raw) < 4 {
		return Payload{}, errors.New("truncated binary frame")
	}
	metaLen := int(binary.BigEndian.Uint32(raw[0:4]))
	if metaLen <= 0 || 4+metaLen > len(raw) {
		return Payload{}, errors.New("invalid binary frame metadata length")
	}
	var meta binaryPayloadMeta
	if err := json.Unmarshal(raw[4:4+metaLen], &meta); err != nil {
		return Payload{}, err
	}
	if meta.TextLen < 0 || meta.HTMLLen < 0 || meta.ImageLen < 0 {
		return Payload{}, errors.New("negative binary frame section length")
	}
	body := raw[4+metaLen:]
	if meta.TextLen+meta.HTMLLen+meta.ImageLen != len(body) {
		return Payload{}, errors.New("binary frame length mismatch")
	}
	off := 0
	text := string(body[off : off+meta.TextLen])
	off += meta.TextLen
	html := string(body[off : off+meta.HTMLLen])
	off += meta.HTMLLen
	var img []byte
	if meta.ImageLen > 0 {
		img = make([]byte, meta.ImageLen)
		copy(img, body[off:off+meta.ImageLen])
	}
	return Payload{
		Seq:            meta.Seq,
		OriginDeviceID: meta.OriginDeviceID,
		OriginName:     meta.OriginName,
		Kind:           meta.Kind,
		Content:        text,
		HTMLContent:    html,
		ImageBytes:     img,
		CreatedAt:      meta.CreatedAt,
	}, nil
}

func encodePayloadBatchBinary(items []Payload) ([]byte, error) {
	out := make([]byte, 4)
	var hdr [4]byte
	written := 0
	for _, it := range items {
		frame, err := encodePayloadBinary(it)
		if err != nil {
			continue
		}
		if len(out)+4+len(frame) > maxPayloadBytes {
			if written == 0 {
				// Skip an individual item that cannot fit in a single batch frame so catch-up does not stall forever.
				continue
			}
			break
		}
		binary.BigEndian.PutUint32(hdr[:], uint32(len(frame)))
		out = append(out, hdr[:]...)
		out = append(out, frame...)
		written++
	}
	binary.BigEndian.PutUint32(out[0:4], uint32(written))
	return out, nil
}

func decodePayloadBatchBinary(raw []byte) ([]Payload, error) {
	if len(raw) < 4 {
		return nil, errors.New("truncated batch frame")
	}
	count := int(binary.BigEndian.Uint32(raw[0:4]))
	if count < 0 || count > 1000 {
		return nil, errors.New("invalid batch count")
	}
	off := 4
	out := make([]Payload, 0, count)
	for off < len(raw) {
		if off+4 > len(raw) {
			return nil, errors.New("truncated batch item length")
		}
		n := int(binary.BigEndian.Uint32(raw[off : off+4]))
		off += 4
		if n <= 0 || off+n > len(raw) {
			return nil, errors.New("invalid batch item length")
		}
		p, err := decodePayloadBinary(raw[off : off+n])
		if err != nil {
			return nil, err
		}
		out = append(out, p)
		off += n
	}
	return out, nil
}

func encryptAESGCM(key, nonce, plaintext, aad []byte) ([]byte, error) {
	if len(key) != aes256KeySize {
		return nil, errors.New("invalid AES-256 key length")
	}
	if len(nonce) != gcmNonceSize {
		return nil, errors.New("invalid GCM nonce length")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Seal(nil, nonce, plaintext, aad), nil
}

func decryptAESGCM(key, nonce, ciphertext, aad []byte) ([]byte, error) {
	if len(key) != aes256KeySize {
		return nil, errors.New("invalid AES-256 key length")
	}
	if len(nonce) != gcmNonceSize {
		return nil, errors.New("invalid GCM nonce length")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, ciphertext, aad)
}

func randomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

func generatePairingCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func newX25519Key() (*ecdh.PrivateKey, error) {
	return ecdh.X25519().GenerateKey(rand.Reader)
}

func derivePairKey(shared, clientNonce, hostNonce []byte, code string) ([]byte, error) {
	salt := make([]byte, 0, len(clientNonce)+len(hostNonce))
	salt = append(salt, clientNonce...)
	salt = append(salt, hostNonce...)
	info := "mytiez-lan-v2-key:" + strings.TrimSpace(code)
	return hkdf.Key(sha256.New, shared, salt, info, aes256KeySize)
}

func computePairProof(code, role string, pubKey []byte, deviceID string, nonces ...[]byte) []byte {
	mac := hmac.New(sha256.New, []byte("mytiez-pair:"+strings.TrimSpace(code)))
	mac.Write([]byte(role))
	mac.Write([]byte{0})
	mac.Write(pubKey)
	mac.Write([]byte{0})
	mac.Write([]byte(deviceID))
	for _, n := range nonces {
		mac.Write([]byte{0})
		mac.Write(n)
	}
	return mac.Sum(nil)
}

func computeRequestSig(key []byte, method, path, deviceID, ts, nonce string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(method))
	mac.Write([]byte("|"))
	mac.Write([]byte(path))
	mac.Write([]byte("|"))
	mac.Write([]byte(deviceID))
	mac.Write([]byte("|"))
	mac.Write([]byte(ts))
	mac.Write([]byte("|"))
	mac.Write([]byte(nonce))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func computePingRespSig(key []byte, deviceID, reqNonce, respTS string, latestSeq int64) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("ping-resp|"))
	mac.Write([]byte(deviceID))
	mac.Write([]byte("|"))
	mac.Write([]byte(reqNonce))
	mac.Write([]byte("|"))
	mac.Write([]byte(respTS))
	mac.Write([]byte("|"))
	mac.Write([]byte(strconv.FormatInt(latestSeq, 10)))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func buildPushAAD(deviceID, ts, nonce string) []byte {
	return []byte("push|" + deviceID + "|" + ts + "|" + nonce)
}

func buildSinceAAD(deviceID, ts, nonce string) []byte {
	return []byte("since|" + deviceID + "|" + ts + "|" + nonce)
}

func isTimestampWithinWindow(tsStr string, now time.Time) bool {
	ms, err := strconv.ParseInt(strings.TrimSpace(tsStr), 10, 64)
	if err != nil || ms <= 0 {
		return false
	}
	diff := now.Sub(time.UnixMilli(ms))
	if diff < 0 {
		diff = -diff
	}
	return diff <= replayWindow
}

func isRemoteAddrAllowed(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err != nil {
		host = strings.TrimSpace(remoteAddr)
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return IsPrivateOrLocalIP(ip)
}

// nonceCache tracks recently seen (deviceID, nonce) pairs with lazy TTL eviction (no background ticker).
type nonceCache struct {
	mu      sync.Mutex
	entries map[string]time.Time
}

func newNonceCache() *nonceCache {
	return &nonceCache{entries: make(map[string]time.Time)}
}

// checkAndMark returns true if the nonce is fresh (not seen before), false if replayed.
func (c *nonceCache) checkAndMark(deviceID, nonce string, now time.Time) bool {
	if deviceID == "" || nonce == "" {
		return false
	}
	key := deviceID + "|" + nonce
	c.mu.Lock()
	defer c.mu.Unlock()
	if exp, ok := c.entries[key]; ok && now.Before(exp) {
		return false
	}
	if len(c.entries) >= nonceCacheMaxSize {
		for k, exp := range c.entries {
			if !now.Before(exp) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= nonceCacheMaxSize {
			clear(c.entries)
		}
	}
	c.entries[key] = now.Add(nonceCacheTTL)
	return true
}
