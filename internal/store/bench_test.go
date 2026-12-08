package store

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkMatchPinyinASCIIOnlyMiss(b *testing.B) {
	text := strings.Repeat("func handleClipboardRequest(ctx context.Context, payload []byte) error { return nil }\n", 30)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if matchPinyin(text, "zxqwy") {
			b.Fatal("unexpected match")
		}
	}
}

func BenchmarkMatchPinyinChineseInitials(b *testing.B) {
	text := "MyTieZ 是一款轻量原生桌面剪贴板历史管理工具，支持隐私保护、开机自启动与全局快捷键"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !matchPinyin(text, "kjzqd") {
			b.Fatal("expected match")
		}
	}
}

func BenchmarkMatchPinyinChineseMiss(b *testing.B) {
	text := strings.Repeat("这是一段用于测试剪贴板拼音搜索性能的中文长文本内容，包含多音字重庆银行长乐未央。", 10)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if matchPinyin(text, "zxqwy") {
			b.Fatal("unexpected match")
		}
	}
}

func BenchmarkTextContentHashRich(b *testing.B) {
	text := strings.Repeat("clipboard rich text body content line\n", 4000)
	html := strings.Repeat("<p style=\"color:#333\"><b>clipboard</b> rich text body content</p>\n", 4000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = TextContentHash(text, html)
	}
}

func BenchmarkListSummariesSearchASCII(b *testing.B) {
	st, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer st.Close()

	codeBody := strings.Repeat("package main\nfunc main() { println(\"hello world\") }\n", 40)
	richHTML := strings.Repeat("<div style=\"color:#222\"><p>Rich <b>formatted</b> snippet</p></div>", 40)
	for i := 0; i < 400; i++ {
		switch i % 4 {
		case 0:
			_, _ = st.SaveText(fmt.Sprintf("Item %d: %s", i, codeBody), SaveOptions{SourceApp: "Code.exe"})
		case 1:
			_, _ = st.SaveText(fmt.Sprintf("第%d条中文剪贴板记录：支持隐私保护与快捷搜索", i), SaveOptions{SourceApp: "WeChat.exe"})
		case 2:
			_, _ = st.SaveText(fmt.Sprintf("Rich entry %d with styled content", i), SaveOptions{HTML: richHTML, SourceApp: "chrome.exe"})
		case 3:
			_, _ = st.SaveText(fmt.Sprintf("https://example.com/docs/guide/%d", i), SaveOptions{SourceApp: "msedge.exe"})
		}
	}
	_, _ = st.SaveText("极速剪贴板工具开机自启动配置说明", SaveOptions{SourceApp: "Notepad.exe"})

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := st.ListSummariesSorted("kjzqd", "", 500, SortActivity)
		if err != nil {
			b.Fatal(err)
		}
		if len(items) != 1 {
			b.Fatalf("expected 1 match, got %d", len(items))
		}
	}
}

func BenchmarkSaveTextWithMaxHistory(b *testing.B) {
	st, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer st.Close()

	for i := 0; i < 200; i++ {
		_, _ = st.SaveText(fmt.Sprintf("seed-item-%d", i), SaveOptions{Deduplicate: true, MaxHistory: 200})
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := st.SaveText(fmt.Sprintf("bench-item-%d", i), SaveOptions{Deduplicate: true, MaxHistory: 200})
		if err != nil {
			b.Fatal(err)
		}
	}
}
