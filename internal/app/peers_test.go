package app

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPeersFindEachOther(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listen := func() (*net.UDPConn, *net.UDPAddr) {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		return conn, conn.LocalAddr().(*net.UDPAddr)
	}
	me := &App{peerID: "me"}
	other := &App{peerID: "other"}
	other.st.Settings.ReceiverName = "Спальня"
	myConn, myAddr := listen()
	otherConn, otherAddr := listen()
	go me.answerPeers(ctx, myConn, 8088)
	go other.answerPeers(ctx, otherConn, 8089)
	otherConn.WriteToUDP([]byte("not json"), otherAddr)

	// The question reaches its sender too, and is asked twice.
	got := me.askPeers(ctx, []*net.UDPAddr{myAddr, otherAddr}, 300*time.Millisecond)
	if len(got) != 1 || got[0] != (Peer{Name: "Спальня", URL: "http://127.0.0.1:8089/"}) {
		t.Fatalf("peers = %+v", got)
	}
}

func TestBroadcastAddr(t *testing.T) {
	for cidr, want := range map[string]string{"192.168.1.45/24": "192.168.1.255", "10.0.5.7/22": "10.0.7.255"} {
		ip, n, _ := net.ParseCIDR(cidr)
		n.IP = ip
		if got := broadcastAddr(n).String(); got != want {
			t.Errorf("%s: %s, want %s", cidr, got, want)
		}
	}
}

func TestDetectReceiverName(t *testing.T) {
	for _, c := range []struct{ file, text, want string }{
		{"model", "dm520\n", "Dreambox DM520"},
		{"vumodel", "uno4kse\n", "Vu+ uno4kse"},
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, c.file), []byte(c.text), 0o644)
		if got := detectReceiverName(dir); got != c.want {
			t.Errorf("%s: %q, want %q", c.file, got, c.want)
		}
	}
}
