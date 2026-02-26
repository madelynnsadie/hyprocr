package main

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/nussjustin/notify"
	"github.com/otiai10/gosseract/v2"
)

func slurp() string {
	cmd := exec.Command("slurp")
	out, err := cmd.Output()

	if err != nil {
		fmt.Println("failed to run slurp, missing deps?")
		return ""
	}

	return string(out)
}

func grim(geometry string) []byte {
	cmd := exec.Command("grim", "-g", strings.TrimSpace(geometry), "-")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("grim failed: %v\n", err)
		fmt.Printf("output (stderr+stdout): %s\n", string(output))
		return []byte{}
	}

	return output
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func main() {
	g := slurp()

	fmt.Println(g)

	i := grim(g)

	client := gosseract.NewClient()

	defer client.Close()
	client.SetImageFromBytes(i)

	text, _ := client.Text()
	fmt.Println(text)

	conn, _ := dbus.SessionBus()
	n, _ := notify.New(conn)

	n.SendNotification(notify.Notification{
		AppName: "hyprocr",
		Summary: "copied text to clipboard!",
		Body:    truncate(text, 20),
	})

	cmd := exec.Command("wl-copy")

	cmd.Stdin = strings.NewReader(text)

	cmd.Run()
}
