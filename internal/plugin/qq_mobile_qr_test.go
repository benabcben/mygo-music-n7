package plugin

import (
	"encoding/binary"
	"testing"
)

func TestParseMQTT5Publish(t *testing.T) {
	var props []byte
	props = mqttPutUserProp(props, "type", "cookies")
	props = mqttPutUserProp(props, "other", "1")

	var body []byte
	body = mqttPutStr(body, "management.qrcode_login/abc")
	body = mqttPutVarInt(body, len(props))
	body = append(body, props...)
	payload := `{"cookies":{"qqmusic_uin":{"value":12345},"qqmusic_key":{"value":"tok"}}}`
	body = append(body, payload...)

	pkt := append([]byte{0x30}, mqttPutVarInt(nil, len(body))...)
	pkt = append(pkt, body...)

	ev, got, err := parseMQTT5Publish(pkt)
	if err != nil {
		t.Fatal(err)
	}
	if ev != "cookies" || string(got) != payload {
		t.Fatalf("got (%q, %q), want (cookies, %q)", ev, string(got), payload)
	}
}

func TestBuildMQTTConnectAndSubscribe(t *testing.T) {
	conn := buildMQTTConnect("qr123")
	if conn[0] != 0x10 {
		t.Fatalf("connect packet type = 0x%x, want 0x10", conn[0])
	}
	sub := buildMQTTSubscribe("qr123")
	if sub[0] != 0x82 {
		t.Fatalf("subscribe packet type = 0x%x, want 0x82", sub[0])
	}
	if binary.BigEndian.Uint16(sub[2:4]) != 1 {
		t.Fatalf("subscribe packet id != 1")
	}
}
