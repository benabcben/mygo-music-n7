package plugin

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/MoeForge/moejs"
	"mygo-music/internal/music"
)

func (p *Plugin) qqMobileQRWait(v *vm) native {
	return func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		qrcodeID := strings.TrimSpace(moejs.Arg(args, 0).String())
		if qrcodeID == "" {
			return moejs.Undefined(), errors.New("qqMobileQRWait: empty qrcodeID")
		}
		if !slices.Contains(p.manifest.Permissions.Network, "mu.y.qq.com") {
			return moejs.Undefined(), errors.New("qqMobileQRWait needs mu.y.qq.com in permissions.network")
		}
		qrText := moejs.Arg(args, 1).String()
		promise, settle := v.loop.NewPromise()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		go func() {
			defer cancel()
			uin, key, err := runQQMobileQRWait(ctx, qrcodeID, func() {
				p.mu.Lock()
				show := p.prompt
				p.mu.Unlock()
				if show != nil {
					show(music.SignInPrompt{QR: qrText, Text: "Scanned — confirm in the QQ Music app"})
				}
			})
			settle(func(rt *moejs.Runtime) (moejs.Value, error) {
				if err != nil {
					return moejs.Undefined(), err
				}
				return rt.FromGo(map[string]any{"uin": uin, "key": key})
			})
		}()
		return promise, nil
	}
}

func runQQMobileQRWait(ctx context.Context, qrcodeID string, onScanned func()) (string, string, error) {
	var conn net.Conn
	var br *bufio.Reader
	wsPath := "/ws/handshake"
	for attempt := 0; attempt < 4; attempt++ {
		c, r, reason, serverRef, err := connectQQMobileMQTT(ctx, wsPath, qrcodeID)
		if err != nil {
			return "", "", err
		}
		if reason == 0x00 {
			conn, br = c, r
			break
		}
		_ = c.Close()
		if reason == 0x9C || reason == 0x9D {
			if serverRef != "" {
				wsPath = "/ws/handshake/" + strings.TrimPrefix(serverRef, "/")
			} else {
				wsPath = "/ws/handshake"
			}
			continue
		}
		return "", "", fmt.Errorf("qq mobile qr: MQTT connect rejected (0x%02x)", reason)
	}
	if conn == nil {
		return "", "", errors.New("qq mobile qr: MQTT server redirect limit exceeded")
	}
	defer conn.Close()
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	if err := wsWriteBinary(conn, buildMQTTSubscribe(qrcodeID)); err != nil {
		return "", "", err
	}

	donePing := make(chan struct{})
	defer close(donePing)
	go func() {
		tk := time.NewTicker(30 * time.Second)
		defer tk.Stop()
		for {
			select {
			case <-donePing:
				return
			case <-ctx.Done():
				return
			case <-tk.C:
				_ = wsWriteBinary(conn, []byte{0xC0, 0x00}) // MQTT PINGREQ
			}
		}
	}()

	for {
		op, frame, err := wsReadFrame(br)
		if err != nil {
			if ctx.Err() != nil {
				return "", "", errors.New("QQ Music app QR login timed out")
			}
			return "", "", err
		}
		if op == 0x08 {
			return "", "", errors.New("QQ Music app QR connection closed")
		}
		if op == 0x09 {
			_ = wsWriteMasked(conn, 0x0A, frame)
			continue
		}
		if op != 0x02 || len(frame) < 2 || frame[0]&0xF0 != 0x30 {
			continue
		}
		eventType, payload, err := parseMQTT5Publish(frame)
		if err != nil {
			continue
		}
		switch eventType {
		case "scanned":
			if onScanned != nil {
				onScanned()
			}
		case "canceled":
			return "", "", errors.New("QQ Music app login canceled")
		case "timeout":
			return "", "", errors.New("The QR code expired, try signing in again")
		case "loginFailed":
			return "", "", errors.New("QQ Music app login failed")
		case "cookies":
			var msg struct {
				Cookies struct {
					Uin struct {
						Value json.RawMessage `json:"value"`
					} `json:"qqmusic_uin"`
					Key struct {
						Value string `json:"value"`
					} `json:"qqmusic_key"`
				} `json:"cookies"`
			}
			if err := json.Unmarshal(payload, &msg); err != nil {
				return "", "", err
			}
			uin := strings.TrimSpace(string(msg.Cookies.Uin.Value))
			if strings.HasPrefix(uin, `"`) {
				var s string
				if err := json.Unmarshal(msg.Cookies.Uin.Value, &s); err == nil {
					uin = strings.TrimSpace(s)
				}
			}
			key := strings.TrimSpace(msg.Cookies.Key.Value)
			if uin == "" || uin == "null" || key == "" {
				return "", "", errors.New("QQ Music app login returned incomplete credentials")
			}
			return uin, key, nil
		}
	}
}

