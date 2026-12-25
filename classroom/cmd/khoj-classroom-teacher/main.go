// khoj-classroom-teacher is the class server on the teacher PC or the classroom hub. See docs/contracts.md.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/roshanasingh4/khoj-os/classroom/internal/teacher"
)

var version = "dev"

func main() {
	var c teacher.Config
	flag.StringVar(&c.StateDir, "state", "/var/lib/khoj-classroom/teacher", "state directory")
	flag.StringVar(&c.LANAddr, "lan-addr", ":8744", "address for phones and lab PCs")
	flag.StringVar(&c.DisplayAddr, "display-addr", "127.0.0.1:8745", "address for the teacher screen (keep it on loopback)")
	flag.StringVar(&c.WWW, "www", "/usr/share/khoj-os/classroom/www", "classroom pages")
	flag.StringVar(&c.Shared, "shared", "/usr/share/khoj-os/www/shared", "the Khoj OS design system")
	flag.StringVar(&c.BooksDir, "books", "/usr/share/khoj-os/books", "khoj-web's books data")
	flag.StringVar(&c.AdvertiseIP, "advertise-ip", "", "address phones and PCs use (default: the first LAN address)")
	flag.StringVar(&c.PublicURL, "public-url", "", "what phones open, if not http://<advertise-ip>:<port> (on a hub: http://khoj.lan)")
	flag.StringVar(&c.Host, "host", "", "mDNS host label (default: the host name)")
	flag.StringVar(&c.ClassName, "class-name", "", "class name until the teacher sets one")
	flag.BoolVar(&c.NoMDNS, "no-mdns", false, "do not advertise by mDNS")
	flag.BoolVar(&c.Dev, "dev", false, "CI only: let the display API be reached from other hosts")
	flag.Parse()
	log.SetFlags(0)
	log.Printf("khoj-classroom-teacher %s", version)
	s, err := teacher.New(c)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := s.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
