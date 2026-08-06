package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// 各子命令从 stdin 读全部文本，处理完写到 w
// 单个命令做一件事，互相不耦合，后面加命令只改这里
var commands = map[string]func(string) string{
	"upper":    func(s string) string { return strings.ToUpper(s) },
	"lower":    func(s string) string { return strings.ToLower(s) },
	"trim":     func(s string) string { return strings.TrimSpace(s) + "\n" },
	"title":    func(s string) string { return strings.Title(strings.ToLower(s)) },
	"reverse":  reverseText,
	"wc":       wordCount,
	"lines":    countLines,
	"sort":     sortLines,
	"dedup":    dedupLines,
	"nospace":  func(s string) string { return strings.Join(strings.Fields(s), "") },
}

func reverseText(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func wordCount(s string) string {
	n := len(strings.Fields(s))
	return fmt.Sprintf("单词数: %d\n", n)
}

func countLines(s string) string {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if line != "" {
			n++
		}
	}
	return fmt.Sprintf("行数: %d\n", n)
}

func sortLines(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	sort.Strings(lines)
	return strings.Join(lines, "\n") + "\n"
}

func dedupLines(s string) string {
	seen := map[string]bool{}
	var out []string
	for _, l := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n") + "\n"
}

func run(name string, in io.Reader, out io.Writer) error {
	fn, ok := commands[name]
	if !ok {
		return fmt.Errorf("没有这个子命令: %s", name)
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	fmt.Fprint(out, fn(string(b)))
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "子命令:", strings.Join(sortedKeys(), " "))
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func sortedKeys() []string {
	keys := make([]string, 0, len(commands))
	for k := range commands {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
