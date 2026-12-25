// This program belongs to the lab "The strange line". Started as it is, it
// builds a small Git repository in a new folder in the temp directory. The copy
// of itself that it puts there, called till, reads that repository's price list
// the way a till in a shop does.
//
// You do not have to read it for the lab. history.go gives the answers away.
package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	run := build
	if strings.HasPrefix(filepath.Base(os.Args[0]), "till") {
		run = func() error { return till(os.Args[1:]) }
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// build makes the folder, the history and the till. It only ever writes into
// the folder that it has just made.
func build() error {
	place, err := os.MkdirTemp("", "strange-line-")
	if err != nil {
		return err
	}
	repo := filepath.Join(place, "prices")
	if err := errors.Join(os.Mkdir(repo, 0o755), git(repo, nil, "init", "--quiet", "--initial-branch=main")); err != nil {
		return err
	}
	for _, setting := range [][]string{{"user.name", "You"}, {"user.email", "you@garden.example"}, {"core.autocrlf", "false"}, {"commit.gpgsign", "false"}} {
		if err := git(repo, nil, "config", setting[0], setting[1]); err != nil {
			return err
		}
	}
	for _, c := range history {
		if err := apply(repo, c); err != nil {
			return fmt.Errorf("%s: %w", c.date, err)
		}
	}
	name := "till"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := copySelf(filepath.Join(place, name)); err != nil {
		return err
	}
	fmt.Printf("The history is ready. Go there with:\n\n  cd \"%s\"\n\n", filepath.ToSlash(repo))
	fmt.Println("Nothing in it is needed anywhere else. You can break it, and delete it afterwards.")
	return nil
}

func apply(repo string, c commit) error {
	for _, name := range slices.Sorted(maps.Keys(c.files)) {
		file := filepath.Join(repo, filepath.FromSlash(name))
		if c.files[name] == "" {
			if err := os.Remove(file); err != nil {
				return err
			}
			continue
		}
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(c.files[name]), 0o644)); err != nil {
			return err
		}
	}
	name, mail, _ := strings.Cut(strings.TrimSuffix(c.author, ">"), " <")
	who := []string{
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + mail, "GIT_AUTHOR_DATE=" + c.date,
		"GIT_COMMITTER_NAME=" + name, "GIT_COMMITTER_EMAIL=" + mail, "GIT_COMMITTER_DATE=" + c.date,
	}
	return errors.Join(git(repo, nil, "add", "--all"), git(repo, who, "commit", "--quiet", "--message", c.message))
}

// git runs git in dir without the learner's own settings and hooks, so that the
// history is the same for everybody.
func git(dir string, env []string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	cmd.Env = append(cmd.Env, env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %w\n%s", args[0], err, out)
	}
	return nil
}

func copySelf(target string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	in, err := os.Open(self)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

// till makes the list of tonight and shows what a till reads from it.
func till(args []string) error {
	old := len(args) == 1 && args[0] == "old"
	if len(args) > 0 && !old {
		return errors.New("usage: ../till   for a till with new software\n       ../till old   for one with old software")
	}
	config, err := settings("config/export.conf")
	if err != nil {
		return fmt.Errorf("%w\nPlease run this in the folder prices", err)
	}
	lines, err := list(config)
	if err != nil {
		return err
	}
	start, err := time.Parse("15:04", config["start_at"])
	if err != nil {
		return err
	}
	wait, _ := strconv.Atoi(config["wait_minutes"])
	fmt.Printf("sent at %s to %s\n\n", start.Add(time.Duration(wait)*time.Minute).Format("15:04"), config["send_to"])

	if old || strings.HasPrefix(lines[0], "sep=") {
		lines = lines[1:]
	}
	prices := map[string]string{}
	for _, line := range lines {
		name, price, _ := strings.Cut(line, ";")
		prices[name] = price
	}
	data, err := os.ReadFile("products.csv")
	if err != nil {
		return err
	}
	all := strings.Fields(strings.ReplaceAll(string(data), " ", "_"))
	for _, product := range all {
		name, _, _ := strings.Cut(strings.ReplaceAll(product, "_", " "), ";")
		price, ok := prices[name]
		if !ok {
			price = "no price"
		}
		fmt.Printf("  %-14s %8s\n", name, price)
	}
	fmt.Printf("\n%d of %d products have a price\n", len(prices), len(all))
	return nil
}

func settings(file string) (map[string]string, error) {
	data, err := os.ReadFile(filepath.FromSlash(file))
	if err != nil {
		return nil, err
	}
	config := map[string]string{}
	for line := range strings.Lines(string(data)) {
		if name, value, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") {
			config[strings.TrimSpace(name)] = strings.TrimSpace(value)
		}
	}
	return config, nil
}

func list(config map[string]string) ([]string, error) {
	data, err := os.ReadFile("products.csv")
	if err != nil {
		return nil, err
	}
	var lines []string
	if first := config["first_line"]; first != "" {
		lines = append(lines, first)
	}
	for line := range strings.Lines(string(data)) {
		name, text, _ := strings.Cut(strings.TrimSpace(line), ";")
		price, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("products.csv: the line %q needs a name, a semicolon and a price", strings.TrimSpace(line))
		}
		cents := math.Round(price * 100)
		if config["round_prices"] == "down" {
			cents = math.Floor(price * 100)
		}
		lines = append(lines, fmt.Sprintf("%s;%.2f", name, cents/100))
	}
	return lines, nil
}
