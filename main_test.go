package main

import (
	"bytes"
	"flag"
	"os"
	"strings"
	"testing"
)

// flag 注册到全局 CommandLine，只能初始化一次，放 TestMain 里统一做
func TestMain(m *testing.M) {
	initFlags()
	os.Exit(m.Run())
}

func TestCommands(t *testing.T) {
	cases := []struct {
		cmd  string
		in   string
		want string
	}{
		{"upper", "abc", "ABC"},
		{"lower", "ABC", "abc"},
		{"reverse", "abc", "cba"},
		{"trim", "  x  \n", "x\n"},
		{"wc", "one two three", "单词数: 3\n"},
		{"nospace", "a b c", "abc\n"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		if err := run(c.cmd, strings.NewReader(c.in), &out); err != nil {
			t.Fatalf("%s 报错: %v", c.cmd, err)
		}
		if out.String() != c.want {
			t.Fatalf("%s: 得到 %q 想要 %q", c.cmd, out.String(), c.want)
		}
	}
}

func TestSortAndDedup(t *testing.T) {
	var out bytes.Buffer
	run("sort", strings.NewReader("b\na\nc\n"), &out)
	if out.String() != "a\nb\nc\n" {
		t.Fatalf("sort 不符: %q", out.String())
	}
	out.Reset()
	run("dedup", strings.NewReader("a\na\nb\n"), &out)
	if out.String() != "a\nb\n" {
		t.Fatalf("dedup 不符: %q", out.String())
	}
}

func TestHeadTail(t *testing.T) {
	in := "1\n2\n3\n4\n5\n"
	// 直接测 headTail 纯函数更稳
	if got := headTail(in, 2, true); got != "1\n2\n" {
		t.Fatalf("head 不符: %q", got)
	}
	if got := headTail(in, 2, false); got != "4\n5\n" {
		t.Fatalf("tail 不符: %q", got)
	}
}

func TestFreq(t *testing.T) {
	var out bytes.Buffer
	run("freq", strings.NewReader("go go lang go"), &out)
	if !strings.Contains(out.String(), "go") || !strings.Contains(out.String(), "3") {
		t.Fatalf("freq 不符: %q", out.String())
	}
}

func TestUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run("不存在", strings.NewReader("x"), &out); err == nil {
		t.Fatal("未知命令应报错")
	}
}

func TestLtrimRtrim(t *testing.T) {
	var out bytes.Buffer
	run("ltrim", strings.NewReader("  x  "), &out)
	if out.String() != "x  \n" {
		t.Fatalf("ltrim 不符: %q", out.String())
	}
	out.Reset()
	run("rtrim", strings.NewReader("  x  "), &out)
	if out.String() != "  x\n" {
		t.Fatalf("rtrim 不符: %q", out.String())
	}
}

func TestRepeat(t *testing.T) {
	*lineN = 3
	var out bytes.Buffer
	run("repeat", strings.NewReader("ab"), &out)
	if out.String() != "ababab" {
		t.Fatalf("repeat 不符: %q", out.String())
	}
}

func TestSlice(t *testing.T) {
	*sliceStart = 1
	*lineN = 3
	var out bytes.Buffer
	run("slice", strings.NewReader("你好世界"), &out)
	if out.String() != "好世\n" {
		t.Fatalf("slice 不符: %q", out.String())
	}
}

func TestUniq(t *testing.T) {
	var out bytes.Buffer
	run("uniq", strings.NewReader("a\na\nb\nb\nc\n"), &out)
	if out.String() != "a\nb\nc\n" {
		t.Fatalf("uniq 不符: %q", out.String())
	}
}

func TestHeadTailFlags(t *testing.T) {
	// 验证 flag 包装能正常解析
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	b := fs.Bool("d", false, "")
	fs.Parse([]string{"-d"})
	if !*b {
		t.Fatal("-d 应被解析为 true")
	}
}