func connectQQMobileMQTT(ctx context.Context, wsPath, qrcodeID string) (net.Conn, *bufio.Reader, byte, string, error) {
	dialer := &tls.Dialer{NetDialer: nil}
	conn, err := dialer.DialContext(ctx, "tcp", "mu.y.qq.com:443")
	if err != nil {
		return nil, nil, 0, "", err
	}
	var keyRaw [16]byte
	_, _ = rand.Read(keyRaw[:])
	hs := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: mu.y.qq.com\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Protocol: mqtt\r\nOrigin: https://y.qq.com\r\nReferer: https://y.qq.com/\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
		wsPath,
		base64.StdEncoding.EncodeToString(keyRaw[:]),
	)
	if _, err := io.WriteString(conn, hs); err != nil {
		_ = conn.Close()
		return nil, nil, 0, "", err
	}
	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		_ = conn.Close()
		return nil, nil, 0, "", fmt.Errorf("qq mobile qr: websocket handshake failed (%q, %v)", strings.TrimSpace(statusLine), err)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return nil, nil, 0, "", err
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	if err := wsWriteBinary(conn, buildMQTTConnect(qrcodeID)); err != nil {
		_ = conn.Close()
		return nil, nil, 0, "", err
	}
	op, data, err := wsReadFrame(br)
	if err != nil {
		_ = conn.Close()
		return nil, nil, 0, "", err
	}
	if op != 2 {
		_ = conn.Close()
		return nil, nil, 0, "", fmt.Errorf("qq mobile qr: unexpected ws opcode %d", op)
	}
	reason, serverRef, err := parseMQTT5ConnAck(data)
	if err != nil {
		_ = conn.Close()
		return nil, nil, 0, "", err
	}
	return conn, br, reason, serverRef, nil
}

func parseMQTT5ConnAck(pkt []byte) (byte, string, error) {
	if len(pkt) < 4 || pkt[0] != 0x20 {
		return 0, "", errors.New("qq mobile qr: invalid CONNACK packet")
	}
	remLen, off, err := mqttReadVarInt(pkt[1:])
	if err != nil {
		return 0, "", err
	}
	pos := 1 + off
	end := pos + remLen
	if end > len(pkt) {
		end = len(pkt)
	}
	if pos+2 > end {
		return 0, "", errors.New("qq mobile qr: short CONNACK header")
	}
	reason := pkt[pos+1]
	pos += 2
	if pos >= end {
		return reason, "", nil
	}
	propLen, n, err := mqttReadVarInt(pkt[pos:end])
	if err != nil {
		return reason, "", nil
	}
	pos += n
	propEnd := pos + propLen
	if propEnd > end {
		propEnd = end
	}
	var serverRef string
	for pos < propEnd {
		propID := pkt[pos]
		pos++
		switch propID {
		case 0x24, 0x25, 0x28, 0x29, 0x2A: // 1-byte
			pos++
		case 0x13, 0x21, 0x22: // 2-byte
			pos += 2
		case 0x11, 0x27: // 4-byte
			pos += 4
		case 0x12, 0x15, 0x1A, 0x1C, 0x1F: // UTF-8 string
			if pos+2 > propEnd {
				return reason, serverRef, nil
			}
			sl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2
			if pos+sl > propEnd {
				return reason, serverRef, nil
			}
			if propID == 0x1C {
				serverRef = string(pkt[pos : pos+sl])
			}
			pos += sl
		case 0x16: // Binary data
			if pos+2 > propEnd {
				return reason, serverRef, nil
			}
			bl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2 + bl
		case 0x26: // User Property (key, value)
			if pos+2 > propEnd {
				return reason, serverRef, nil
			}
			kl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2 + kl
			if pos+2 > propEnd {
				return reason, serverRef, nil
			}
			vl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2 + vl
		default:
			pos = propEnd
		}
	}
	return reason, serverRef, nil
}

func buildMQTTConnect(qrcodeID string) []byte {
	var props []byte
	props = append(props, 0x15)
	props = mqttPutStr(props, "pass")
	props = mqttPutUserProp(props, "tmeAppID", "qqmusic")
	props = mqttPutUserProp(props, "business", "management")
	props = mqttPutUserProp(props, "hashTag", qrcodeID)
	props = mqttPutUserProp(props, "clientTag", "management.user")
	props = mqttPutUserProp(props, "userID", qrcodeID)

	var vh []byte
	vh = mqttPutStr(vh, "MQTT")
	vh = append(vh, 5, 0x02, 0, 45)
	vh = mqttPutVarInt(vh, len(props))
	vh = append(vh, props...)
	vh = mqttPutStr(vh, fmt.Sprintf("%d1234", time.Now().UnixMilli()))

	pkt := append([]byte{0x10}, mqttPutVarInt(nil, len(vh))...)
	return append(pkt, vh...)
}

func buildMQTTSubscribe(qrcodeID string) []byte {
	var subProps []byte
	subProps = mqttPutUserProp(subProps, "authorization", "tmelogin")
	subProps = mqttPutUserProp(subProps, "pubsub", "unicast")

	var body []byte
	body = append(body, 0, 1)
	body = mqttPutVarInt(body, len(subProps))
	body = append(body, subProps...)
	body = mqttPutStr(body, "management.qrcode_login/"+qrcodeID)
	body = append(body, 0x00)

	pkt := append([]byte{0x82}, mqttPutVarInt(nil, len(body))...)
	return append(pkt, body...)
}

