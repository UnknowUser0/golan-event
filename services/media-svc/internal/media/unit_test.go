package media

import (
	"bufio"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"
)

// Vector checked against a running darthsim/imgproxy:v4.0.27 (signed URL
// accepted, the same URL with another signature refused with 403).
func TestImgproxySignature(t *testing.T) {
	p, err := NewImgproxy("http://img",
		"943b421c9eb07c830af81030552c86009268de4e532ba2ee2eab8247c6da0881",
		"520f986b998545b4785e0defbc4f3c1203f22de2374a3d53cb7a7fe9fea309c5")
	if err != nil {
		t.Fatal(err)
	}
	got := p.sign("/rs:fill:10:10/aHR0cDovLzEyNy4wLjAuMToxL3gucG5n.png")
	if got != "0-DVBGxx_cKp9rewVD1zvkS6bi29fBfcxMZJVmCwH1E" {
		t.Fatalf("signature = %s", got)
	}
}

// fakeClamd answers like clamd: FOUND when the stream contains "EICAR".
func fakeClamd(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				cmd, _ := r.ReadString(0)
				if cmd != "zINSTREAM\x00" {
					c.Write([]byte("UNKNOWN COMMAND\x00"))
					return
				}
				var body strings.Builder
				for {
					var n uint32
					if binary.Read(r, binary.BigEndian, &n) != nil || n == 0 {
						break
					}
					io.CopyN(&body, r, int64(n))
				}
				if strings.Contains(body.String(), "EICAR") {
					c.Write([]byte("stream: Eicar-Test-Signature FOUND\x00"))
				} else {
					c.Write([]byte("stream: OK\x00"))
				}
			}()
		}
	}()
	return l.Addr().String()
}

func TestClamdProtocol(t *testing.T) {
	addr := fakeClamd(t)
	big := strings.Repeat("x", 100_000) // spans several INSTREAM chunks
	if sig, err := scanClamd(addr, strings.NewReader(big)); err != nil || sig != "" {
		t.Fatalf("clean: %q %v", sig, err)
	}
	if sig, err := scanClamd(addr, strings.NewReader(big+"EICAR")); err != nil || sig != "Eicar-Test-Signature" {
		t.Fatalf("infected: %q %v", sig, err)
	}
	if _, err := scanClamd("127.0.0.1:1", strings.NewReader("x")); err == nil {
		t.Fatal("unreachable clamd must be an error, never clean")
	}
}
