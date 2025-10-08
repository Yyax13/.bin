package main

import (
	"fmt"
	"net"
	"os"
	"github.com/spf13/pflag"
	"time"
	"golang.org/x/net/icmp"
    "golang.org/x/net/ipv4"

)

type PingResult struct {
	packetsTrasmitted 	int
	receivedCount 		int
	lossCount 			int
	totalTime 			float64

}

var hosts []string = []string{"1.1.1.1", "8.8.8.8", "8.8.4.4", "1.0.0.1", "9.9.9.9", "149.112.112.112", "208.67.222.222", "64.6.64.6", "8.26.56.26", "4.2.2.2"}

func main() {
	pings := pflag.IntP("count", "c", 2, "Packets count (e.g.: 4 will send 4 packets to each host)")
	verboseMode := pflag.BoolP("verbose", "v", false, "Verbose mode (extra things in your screen, just for pros)")
	_hostsCount := pflag.IntP("hosts-count", "H", 5, "How many hosts to ping (max 10)")
	pflag.Parse()

	pingCount := *pings
	verbose := *verboseMode
	hostsCount := *_hostsCount

	if hostsCount == 0 {
		fmt.Fprintln(os.Stderr, "hosts-count can't be zero (0). Aborting...")
		os.Exit(1)

	}

	if pingCount == 0 {
		fmt.Fprintln(os.Stderr, "count can't be zero (0). Aborting...")
		os.Exit(1)

	}

	if hostsCount > len(hosts) {
		fmt.Fprintf(os.Stderr, "hosts-count can't be higher than %d (0). Aborting...\n", len(hosts))
		os.Exit(1)
		
	}

	fmt.Printf("Starting net-test with %d pings-per-host\n\n", pingCount)

	waitChan := make(chan struct{})
	if !verbose {
		go waiting(waitChan)
	
	}

	data := PingResult{}
	for i := range hostsCount {
		host := hosts[i]
		_data := ping(host, pingCount, verbose)
		data.packetsTrasmitted += _data.packetsTrasmitted
		data.receivedCount += _data.receivedCount
		data.lossCount += _data.lossCount
		data.totalTime += _data.totalTime

	}

	if !verbose {
		waitChan <- struct{}{}

	}
	
	fmt.Printf("Packets sent: %d - Packets received: %d - Packet loss: %d%%\nTime taken per ping: %.2fms - Total time taken: %.2fms\n\r", 
		data.packetsTrasmitted, 
		data.receivedCount, 
		int(data.lossCount / data.packetsTrasmitted),
		float64(data.totalTime / float64(pingCount * hostsCount)) * 100,
		data.totalTime)

}

func waiting(ch chan struct{}) {
	for {
		select {
		case <- ch:
			fmt.Print("\r\033[2K")
			return

		default:
			symbols := []string{"-", "\\", "|", "/"}
			for _, symbol := range symbols {
				fmt.Print(symbol)
				time.Sleep(450 * time.Millisecond)
				fmt.Print("\r\033[2K")

			}

	}}

}

func ping(hostIPV4 string, count int, verbose bool) PingResult {
	var result PingResult = PingResult{};
	for range count {
		reqTime, unavaliable := conn(hostIPV4, verbose)
		result.packetsTrasmitted++
		switch unavaliable {
		case true:
			result.lossCount++
		
		case false:
			result.receivedCount++
			result.totalTime += reqTime

		}

	}

	return result

}

func conn(hostIPV4 string, verbose bool) (delay float64, unavaliable bool) {
	conn, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		fmt.Printf("\nSome error occurred during ICMP packet creation: %s, aborting...\n", err)
		os.Exit(1)
		
	}

	defer conn.Close()
	icmpMessage := icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			Data: []byte("Hello guys, i'm net-test v0.0.1"),
			ID: os.Getpid() & 0xfffff,
			Seq: 1,

		},

	}

	icmpMessageBytes, err := icmpMessage.Marshal(nil)
	if err != nil {
		unavaliable = true
		delay = 0
		return

	}

	strt := time.Now()
	if _, err = conn.WriteTo(icmpMessageBytes, &net.IPAddr{IP: net.ParseIP(hostIPV4)}); err != nil {
		if verbose {
			fmt.Printf("Can't write to %s: %s", hostIPV4, err)

		}

		delay = 0
		unavaliable = true
		return

	}

	if verbose {
		fmt.Printf("Successfuly sent <")
		for i, b := range icmpMessageBytes {
			if i >= 3 {
				fmt.Print(", ...")
				break

			} else if i == 0 {
				fmt.Printf("0x%b", b)
				continue

			}

			fmt.Printf(", 0x%b", b)

		}

		fmt.Printf("> to %s\n", hostIPV4)

	}

	reply := make([]byte, 1500)
	if _, _, err = conn.ReadFrom(reply); err != nil {
		if verbose {
			fmt.Printf("Can't read from %s: %s", hostIPV4, err)

		}

		delay = 0
		unavaliable = true
		return

	}

	if verbose {
		fmt.Printf("Received <")
		for i, b := range reply {
			if i >= 3 {
				fmt.Print(", ...")
				break

			} else if i == 0 {
				fmt.Printf("0x%b", b)
				continue

			}

			fmt.Printf(", 0x%b", b)

		}

		fmt.Printf("> from %s\n", hostIPV4)

	}

	elap := time.Since(strt)
	delay = float64(elap.Milliseconds())
	if verbose {
		fmt.Printf("Successfuly ping echo %s - Time taken: %.2fms\n\n", hostIPV4, delay)

	}

	unavaliable = false
	return

}