func parseMQTT5Publish(pkt []byte) (string, []byte, error) {
	if len(pkt) < 2 || pkt[0]&0xF0 != 0x30 {
		return "", nil, errors.New("not a PUBLISH packet")
	}
	qos := (pkt[0] >> 1) & 0x03
	remLen, off, err := mqttReadVarInt(pkt[1:])
	if err != nil {
		return "", nil, err
	}
	pos := 1 + off
	end := pos + remLen
	if end > len(pkt) {
		end = len(pkt)
	}
	if pos+2 > end {
		return "", nil, errors.New("short topic")
	}
	topicLen := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
	pos += 2 + topicLen
	if qos > 0 {
		pos += 2
	}
	if pos >= end {
		return "", nil, errors.New("short publish properties")
	}
	propLen, n, err := mqttReadVarInt(pkt[pos:end])
	if err != nil {
		return "", nil, err
	}
	pos += n
	propEnd := pos + propLen
	if propEnd > end {
		return "", nil, errors.New("bad property length")
	}
	var eventType string
	for pos < propEnd {
		propID := pkt[pos]
		pos++
		switch propID {
		case 0x01, 0x24: // Byte
			pos++
		case 0x21, 0x22: // 2-byte int
			pos += 2
		case 0x02: // 4-byte int
			pos += 4
		case 0x0B: // VarInt
			_, vn, err := mqttReadVarInt(pkt[pos:propEnd])
			if err != nil {
				return "", nil, err
			}
			pos += vn
		case 0x03, 0x08: // UTF-8 string
			if pos+2 > propEnd {
				return "", nil, errors.New("bad string prop")
			}
			sl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2 + sl
		case 0x09: // Binary data
			if pos+2 > propEnd {
				return "", nil, errors.New("bad bin prop")
			}
			bl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2 + bl
		case 0x26: // User Property (key, value)
			if pos+2 > propEnd {
				return "", nil, errors.New("bad user prop key")
			}
			kl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2
			if pos+kl+2 > propEnd {
				return "", nil, errors.New("bad user prop val")
			}
			k := string(pkt[pos : pos+kl])
			pos += kl
			vl := int(binary.BigEndian.Uint16(pkt[pos : pos+2]))
			pos += 2
			if pos+vl > propEnd {
				return "", nil, errors.New("bad user prop val len")
			}
			v := string(pkt[pos : pos+vl])
			pos += vl
			if k == "type" {
				eventType = v
			}
		default:
			pos = propEnd
		}
	}
	return eventType, pkt[propEnd:end], nil
}

func mqttPutStr(b []byte, s string) []byte {
	var lenBuf [2]byte
	binary.BigEndian.PutUint16(lenBuf[:], uint16(len(s)))
	b = append(b, lenBuf[:]...)
	return append(b, s...)
}

func mqttPutVarInt(b []byte, n int) []byte {
	for {
		enc := byte(n % 128)
		n /= 128
		if n > 0 {
			enc |= 128
		}
		b = append(b, enc)
		if n == 0 {
			break
		}
	}
	return b
}

func mqttReadVarInt(b []byte) (int, int, error) {
	mul, val := 1, 0
	for i := 0; i < len(b) && i < 4; i++ {
		val += int(b[i]&0x7F) * mul
		if b[i]&0x80 == 0 {
			return val, i + 1, nil
		}
		mul *= 128
	}
	return 0, 0, errors.New("malformed mqtt varint")
}

func mqttPutUserProp(b []byte, k, v string) []byte {
	b = append(b, 0x26)
	b = mqttPutStr(b, k)
	return mqttPutStr(b, v)
}

func wsWriteBinary(w io.Writer, payload []byte) error {
	return wsWriteMasked(w, 0x02, payload)
}

func wsWriteMasked(w io.Writer, opcode byte, payload []byte) error {
	var hdr []byte
	hdr = append(hdr, 0x80|opcode)
	l := len(payload)
	switch {
	case l < 126:
		hdr = append(hdr, 0x80|byte(l))
	case l <= 65535:
		hdr = append(hdr, 0x80|126, byte(l>>8), byte(l))
	default:
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(l))
		hdr = append(hdr, 0x80|127)
		hdr = append(hdr, ext[:]...)
	}
	var mask [4]byte
	_, _ = rand.Read(mask[:])
	hdr = append(hdr, mask[:]...)
	masked := make([]byte, l)
	for i, c := range payload {
		masked[i] = c ^ mask[i%4]
	}
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	_, err := w.Write(masked)
	return err
}

func wsReadFrame(r *bufio.Reader) (byte, []byte, error) {
	b1, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	b2, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}
	masked := b2&0x80 != 0
	n := int(b2 & 0x7F)
	switch n {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		n = int(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		n = int(binary.BigEndian.Uint64(ext[:]))
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range buf {
			buf[i] ^= mask[i%4]
		}
	}
	return b1 & 0x0F, buf, nil
}
