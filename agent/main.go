// Command agent runs on the presenter's laptop and receives remote commands.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/skip2/go-qrcode"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/apps"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/keys"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/pairing"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/screen"
	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/server"
)

func lanIPs() []net.IP {
	var out []net.IP
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			out = append(out, n.IP)
		}
	}
	return out
}

func main() {
	port := flag.Int("port", 8765, "port to listen on")
	display := flag.Int("display", 0, "display to show on the phone and click on (0 = main screen)")
	flag.Parse()

	ip, err := pairing.PickIPv4(lanIPs())
	if err != nil {
		fmt.Fprintln(os.Stderr, "No network found. Connect this laptop to your phone's hotspot or the room Wi-Fi, then restart.")
		os.Exit(1)
	}
	sender, err := keys.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	var opts []server.Option
	if d, err := screen.New(*display); err != nil {
		fmt.Fprintln(os.Stderr, "Screen mirroring disabled:", err)
	} else {
		opts = append(opts, server.WithScreen(d))
	}
	opts = append(opts, server.WithLauncher(apps.New()))
	token := pairing.NewToken()
	uri := pairing.PairURI(ip, *port, token)

	if q, err := qrcode.New(uri, qrcode.Medium); err == nil {
		fmt.Println(q.ToSmallString(false))
	}
	fmt.Println("Scan this QR code with the slide-remote app, or enter:", uri)

	srv := &http.Server{Addr: fmt.Sprintf("0.0.0.0:%d", *port), Handler: server.New(sender, token, opts...).Handler()}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
