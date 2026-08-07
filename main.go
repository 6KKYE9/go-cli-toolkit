package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

// 各子命令从 stdin 读全部文本，处理完写到 w
// 单个命令做一件事，互相不耦合，后面加命令只往这张表塞
var commands = map[string]func(string) (string, error){
	"upper":   func(s string) (string, error) { return strings.ToUpper(s), nil },
	"lower":   func(s string) (string, error) { return strings.ToLower(s), nil },
	"trim":    func(s string) (string, error) { return strings.TrimSpace(s) + "\n", nil },
	"title":   func(s string) (string, error) { return titleCase(s), nil },
	"reverse": func(s string) (string, error) { return reverseText(s), nil },
	"wc":      func(s string) (string, error) { return fmt.Sprintf("单词数: %d\n", len(strings.Fields(s))), nil },
	"lines":   func(s string) (string, error) { return fmt.Sprintf("行数: %d\n", countNonEmptyLines(s)), nil },
	"sort": func(s string) (string, error) {
		lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
		sort.Strings(lines)
		return strings.Join(lines, "\n") + "\n", nil
	},
	"dedup": func(s string) (string, error) {
		seen := map[string]bool{}
		var out []string
		for _, l := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n") + "\n", nil
	},
	"nospace": func(s string) (string, error) { return strings.Join(strings.Fields(s), "") + "\n", nil },
	// 单侧去空白
	"ltrim": func(s string) (string, error) { return strings.TrimLeft(s, " \t\r\n") + "\n", nil },
	"rtrim": func(s string) (string, error) { return strings.TrimRight(s, " \t\r\n") + "\n", nil },
	// repeat 把整段文本重复 N 次（N 来自 -n，默认 2）
	"repeat": func(s string) (string, error) {
		n := *lineN
		if n <= 0 {
			n = 2
		}
		var b strings.Builder
		for i := 0; i < n; i++ {
			b.WriteString(s)
		}
		return b.String(), nil
	},
	// slice 取第 m 到 n 个字符（按 rune），-n 给结束位置，再借一个标志给起始
	"slice": func(s string) (string, error) {
		runes := []rune(s)
		start := *sliceStart
		end := *lineN
		if start < 0 {
			start = 0
		}
		if end <= 0 || end > len(runes) {
			end = len(runes)
		}
		if start > end {
			start = end
		}
		return string(runes[start:end]) + "\n", nil
	},
	// uniq 去掉相邻重复行
	"uniq": func(s string) (string, error) {
		lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
		var out []string
		for _, l := range lines {
			if len(out) == 0 || out[len(out)-1] != l {
				out = append(out, l)
			}
		}
		return strings.Join(out, "\n") + "\n", nil
	},
	// base64 编解码，靠 -d 决定方向
	"base64": func(s string) (string, error) {
		s = strings.TrimSpace(s) // 容忍输入里的换行/空格
		if *b64decode {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				return "", err
			}
			return string(b) + "\n", nil
		}
		return base64.StdEncoding.EncodeToString([]byte(s)) + "\n", nil
	},
	// replace 把正则匹配到的部分替换成给定串
	"replace": func(s string) (string, error) {
		if *replPattern == "" {
			return "", fmt.Errorf("replace 需要 -p 正则 和 -r 替换串")
		}
		re, err := regexp.Compile(*replPattern)
		if err != nil {
			return "", err
		}
		return re.ReplaceAllString(s, *replRepl), nil
	},
	// count 统计每个字符出现次数，按频次降序
	"count": func(s string) (string, error) {
		counts := map[rune]int{}
		for _, r := range s {
			if r == '\n' || r == '\r' {
				continue
			}
			counts[r]++
		}
		type kv struct {
			r rune
			c int
		}
		pairs := make([]kv, 0, len(counts))
		for r, c := range counts {
			pairs = append(pairs, kv{r, c})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].c > pairs[j].c })
		var b strings.Builder
		for _, p := range pairs {
			b.WriteString(fmt.Sprintf("%q  %d\n", string(p.r), p.c))
		}
		return b.String(), nil
	},
	// head 取前 N 行
	"head": func(s string) (string, error) {
		return headTail(s, *lineN, true), nil
	},
	// tail 取后 N 行
	"tail": func(s string) (string, error) {
		return headTail(s, *lineN, false), nil
	},
	// freq 词频统计，按次数降序
	"freq": func(s string) (string, error) {
		re := regexp.MustCompile(`[[:alnum:]]+`)
		counts := map[string]int{}
		for _, w := range re.FindAllString(s, -1) {
			counts[strings.ToLower(w)]++
		}
		type kv struct {
			w string
			c int
		}
		pairs := make([]kv, 0, len(counts))
		for w, c := range counts {
			pairs = append(pairs, kv{w, c})
		}
		sort.Slice(pairs, func(i, j int) bool {
			if pairs[i].c == pairs[j].c {
				return pairs[i].w < pairs[j].w
			}
			return pairs[i].c > pairs[j].c
		})
		var b strings.Builder
		for _, p := range pairs {
			b.WriteString(fmt.Sprintf("%-15s %d\n", p.w, p.c))
		}
		return b.String(), nil
	},
}

// titleCase 首字母大写（不引第三方包，简单按空格断词）
func titleCase(s string) string {
	return strings.Title(strings.ToLower(s))
}

func reverseText(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func countNonEmptyLines(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if line != "" {
			n++
		}
	}
	return n
}

// headTail 取前/后 N 行（N<=0 表示全部）
func headTail(s string, n int, head bool) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if n <= 0 || n >= len(lines) {
		return strings.Join(lines, "\n") + "\n"
	}
	if head {
		return strings.Join(lines[:n], "\n") + "\n"
	}
	return strings.Join(lines[len(lines)-n:], "\n") + "\n"
}

// 给特定子命令用的全局 flag（在 run 之前解析）
var (
	b64decode   *bool
	replPattern *string
	replRepl    *string
	lineN       *int
	sliceStart  *int
)

func initFlags() {
	b64decode = flagBool("d", false, "base64 子命令用：解码而不是编码")
	replPattern = flagString("p", "", "replace 子命令用：匹配的正则")
	replRepl = flagString("r", "", "replace 子命令用：替换成这个串")
	lineN = flagInt("n", 10, "head/tail 子命令用：取多少行；repeat 用它表重复次数；slice 用它表结束位置")
	sliceStart = flagInt("m", 0, "slice 子命令用：起始字符位置（从 0 开始）")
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
	res, err := fn(string(b))
	if err != nil {
		return err
	}
	fmt.Fprint(out, res)
	return nil
}

func main() {
	initFlags()
	flag.Parse()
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

// flag 的薄包装，统一入口
func flagBool(name string, def bool, usage string) *bool {
	var b bool
	flag.BoolVar(&b, name, def, usage)
	return &b
}
func flagString(name, def, usage string) *string {
	var s string
	flag.StringVar(&s, name, def, usage)
	return &s
}
func flagInt(name string, def int, usage string) *int {
	var n int
	flag.IntVar(&n, name, def, usage)
	return &n
}
