package media

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// Imgproxy builds signed URLs; imgproxy rejects unsigned ones, so nobody can
// make it resize arbitrary images on our bill.
type Imgproxy struct {
	BaseURL   string
	key, salt []byte
}

func NewImgproxy(baseURL, hexKey, hexSalt string) (*Imgproxy, error) {
	k, err1 := hex.DecodeString(hexKey)
	s, err2 := hex.DecodeString(hexSalt)
	if err1 != nil || err2 != nil || len(k) == 0 || len(s) == 0 {
		return nil, fmt.Errorf("IMGPROXY_KEY and IMGPROXY_SALT must be hex")
	}
	return &Imgproxy{BaseURL: strings.TrimRight(baseURL, "/"), key: k, salt: s}, nil
}

// Presets are the only sizes the apps ask for (keeps the CDN cache small).
var Presets = map[string]string{
	"thumb":  "rs:fill:400:225",
	"card":   "rs:fill:800:450",
	"full":   "rs:fit:1600:1600",
	"avatar": "rs:fill:256:256",
	// Logos and profile photos are cropped square, banners 4:1: a 16:9 fill would cut them again.
	"square": "rs:fill:512:512",
	"banner": "rs:fill:1600:400",
}

// URL signs options + source per imgproxy's scheme:
// base64url(HMAC-SHA256(key, salt + path)).
func (p *Imgproxy) URL(options, source, ext string) string {
	path := "/" + options + "/" + base64.RawURLEncoding.EncodeToString([]byte(source)) + "." + ext
	return p.BaseURL + "/" + p.sign(path) + path
}

func (p *Imgproxy) sign(path string) string {
	m := hmac.New(sha256.New, p.key)
	m.Write(p.salt)
	m.Write([]byte(path))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
