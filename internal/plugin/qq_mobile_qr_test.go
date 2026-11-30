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

func TestParseMQTT5ConnAckRedirect(t *testing.T) {
	var props []byte
	props = mqttPutUserProp(props, "server", "11.168.20.221_29001")
	props = mqttPutUserProp(props, "channelID", "2127292141646237696")
	props = append(props, 0x1C)
	props = mqttPutStr(props, "11.168.20.203:29001")

	vh := []byte{0x00, 0x9D}
	vh = mqttPutVarInt(vh, len(props))
	vh = append(vh, props...)

	pkt := append([]byte{0x20}, mqttPutVarInt(nil, len(vh))...)
	pkt = append(pkt, vh...)

	reason, serverRef, err := parseMQTT5ConnAck(pkt)
	if err != nil {
		t.Fatal(err)
	}
	if reason != 0x9D || serverRef != "11.168.20.203:29001" {
		t.Fatalf("got (0x%02x, %q), want (0x9d, 11.168.20.203:29001)", reason, serverRef)
	}

	reasonOK, refOK, err := parseMQTT5ConnAck([]byte{0x20, 0x03, 0x00, 0x00, 0x00})
	if err != nil {
		t.Fatal(err)
	}
	if reasonOK != 0x00 || refOK != "" {
		t.Fatalf("got (0x%02x, %q), want (0x00, \"\")", reasonOK, refOK)
	}
}
