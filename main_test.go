package main

import (
	"bytes"
	"strings"
	"testing"
)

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
		{"nospace", "a b c", "abc"},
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

func TestUnknownCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run("不存在", strings.NewReader("x"), &out); err == nil {
		t.Fatal("未知命令应报错")
	}
}
