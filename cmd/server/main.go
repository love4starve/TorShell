package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/term"
	"torshell/pkg/torsocket"
)

const asciiBanner = ` _____          _____ _          _ _ 
|_   _|        /  ___| |        | | |
  | | ___  _ __\ ` + "`" + `--.| |__   ___| | |
  | |/ _ \| '__|` + "`" + `--. \ '_ \ / _ \ | |
  | | (_) | |  /\__/ / | | |  __/ | |
  \_/\___/|_|  \____/|_| |_|\___|_|_|
                                     
==================================================
`

func main() {
	torExePath, err := torsocket.ExtractEmbeddedTor()
	if err != nil {
		log.Fatalf("Error extracting Tor: %v", err)
	}

	ctx := context.Background()
	wrapper, err := torsocket.StartTor(ctx, torExePath)
	if err != nil {
		log.Fatalf("Error starting Tor: %v", err)
	}
	defer wrapper.Close()

	log.Println("Creating v3 onion hidden service...")
	listener, address, err := wrapper.Listen(ctx, 0)
	if err != nil {
		log.Fatalf("Error creating hidden service: %v", err)
	}
	defer listener.Close()

	fmt.Println("==================================================")
	fmt.Printf("Server listening on: %s:80\n", address)
	fmt.Println("Waiting for peer to connect...")
	fmt.Println("==================================================")

	stdinCh := make(chan byte, 512)
	go func() {
		buf := make([]byte, 64)
		for {
			n, err := os.Stdin.Read(buf)
			for i := 0; i < n; i++ {
				stdinCh <- buf[i]
			}
			if err != nil {
				return
			}
		}
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept failed: %v", err)
			continue
		}
		fmt.Println("\n[Peer Connected!]")
		fmt.Println(asciiBanner)
		handleConnection(conn, stdinCh)
		fmt.Println("\n[Peer Disconnected. Waiting for new connection...]")
	}
}

func handleConnection(conn net.Conn, stdinCh <-chan byte) {
	defer conn.Close()

	done := make(chan struct{})
	var closeOnce sync.Once
	closeDone := func() { closeOnce.Do(func() { close(done) }) }

	var promptMu sync.Mutex
	prompt := "> "
	printPrompt := func() {
		promptMu.Lock()
		p := prompt
		promptMu.Unlock()
		fmt.Printf("\r%s", p)
	}

	fd := int(os.Stdin.Fd())
	oldState, rawErr := term.MakeRaw(fd)
	if rawErr == nil {
		defer term.Restore(fd, oldState)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)

	go func() {
		for range sigCh {
			conn.Write([]byte{0x03})
			if rawErr == nil {
				fmt.Print("^C\r\n")
			}
		}
	}()

	go func() {
		defer closeDone()
		reader := bufio.NewReaderSize(conn, 4*1024*1024)
		var lineBuf strings.Builder

		for {
			b, err := reader.ReadByte()
			if err != nil {
				return
			}

			if b == '\n' {
				line := lineBuf.String()
				lineBuf.Reset()

				switch {
				case strings.HasPrefix(line, "PROMPT:"):
					promptMu.Lock()
					prompt = line[7:]
					promptMu.Unlock()
					printPrompt()

				case strings.HasPrefix(line, "XFER_B64:"):
					rest := line[9:]
					idx := strings.Index(rest, ":")
					if idx < 0 {
						break
					}
					filename := rest[:idx]
					b64data := rest[idx+1:]
					data, err := base64.StdEncoding.DecodeString(b64data)
					if err != nil {
						fmt.Printf("\r\n\033[1;31m✗ decode error: %v\033[0m\r\n", err)
						break
					}
					savePath := filepath.Base(filename)
					if err := os.WriteFile(savePath, data, 0644); err != nil {
						fmt.Printf("\r\n\033[1;31m✗ save error: %v\033[0m\r\n", err)
						break
					}
					fmt.Printf("\r\n\033[1;32m✔ Downloaded\033[0m  %s  \033[2m(%s)\033[0m  →  \033[1m./%s\033[0m\r\n",
						filename, humanSize(int64(len(data))), savePath)

				case strings.HasPrefix(line, "XFER_OK"):
					fmt.Printf("\r\n\033[1;32m✔ Upload complete\033[0m\r\n")

				case strings.HasPrefix(line, "XFER_ERR:"):
					fmt.Printf("\r\n\033[1;31m✗ %s\033[0m\r\n", line[9:])

				default:
					if rawErr == nil {
						fmt.Printf("\r%s\r\n", line)
					} else {
						fmt.Printf("\r%s\n", line)
					}
				}
			} else {
				lineBuf.WriteByte(b)
			}
		}
	}()

	printPrompt()

	var lineBuf []byte

	for {
		select {
		case <-done:
			return
		case b := <-stdinCh:
			switch b {
			case 0x03:
				conn.Write([]byte{0x03})
				if rawErr == nil {
					fmt.Print("^C\r\n")
					printPrompt()
				}
				lineBuf = nil

			case 0x0c:
				fmt.Print("\033[2J\033[H")
				printPrompt()

			case 0x04:
				return

			case 0x7f, 0x08:
				if len(lineBuf) > 0 {
					lineBuf = lineBuf[:len(lineBuf)-1]
					if rawErr == nil {
						fmt.Print("\b \b")
					}
				}

			case 0x1b:
				conn.Write([]byte{0x1b})
				done := false
				for !done {
					select {
					case nb := <-stdinCh:
						conn.Write([]byte{nb})
						if nb >= 0x40 && nb <= 0x7e {
							done = true
						}
					default:
						done = true
					}
				}

			case '\r', '\n':
				if rawErr == nil {
					fmt.Print("\r\n")
				}
				line := strings.TrimSpace(string(lineBuf))
				lineBuf = nil

				if line == "" {
					printPrompt()
					continue
				}

				parts := strings.Fields(line)

				switch parts[0] {
				case "download":
					if len(parts) < 2 {
						fmt.Print("Usage: download <remote_path>\r\n")
						printPrompt()
					} else {
						fmt.Printf("\033[2mRequesting %s ...\033[0m\r\n", parts[1])
						conn.Write([]byte("DOWNLOAD_REQ:" + parts[1] + "\n"))
					}

				case "upload":
					if len(parts) < 2 {
						fmt.Print("Usage: upload <local_path>\r\n")
						printPrompt()
					} else {
						data, err := os.ReadFile(parts[1])
						if err != nil {
							fmt.Printf("\033[1;31mupload: %v\033[0m\r\n", err)
							printPrompt()
						} else {
							destName := filepath.Base(parts[1])
							b64 := base64.StdEncoding.EncodeToString(data)
							fmt.Printf("\033[2mUploading %s  (%s) ...\033[0m\r\n",
								destName, humanSize(int64(len(data))))
							conn.Write([]byte("UPLOAD_B64:" + destName + ":" + b64 + "\n"))
						}
					}

				default:
					conn.Write([]byte(line + "\n"))
				}

			default:
				if b >= 0x20 || b == '\t' {
					if rawErr == nil {
						os.Stdout.Write([]byte{b})
					}
					lineBuf = append(lineBuf, b)
				}
			}
		}
	}
}

func humanSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", float64(n)/(1024*1024*1024))
	}
}
