package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Other receivers at home that run Dreaminator too. Nothing is scanned: one
// broadcast question goes out when somebody opens the page, and only another
// Dreaminator answers. Each receiver keeps serving its own interface, so the
// result is just an address to open.

const peerPort = 8088 // UDP, whatever port the web interface uses

type peerPacket struct {
	Kind string `json:"dreaminator"` // "who" or "here"
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Port int    `json:"port,omitempty"`
}

type Peer struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func newPeerID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ReceiverName is what people call this receiver, or its model.
func (a *App) ReceiverName() string {
	a.mu.Lock()
	name := a.st.Settings.ReceiverName
	a.mu.Unlock()
	if name == "" {
		name = detectReceiverName("/proc/stb/info")
	}
	return name
}

func detectReceiverName(dir string) string {
	read := func(file string) string {
		b, _ := os.ReadFile(filepath.Join(dir, file))
		return strings.TrimSpace(string(b))
	}
	if model := read("vumodel"); model != "" {
		return "Vu+ " + model
	}
	model := read("model")
	if strings.HasPrefix(strings.ToLower(model), "dm") {
		return "Dreambox " + strings.ToUpper(model)
	}
	if model != "" {
		return model
	}
	host, _ := os.Hostname()
	return host
}

func cleanPeerName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 40 {
		s = string(r[:40])
	}
	return s
}

// answerPeers replies to the questions arriving on conn until ctx ends.
func (a *App) answerPeers(ctx context.Context, conn *net.UDPConn, port int) {
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	buf := make([]byte, 512)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(time.Second) // a passing network error must not spin
			continue
		}
		var q peerPacket
		if json.Unmarshal(buf[:n], &q) != nil || q.Kind != "who" || q.ID == a.peerID {
			continue
		}
		if !from.IP.IsPrivate() && !from.IP.IsLoopback() {
			continue
		}
		answer, _ := json.Marshal(peerPacket{Kind: "here", ID: a.peerID, Name: a.ReceiverName(), Port: port})
		conn.WriteToUDP(answer, from)
	}
}

// Peers asks the home network which other receivers run Dreaminator.
func (a *App) Peers(ctx context.Context) []Peer {
	if !a.cfg.Discover {
		return []Peer{}
	}
	return a.askPeers(ctx, broadcastAddrs(), 800*time.Millisecond)
}

func (a *App) askPeers(ctx context.Context, targets []*net.UDPAddr, wait time.Duration) []Peer {
	peers := []Peer{}
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return peers
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	question, _ := json.Marshal(peerPacket{Kind: "who", ID: a.peerID})
	ask := func() {
		for _, to := range targets {
			conn.WriteToUDP(question, to)
		}
	}
	ask()
	// UDP may lose a packet; one repeat is enough on a home network.
	defer time.AfterFunc(wait/3, ask).Stop()
	conn.SetReadDeadline(time.Now().Add(wait))
	seen := map[string]bool{a.peerID: true}
	buf := make([]byte, 512)
	for len(peers) < 16 {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			break
		}
		var p peerPacket
		if json.Unmarshal(buf[:n], &p) != nil || p.Kind != "here" || seen[p.ID] || p.Port < 1 || p.Port > 65535 {
			continue
		}
		seen[p.ID] = true
		// The address comes from the packet's sender, never from its text.
		host := fmt.Sprintf("%s:%d", from.IP, p.Port)
		name := cleanPeerName(p.Name)
		if name == "" {
			name = host
		}
		peers = append(peers, Peer{Name: name, URL: "http://" + host + "/"})
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i].Name+peers[i].URL < peers[j].Name+peers[j].URL })
	return peers
}

func broadcastAddr(n *net.IPNet) net.IP {
	ip, mask := n.IP.To4(), n.Mask
	if ip == nil || len(mask) != net.IPv4len {
		return nil
	}
	out := make(net.IP, net.IPv4len)
	for i := range out {
		out[i] = ip[i] | ^mask[i]
	}
	return out
}

func broadcastAddrs() []*net.UDPAddr {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []*net.UDPAddr
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			n, ok := addr.(*net.IPNet)
			if !ok || len(pickAddresses([]ifaceAddr{{iface.Name, n.IP}})) == 0 {
				continue
			}
			if ip := broadcastAddr(n); ip != nil {
				out = append(out, &net.UDPAddr{IP: ip, Port: peerPort})
			}
		}
	}
	return out
}
